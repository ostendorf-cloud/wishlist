// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

const dateLayout = "2006-01-02"

// List is what a guest sees of a shared list. The explicit copy keeps a field
// added to a store type off the wire until somebody adds it here: no owner id,
// no share token, no login, no name of another guest.
type List struct {
	Title    string `json:"title"`
	Occasion string `json:"occasion"`
	Greeting string `json:"greeting"`
	// EventDate is YYYY-MM-DD, or null.
	EventDate *string `json:"event_date"`
	// ReserveOpen says whether guests may still take wishes.
	ReserveOpen bool `json:"reserve_open"`
	// OwnerName is the name the owner shows to guests.
	OwnerName string `json:"owner_name"`
	// Returning is true when the browser sent a guest key of the right shape.
	// The server keeps no state for a key, so any such key counts, whether this
	// server issued it or not.
	Returning bool   `json:"returning"`
	Wishes    []Wish `json:"wishes"`
}

// Wish is one wish of a shared list.
type Wish struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Shop        string `json:"shop"`
	PriceCents  *int64 `json:"price_cents"`
	Currency    string `json:"currency"`
	Priority    int    `json:"priority"`
	Quantity    int    `json:"quantity"`
	GroupGift   bool   `json:"group_gift"`
	// HasPicture says whether the wish has an uploaded picture. The object key
	// stays on the server: the picture is read from PicturePattern.
	HasPicture bool `json:"has_picture"`
	// Open is how many of the wanted quantity nobody has taken yet.
	Open int `json:"open"`
	// Mine says whether this guest holds a part of the wish.
	Mine bool `json:"mine"`
	// PledgedCents is the sum of the pledges on a group gift, 0 on any other
	// wish. It may be above the price: a pledge above the open rest is allowed.
	PledgedCents int64 `json:"pledged_cents"`
	// Pledges are the pledges on a group gift, oldest first, with the names the
	// guests chose. Empty on any other wish.
	Pledges []Pledge `json:"pledges"`
	// Comments are the messages of the guests on this wish, oldest first.
	Comments []Comment `json:"comments"`
}

// Pledge is what a guest pays towards a group gift. Name is what the guest chose
// to show, or empty. Mine marks the pledge of this guest, the only one they may
// change. No id and no key: nothing names a pledge to another guest.
type Pledge struct {
	Name        string `json:"name"`
	AmountCents int64  `json:"amount_cents"`
	Mine        bool   `json:"mine"`
}

// Comment is a message on a wish. Author is the name its writer chose, or
// empty. Mine marks the comments of this guest, the only ones they may delete.
// FromOwner marks the owner's answer to a comment of this guest: no other guest
// is sent it.
type Comment struct {
	ID        int64  `json:"id"`
	Author    string `json:"author"`
	Body      string `json:"body"`
	Mine      bool   `json:"mine"`
	FromOwner bool   `json:"from_owner"`
	CreatedAt string `json:"created_at"`
}

func listResponse(l store.GuestList, wishes []store.GuestWish, comments map[int64][]store.Comment, returning bool) List {
	out := List{
		Title:       l.Title,
		Occasion:    l.Occasion,
		Greeting:    l.Greeting,
		ReserveOpen: l.ReserveOpen,
		OwnerName:   l.OwnerName,
		Returning:   returning,
		Wishes:      make([]Wish, 0, len(wishes)),
	}
	if l.EventDate != nil {
		day := l.EventDate.Format(dateLayout)
		out.EventDate = &day
	}
	for _, w := range wishes {
		thread := make([]Comment, 0, len(comments[w.ID]))
		for _, c := range comments[w.ID] {
			thread = append(thread, Comment{
				ID:        c.ID,
				Author:    c.Author,
				Body:      c.Body,
				Mine:      c.Mine,
				FromOwner: c.FromOwner(),
				CreatedAt: c.CreatedAt.UTC().Format(time.RFC3339),
			})
		}
		pledges := make([]Pledge, 0, len(w.Reservations))
		if w.GroupGift {
			for _, r := range w.Reservations {
				if r.AmountCents == nil {
					continue
				}
				pledges = append(pledges, Pledge{Name: r.GuestName, AmountCents: *r.AmountCents, Mine: r.Mine})
			}
		}
		out.Wishes = append(out.Wishes, Wish{
			ID:          w.ID,
			Title:       w.Title,
			Description: w.Description,
			URL:         w.URL,
			Shop:        w.Shop,
			PriceCents:  w.PriceCents,
			Currency:    w.Currency,
			Priority:    int(w.Priority),
			Quantity:    w.Quantity,
			GroupGift:   w.GroupGift,
			HasPicture:  w.ImageKey != "",
			Open:        w.Open(),
			Mine:        w.Mine != nil,
			Comments:    thread,

			PledgedCents: w.PledgedCents,
			Pledges:      pledges,
		})
	}
	return out
}
