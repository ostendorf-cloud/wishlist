// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/reqctx"
)

// Account is what the deletion of an account needs from the sign-in.
type Account interface {
	// ConfirmAccountDeletion refuses a deletion that the owner of the session did not confirm.
	ConfirmAccountDeletion(ctx context.Context, body *gen.AccountDeletion) error
	// Cookies are the cookie settings, to clear the cookies of the owner.
	Cookies() auth.Cookies
}

// DeleteAccount deletes the account of the owner with everything that belongs to it.
func (s *Service) DeleteAccount(ctx context.Context, req gen.DeleteAccountRequestObject) (gen.DeleteAccountResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.account.ConfirmAccountDeletion(ctx, req.Body); err != nil {
		return nil, err
	}
	var keys []string
	// The locks on the owner and the lists keep new lists and wishes out, so the third statement sees
	// every wish and waits for an upload that is still open.
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		if _, err := q.LockOwner(ctx, owner); db.IsNoRows(err) {
			return problem.ErrUnauthenticated
		} else if err != nil {
			return internal("lock owner", err)
		}
		if _, err := q.LockListsOfOwner(ctx, owner); err != nil {
			return internal("lock lists", err)
		}
		var err error
		if keys, err = q.LockImageKeysOfOwner(ctx, owner); err != nil {
			return internal("lock wishes", err)
		}
		if _, err := q.DeleteOwner(ctx, owner); err != nil {
			return internal("delete owner", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.account.Cookies().ClearOwner(reqctx.Writer(ctx))
	s.deleteObjects(ctx, keys...)
	return gen.DeleteAccount204Response{}, nil
}
