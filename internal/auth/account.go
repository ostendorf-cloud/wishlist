// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"context"
	"fmt"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
)

// ConfirmAccountDeletion checks that the owner of the session means to delete the account. An owner
// with a password sends it, and a code or a recovery code when the second factor is on. An owner who
// signed in through a provider has none and sends the email address of the account.
func (s *Service) ConfirmAccountDeletion(ctx context.Context, body *gen.AccountDeletion) error {
	sess, ok := SessionFrom(ctx)
	if !ok {
		return problem.ErrUnauthenticated
	}
	if err := s.limit(ctx); err != nil {
		return err
	}
	if body == nil {
		return problem.Invalid(problem.Field("body", gen.Required))
	}
	if value(body.Code) != "" && value(body.RecoveryCode) != "" {
		return problem.Invalid(problem.Field("recovery_code", gen.InvalidFormat))
	}
	owner, err := s.q.GetOwnerByEmailKey(ctx, emailKey(sess.Email))
	if db.IsNoRows(err) {
		return problem.ErrUnauthenticated // A call that ran at the same time deleted the account.
	}
	if err != nil {
		return problem.ErrInternal.WithCause(fmt.Errorf("get owner: %w", err))
	}
	if owner.ID != sess.OwnerID {
		return problem.ErrUnauthenticated // The account is gone and the address was taken again.
	}
	if owner.PasswordHash != nil {
		if body.Password == nil || *body.Password == "" {
			return problem.Invalid(problem.Field("password", gen.Required))
		}
		ok, err := VerifyPassword(*owner.PasswordHash, *body.Password)
		if err != nil {
			return problem.ErrInternal.WithCause(err)
		}
		if !ok {
			return problem.ErrBadLogin
		}
	} else {
		switch key := emailKey(value(body.Email)); {
		case key == "":
			return problem.Invalid(problem.Field("email", gen.Required))
		case key != owner.EmailKey:
			return problem.Invalid(problem.Field("email", gen.InvalidFormat))
		}
	}
	if owner.TotpEnabled {
		return s.checkSecondFactor(ctx, owner.ID, body.Code, body.RecoveryCode)
	}
	return nil
}
