// SPDX-License-Identifier: Apache-2.0

package app_test

import (
	"bytes"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/picture/picturetest"
)

const octet = "application/octet-stream"

// pictureFixture is an owner with a list and one wish, and an object store the test can look into.
type pictureFixture struct {
	env   *env
	store *picturetest.Memory
	owner *client
	list  gen.List
	wish  gen.Wish
}

func newPictures(t *testing.T) pictureFixture {
	t.Helper()
	store := &picturetest.Memory{}
	e := newEnvWithPictures(t, store)
	owner := e.client()
	owner.signup("ada@example.com")
	list := owner.createList("Birthday")
	return pictureFixture{env: e, store: store, owner: owner, list: list, wish: owner.createWish(list, map[string]any{"title": "Book"})}
}

func (f pictureFixture) path() string { return "/wishes/" + f.wish.Id.String() + "/picture" }

func (f pictureFixture) upload(t *testing.T, body []byte) gen.Wish {
	t.Helper()
	res := f.owner.putRaw(f.path(), octet, body)
	if res.Status != http.StatusOK {
		t.Fatalf("upload = %d %s", res.Status, res.Body)
	}
	var w gen.Wish
	res.decode(t, &w)
	return w
}

func fieldOf(t *testing.T, res response) (gen.ErrorCode, string, gen.FieldErrorCode) {
	t.Helper()
	var p gen.Problem
	res.decode(t, &p)
	if p.Errors == nil || len(*p.Errors) != 1 {
		return p.Code, "", ""
	}
	return p.Code, (*p.Errors)[0].Field, (*p.Errors)[0].Code
}

