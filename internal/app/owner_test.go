// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"net/http"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
)

func TestListsAndWishesLifecycle(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("ada@example.com")

	res := c.post("/lists", map[string]any{"title": "  Birthday ", "occasion": "30th", "event_date": "2027-03-14"})
	if res.Status != http.StatusCreated {
		t.Fatalf("create list = %d %s", res.Status, res.Body)
	}
	var list gen.List
	res.decode(t, &list)
	if list.Title != "Birthday" || list.Occasion != "30th" || list.EventDate == nil || list.EventDate.String() != "2027-03-14" {
		t.Errorf("list = %+v", list)
	}
	if list.ShareToken != nil || !list.ReserveOpen || list.Archived {
		t.Errorf("a new list is unshared, open and not archived, got %+v", list)
	}

	wish := c.createWish(list, map[string]any{"title": "Headphones", "price_cents": 12900, "quantity": 2, "url": "https://shop.example/h"})
	if wish.Currency != "EUR" || wish.Priority != 1 || wish.Quantity != 2 || wish.PriceCents == nil || *wish.PriceCents != 12900 {
		t.Errorf("wish = %+v", wish)
	}
	second := c.createWish(list, map[string]any{"title": "Book"})
	if second.Position <= wish.Position {
		t.Errorf("positions %d then %d: a new wish goes to the end", wish.Position, second.Position)
	}

	var detail gen.ListDetail
	c.get("/lists/"+list.Id.String()).decode(t, &detail)
	if len(detail.Wishes) != 2 || detail.Wishes[0].Id != wish.Id || detail.List.WishCount != 2 {
		t.Errorf("detail = %+v", detail)
	}
	var page gen.ListPage
	c.get("/lists").decode(t, &page)
	if len(page.Items) != 1 || page.Items[0].WishCount != 2 {
		t.Errorf("page = %+v", page)
	}

	// A patch changes only what it names, and can clear the date and the price.
	res = c.patch("/lists/"+list.Id.String(), map[string]any{"event_date": "", "reserve_open": false})
	var patched gen.List
	res.decode(t, &patched)
	if res.Status != http.StatusOK || patched.EventDate != nil || patched.ReserveOpen || patched.Title != "Birthday" {
		t.Errorf("patched list = %d %+v", res.Status, patched)
	}
	res = c.patch("/wishes/"+wish.Id.String(), map[string]any{"clear_price": true, "title": "Better headphones"})
	var pw gen.Wish
	res.decode(t, &pw)
	if res.Status != http.StatusOK || pw.PriceCents != nil || pw.Title != "Better headphones" || pw.Quantity != 2 {
		t.Errorf("patched wish = %d %+v", res.Status, pw)
	}
	if res := c.get("/wishes/" + wish.Id.String()); res.Status != http.StatusOK {
		t.Errorf("get wish = %d", res.Status)
	}

	if res := c.delete("/wishes/" + second.Id.String()); res.Status != http.StatusNoContent {
		t.Errorf("delete wish = %d", res.Status)
	}
	if res := c.get("/wishes/" + second.Id.String()); res.Status != http.StatusNotFound {
		t.Errorf("deleted wish = %d, want 404", res.Status)
	}
	if res := c.delete("/lists/" + list.Id.String()); res.Status != http.StatusNoContent {
		t.Errorf("delete list = %d", res.Status)
	}
	if res := c.get("/wishes/" + wish.Id.String()); res.Status != http.StatusNotFound {
		t.Errorf("a wish of a deleted list = %d, want 404", res.Status)
	}
	if got := e.counter("wishlist_lists_created_total"); got != 1 {
		t.Errorf("lists counter = %v", got)
	}
	if got := e.counter("wishlist_wishes_created_total"); got != 2 {
		t.Errorf("wishes counter = %v", got)
	}
}

