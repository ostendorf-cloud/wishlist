// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package store

// Everything the guest side reads and writes: the list behind a share token,
// the reservations, and the comment thread. This is the one file that may name
// the reservations table. boundary_test.go fails when another file in this
// package does, which is what keeps a reservation blind to the owner
// (docs/adr/0001-blind-reservations.md).

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrClosed is returned when a guest tries to take a wish on a list whose
// owner has closed reservations.
var ErrClosed = errors.New("list closed for reservations")

// ErrTaken is returned when other guests already hold so much of the wish that
// the wanted quantity is used up. It is a conflict, not a bad input.
var ErrTaken = errors.New("wish already taken")

// ErrInvalidQuantity is returned for a quantity below 1, above maxQuantity, or
// above what the wish asks for in total.
var ErrInvalidQuantity = errors.New("invalid quantity")

// ErrInvalidAmount is returned for a pledge that is not between 1 and
// MaxAmountCents.
var ErrInvalidAmount = errors.New("invalid amount")

// ErrHasPledge is returned when a guest takes a wish that other guests already
// pledge money to. A pledge and a full reservation exclude each other on one
// wish.
var ErrHasPledge = errors.New("wish already has a pledge")

// ErrHasReservation is returned when a guest pledges to a wish that a guest
// already took in full, the pledge's counterpart of ErrHasPledge.
var ErrHasReservation = errors.New("wish already has a reservation")

// ErrGuestKeyRequired is returned when a guest write comes without the
// guest's key: the key is what lets a guest undo their own entry later.
var ErrGuestKeyRequired = errors.New("guest key is required")

// Input limits, far above any real wish and far below what PostgreSQL's
// integer columns hold, so the database never answers with a raw check or
// overflow error for a plausible mistake.
const (
	maxQuantity = 10_000

	// MaxAmountCents is the one limit of a pledge, as high as the owner may
	// price a wish. The guest handler checks the same value, so the store
	// tests pin the limit a guest can really reach.
	MaxAmountCents = int64(1_000_000_000)
)

// Reservation states.
const (
	StateReserved = "reserved"
	StateBought   = "bought"
)