func TestOwnerUploadsReplacesAndRemovesAPicture(t *testing.T) {
	t.Parallel()
	f := newPictures(t)
	if f.wish.HasPicture {
		t.Fatal("a new wish has a picture")
	}

	png := picturetest.PNG(3, 2)
	f.env.clock.Advance(time.Minute)
	w := f.upload(t, png)
	if !w.HasPicture || w.Id != f.wish.Id {
		t.Fatalf("wish after upload = %+v", w)
	}
	if !w.UpdatedAt.After(f.wish.UpdatedAt) {
		t.Errorf("updated_at %v did not move past %v", w.UpdatedAt, f.wish.UpdatedAt)
	}
	first := f.store.Keys()
	if len(first) != 1 {
		t.Fatalf("keys = %v", first)
	}

	res := f.owner.get(f.path())
	if res.Status != http.StatusOK || !bytes.Equal(res.Body, png) {
		t.Fatalf("get picture = %d, %d bytes", res.Status, len(res.Body))
	}
	for name, want := range map[string]string{
		"Content-Type": "image/png", "Cache-Control": "private, no-cache",
		"X-Content-Type-Options": "nosniff", "Content-Disposition": "inline",
	} {
		if got := res.Header.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	etag := res.Header.Get("ETag")
	if etag == "" {
		t.Fatal("no ETag")
	}
	if res := f.owner.getWith(f.path(), http.Header{"If-None-Match": {etag}}); res.Status != http.StatusNotModified || len(res.Body) != 0 {
		t.Errorf("conditional get = %d with %d bytes", res.Status, len(res.Body))
	}

	// The wish and the list show the flag and never the key.
	var detail gen.ListDetail
	f.owner.get("/lists/"+f.list.Id.String()).decode(t, &detail)
	if len(detail.Wishes) != 1 || !detail.Wishes[0].HasPicture {
		t.Errorf("detail = %+v", detail.Wishes)
	}
	if res := f.owner.get("/wishes/" + f.wish.Id.String()); contains(res.Body, first[0], "image_key") {
		t.Errorf("the wish shows the object key: %s", res.Body)
	}

	// A replacement takes a new key, any image/* type is fine, and the old object goes.
	jpeg := picturetest.JPEG(4, 4)
	res = f.owner.putRaw(f.path(), "image/jpeg", jpeg)
	if res.Status != http.StatusOK {
		t.Fatalf("replace = %d %s", res.Status, res.Body)
	}
	second := f.store.Keys()
	if len(second) != 1 || second[0] == first[0] {
		t.Fatalf("keys after replace = %v, was %v", second, first)
	}
	res = f.owner.get(f.path())
	if res.Header.Get("Content-Type") != "image/jpeg" || res.Header.Get("ETag") == etag {
		t.Errorf("after replace: type %q, etag %q (was %q)", res.Header.Get("Content-Type"), res.Header.Get("ETag"), etag)
	}

	// The type of the request does not matter: the bytes decide.
	if res := f.owner.putRaw(f.path(), "text/plain", png); res.Status != http.StatusOK {
		t.Fatalf("upload with a wrong content type = %d %s", res.Status, res.Body)
	}
	if got := f.owner.get(f.path()).Header.Get("Content-Type"); got != "image/png" {
		t.Errorf("served type = %q, want the sniffed image/png", got)
	}

	// Remove: the object goes and the call can be repeated.
	for range 2 {
		res = f.owner.delete(f.path())
		var gone gen.Wish
		res.decode(t, &gone)
		if res.Status != http.StatusOK || gone.HasPicture {
			t.Fatalf("remove = %d %s", res.Status, res.Body)
		}
	}
	if keys := f.store.Keys(); len(keys) != 0 {
		t.Errorf("keys after remove = %v", keys)
	}
	if res := f.owner.get(f.path()); res.Status != http.StatusNotFound {
		t.Errorf("get after remove = %d", res.Status)
	}
}

func TestPictureIsDeletedWithTheWishAndTheList(t *testing.T) {
	t.Parallel()
	f := newPictures(t)
	f.upload(t, picturetest.PNG(2, 2))
	other := f.owner.createWish(f.list, map[string]any{"title": "Socks"})
	if res := f.owner.putRaw("/wishes/"+other.Id.String()+"/picture", octet, picturetest.GIF(2, 2)); res.Status != http.StatusOK {
		t.Fatalf("upload = %d %s", res.Status, res.Body)
	}
	if got := len(f.store.Keys()); got != 2 {
		t.Fatalf("keys = %d, want 2", got)
	}

	if res := f.owner.delete("/wishes/" + f.wish.Id.String()); res.Status != http.StatusNoContent {
		t.Fatalf("delete wish = %d", res.Status)
	}
	if got := len(f.store.Keys()); got != 1 {
		t.Errorf("keys after the wish is deleted = %d, want 1", got)
	}
	if res := f.owner.delete("/lists/" + f.list.Id.String()); res.Status != http.StatusNoContent {
		t.Fatalf("delete list = %d", res.Status)
	}
	if keys := f.store.Keys(); len(keys) != 0 {
		t.Errorf("keys after the list is deleted = %v", keys)
	}
}

func TestPictureUploadRefusals(t *testing.T) {
	t.Parallel()
	f := newPictures(t)
	padded := func(n int) []byte {
		return append(picturetest.PNG(1, 1), make([]byte, n-len(picturetest.PNG(1, 1)))...)
	}
	tests := []struct {
		name      string
		body      []byte
		status    int
		code      gen.ErrorCode
		wantField gen.FieldErrorCode
	}{
		{name: "text", body: []byte("hello"), status: 400, code: gen.ValidationFailed, wantField: gen.UnsupportedType},
		{name: "html", body: []byte("<!DOCTYPE html><script>alert(1)</script>"), status: 400, code: gen.ValidationFailed, wantField: gen.UnsupportedType},
		{name: "text renamed to png", body: []byte("not a png at all"), status: 400, code: gen.ValidationFailed, wantField: gen.UnsupportedType},
		{name: "empty", body: nil, status: 400, code: gen.ValidationFailed, wantField: gen.Required},
		{name: "truncated", body: picturetest.JPEG(4, 4)[:6], status: 400, code: gen.ValidationFailed, wantField: gen.InvalidFormat},
		{name: "too wide", body: picturetest.WebPLossless(picture.MaxSide+1, 1), status: 400, code: gen.ValidationFailed, wantField: gen.OutOfRange},
		{name: "too many pixels", body: picturetest.WebPExtended(6000, 4001), status: 400, code: gen.ValidationFailed, wantField: gen.OutOfRange},
		{name: "one byte over the limit", body: padded(picture.MaxBytes + 1), status: 413, code: gen.PayloadTooLarge},
		{name: "far over the limit", body: padded(picture.MaxBytes + 100_000), status: 413, code: gen.PayloadTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := f.owner.putRaw(f.path(), octet, tt.body)
			if res.Status != tt.status || res.code(t) != tt.code {
				t.Fatalf("upload = %d %s, want %d %s", res.Status, res.Body, tt.status, tt.code)
			}
			if tt.wantField != "" {
				if _, field, code := fieldOf(t, res); field != "picture" || code != tt.wantField {
					t.Errorf("field error = %q %q, want picture %q: %s", field, code, tt.wantField, res.Body)
				}
			}
		})
	}
	if keys := f.store.Keys(); len(keys) != 0 {
		t.Errorf("a refused upload left objects: %v", keys)
	}

	// A picture of exactly the byte limit is accepted.
	if res := f.owner.putRaw(f.path(), octet, padded(picture.MaxBytes)); res.Status != http.StatusOK {
		t.Errorf("upload of exactly the limit = %d %s", res.Status, res.Body)
	}
	// Every other route keeps the limit of 1 MiB.
	big := map[string]any{"title": string(bytes.Repeat([]byte("a"), 1<<20+10))}
	if res := f.owner.patch("/wishes/"+f.wish.Id.String(), big); res.Status != http.StatusRequestEntityTooLarge {
		t.Errorf("a JSON body over 1 MiB = %d", res.Status)
	}
}

