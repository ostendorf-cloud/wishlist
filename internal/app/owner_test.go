// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/preview"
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

// pngPicture is a small valid PNG.
var pngPicture = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0xf8, 0xcf, 0xc0, 0xf0,
	0x1f, 0x00, 0x05, 0x00, 0x01, 0xff, 0x89, 0x99, 0x3d, 0x1d, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45,
	0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
}

func shopResult() preview.Result {
	cents, currency := int64(12990), "EUR"
	return preview.Result{
		URL: "https://shop.example/p/1", Title: "Headphones", Shop: "Example Shop", PriceCents: &cents, Currency: &currency,
		Image: &preview.Image{ContentType: "image/png", Data: pngPicture},
	}
}

func (c *client) preview(link string) response {
	c.env.t.Helper()
	return c.post("/wish-previews", map[string]any{"url": link})
}

func TestPreviewNeedsASessionAndCSRF(t *testing.T) {
	t.Parallel()
	f := &fakePreviewer{result: shopResult()}
	e := newEnvWith(t, f)
	anon := e.client()
	if res := anon.preview("https://shop.example/p/1"); res.Status != http.StatusUnauthorized {
		t.Errorf("without a session = %d, want 401", res.Status)
	}
	c := e.client()
	c.signup("ada@example.com")
	c.noCSRF = true
	if res := c.preview("https://shop.example/p/1"); res.Status != http.StatusForbidden {
		t.Errorf("without the CSRF token = %d, want 403", res.Status)
	}
	if f.calls != 0 {
		t.Errorf("the previewer was called %d times for refused requests", f.calls)
	}
}

func TestPreviewStoresThePictureAndCreatesNoWish(t *testing.T) {
	t.Parallel()
	f := &fakePreviewer{result: shopResult()}
	e := newEnvWith(t, f)
	c := e.client()
	c.signup("ada@example.com")
	list := c.createList("Birthday")

	res := c.preview("https://shop.example/p/1")
	if res.Status != http.StatusOK {
		t.Fatalf("preview = %d %s", res.Status, res.Body)
	}
	var p gen.WishPreview
	res.decode(t, &p)
	if p.Title != "Headphones" || p.Shop != "Example Shop" || p.Url != "https://shop.example/p/1" ||
		p.PriceCents == nil || *p.PriceCents != 12990 || p.Currency == nil || *p.Currency != "EUR" || p.ImageId == nil {
		t.Fatalf("preview = %+v", p)
	}
	var detail gen.ListDetail
	c.get("/lists/"+list.Id.String()).decode(t, &detail)
	if len(detail.Wishes) != 0 {
		t.Errorf("a preview created %d wishes", len(detail.Wishes))
	}

	img := c.get("/images/" + p.ImageId.String())
	if img.Status != http.StatusOK || img.Header.Get("Content-Type") != "image/png" || !bytes.Equal(img.Body, pngPicture) {
		t.Errorf("image = %d %s %d bytes", img.Status, img.Header.Get("Content-Type"), len(img.Body))
	}
	if cc := img.Header.Get("Cache-Control"); cc != "private, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %q", cc)
	}
	if img.Header.Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(img.Header.Get("Content-Security-Policy"), "default-src 'none'") {
		t.Errorf("the image lost its security headers: %v", img.Header)
	}
	if got := e.labeled("wishlist_wish_previews_total", "result", "ok"); got != 1 {
		t.Errorf("ok previews = %v, want 1", got)
	}
}

func TestPreviewWithoutAPictureOrPrice(t *testing.T) {
	t.Parallel()
	f := &fakePreviewer{result: preview.Result{URL: "https://shop.example/", Title: "Plain", Shop: "shop.example"}}
	c := newEnvWith(t, f).client()
	c.signup("ada@example.com")
	res := c.preview("https://shop.example/")
	var raw map[string]any
	res.decode(t, &raw)
	if res.Status != http.StatusOK || raw["image_id"] != nil || raw["price_cents"] != nil || raw["currency"] != nil {
		t.Errorf("preview = %d %s", res.Status, res.Body)
	}
	if _, ok := raw["image_id"]; !ok {
		t.Errorf("image_id is missing, the contract requires it: %s", res.Body)
	}
}

