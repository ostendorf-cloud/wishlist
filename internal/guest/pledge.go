// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

func toSharedPledge(name string, amountCents int64, mine bool) gen.SharedPledge {
	return gen.SharedPledge{Name: name, AmountCents: amountCents, Mine: mine}
}

// pledgesOrEmpty makes a wish without pledges answer an empty array, not null.
func pledgesOrEmpty(p []gen.SharedPledge) []gen.SharedPledge {
	if p == nil {
		return []gen.SharedPledge{}
	}
	return p
}

// PledgeWish adds the amount of the guest to the pledges of a wish. A second call changes the
// first pledge of the guest. The pledges of all guests never exceed the price.
func (s *Service) PledgeWish(ctx context.Context, req gen.PledgeWishRequestObject) (gen.PledgeWishResponseObject, error) {
	if err := s.limit(ctx, req.Token); err != nil {
		return nil, err
	}
	amount, name, err := validatePledge(req.Body)
	if err != nil {
		return nil, err
	}
	guestKey, err := s.identity(ctx, true)
	if err != nil {
		return nil, err
	}
	id, err := token.NewID()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		// The lock comes first, then the other table is read: a reservation and a pledge that
		// arrive together are served one after the other, and the sum cannot overshoot.
		wish, err := q.LockSharedWish(ctx, sqlcgen.LockSharedWishParams{WishID: req.WishId, ShareToken: ptr(req.Token)})
		if db.IsNoRows(err) {
			return problem.ErrNotFound
		}
		if err != nil {
			return internal("lock wish", err)
		}
		if !wish.ReserveOpen {
			return problem.ErrListClosed
		}
		existed := true
		own, err := q.GetOwnPledge(ctx, sqlcgen.GetOwnPledgeParams{WishID: req.WishId, GuestKeyHash: guestKey})
		switch {
		case db.IsNoRows(err):
			existed = false
		case err != nil:
			return internal("look for the pledge", err)
		}
		// Lowering a pledge, or changing only the name, always works: the owner may have changed the
		// wish after the pledge, and a guest must be able to take their money back.
		if !existed || amount > own {
			if wish.Quantity != 1 || wish.PriceCents == nil || *wish.PriceCents <= 0 {
				return problem.ErrNotPledgeable
			}
			reserved, err := q.HasAnyReservation(ctx, req.WishId)
			if err != nil {
				return internal("look for reservations", err)
			}
			if reserved {
				return problem.ErrHasReservation
			}
			others, err := q.SumPledgedByOthers(ctx, sqlcgen.SumPledgedByOthersParams{WishID: req.WishId, GuestKeyHash: guestKey})
			if err != nil {
				return internal("sum the pledges", err)
			}
			// Compare without adding: the sum of two large numbers could wrap around.
			if amount > *wish.PriceCents-others {
				return problem.ErrNotAvailable
			}
		}
		if _, err := q.UpsertPledge(ctx, sqlcgen.UpsertPledgeParams{
			ID: id, WishID: req.WishId, GuestKeyHash: guestKey, GuestName: name, AmountCents: amount, Now: s.now(),
		}); err != nil {
			return internal("save the pledge", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	view, err := s.view(ctx, req.Token, req.WishId, guestKey)
	if err != nil {
		return nil, err
	}
	return gen.PledgeWish200JSONResponse(view), nil
}

// WithdrawPledge removes the pledge of the guest. It works on a closed list and never touches the
// pledge of another guest.
func (s *Service) WithdrawPledge(ctx context.Context, req gen.WithdrawPledgeRequestObject) (gen.WithdrawPledgeResponseObject, error) {
	if err := s.limit(ctx, req.Token); err != nil {
		return nil, err
	}
	guestKey, err := s.identity(ctx, false)
	if err != nil {
		return nil, err
	}
	if _, err := s.q.SharedWishInList(ctx, sqlcgen.SharedWishInListParams{WishID: req.WishId, ShareToken: ptr(req.Token)}); db.IsNoRows(err) {
		return nil, problem.ErrNotFound
	} else if err != nil {
		return nil, internal("find wish", err)
	}
	n, err := s.q.DeletePledge(ctx, sqlcgen.DeletePledgeParams{WishID: req.WishId, GuestKeyHash: guestKey})
	if err != nil {
		return nil, internal("delete the pledge", err)
	}
	if n == 0 {
		return nil, problem.ErrNotFound
	}
	view, err := s.view(ctx, req.Token, req.WishId, guestKey)
	if err != nil {
		return nil, err
	}
	return gen.WithdrawPledge200JSONResponse(view), nil
}

// maxPledgeCents is the highest amount of one pledge, 10 billion in the main unit of a currency.
const maxPledgeCents = 1_000_000_000_000

func validatePledge(body *gen.PledgeWishJSONRequestBody) (amount int64, name string, err error) {
	if body == nil {
		return 0, "", problem.Invalid(problem.Field("amount_cents", gen.Required))
	}
	var fields []gen.FieldError
	if body.AmountCents < 1 || body.AmountCents > maxPledgeCents {
		fields = append(fields, problem.Field("amount_cents", gen.OutOfRange))
	}
	if body.Name != nil {
		name = strings.TrimSpace(*body.Name)
		if utf8.RuneCountInString(name) > maxNameRune {
			fields = append(fields, problem.Field("name", gen.TooLong))
		}
	}
	if len(fields) > 0 {
		return 0, "", problem.Invalid(fields...)
	}
	return body.AmountCents, name, nil
}
