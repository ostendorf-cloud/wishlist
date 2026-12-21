// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/reqctx"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

const (
	// totpIssuer is the name an authenticator app shows for the account.
	totpIssuer = "wishlist"
	// totpMaxFailures is how many wrong codes an account takes before it refuses codes.
	totpMaxFailures = 5
	// totpLockFor is how long an account refuses codes after totpMaxFailures wrong ones.
	totpLockFor = 15 * time.Minute
	// maxRecoveryCodeInput is the longest recovery code the contract accepts.
	maxRecoveryCodeInput = 20
)

// StartTotpSetup makes a new secret for the owner and stores it, encrypted, as a pending setup. A
// setup that was pending before is replaced. The second factor is not on until ConfirmTotp.
func (s *Service) StartTotpSetup(ctx context.Context, _ gen.StartTotpSetupRequestObject) (gen.StartTotpSetupResponseObject, error) {
	sess, ok := SessionFrom(ctx)
	if !ok {
		return nil, problem.ErrUnauthenticated
	}
	if !sess.HasPassword {
		// The second factor guards the password login. An owner who has none could never turn it off again.
		return nil, problem.ErrTOTPNeedsPassword
	}
	secret, err := GenerateSecret()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	sealed, err := s.box.Seal(sess.OwnerID, secret)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	id, err := token.NewID()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	n, err := s.q.UpsertPendingTOTP(ctx, sqlcgen.UpsertPendingTOTPParams{
		ID: id, OwnerID: sess.OwnerID, SecretCiphertext: sealed, Now: s.opts.Now(),
	})
	if err != nil {
		return nil, problem.ErrInternal.WithCause(fmt.Errorf("store the pending secret: %w", err))
	}
	if n == 0 {
		return nil, problem.ErrTOTPEnabled
	}
	return gen.StartTotpSetup200JSONResponse{
		Secret: EncodeSecret(secret),
		Uri:    ProvisioningURI(totpIssuer, sess.Email, secret),
	}, nil
}

// ConfirmTotp turns the second factor on when the code matches the pending secret. It makes the
// recovery codes and ends every other session of the owner.
func (s *Service) ConfirmTotp(ctx context.Context, req gen.ConfirmTotpRequestObject) (gen.ConfirmTotpResponseObject, error) {
	sess, ok := SessionFrom(ctx)
	if !ok {
		return nil, problem.ErrUnauthenticated
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	row, err := s.q.GetTOTP(ctx, sess.OwnerID)
	if db.IsNoRows(err) || (err == nil && row.ConfirmedAt != nil) {
		return nil, problem.ErrTOTPNotPending
	}
	if err != nil {
		return nil, problem.ErrInternal.WithCause(fmt.Errorf("get the second factor: %w", err))
	}
	now := s.opts.Now()
	if err := lockedError(row, now); err != nil {
		return nil, err
	}
	secret, err := s.box.Open(sess.OwnerID, row.SecretCiphertext)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(fmt.Errorf("open the secret: %w", err))
	}
	step, ok := MatchStep(secret, req.Body.Code, now)
	if !ok {
		return nil, s.failure(ctx, sess.OwnerID)
	}
	codes, err := GenerateRecoveryCodes(RecoveryCodeCount)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	ids := make([]uuid.UUID, len(codes))
	for i := range ids {
		if ids[i], err = token.NewID(); err != nil {
			return nil, problem.ErrInternal.WithCause(err)
		}
	}
	keep := s.currentTokenHash(ctx)
	err = db.InTx(ctx, s.opts.DB, func(q *sqlcgen.Queries) error {
		n, err := q.ConfirmTOTP(ctx, sqlcgen.ConfirmTOTPParams{OwnerID: sess.OwnerID, Step: step, Now: now})
		if err != nil {
			return fmt.Errorf("confirm: %w", err)
		}
		if n == 0 {
			return problem.ErrTOTPNotPending
		}
		if err := q.DeleteRecoveryCodes(ctx, sess.OwnerID); err != nil {
			return fmt.Errorf("delete old recovery codes: %w", err)
		}
		for i, code := range codes {
			err := q.InsertRecoveryCode(ctx, sqlcgen.InsertRecoveryCodeParams{
				ID: ids[i], OwnerID: sess.OwnerID, CodeHash: HashRecoveryCode(code), Now: now,
			})
			if err != nil {
				return fmt.Errorf("store a recovery code: %w", err)
			}
		}
		if err := q.DeleteOtherSessions(ctx, sqlcgen.DeleteOtherSessionsParams{OwnerID: sess.OwnerID, Keep: keep}); err != nil {
			return fmt.Errorf("end the other sessions: %w", err)
		}
		return nil
	})
	if pe, ok := asProblem(err); ok {
		return nil, pe
	}
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	return gen.ConfirmTotp200JSONResponse{Codes: codes}, nil
}