func TestPictureRefusalsOfTheEdge(t *testing.T) {
	t.Parallel()
	f := newPictures(t)
	png := picturetest.PNG(1, 1)

	anon := f.env.client()
	if res := anon.putRaw(f.path(), octet, png); res.Status != http.StatusUnauthorized {
		t.Errorf("anonymous upload = %d", res.Status)
	}
	if res := anon.get(f.path()); res.Status != http.StatusUnauthorized {
		t.Errorf("anonymous get = %d", res.Status)
	}
	if res := anon.delete(f.path()); res.Status != http.StatusUnauthorized {
		t.Errorf("anonymous delete = %d", res.Status)
	}
	f.owner.noCSRF = true
	if res := f.owner.putRaw(f.path(), octet, png); res.Status != http.StatusForbidden {
		t.Errorf("upload without the CSRF token = %d", res.Status)
	}
	if res := f.owner.delete(f.path()); res.Status != http.StatusForbidden {
		t.Errorf("delete without the CSRF token = %d", res.Status)
	}
	f.owner.noCSRF = false
	f.owner.origin = "https://evil.example"
	if res := f.owner.putRaw(f.path(), octet, png); res.Status != http.StatusForbidden {
		t.Errorf("upload from another origin = %d", res.Status)
	}
	f.owner.origin = ""
	if keys := f.store.Keys(); len(keys) != 0 {
		t.Errorf("a refused request left objects: %v", keys)
	}
}

func TestAnotherOwnerCannotTouchAPicture(t *testing.T) {
	t.Parallel()
	f := newPictures(t)
	f.upload(t, picturetest.PNG(2, 2))
	keys := f.store.Keys()

	eve := f.env.client()
	eve.signup("eve@example.com")
	if res := eve.putRaw(f.path(), octet, picturetest.PNG(1, 1)); res.Status != http.StatusNotFound {
		t.Errorf("upload by another owner = %d", res.Status)
	}
	if res := eve.delete(f.path()); res.Status != http.StatusNotFound {
		t.Errorf("delete by another owner = %d", res.Status)
	}
	if res := eve.get(f.path()); res.Status != http.StatusNotFound {
		t.Errorf("get by another owner = %d", res.Status)
	}
	if !reflect.DeepEqual(f.store.Keys(), keys) {
		t.Errorf("keys changed from %v to %v", keys, f.store.Keys())
	}
	// The same answer for a wish that does not exist.
	missing := "/wishes/019a0000-0000-7000-8000-000000000000/picture"
	if res := f.owner.putRaw(missing, octet, picturetest.PNG(1, 1)); res.Status != http.StatusNotFound {
		t.Errorf("upload to a missing wish = %d", res.Status)
	}
	if res := f.owner.get(missing); res.Status != http.StatusNotFound {
		t.Errorf("get of a missing wish = %d", res.Status)
	}
}