func TestOwnerValidation(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("ada@example.com")
	list := c.createList("Birthday")
	wishes := "/lists/" + list.Id.String() + "/wishes"

	tests := []struct {
		name  string
		path  string
		body  map[string]any
		field string
	}{
		{"list without a title", "/lists", map[string]any{"title": "   "}, "title"},
		{"list with a long title", "/lists", map[string]any{"title": string(make([]rune, 201))}, "title"},
		{"wish without a title", wishes, map[string]any{"title": ""}, "title"},
		{"a script link", wishes, map[string]any{"title": "x", "url": "javascript:alert(1)"}, "url"},
		{"a data link", wishes, map[string]any{"title": "x", "url": "data:text/html,hi"}, "url"},
		{"a link without a host", wishes, map[string]any{"title": "x", "url": "https://"}, "url"},
		{"a negative price", wishes, map[string]any{"title": "x", "price_cents": -1}, "price_cents"},
		{"a bad currency", wishes, map[string]any{"title": "x", "currency": "euro"}, "currency"},
		{"a priority out of range", wishes, map[string]any{"title": "x", "priority": 3}, "priority"},
		{"no pieces", wishes, map[string]any{"title": "x", "quantity": 0}, "quantity"},
		{"too many pieces", wishes, map[string]any{"title": "x", "quantity": 1000}, "quantity"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			res := c.post(tt.path, tt.body)
			if res.Status != http.StatusBadRequest {
				t.Fatalf("status = %d %s, want 400", res.Status, res.Body)
			}
			var p gen.Problem
			res.decode(t, &p)
			if p.Errors == nil || len(*p.Errors) == 0 || (*p.Errors)[0].Field != tt.field {
				t.Errorf("errors = %+v, want the field %q", p.Errors, tt.field)
			}
		})
	}

	if res := c.post("/lists", nil); res.Status != http.StatusBadRequest {
		t.Errorf("a list without a body = %d, want 400", res.Status)
	}
	if res := c.patch("/lists/not-an-id", map[string]any{"title": "x"}); res.Status != http.StatusBadRequest {
		t.Errorf("a bad id = %d, want 400", res.Status)
	}
	if res := c.patch("/lists/"+list.Id.String(), map[string]any{"event_date": "14.03.2027"}); res.Status != http.StatusBadRequest {
		t.Errorf("a bad date = %d, want 400", res.Status)
	}
}

func TestOwnerIsolation(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	a, b := e.client(), e.client()
	a.signup("a@example.com")
	b.signup("b@example.com")
	list := a.createList("A's list")
	wish := a.createWish(list, map[string]any{"title": "A's wish"})
	token := a.share(list)
	id, wid := list.Id.String(), wish.Id.String()

	for _, tt := range []struct {
		name         string
		method, path string
		body         any
	}{
		{"get list", http.MethodGet, "/lists/" + id, nil},
		{"patch list", http.MethodPatch, "/lists/" + id, map[string]any{"title": "stolen"}},
		{"delete list", http.MethodDelete, "/lists/" + id, nil},
		{"share list", http.MethodPost, "/lists/" + id + "/share", nil},
		{"unshare list", http.MethodDelete, "/lists/" + id + "/share", nil},
		{"add a wish", http.MethodPost, "/lists/" + id + "/wishes", map[string]any{"title": "planted"}},
		{"get wish", http.MethodGet, "/wishes/" + wid, nil},
		{"patch wish", http.MethodPatch, "/wishes/" + wid, map[string]any{"title": "stolen"}},
		{"delete wish", http.MethodDelete, "/wishes/" + wid, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if res := b.do(tt.method, tt.path, tt.body); res.Status != http.StatusNotFound || res.code(t) != gen.NotFound {
				t.Errorf("owner B: %d %s, want 404 not_found", res.Status, res.Body)
			}
		})
	}

	var page gen.ListPage
	b.get("/lists").decode(t, &page)
	if len(page.Items) != 0 {
		t.Errorf("owner B sees %d lists of A", len(page.Items))
	}
	// Everything of A is as it was.
	var detail gen.ListDetail
	a.get("/lists/"+id).decode(t, &detail)
	if detail.List.Title != "A's list" || len(detail.Wishes) != 1 || detail.Wishes[0].Title != "A's wish" {
		t.Errorf("A's list changed: %+v", detail)
	}
	if detail.List.ShareToken == nil || *detail.List.ShareToken != token {
		t.Error("A's share link changed")
	}
}

func TestShareSetRotateOff(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	c.signup("ada@example.com")
	list := c.createList("Birthday")
	c.createWish(list, map[string]any{"title": "Book"})

	guest := e.client()
	first := c.share(list)
	if res := guest.get("/shared/" + first); res.Status != http.StatusOK {
		t.Fatalf("the shared list = %d %s", res.Status, res.Body)
	}

	second := c.share(list)
	if second == first {
		t.Fatal("a rotation gave the same token")
	}
	if res := guest.get("/shared/" + first); res.Status != http.StatusNotFound {
		t.Errorf("the old token = %d, want 404", res.Status)
	}
	if res := guest.get("/shared/" + second); res.Status != http.StatusOK {
		t.Errorf("the new token = %d, want 200", res.Status)
	}

	res := c.delete("/lists/" + list.Id.String() + "/share")
	var off gen.List
	res.decode(t, &off)
	if res.Status != http.StatusOK || off.ShareToken != nil {
		t.Errorf("unshare = %d %+v", res.Status, off)
	}
	if res := guest.get("/shared/" + second); res.Status != http.StatusNotFound {
		t.Errorf("the token of a list that is off = %d, want 404", res.Status)
	}
	if got := e.counter("wishlist_share_tokens_set_total"); got != 2 {
		t.Errorf("share counter = %v, want 2", got)
	}
}