// DisableTotp turns the second factor off. It needs the password and a code or a recovery code.
func (s *Service) DisableTotp(ctx context.Context, req gen.DisableTotpRequestObject) (gen.DisableTotpResponseObject, error) {
	sess, ok := SessionFrom(ctx)
	if !ok {
		return nil, problem.ErrUnauthenticated
	}
	if err := s.limit(ctx); err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	code, recovery := value(req.Body.Code), value(req.Body.RecoveryCode)
	switch {
	case code != "" && recovery != "":
		return nil, problem.Invalid(problem.Field("recovery_code", gen.InvalidFormat))
	case code == "" && recovery == "":
		return nil, problem.Invalid(problem.Field("code", gen.Required))
	}
	owner, err := s.q.GetOwnerByEmailKey(ctx, emailKey(sess.Email))
	if err != nil {
		return nil, problem.ErrInternal.WithCause(fmt.Errorf("get owner: %w", err))
	}
	if owner.PasswordHash == nil {
		// An owner who signed in through a provider has no password to confirm with.
		_, _ = VerifyPassword(s.dummyHash, req.Body.Password)
		return nil, problem.ErrBadLogin
	}
	ok, err = VerifyPassword(*owner.PasswordHash, req.Body.Password)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	if !ok {
		return nil, problem.ErrBadLogin
	}
	if !owner.TotpEnabled {
		return nil, problem.ErrTOTPNotEnabled
	}
	if err := s.checkSecondFactor(ctx, owner.ID, req.Body.Code, req.Body.RecoveryCode); err != nil {
		return nil, err
	}
	err = db.InTx(ctx, s.opts.DB, func(q *sqlcgen.Queries) error {
		if _, err := q.DeleteTOTP(ctx, owner.ID); err != nil {
			return fmt.Errorf("delete the second factor: %w", err)
		}
		if err := q.DeleteRecoveryCodes(ctx, owner.ID); err != nil {
			return fmt.Errorf("delete the recovery codes: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	return gen.DisableTotp204Response{}, nil
}

// checkSecondFactor accepts the code or the recovery code of an owner whose second factor is on. A
// locked account refuses both without looking at them. A wrong or used code counts against the
// lock. Neither given is totp_required.
func (s *Service) checkSecondFactor(ctx context.Context, ownerID uuid.UUID, codeIn, recoveryIn *string) error {
	code, recovery := value(codeIn), value(recoveryIn)
	row, err := s.q.GetTOTP(ctx, ownerID)
	if db.IsNoRows(err) {
		return nil // The second factor was turned off while this request ran.
	}
	if err != nil {
		return problem.ErrInternal.WithCause(fmt.Errorf("get the second factor: %w", err))
	}
	now := s.opts.Now()
	if err := lockedError(row, now); err != nil {
		return err
	}
	switch {
	case code != "":
		secret, err := s.box.Open(ownerID, row.SecretCiphertext)
		if err != nil {
			return problem.ErrInternal.WithCause(fmt.Errorf("open the secret: %w", err))
		}
		if step, ok := MatchStep(secret, code, now); ok {
			n, err := s.q.UseTOTPStep(ctx, sqlcgen.UseTOTPStepParams{OwnerID: ownerID, Step: step, Now: now})
			if err != nil {
				return problem.ErrInternal.WithCause(fmt.Errorf("use the step: %w", err))
			}
			if n == 1 {
				return nil
			}
		}
		return s.failure(ctx, ownerID)
	case recovery != "":
		if len(recovery) <= maxRecoveryCodeInput {
			n, err := s.q.UseRecoveryCode(ctx, sqlcgen.UseRecoveryCodeParams{
				OwnerID: ownerID, CodeHash: HashRecoveryCode(recovery), Now: now,
			})
			if err != nil {
				return problem.ErrInternal.WithCause(fmt.Errorf("use the recovery code: %w", err))
			}
			if n == 1 {
				if err := s.q.ResetTOTPFailures(ctx, sqlcgen.ResetTOTPFailuresParams{OwnerID: ownerID, Now: now}); err != nil {
					return problem.ErrInternal.WithCause(fmt.Errorf("reset the failures: %w", err))
				}
				return nil
			}
		}
		return s.failure(ctx, ownerID)
	default:
		return problem.ErrTOTPRequired
	}
}

// failure counts a wrong code against the account and answers totp_invalid. The count and the lock
// are written outside of any transaction of the caller, so an error answer does not undo them.
func (s *Service) failure(ctx context.Context, ownerID uuid.UUID) error {
	now := s.opts.Now()
	_, err := s.q.RecordTOTPFailure(ctx, sqlcgen.RecordTOTPFailureParams{
		OwnerID: ownerID, MaxAttempts: totpMaxFailures, LockUntil: now.Add(totpLockFor), Now: now,
	})
	if err != nil {
		return problem.ErrInternal.WithCause(fmt.Errorf("record the failure: %w", err))
	}
	return problem.ErrTOTPInvalid
}

// lockedError is rate_limited with the time left when the account refuses codes, and nil otherwise.
func lockedError(row sqlcgen.GetTOTPRow, now time.Time) error {
	if row.LockedUntil != nil && row.LockedUntil.After(now) {
		return problem.RateLimited(row.LockedUntil.Sub(now))
	}
	return nil
}

// currentTokenHash is the hash of the session token of the request, or nil without one.
func (s *Service) currentTokenHash(ctx context.Context) []byte {
	c, err := reqctx.Request(ctx).Cookie(s.opts.Cookies.SessionName())
	if err != nil {
		return nil
	}
	return token.Hash(c.Value)
}

func value(s *string) string {
	if s == nil {
		return ""
	}
	return strings.TrimSpace(*s)
}

func asProblem(err error) (*problem.Error, bool) {
	var pe *problem.Error
	if err != nil && errors.As(err, &pe) {
		return pe, true
	}
	return nil, false
}