func TestPictureStoreFailures(t *testing.T) {
	t.Parallel()
	f := newPictures(t)
	first := f.upload(t, picturetest.PNG(2, 2))
	keys := f.store.Keys()

	// A store that refuses the write leaves the old picture in place.
	f.store.PutErr = errors.New("gateway down")
	if res := f.owner.putRaw(f.path(), octet, picturetest.PNG(3, 3)); res.Status != http.StatusInternalServerError {
		t.Errorf("upload with a failing store = %d", res.Status)
	}
	f.store.PutErr = nil
	var now gen.Wish
	f.owner.get("/wishes/"+f.wish.Id.String()).decode(t, &now)
	if !now.HasPicture || !reflect.DeepEqual(f.store.Keys(), keys) || !now.UpdatedAt.Equal(first.UpdatedAt) {
		t.Errorf("a failed upload changed the wish: %+v, keys %v", now, f.store.Keys())
	}

	// A failed delete is logged and the answer stays 200: the row is the truth.
	f.store.DeleteErr = errors.New("gateway down")
	if res := f.owner.delete(f.path()); res.Status != http.StatusOK {
		t.Errorf("remove with a failing store = %d %s", res.Status, res.Body)
	}
	f.store.DeleteErr = nil
	var after gen.Wish
	f.owner.get("/wishes/"+f.wish.Id.String()).decode(t, &after)
	if after.HasPicture {
		t.Error("the wish still has a picture after the remove")
	}

	// An object that is gone from the store is a 404, never a 500.
	f.upload(t, picturetest.PNG(2, 2))
	for _, k := range f.store.Keys() {
		if err := f.store.Delete(t.Context(), k); err != nil {
			t.Fatal(err)
		}
	}
	if res := f.owner.get(f.path()); res.Status != http.StatusNotFound {
		t.Errorf("get of a missing object = %d", res.Status)
	}
}

func TestPicturesOff(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	owner := e.client()
	owner.signup("ada@example.com")
	list := owner.createList("Birthday")
	wish := owner.createWish(list, map[string]any{"title": "Book"})
	if wish.HasPicture {
		t.Error("has_picture is true without a store")
	}
	path := "/wishes/" + wish.Id.String() + "/picture"
	check := func(name string, res response) {
		t.Helper()
		if res.Status != http.StatusServiceUnavailable || res.code(t) != gen.PicturesOff {
			t.Errorf("%s = %d %s, want 503 pictures_off", name, res.Status, res.Body)
		}
	}
	check("upload", owner.putRaw(path, octet, picturetest.PNG(1, 1)))
	check("remove", owner.delete(path))
	check("get", owner.get(path))

	token := owner.share(list)
	check("guest get", e.client().get("/shared/"+token+"/wishes/"+wish.Id.String()+"/picture"))
	var shared gen.SharedList
	e.client().get("/shared/"+token).decode(t, &shared)
	if len(shared.Wishes) != 1 || shared.Wishes[0].HasPicture {
		t.Errorf("shared wishes = %+v", shared.Wishes)
	}
	// The other operations work as before.
	if res := owner.delete("/wishes/" + wish.Id.String()); res.Status != http.StatusNoContent {
		t.Errorf("delete wish = %d", res.Status)
	}
}

// guestPictures is a shared list with a wish that has a picture.
type guestPictures struct {
	pictureFixture
	token string
	png   []byte
}

func newGuestPictures(t *testing.T) guestPictures {
	t.Helper()
	f := newPictures(t)
	g := guestPictures{pictureFixture: f, png: picturetest.PNG(5, 5)}
	f.upload(t, g.png)
	g.token = f.owner.share(f.list)
	return g
}

func (g guestPictures) guestPath(wishID string) string {
	return "/shared/" + g.token + "/wishes/" + wishID + "/picture"
}