// Reservation is a guest's claim on a wish, either a full one (AmountCents is
// nil) or a pledge of money towards it. Nothing the owner ever sees.
type Reservation struct {
	ID          int64
	WishID      int64
	GuestName   string
	Quantity    int
	State       string
	AmountCents *int64
	Mine        bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// GuestList is a list as a guest sees it, with the name of the person whose
// wishes they are.
type GuestList struct {
	List
	OwnerName string
}

// GuestWish is a wish as a guest sees it: with who took it and how much the
// pledges to it add up to.
type GuestWish struct {
	Wish
	Reservations  []Reservation
	TakenQuantity int
	PledgedCents  int64
	Mine          *Reservation
}

// Open is how many of the wanted quantity nobody has taken yet.
func (g GuestWish) Open() int {
	return max(g.Quantity-g.TakenQuantity, 0)
}

// Taken is true when the wish needs nobody else.
func (g GuestWish) Taken() bool { return g.Open() == 0 }

// OpenCents is what the pledges still miss of the price, 0 when there is no
// price or it is covered.
func (g GuestWish) OpenCents() int64 {
	if g.PriceCents == nil {
		return 0
	}
	return max(*g.PriceCents-g.PledgedCents, 0)
}

// ListByToken resolves a share token. An archived list and an unknown token are
// the same answer, so a guest cannot tell one from the other.
func (s *GuestStore) ListByToken(ctx context.Context, token string) (GuestList, error) {
	if token == "" {
		return GuestList{}, ErrNotFound
	}
	var list GuestList
	err := s.pool.QueryRow(ctx, `
		select l.id, l.owner_id, l.title, l.occasion, l.event_date, l.greeting,
		       coalesce(l.share_token, ''), l.reserve_open, l.archived, l.created_at, l.updated_at,
		       case when o.display_name <> '' then o.display_name else o.username end
		from lists l
		join owners o on o.id = l.owner_id
		where l.share_token = $1 and not l.archived`, token,
	).Scan(&list.ID, &list.OwnerID, &list.Title, &list.Occasion, &list.EventDate, &list.Greeting,
		&list.ShareToken, &list.ReserveOpen, &list.Archived, &list.CreatedAt, &list.UpdatedAt,
		&list.OwnerName)
	if err != nil {
		return GuestList{}, fmt.Errorf("share token: %w", notFound(err))
	}
	return list, nil
}

// WishOnList resolves a wish id against a list: the proof that the wish
// belongs to that token, without any reservation.
func (s *GuestStore) WishOnList(ctx context.Context, listID, wishID int64) (Wish, error) {
	var wish Wish
	err := scanWish(s.pool.QueryRow(ctx,
		`select `+wishColumns+` from wishes where id = $1 and list_id = $2 and not archived`,
		wishID, listID), &wish)
	if err != nil {
		return Wish{}, fmt.Errorf("wish on list: %w", notFound(err))
	}
	return wish, nil
}

// GuestWishes are the wishes of a list with every reservation on them. guestKey
// marks the viewer's own entries, which are the only ones they may undo.
//
// A row with an amount is a pledge. It does not use up the quantity of the wish,
// and the sum of the pledges is computed by the query.
func (s *GuestStore) GuestWishes(ctx context.Context, listID int64, guestKey string) ([]GuestWish, error) {
	rows, err := s.pool.Query(ctx, `
		select `+wishColumns+`
		from wishes
		where list_id = $1 and not archived
		order by priority desc, position, id`, listID)
	if err != nil {
		return nil, fmt.Errorf("guest wishes: %w", err)
	}
	defer rows.Close()

	wishes := make([]GuestWish, 0, 16)
	index := map[int64]int{}
	for rows.Next() {
		var wish GuestWish
		if err := scanWish(rows, &wish.Wish); err != nil {
			return nil, fmt.Errorf("guest wishes: %w", err)
		}
		index[wish.ID] = len(wishes)
		wishes = append(wishes, wish)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("guest wishes: %w", err)
	}
	if len(wishes) == 0 {
		return wishes, nil
	}

	reservations, err := s.pool.Query(ctx, `
		select r.id, r.wish_id, r.guest_name, r.quantity, r.state, r.amount_cents,
		       r.guest_key = $2, r.created_at, r.updated_at,
		       coalesce(sum(r.amount_cents) over (partition by r.wish_id), 0)::bigint
		from reservations r
		join wishes w on w.id = r.wish_id
		where w.list_id = $1
		order by r.created_at, r.id`, listID, guestKey)
	if err != nil {
		return nil, fmt.Errorf("reservations: %w", err)
	}
	defer reservations.Close()

	for reservations.Next() {
		var r Reservation
		var pledged int64
		if err := reservations.Scan(&r.ID, &r.WishID, &r.GuestName, &r.Quantity, &r.State,
			&r.AmountCents, &r.Mine, &r.CreatedAt, &r.UpdatedAt, &pledged); err != nil {
			return nil, fmt.Errorf("reservations: %w", err)
		}
		at, ok := index[r.WishID]
		if !ok {
			// An archived wish keeps its reservations; it is simply not shown.
			continue
		}
		wish := &wishes[at]
		wish.Reservations = append(wish.Reservations, r)
		if r.AmountCents != nil {
			// Several guests pay towards one present: nothing is used up.
			wish.PledgedCents = pledged
		} else {
			wish.TakenQuantity += r.Quantity
		}
		if r.Mine {
			mine := r
			wish.Mine = &mine
		}
	}
	if err := reservations.Err(); err != nil {
		return nil, fmt.Errorf("reservations: %w", err)
	}
	return wishes, nil
}

// GuestWish is one wish of a list, for the pages that show a single one.
func (s *GuestStore) GuestWish(ctx context.Context, listID, wishID int64, guestKey string) (GuestWish, error) {
	wishes, err := s.GuestWishes(ctx, listID, guestKey)
	if err != nil {
		return GuestWish{}, err
	}
	for _, wish := range wishes {
		if wish.ID == wishID {
			return wish, nil
		}
	}
	return GuestWish{}, ErrNotFound
}

// Reserve is what a guest does with a wish: take it, or change what they took.
// One row per guest and wish, so a reload cannot take the same wish twice.
//
// state is reserved or bought. The list has to be open and the wish has to be
// on it, both checked in the transaction rather than beforehand: two guests
// click at the same time. A wish with a pledge on it is ErrHasPledge: a pledge
// and a full reservation exclude each other. The check runs under the lock on
// the wish row, which Pledge takes too, so a pledge and a reservation that
// arrive together cannot both pass.
func (s *GuestStore) Reserve(ctx context.Context, listID, wishID int64, guestKey, guestName, state string, quantity int) error {
	if guestKey == "" {
		return ErrGuestKeyRequired
	}
	if state != StateReserved && state != StateBought {
		return fmt.Errorf("state %q is not reserved or bought", state)
	}
	if quantity < 1 || quantity > maxQuantity {
		return fmt.Errorf("%w: %d is not between 1 and %d", ErrInvalidQuantity, quantity, maxQuantity)
	}

	return runTx(ctx, s.pool, func(tx pgx.Tx) error {
		var open bool
		var wanted int
		err := tx.QueryRow(ctx, `
			select l.reserve_open, w.quantity
			from wishes w
			join lists l on l.id = w.list_id
			where w.id = $1 and w.list_id = $2 and not w.archived and not l.archived
			for no key update of w`, wishID, listID).Scan(&open, &wanted)
		if err != nil {
			return notFound(err)
		}
		if !open {
			return ErrClosed
		}

		// How much others have taken, without this guest's own row, and whether
		// anybody pledged money to the wish.
		var taken int
		var pledged bool
		if err := tx.QueryRow(ctx, `
			select coalesce(sum(quantity) filter (where guest_key <> $2), 0),
			       coalesce(bool_or(amount_cents is not null), false)
			from reservations
			where wish_id = $1`, wishID, guestKey).Scan(&taken, &pledged); err != nil {
			return fmt.Errorf("taken: %w", err)
		}
		if pledged {
			return ErrHasPledge
		}
		if quantity > wanted {
			// Nobody else is involved: the request alone asks for too much.
			return fmt.Errorf("%w: %d asked, %d wanted", ErrInvalidQuantity, quantity, wanted)
		}
		if taken+quantity > wanted {
			return ErrTaken
		}

		_, err = tx.Exec(ctx, `
			insert into reservations (wish_id, guest_key, guest_name, quantity, state)
			values ($1, $2, $3, $4, $5)
			on conflict (wish_id, guest_key) do update
			set guest_name = excluded.guest_name,
			    quantity = excluded.quantity,
			    state = excluded.state,
			    updated_at = now()`,
			wishID, guestKey, guestName, quantity, state)
		if err != nil {
			return fmt.Errorf("reserve: %w", err)
		}
		return nil
	})
}

// Release undoes a guest's own reservation. Somebody else's is ErrNotFound: the
// cookie is what identifies a guest. A pledge is not a reservation, it is
// taken back by Withdraw, so Release leaves it alone.
func (s *GuestStore) Release(ctx context.Context, listID, wishID int64, guestKey string) error {
	if guestKey == "" {
		return ErrNotFound
	}
	tag, err := s.pool.Exec(ctx, `
		delete from reservations
		where wish_id = $1 and guest_key = $2 and amount_cents is null
		  and wish_id in (select id from wishes where list_id = $3)`,
		wishID, guestKey, listID)
	if err != nil {
		return fmt.Errorf("release: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Pledge is what a guest pays towards a wish: a free amount, set again by a
// repeat. The unique index on (wish_id, guest_key) keeps it one row per guest
// and wish, and one upsert writes it, so two guests pledging at the same moment
// both succeed. Nothing reads the sum before writing: it is computed when the
// list is read, and a pledge above the open rest is allowed.
//
// guestName is what other guests see next to the amount, and may be empty. The
// list has to be open and the wish has to be on it. A wish that a guest took in
// full, this guest included, is ErrHasReservation: a pledge and a full
// reservation exclude each other, and the guest releases first. The check runs
// under the lock on the wish row, which Reserve takes too.
func (s *GuestStore) Pledge(ctx context.Context, listID, wishID int64, guestKey, guestName string, amountCents int64) error {
	if guestKey == "" {
		return ErrGuestKeyRequired
	}
	if amountCents < 1 || amountCents > MaxAmountCents {
		return fmt.Errorf("%w: %d cents is not between 1 and %d", ErrInvalidAmount, amountCents, MaxAmountCents)
	}

	return runTx(ctx, s.pool, func(tx pgx.Tx) error {
		var open bool
		err := tx.QueryRow(ctx, `
			select l.reserve_open
			from wishes w
			join lists l on l.id = w.list_id
			where w.id = $1 and w.list_id = $2 and not w.archived and not l.archived
			for no key update of w`, wishID, listID).Scan(&open)
		if err != nil {
			return notFound(err)
		}
		if !open {
			return ErrClosed
		}
		var reserved bool
		if err := tx.QueryRow(ctx, `
			select exists (select 1 from reservations where wish_id = $1 and amount_cents is null)`,
			wishID).Scan(&reserved); err != nil {
			return fmt.Errorf("pledge: %w", err)
		}
		if reserved {
			return ErrHasReservation
		}
		_, err = tx.Exec(ctx, `
			insert into reservations (wish_id, guest_key, guest_name, quantity, state, amount_cents)
			values ($1, $2, $3, 1, $4, $5)
			on conflict (wish_id, guest_key) do update
			set guest_name = excluded.guest_name,
			    quantity = 1,
			    state = excluded.state,
			    amount_cents = excluded.amount_cents,
			    updated_at = now()`,
			wishID, guestKey, guestName, StateReserved, amountCents)
		if err != nil {
			return fmt.Errorf("pledge: %w", err)
		}
		return nil
	})
}

// Withdraw takes a guest's own pledge back. Somebody else's, a missing one and
// the guest's own full reservation are ErrNotFound: the cookie is what
// identifies a guest. It works on a closed list, like Release.
func (s *GuestStore) Withdraw(ctx context.Context, listID, wishID int64, guestKey string) error {
	if guestKey == "" {
		return ErrNotFound
	}
	tag, err := s.pool.Exec(ctx, `
		delete from reservations
		where wish_id = $1 and guest_key = $2 and amount_cents is not null
		  and wish_id in (select id from wishes where list_id = $3)`,
		wishID, guestKey, listID)
	if err != nil {
		return fmt.Errorf("withdraw: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GuestComments are the comments a guest sees on the wishes of a list: every
// guest comment, whatever its visibility, and the owner's answers to the
// guest's own comments, never an answer to somebody else's. An answer reaches
// exactly the guest who asked, so the filter on the parent is deliberate. An
// answer without a parent (null reply_to) matches nobody.
func (s *GuestStore) GuestComments(ctx context.Context, listID int64, guestKey string) (map[int64][]Comment, error) {
	rows, err := s.pool.Query(ctx, `
		select c.id, c.wish_id, c.author_kind, c.author, c.body, c.visibility,
		       c.guest_key <> '' and c.guest_key = $2, c.created_at, coalesce(c.reply_to, 0)
		from comments c
		join wishes w on w.id = c.wish_id
		left join comments p on p.id = c.reply_to
		where w.list_id = $1 and not w.archived
		  and (c.author_kind = 'guest'
		       or (p.guest_key <> '' and p.guest_key = $2))
		order by c.created_at, c.id`, listID, guestKey)
	if err != nil {
		return nil, fmt.Errorf("comments: %w", err)
	}
	out, err := scanComments(rows)
	if err != nil {
		return nil, fmt.Errorf("comments: %w", err)
	}
	return out, nil
}

// AddGuestComment writes a guest's message. visibility guests keeps it among
// the guests, visibility owner asks the owner, who then sees it.
func (s *GuestStore) AddGuestComment(ctx context.Context, listID, wishID int64, guestKey, author, body, visibility string) error {
	if guestKey == "" {
		return ErrGuestKeyRequired
	}
	if visibility != VisibleToGuests && visibility != VisibleToOwner {
		return fmt.Errorf("visibility %q is not guests or owner", visibility)
	}
	tag, err := s.pool.Exec(ctx, `
		insert into comments (wish_id, author_kind, guest_key, author, body, visibility)
		select w.id, $3, $4, $5, $6, $7
		from wishes w
		join lists l on l.id = w.list_id
		where w.id = $1 and w.list_id = $2 and not w.archived and not l.archived`,
		wishID, listID, AuthorGuest, guestKey, author, body, visibility)
	if err != nil {
		return fmt.Errorf("add comment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// CountGuestComments counts the comments a guest wrote on a list within the
// window before now. The guest API caps how many a guest may write. A comment
// the guest deleted is gone and no longer counts.
func (s *GuestStore) CountGuestComments(ctx context.Context, listID int64, guestKey string, window time.Duration) (int, error) {
	if guestKey == "" {
		return 0, nil
	}
	var n int
	err := s.pool.QueryRow(ctx, `
		select count(*)
		from comments c
		join wishes w on w.id = c.wish_id
		where w.list_id = $1 and c.author_kind = $2 and c.guest_key = $3
		  and c.created_at > now() - make_interval(secs => $4)`,
		listID, AuthorGuest, guestKey, window.Seconds()).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("count comments: %w", err)
	}
	return n, nil
}

// DeleteComment removes a guest's own comment, identified by their cookie.
func (s *GuestStore) DeleteComment(ctx context.Context, listID, commentID int64, guestKey string) error {
	if guestKey == "" {
		return ErrNotFound
	}
	tag, err := s.pool.Exec(ctx, `
		delete from comments
		where id = $1 and guest_key = $2
		  and wish_id in (select id from wishes where list_id = $3)`,
		commentID, guestKey, listID)
	if err != nil {
		return fmt.Errorf("delete comment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
