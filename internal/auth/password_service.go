// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"fmt"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
)

// ChangePassword replaces the password of the owner. It needs the current one, and a code or a
// recovery code when the second factor is on. The current session stays and every other one ends.
// API tokens stay valid.
func (s *Service) ChangePassword(ctx context.Context, req gen.ChangePasswordRequestObject) (gen.ChangePasswordResponseObject, error) {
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
	if value(req.Body.Code) != "" && value(req.Body.RecoveryCode) != "" {
		return nil, problem.Invalid(problem.Field("recovery_code", gen.InvalidFormat))
	}
	// Before the second factor, so a refused new password does not use up a code.
	var fields []gen.FieldError
	if req.Body.CurrentPassword == "" {
		fields = append(fields, problem.Field("current_password", gen.Required))
	}
	if fields = append(fields, passwordErrors("new_password", req.Body.NewPassword)...); len(fields) > 0 {
		return nil, problem.Invalid(fields...)
	}
	owner, err := s.q.GetOwnerByEmailKey(ctx, emailKey(sess.Email))
	if db.IsNoRows(err) {
		return nil, problem.ErrUnauthenticated // A call that ran at the same time deleted the account.
	}
	if err != nil {
		return nil, problem.ErrInternal.WithCause(fmt.Errorf("get owner: %w", err))
	}
	if owner.ID != sess.OwnerID {
		return nil, problem.ErrUnauthenticated // The account is gone and the address was taken again.
	}
	if owner.PasswordHash == nil {
		return nil, problem.ErrNoPassword
	}
	ok, err = VerifyPassword(*owner.PasswordHash, req.Body.CurrentPassword)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	if !ok {
		return nil, problem.ErrBadLogin
	}
	if owner.TotpEnabled {
		if err := s.checkSecondFactor(ctx, owner.ID, req.Body.Code, req.Body.RecoveryCode); err != nil {
			return nil, err
		}
	}
	hash, err := HashPassword(req.Body.NewPassword)
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	keep := s.currentTokenHash(ctx)
	err = db.InTx(ctx, s.opts.DB, func(q *sqlcgen.Queries) error {
		n, err := q.ChangeOwnerPassword(ctx, sqlcgen.ChangeOwnerPasswordParams{
			ID: owner.ID, OldHash: owner.PasswordHash, NewHash: &hash, Now: s.opts.Now(),
		})
		if err != nil {
			return fmt.Errorf("change the password: %w", err)
		}
		if n == 0 {
			return problem.ErrBadLogin // The password changed or ended while this request ran.
		}
		if err := q.DeleteOtherSessions(ctx, sqlcgen.DeleteOtherSessionsParams{OwnerID: owner.ID, Keep: keep}); err != nil {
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
	return gen.ChangePassword204Response{}, nil
}