func TestGuestSeesThePicture(t *testing.T) {
	t.Parallel()
	g := newGuestPictures(t)
	guest := g.env.client()

	var shared gen.SharedList
	guest.get("/shared/"+g.token).decode(t, &shared)
	if len(shared.Wishes) != 1 || !shared.Wishes[0].HasPicture {
		t.Fatalf("shared wishes = %+v", shared.Wishes)
	}

	res := guest.get(g.guestPath(g.wish.Id.String()))
	if res.Status != http.StatusOK || !bytes.Equal(res.Body, g.png) {
		t.Fatalf("guest get = %d, %d bytes", res.Status, len(res.Body))
	}
	if res.Header.Get("Content-Type") != "image/png" || res.Header.Get("Cache-Control") != "private, no-cache" ||
		res.Header.Get("X-Content-Type-Options") != "nosniff" || res.Header.Get("Content-Disposition") != "inline" {
		t.Errorf("headers = %v", res.Header)
	}
	etag := res.Header.Get("ETag")
	cond := guest.getWith(g.guestPath(g.wish.Id.String()), http.Header{"If-None-Match": {etag}})
	if cond.Status != http.StatusNotModified || len(cond.Body) != 0 {
		t.Errorf("conditional get = %d with %d bytes", cond.Status, len(cond.Body))
	}
	// The guest and the owner see the same tag: it follows from the key.
	if got := g.owner.get(g.path()).Header.Get("ETag"); got != etag {
		t.Errorf("owner etag %q, guest etag %q", got, etag)
	}
}

func TestGuestPictureLeavesNoTrace(t *testing.T) {
	t.Parallel()
	g := newGuestPictures(t)
	guest := g.env.client()
	for _, id := range []string{g.wish.Id.String(), "019a0000-0000-7000-8000-000000000000"} {
		res := guest.get(g.guestPath(id))
		if len(res.Header.Values("Set-Cookie")) != 0 {
			t.Errorf("Set-Cookie on the picture of %s: %v", id, res.Header.Values("Set-Cookie"))
		}
	}
	if len(guest.cookies) != 0 {
		t.Errorf("the picture minted cookies: %v", guest.cookies)
	}
	// A guest key is still made by the list, as before.
	guest.get("/shared/" + g.token)
	if _, ok := guest.cookies["wishlist_guest"]; !ok {
		t.Error("the list no longer mints the guest key")
	}
}

// normalize drops the headers that differ between two requests by nature.
func normalize(h http.Header) http.Header {
	out := h.Clone()
	out.Del("Date")
	return out
}

