// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"sort"

	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
)

// The input schemas are static text, checked against the argument types by
// toolset_test.go. A tool takes no owner id: the owner is the token's.
const (
	schemaListWishlists = `{"type":"object","additionalProperties":false,"properties":{` +
		`"include_archived":{"type":"boolean","description":"Also return archived wish lists. Default false."}}}`

	schemaListItems = `{"type":"object","additionalProperties":false,"required":["list_id"],"properties":{` +
		`"list_id":{"type":"integer","description":"Id of a wish list, from list_wishlists."},` +
		`"include_archived":{"type":"boolean","description":"Also return archived items. Default false."}}}`

	schemaAddItem = `{"type":"object","additionalProperties":false,"required":["list_id","title"],"properties":{` +
		`"list_id":{"type":"integer","description":"Id of the wish list the item goes to, at the end."},` +
		`"title":{"type":"string","description":"Name of the item, at most 300 characters."},` +
		`"description":{"type":"string","description":"Free text, at most 4000 characters."},` +
		`"url":{"type":"string","description":"Link to the product, http or https, at most 2000 characters."},` +
		`"shop":{"type":"string","description":"Name of the shop, at most 200 characters."},` +
		`"price_cents":{"type":"integer","minimum":0,"description":"Price in cents. Needs currency, which defaults to EUR."},` +
		`"currency":{"type":"string","description":"ISO 4217 code, three capital letters. Default EUR."},` +
		`"image_url":{"type":"string","description":"Address of a picture, http or https. It is never fetched."},` +
		`"priority":{"type":"integer","description":"1 is the default, higher means more wanted."},` +
		`"quantity":{"type":"integer","minimum":1,"maximum":99,"description":"How many are wanted. Default 1."}}}`

	schemaChangeItem = `{"type":"object","additionalProperties":false,"required":["item_id"],"properties":{` +
		`"item_id":{"type":"integer","description":"Id of an item, from list_items."},` +
		`"title":{"type":"string"},"description":{"type":"string"},"url":{"type":"string"},"shop":{"type":"string"},` +
		`"price_cents":{"type":"integer","minimum":0},` +
		`"clear_price":{"type":"boolean","description":"Remove the price. Not together with price_cents."},` +
		`"currency":{"type":"string"},"image_url":{"type":"string"},` +
		`"priority":{"type":"integer"},"quantity":{"type":"integer","minimum":1,"maximum":99}}}`

	schemaRemoveItem = `{"type":"object","additionalProperties":false,"required":["item_id"],"properties":{` +
		`"item_id":{"type":"integer","description":"Id of the item to remove for good."}}}`
)

type listWishlistsArgs struct {
	IncludeArchived bool `json:"include_archived"`
}

type listItemsArgs struct {
	ListID          int64 `json:"list_id"`
	IncludeArchived bool  `json:"include_archived"`
}

type addItemArgs struct {
	ListID      int64  `json:"list_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Shop        string `json:"shop"`
	PriceCents  *int64 `json:"price_cents"`
	Currency    string `json:"currency"`
	ImageURL    string `json:"image_url"`
	Priority    *int   `json:"priority"`
	Quantity    *int   `json:"quantity"`
}

// changeItemArgs names only what changes: a pointer that is nil keeps the
// stored value.
type changeItemArgs struct {
	ItemID      int64   `json:"item_id"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	URL         *string `json:"url"`
	Shop        *string `json:"shop"`
	PriceCents  *int64  `json:"price_cents"`
	ClearPrice  bool    `json:"clear_price"`
	Currency    *string `json:"currency"`
	ImageURL    *string `json:"image_url"`
	Priority    *int    `json:"priority"`
	Quantity    *int    `json:"quantity"`
}

type removeItemArgs struct {
	ItemID int64 `json:"item_id"`
}

// toolTable is the list of tools. A tool added here appears in tools/list,
// in the scope tests and in the blindness walk, and nowhere else.
func (s *Server) toolTable() []tool {
	return []tool{
		typed(tool{
			name:        "list_wishlists",
			description: "List the owner's wish lists with the number of items in each. Use it first to find a list id.",
			scope:       ScopeRead,
			schema:      json.RawMessage(schemaListWishlists),
		}, s.listWishlists),
		typed(tool{
			name:        "list_items",
			description: "List the items of one wish list in their order, with their ids.",
			scope:       ScopeRead,
			schema:      json.RawMessage(schemaListItems),
		}, s.listItems),
		typed(tool{
			name:        "add_item",
			description: "Add an item at the end of one of the owner's wish lists.",
			scope:       ScopeWrite,
			writes:      true,
			schema:      json.RawMessage(schemaAddItem),
		}, s.addItem),
		typed(tool{
			name:        "change_item",
			description: "Change fields of an item. Fields that are not named keep their value.",
			scope:       ScopeWrite,
			writes:      true,
			schema:      json.RawMessage(schemaChangeItem),
		}, s.changeItem),
		typed(tool{
			name:        "remove_item",
			description: "Remove an item for good. It cannot be undone. Prefer change_item when unsure.",
			scope:       ScopeWrite,
			writes:      true,
			destructive: true,
			schema:      json.RawMessage(schemaRemoveItem),
		}, s.removeItem),
	}
}

// storeError maps what the store says to what a tool shows. A row of somebody
// else and a row that does not exist are one answer.
func storeError(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return &refusal{key: keyNotFound}
	}
	return err
}

func (s *Server) listWishlists(ctx context.Context, c *call, a listWishlistsArgs) (WishlistsResult, string, error) {
	lists, err := s.owner.Lists(ctx, c.ownerID, a.IncludeArchived)
	if err != nil {
		return WishlistsResult{}, "", storeError(err)
	}
	out := WishlistsResult{Wishlists: make([]Wishlist, 0, len(lists))}
	for _, l := range lists {
		out.Wishlists = append(out.Wishlists, wishlistView(l))
	}
	return out, "", nil
}

