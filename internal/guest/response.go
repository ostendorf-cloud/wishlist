// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guest

import "github.com/ostendorf-cloud/wishlist/internal/store"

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
}

func listResponse(l store.GuestList, wishes []store.GuestWish, returning bool) List {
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
		})
	}
	return out
}