func TestGuestPictureIsTheSameForAReservedWish(t *testing.T) {
	t.Parallel()
	g := newGuestPictures(t)
	other := g.owner.createWish(g.list, map[string]any{"title": "Socks"})
	g.owner.putRaw("/wishes/"+other.Id.String()+"/picture", octet, g.png)

	same := http.Header{"X-Request-Id": {"fixed-request-id"}}
	ask := func(path string, c *client, h http.Header) response {
		t.Helper()
		merged := same.Clone()
		for k, v := range h {
			merged[k] = v
		}
		return c.getWith(path, merged)
	}
	path := g.guestPath(g.wish.Id.String())
	free := ask(path, g.env.client(), nil)
	etag := free.Header.Get("ETag")
	freeCond := ask(path, g.env.client(), http.Header{"If-None-Match": {etag}})

	// A guest takes the wish. Nothing about the picture may change, for the taker or anybody else.
	taker := g.env.client()
	taker.get("/shared/" + g.token)
	res := taker.put("/shared/"+g.token+"/wishes/"+g.wish.Id.String()+"/reservation", map[string]any{"quantity": 1})
	if res.Status != http.StatusOK {
		t.Fatalf("reserve = %d %s", res.Status, res.Body)
	}
	for name, c := range map[string]*client{"another guest": g.env.client(), "the taker": taker} {
		taken := ask(path, c, nil)
		takenCond := ask(path, c, http.Header{"If-None-Match": {etag}})
		for _, pair := range []struct {
			label       string
			before, now response
		}{{"200", free, taken}, {"304", freeCond, takenCond}} {
			if pair.before.Status != pair.now.Status || !reflect.DeepEqual(normalize(pair.before.Header), normalize(pair.now.Header)) ||
				!bytes.Equal(pair.before.Body, pair.now.Body) {
				t.Errorf("%s, %s: the picture of a taken wish differs from a free one:\nfree  %d %v\ntaken %d %v",
					name, pair.label, pair.before.Status, pair.before.Header, pair.now.Status, pair.now.Header)
			}
		}
	}

	// A comment on the wish and the answer of the owner change nothing about the picture either.
	commenter := g.env.client()
	commenter.get("/shared/" + g.token)
	res = commenter.post("/shared/"+g.token+"/wishes/"+g.wish.Id.String()+"/comments", map[string]any{"body": "Which color?"})
	if res.Status != http.StatusCreated {
		t.Fatalf("comment = %d %s", res.Status, res.Body)
	}
	var commented gen.SharedWish
	res.decode(t, &commented)
	if len(commented.Comments) != 1 {
		t.Fatalf("comments = %d, want 1", len(commented.Comments))
	}
	if res := g.owner.post("/comments/"+commented.Comments[0].Id.String()+"/answers", map[string]any{"body": "Blue."}); res.Status != http.StatusCreated {
		t.Fatalf("answer = %d %s", res.Status, res.Body)
	}
	for name, c := range map[string]*client{"another guest": g.env.client(), "the commenter": commenter} {
		after := ask(path, c, nil)
		afterCond := ask(path, c, http.Header{"If-None-Match": {etag}})
		for _, pair := range []struct {
			label       string
			before, now response
		}{{"200", free, after}, {"304", freeCond, afterCond}} {
			if pair.before.Status != pair.now.Status || !reflect.DeepEqual(normalize(pair.before.Header), normalize(pair.now.Header)) ||
				!bytes.Equal(pair.before.Body, pair.now.Body) {
				t.Errorf("%s, %s: a comment changed the picture answer:\nbefore %d %v\nafter  %d %v",
					name, pair.label, pair.before.Status, pair.before.Header, pair.now.Status, pair.now.Header)
			}
		}
	}

	// The owner sees nothing different either, and the second wish (never taken) answers the same
	// except for its own key.
	untaken := ask(g.guestPath(other.Id.String()), g.env.client(), nil)
	if untaken.Status != http.StatusOK || !bytes.Equal(untaken.Body, free.Body) {
		t.Errorf("the free wish answers %d with %d bytes", untaken.Status, len(untaken.Body))
	}
	freeHeaders, untakenHeaders := normalize(free.Header), normalize(untaken.Header)
	freeHeaders.Del("Etag")
	untakenHeaders.Del("Etag")
	if !reflect.DeepEqual(freeHeaders, untakenHeaders) {
		t.Errorf("headers of a taken and an untaken wish differ:\n%v\n%v", freeHeaders, untakenHeaders)
	}
}