func TestPreviewErrors(t *testing.T) {
	t.Parallel()
	f := &fakePreviewer{err: fmt.Errorf("%w: blocked", preview.ErrFetch)}
	e := newEnvWith(t, f)
	c := e.client()
	c.signup("ada@example.com")

	res := c.preview("http://127.0.0.1:8080/")
	if res.Status != http.StatusBadRequest || res.code(t) != gen.ValidationFailed {
		t.Errorf("a link with a bad port = %d %s", res.Status, res.Body)
	}
	for _, link := range []string{"", "ftp://shop.example/", "javascript:alert(1)", "http://u:p@shop.example/"} {
		if res := c.preview(link); res.Status != http.StatusBadRequest {
			t.Errorf("preview(%q) = %d, want 400", link, res.Status)
		}
	}
	var p gen.Problem
	c.preview("not a link").decode(t, &p)
	if p.Errors == nil || len(*p.Errors) != 1 || (*p.Errors)[0].Field != "url" || (*p.Errors)[0].Code != gen.InvalidFormat {
		t.Errorf("problem = %+v", p)
	}

	res = c.preview("http://169.254.169.254/")
	if res.Status != http.StatusUnprocessableEntity || res.code(t) != gen.PreviewFailed {
		t.Errorf("a failed fetch = %d %s", res.Status, res.Body)
	}
	if contains(res.Body, "blocked", "169.254") {
		t.Errorf("the answer names the cause: %s", res.Body)
	}
	if got := e.labeled("wishlist_wish_previews_total", "result", "failed"); got != 1 {
		t.Errorf("failed previews = %v, want 1", got)
	}
	if got := e.labeled("wishlist_wish_previews_total", "result", "invalid"); got != 6 {
		t.Errorf("invalid previews = %v, want 6", got)
	}
	// An unreachable shop and a blocked address give the same answer.
	f.err = fmt.Errorf("%w: connection refused", preview.ErrFetch)
	res2 := c.preview("https://shop.example/")
	if res2.Status != res.Status || !bytes.Equal(res2.Body, res.Body) {
		t.Errorf("the two failures differ: %s and %s", res.Body, res2.Body)
	}
}

func TestPreviewIsLimitedPerOwner(t *testing.T) {
	t.Parallel()
	f := &fakePreviewer{result: preview.Result{URL: "https://shop.example/", Title: "x"}}
	e := newEnvWith(t, f)
	c := e.client()
	c.signup("ada@example.com")
	for i := 1; i <= 20; i++ {
		if res := c.preview("https://shop.example/"); res.Status != http.StatusOK {
			t.Fatalf("preview %d = %d", i, res.Status)
		}
	}
	res := c.preview("https://shop.example/")
	if res.Status != http.StatusTooManyRequests || res.code(t) != gen.RateLimited || res.Header.Get("Retry-After") == "" {
		t.Errorf("the 21st preview = %d %s", res.Status, res.Body)
	}
	if f.calls != 20 {
		t.Errorf("the previewer was called %d times, want 20", f.calls)
	}
	other := e.client()
	other.signup("bob@example.com")
	if res := other.preview("https://shop.example/"); res.Status != http.StatusOK {
		t.Errorf("another owner = %d, want 200", res.Status)
	}
	e.clock.Advance(11 * time.Minute)
	if res := c.preview("https://shop.example/"); res.Status != http.StatusOK {
		t.Errorf("after the window = %d, want 200", res.Status)
	}
}

func previewImage(t *testing.T, c *client) uuid.UUID {
	t.Helper()
	res := c.preview("https://shop.example/p/1")
	if res.Status != http.StatusOK {
		t.Fatalf("preview = %d %s", res.Status, res.Body)
	}
	var p gen.WishPreview
	res.decode(t, &p)
	if p.ImageId == nil {
		t.Fatal("the preview stored no picture")
	}
	return *p.ImageId
}