func (s *Server) listItems(ctx context.Context, c *call, a listItemsArgs) (ItemsResult, string, error) {
	if a.ListID < 1 {
		return ItemsResult{}, "", invalid(Problem{Field: problemNoList, Code: codeRequired})
	}
	subject := formatID(a.ListID)
	list, err := s.owner.List(ctx, c.ownerID, a.ListID)
	if err != nil {
		return ItemsResult{}, subject, storeError(err)
	}
	wishes, err := s.owner.Wishes(ctx, c.ownerID, a.ListID, a.IncludeArchived)
	if err != nil {
		return ItemsResult{}, subject, storeError(err)
	}
	out := ItemsResult{Wishlist: wishlistView(list), Items: make([]Item, 0, len(wishes))}
	for _, w := range wishes {
		out.Items = append(out.Items, itemView(w))
	}
	return out, subject, nil
}

func (s *Server) addItem(ctx context.Context, c *call, a addItemArgs) (ItemResult, string, error) {
	var problems []Problem
	if a.ListID < 1 {
		problems = append(problems, Problem{Field: problemNoList, Code: codeRequired})
	}
	in, found := owner.CheckWish(dto.WishRequest{
		Title:       a.Title,
		Description: a.Description,
		URL:         a.URL,
		Shop:        a.Shop,
		PriceCents:  a.PriceCents,
		Currency:    a.Currency,
		ImageURL:    a.ImageURL,
		Priority:    a.Priority,
		Quantity:    a.Quantity,
	})
	if problems = append(problems, problemList(found)...); len(problems) > 0 {
		return ItemResult{}, "", invalid(problems...)
	}
	w, err := s.owner.CreateWishAudited(ctx, c.ownerID, a.ListID, in, c.audit())
	if err != nil {
		return ItemResult{}, "", storeError(err)
	}
	return ItemResult{Item: itemView(w)}, formatID(w.ID), nil
}

func (s *Server) changeItem(ctx context.Context, c *call, a changeItemArgs) (ItemResult, string, error) {
	if a.ItemID < 1 {
		return ItemResult{}, "", invalid(Problem{Field: problemNoItem, Code: codeRequired})
	}
	subject := formatID(a.ItemID)
	if a.ClearPrice && a.PriceCents != nil {
		return ItemResult{}, subject, invalid(Problem{Field: "price_cents", Code: codeInvalid})
	}
	have, err := s.owner.Wish(ctx, c.ownerID, a.ItemID)
	if err != nil {
		return ItemResult{}, subject, storeError(err)
	}
	priority, quantity := int(have.Priority), have.Quantity
	req := dto.WishRequest{
		Title:       have.Title,
		Description: have.Description,
		URL:         have.URL,
		Shop:        have.Shop,
		PriceCents:  have.PriceCents,
		Currency:    have.Currency,
		ImageURL:    have.ImageURL,
		Priority:    &priority,
		Quantity:    &quantity,
	}
	set(&req.Title, a.Title)
	set(&req.Description, a.Description)
	set(&req.URL, a.URL)
	set(&req.Shop, a.Shop)
	set(&req.Currency, a.Currency)
	set(&req.ImageURL, a.ImageURL)
	if a.PriceCents != nil {
		req.PriceCents = a.PriceCents
	}
	if a.ClearPrice {
		req.PriceCents = nil
	}
	if a.Priority != nil {
		req.Priority = a.Priority
	}
	if a.Quantity != nil {
		req.Quantity = a.Quantity
	}
	in, found := owner.CheckWish(req)
	if len(found) > 0 {
		return ItemResult{}, subject, invalid(problemList(found)...)
	}
	if err := s.owner.UpdateWishAudited(ctx, c.ownerID, a.ItemID, in, c.audit()); err != nil {
		return ItemResult{}, subject, storeError(err)
	}
	now, err := s.owner.Wish(ctx, c.ownerID, a.ItemID)
	if err != nil {
		return ItemResult{}, subject, storeError(err)
	}
	return ItemResult{Item: itemView(now)}, subject, nil
}

func (s *Server) removeItem(ctx context.Context, c *call, a removeItemArgs) (RemovedResult, string, error) {
	if a.ItemID < 1 {
		return RemovedResult{}, "", invalid(Problem{Field: problemNoItem, Code: codeRequired})
	}
	subject := formatID(a.ItemID)
	key, err := s.owner.DeleteWishAudited(ctx, c.ownerID, a.ItemID, c.audit())
	if err != nil {
		return RemovedResult{}, subject, storeError(err)
	}
	if key != "" && s.pictures != nil {
		// The row is gone and recorded. A picture that stays behind is a leak
		// of space, not of data, so it is logged and does not fail the call.
		if err := s.pictures.Delete(ctx, key); err != nil {
			s.logger.WarnContext(ctx, "delete the picture of a removed item", "error", err)
		}
	}
	return RemovedResult{ID: a.ItemID, Removed: true}, subject, nil
}

func set(dst *string, v *string) {
	if v != nil {
		*dst = *v
	}
}

// problemList turns the field to code map of the shared rule body into a
// list in a fixed order.
func problemList(found map[string]string) []Problem {
	out := make([]Problem, 0, len(found))
	for field, code := range found {
		out = append(out, Problem{Field: field, Code: code})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Field < out[j].Field })
	return out
}

// The codes of a problem, the same three the owner API uses.
const (
	codeRequired = "required"
	codeInvalid  = "invalid"
)
