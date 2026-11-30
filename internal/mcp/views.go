// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// The types in this file are everything a tool sends. They are explicit
// copies: a store struct is never sent as it is, and a field added to a store
// type does not reach a client until somebody adds it here. views_test.go walks
// each one with internal/blindness, so none of them can reach a reservation, a
// guest or what a guest did.
//
// The guest link of a list is not a field of any view: the owner reads it in
// the app, and a token that can be pasted into a chat has no use for it.

// Wishlist is one list of the owner.
type Wishlist struct {
	ID        int64   `json:"id"`
	Title     string  `json:"title"`
	Occasion  string  `json:"occasion"`
	Greeting  string  `json:"greeting"`
	EventDate *string `json:"event_date"`
	Archived  bool    `json:"archived"`
	// ItemCount counts the live items, filled by list_wishlists only.
	ItemCount int `json:"item_count"`
}

// Item is one wish of a list.
type Item struct {
	ID          int64     `json:"id"`
	ListID      int64     `json:"list_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Shop        string    `json:"shop"`
	PriceCents  *int64    `json:"price_cents"`
	Currency    string    `json:"currency"`
	ImageURL    string    `json:"image_url"`
	HasPicture  bool      `json:"has_picture"`
	Priority    int       `json:"priority"`
	Quantity    int       `json:"quantity"`
	Position    int       `json:"position"`
	Archived    bool      `json:"archived"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// WishlistsResult answers list_wishlists.
type WishlistsResult struct {
	Wishlists []Wishlist `json:"wishlists"`
}

// ItemsResult answers list_items.
type ItemsResult struct {
	Wishlist Wishlist `json:"wishlist"`
	Items    []Item   `json:"items"`
}

// ItemResult answers add_item and change_item.
type ItemResult struct {
	Item Item `json:"item"`
}

// RemovedResult answers remove_item.
type RemovedResult struct {
	ID      int64 `json:"id"`
	Removed bool  `json:"removed"`
}

// Problem is one field of a call that was refused. Code is one of required,
// too_long and invalid, never text.
type Problem struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}

// ErrorResult is what a tool sends when the call did not happen. Error is a
// stable key: invalid, not_found, insufficient_scope or failed. A row of
// somebody else and a row that does not exist are both not_found.
type ErrorResult struct {
	Error    string    `json:"error"`
	Problems []Problem `json:"problems"`
}

const dateLayout = "2006-01-02"

func wishlistView(l store.List) Wishlist {
	out := Wishlist{
		ID:        l.ID,
		Title:     l.Title,
		Occasion:  l.Occasion,
		Greeting:  l.Greeting,
		Archived:  l.Archived,
		ItemCount: l.WishCount,
	}
	if l.EventDate != nil {
		day := l.EventDate.Format(dateLayout)
		out.EventDate = &day
	}
	return out
}

func itemView(w store.Wish) Item {
	return Item{
		ID:          w.ID,
		ListID:      w.ListID,
		Title:       w.Title,
		Description: w.Description,
		URL:         w.URL,
		Shop:        w.Shop,
		PriceCents:  w.PriceCents,
		Currency:    w.Currency,
		ImageURL:    w.ImageURL,
		HasPicture:  w.ImageKey != "",
		Priority:    int(w.Priority),
		Quantity:    w.Quantity,
		Position:    w.Position,
		Archived:    w.Archived,
		UpdatedAt:   w.UpdatedAt,
	}
}