func TestWishesTakeThePictureOfTheOwnerOnly(t *testing.T) {
	t.Parallel()
	f := &fakePreviewer{result: shopResult()}
	e := newEnvWith(t, f)
	ada, bob := e.client(), e.client()
	ada.signup("ada@example.com")
	bob.signup("bob@example.com")
	list := ada.createList("Birthday")
	bobList := bob.createList("Name day")
	image := previewImage(t, ada)

	// Another owner cannot read the picture, attach it or learn that it exists.
	if res := bob.get("/images/" + image.String()); res.Status != http.StatusNotFound {
		t.Errorf("getImage of another owner = %d, want 404", res.Status)
	}
	if res := bob.get("/images/" + uuid.NewString()); res.Status != http.StatusNotFound {
		t.Errorf("getImage of an unknown picture = %d, want 404", res.Status)
	}
	res := bob.post("/lists/"+bobList.Id.String()+"/wishes", map[string]any{"title": "Mine now", "image_id": image})
	if res.Status != http.StatusBadRequest {
		t.Fatalf("createWish with another owner's picture = %d %s", res.Status, res.Body)
	}
	var p gen.Problem
	res.decode(t, &p)
	if p.Errors == nil || (*p.Errors)[0].Field != "image_id" || (*p.Errors)[0].Code != gen.InvalidFormat {
		t.Errorf("problem = %+v", p)
	}
	if res := anonymousGet(e, "/images/"+image.String()); res.Status != http.StatusUnauthorized {
		t.Errorf("getImage without a session = %d, want 401", res.Status)
	}

	wish := ada.createWish(list, map[string]any{"title": "Headphones", "image_id": image})
	if wish.ImageId == nil || *wish.ImageId != image {
		t.Fatalf("wish = %+v", wish)
	}
	var detail gen.ListDetail
	ada.get("/lists/"+list.Id.String()).decode(t, &detail)
	if len(detail.Wishes) != 1 || detail.Wishes[0].ImageId == nil || *detail.Wishes[0].ImageId != image {
		t.Errorf("detail = %+v", detail)
	}

	// An update without the field keeps the picture. A foreign picture is refused.
	var kept gen.Wish
	ada.patch("/wishes/"+wish.Id.String(), map[string]any{"title": "Better headphones"}).decode(t, &kept)
	if kept.ImageId == nil || *kept.ImageId != image {
		t.Errorf("an update lost the picture: %+v", kept)
	}
	if res := bob.patch("/wishes/"+wish.Id.String(), map[string]any{"image_id": image}); res.Status != http.StatusNotFound {
		t.Errorf("another owner's update = %d, want 404", res.Status)
	}

	// clear_image removes it, image_id sets it again.
	var cleared gen.Wish
	res = ada.patch("/wishes/"+wish.Id.String(), map[string]any{"clear_image": true})
	res.decode(t, &cleared)
	if res.Status != http.StatusOK || cleared.ImageId != nil {
		t.Errorf("clear_image = %d %+v", res.Status, cleared)
	}
	var again gen.Wish
	ada.patch("/wishes/"+wish.Id.String(), map[string]any{"image_id": image}).decode(t, &again)
	if again.ImageId == nil || *again.ImageId != image {
		t.Errorf("image_id did not set the picture: %+v", again)
	}
	if res := ada.patch("/wishes/"+wish.Id.String(), map[string]any{"image_id": uuid.NewString()}); res.Status != http.StatusBadRequest {
		t.Errorf("an unknown picture = %d, want 400", res.Status)
	}
}

func anonymousGet(e *env, path string) response { return e.client().get(path) }

func TestStaleImagesAreDeletedOnThePreviewAfter(t *testing.T) {
	t.Parallel()
	f := &fakePreviewer{result: shopResult()}
	e := newEnvWith(t, f, func(c *config.Config) { c.SessionTTL = 72 * time.Hour })
	c := e.client()
	c.signup("ada@example.com")
	list := c.createList("Birthday")

	used := previewImage(t, c)
	c.createWish(list, map[string]any{"title": "Headphones", "image_id": used})
	unused := previewImage(t, c)
	e.clock.Advance(23 * time.Hour)
	fresh := previewImage(t, c)
	if res := c.get("/images/" + unused.String()); res.Status != http.StatusOK {
		t.Errorf("an unused picture under 24 hours = %d, want it kept", res.Status)
	}

	e.clock.Advance(2 * time.Hour)
	newest := previewImage(t, c)
	if res := c.get("/images/" + unused.String()); res.Status != http.StatusNotFound {
		t.Errorf("an unused picture over 24 hours = %d, want 404", res.Status)
	}
	for name, id := range map[string]uuid.UUID{"used": used, "fresh": fresh, "newest": newest} {
		if res := c.get("/images/" + id.String()); res.Status != http.StatusOK {
			t.Errorf("the %s picture = %d, want 200", name, res.Status)
		}
	}
}