func TestGuestPictureRefusalsAreOneAnswer(t *testing.T) {
	t.Parallel()
	g := newGuestPictures(t)

	// A wish without a picture, a wish of another list, an archived wish and a missing object.
	plain := g.owner.createWish(g.list, map[string]any{"title": "Plain"})
	otherList := g.owner.createList("Other")
	foreign := g.owner.createWish(otherList, map[string]any{"title": "Foreign"})
	g.owner.putRaw("/wishes/"+foreign.Id.String()+"/picture", octet, g.png)
	archived := g.owner.createWish(g.list, map[string]any{"title": "Old"})
	g.owner.putRaw("/wishes/"+archived.Id.String()+"/picture", octet, g.png)
	g.owner.patch("/wishes/"+archived.Id.String(), map[string]any{"archived": true})
	gone := g.owner.createWish(g.list, map[string]any{"title": "Gone"})
	g.owner.putRaw("/wishes/"+gone.Id.String()+"/picture", octet, g.png)
	before := g.store.Keys()
	g.owner.putRaw("/wishes/"+gone.Id.String()+"/picture", octet, g.png)
	// Remove the object behind the wish from the store, leaving the row.
	for _, k := range g.store.Keys() {
		if !slices.Contains(before, k) {
			if err := g.store.Delete(t.Context(), k); err != nil {
				t.Fatal(err)
			}
		}
	}

	same := http.Header{"X-Request-Id": {"fixed-request-id"}}
	missingID := "019a0000-0000-7000-8000-000000000000"
	refusals := map[string]string{
		"no picture":      g.guestPath(plain.Id.String()),
		"another list":    g.guestPath(foreign.Id.String()),
		"archived wish":   g.guestPath(archived.Id.String()),
		"missing object":  g.guestPath(gone.Id.String()),
		"unknown wish":    g.guestPath(missingID),
		"unknown token":   "/shared/no-such-token-at-all/wishes/" + g.wish.Id.String() + "/picture",
		"token of nobody": "/shared/" + g.token + "x/wishes/" + g.wish.Id.String() + "/picture",
	}
	var want *response
	for name, path := range refusals {
		res := g.env.client().getWith(path, same)
		if res.Status != http.StatusNotFound || res.code(t) != gen.NotFound {
			t.Errorf("%s = %d %s, want 404 not_found", name, res.Status, res.Body)
		}
		if len(res.Header.Values("Set-Cookie")) != 0 {
			t.Errorf("%s sets a cookie", name)
		}
		if want == nil {
			want = &res
			continue
		}
		if !bytes.Equal(res.Body, want.Body) || !reflect.DeepEqual(normalize(res.Header), normalize(want.Header)) {
			t.Errorf("%s differs from the other refusals:\n%d %v %s\n%d %v %s", name, res.Status, res.Header, res.Body, want.Status, want.Header, want.Body)
		}
	}

	// A conditional request cannot tell a refusal from another one, and gets no 304 for a wish the
	// lookup refuses.
	etag := g.env.client().get(g.guestPath(g.wish.Id.String())).Header.Get("ETag")
	res := g.env.client().getWith(g.guestPath(archived.Id.String()), http.Header{"If-None-Match": {etag}})
	if res.Status != http.StatusNotFound {
		t.Errorf("conditional get of an archived wish = %d", res.Status)
	}

	// Turning the link off ends the picture too.
	g.owner.delete("/lists/" + otherList.Id.String() + "/share")
	if res := g.owner.delete("/lists/" + g.list.Id.String() + "/share"); res.Status != http.StatusOK {
		t.Fatalf("unshare = %d", res.Status)
	}
	if res := g.env.client().get(g.guestPath(g.wish.Id.String())); res.Status != http.StatusNotFound {
		t.Errorf("picture after the link is off = %d", res.Status)
	}
}

func TestAnUploadReplacesThePictureOfAShopLink(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	e := newEnvFull(t, &fakePreviewer{result: shopResult()}, store)
	owner := e.client()
	owner.signup("ada@example.com")
	list := owner.createList("Birthday")
	imported := previewImage(t, owner)

	wish := owner.createWish(list, map[string]any{"title": "Headphones", "image_id": imported})
	if wish.ImageId == nil || wish.HasPicture {
		t.Fatalf("a wish with a picture of a link: image_id %v, has_picture %v", wish.ImageId, wish.HasPicture)
	}
	path := "/wishes/" + wish.Id.String() + "/picture"

	// An upload takes the place of the picture of the link, so the wish has one picture.
	var uploaded gen.Wish
	res := owner.putRaw(path, octet, pngPicture)
	if res.Status != http.StatusOK {
		t.Fatalf("upload = %d %s", res.Status, res.Body)
	}
	res.decode(t, &uploaded)
	if uploaded.ImageId != nil || !uploaded.HasPicture {
		t.Errorf("after an upload: image_id %v, has_picture %v", uploaded.ImageId, uploaded.HasPicture)
	}

	// A removal takes away the upload and leaves the picture of a link, which has its own remove.
	other := owner.createWish(list, map[string]any{"title": "Socks", "image_id": previewImage(t, owner)})
	var removed gen.Wish
	res = owner.delete("/wishes/" + other.Id.String() + "/picture")
	if res.Status != http.StatusOK {
		t.Fatalf("remove = %d %s", res.Status, res.Body)
	}
	res.decode(t, &removed)
	if removed.ImageId == nil || removed.HasPicture {
		t.Errorf("after a removal without an upload: image_id %v, has_picture %v", removed.ImageId, removed.HasPicture)
	}
	res = owner.delete(path)
	var gone gen.Wish
	res.decode(t, &gone)
	if res.Status != http.StatusOK || gone.HasPicture || gone.ImageId != nil {
		t.Errorf("removing the upload: %d image_id %v, has_picture %v", res.Status, gone.ImageId, gone.HasPicture)
	}
	if got := len(store.Keys()); got != 0 {
		t.Errorf("objects in the store = %d, want 0", got)
	}
}