func TestUnusedImagesAreCappedPerOwner(t *testing.T) {
	const keptImages = 20 // maxUnusedImages of the owner package
	t.Parallel()
	f := &fakePreviewer{result: shopResult()}
	e := newEnvWith(t, f, func(c *config.Config) { c.SessionTTL = 72 * time.Hour })
	other := e.client()
	other.signup("grace@example.com")
	otherUnused := previewImage(t, other)

	c := e.client()
	c.signup("ada@example.com")
	list := c.createList("Birthday")
	used := previewImage(t, c)
	c.createWish(list, map[string]any{"title": "Headphones", "image_id": used})

	// 21 unused pictures, the first of them is the oldest. The clock moves on after each preview,
	// and past the rate limit window after each 20 previews of the owner.
	var unused []uuid.UUID
	made := 1
	for range keptImages + 1 {
		e.clock.Advance(time.Second)
		if made%20 == 0 {
			e.clock.Advance(10 * time.Minute)
		}
		unused = append(unused, previewImage(t, c))
		made++
	}

	if res := c.get("/images/" + unused[0].String()); res.Status != http.StatusNotFound {
		t.Errorf("the oldest unused picture = %d, want 404", res.Status)
	}
	for i, id := range unused[1:] {
		if res := c.get("/images/" + id.String()); res.Status != http.StatusOK {
			t.Errorf("the unused picture %d of the newest %d = %d, want 200", i, keptImages, res.Status)
		}
	}
	if res := c.get("/images/" + used.String()); res.Status != http.StatusOK {
		t.Errorf("the used picture = %d, want 200", res.Status)
	}
	if res := other.get("/images/" + otherUnused.String()); res.Status != http.StatusOK {
		t.Errorf("the unused picture of another owner = %d, want 200", res.Status)
	}
}

func TestStaleImagesOfAnIdleOwnerAreCleanedUp(t *testing.T) {
	t.Parallel()
	f := &fakePreviewer{result: shopResult()}
	e := newEnvWith(t, f, func(c *config.Config) { c.SessionTTL = 72 * time.Hour })
	a := e.client()
	a.signup("ada@example.com")
	list := a.createList("Birthday")
	b := e.client()
	b.signup("grace@example.com")

	aUnused := previewImage(t, a)
	aUsed := previewImage(t, a)
	a.createWish(list, map[string]any{"title": "Headphones", "image_id": aUsed})
	bUnused := previewImage(t, b)

	// A third owner previews after the 25 hours. Neither a nor b previews again, so only the
	// clean-up can remove their pictures.
	e.clock.Advance(25 * time.Hour)
	c := e.client()
	c.signup("linus@example.com")
	fresh := previewImage(t, c)
	e.clock.Advance(time.Minute)
	n, err := e.app.Owner.CleanImages(t.Context())
	if err != nil {
		t.Fatalf("CleanImages: %v", err)
	}
	if n != 2 {
		t.Errorf("CleanImages removed %d pictures, want 2", n)
	}
	for name, got := range map[string]response{"ada unused": a.get("/images/" + aUnused.String()), "grace unused": b.get("/images/" + bUnused.String())} {
		if got.Status != http.StatusNotFound {
			t.Errorf("the %s picture = %d, want 404", name, got.Status)
		}
	}
	if res := a.get("/images/" + aUsed.String()); res.Status != http.StatusOK {
		t.Errorf("the used picture = %d, want 200", res.Status)
	}
	if res := c.get("/images/" + fresh.String()); res.Status != http.StatusOK {
		t.Errorf("the fresh unused picture = %d, want 200", res.Status)
	}
}

func TestPreviewOfARefusedRedirectIsAFailedFetch(t *testing.T) {
	t.Parallel()
	// A valid link whose page redirects somewhere the client refuses is a failed fetch, not a bad
	// link. The error has the shape that the client gives for it: ErrFetch and no ErrInvalidURL.
	f := &fakePreviewer{err: fmt.Errorf("%w: redirect refused: %v", preview.ErrFetch, preview.CheckURL("http://example.com:8080/"))} //nolint:errorlint // The cause is quoted, as the client does.
	e := newEnvWith(t, f)
	c := e.client()
	c.signup("ada@example.com")
	res := c.preview("https://shop.example/redirect")
	if res.Status != http.StatusUnprocessableEntity || res.code(t) != gen.PreviewFailed {
		t.Errorf("a refused redirect = %d %s, want 422 preview_failed", res.Status, res.Body)
	}
}
