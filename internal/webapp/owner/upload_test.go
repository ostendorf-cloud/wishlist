// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/picture/picturetest"
	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
)

func idPath(n int64) string { return strconv.FormatInt(n, 10) }

// upload sends bytes as the picture of a wish.
func (w *world) upload(t *testing.T, owner int, wish int64, data []byte, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	return w.do(t, call{
		method: "PUT", path: "/wishes/" + idPath(wish) + "/picture", owner: owner,
		body: string(data), contentType: contentType,
	})
}

func (w *world) wishOf(t *testing.T, owner int, wish int64) store.Wish {
	t.Helper()
	got, err := w.fake.Wish(t.Context(), int64(owner), wish)
	if err != nil {
		t.Fatalf("Wish() error = %v", err)
	}
	return got
}

func TestPutPicture_StoresAcceptedImages(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		data     []byte
		wantType string
	}{
		{name: "png", data: picturetest.PNG(3, 2), wantType: picture.TypePNG},
		{name: "jpeg", data: picturetest.JPEG(3, 2), wantType: picture.TypeJPEG},
		{name: "gif", data: picturetest.GIF(3, 2), wantType: picture.TypeGIF},
		{name: "webp", data: picturetest.WebPLossless(640, 480), wantType: picture.TypeWebP},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			// The client claims something else: it is never read.
			rec := w.upload(t, alice, w.aliceWish1, tt.data, "text/html")
			if rec.Code != http.StatusOK {
				t.Fatalf("PUT = %d %s", rec.Code, rec.Body)
			}
			if got := decodeBody[dto.Wish](t, rec); !got.HasPicture || got.ID != w.aliceWish1 {
				t.Fatalf("answer = %+v, want the wish with a picture", got)
			}
			keys := w.pictures.Keys()
			if len(keys) != 1 {
				t.Fatalf("objects = %v, want one", keys)
			}
			if got := w.pictures.Type(keys[0]); got != tt.wantType {
				t.Errorf("stored content type = %q, want %q", got, tt.wantType)
			}
			if got := w.wishOf(t, alice, w.aliceWish1).ImageKey; got != keys[0] {
				t.Errorf("wish key = %q, want %q", got, keys[0])
			}

			// The same bytes come back from this origin, not from the store.
			get := w.do(t, call{method: "GET", path: "/wishes/" + idPath(w.aliceWish1) + "/picture", owner: alice})
			if get.Code != http.StatusOK || !bytes.Equal(get.Body.Bytes(), tt.data) {
				t.Fatalf("GET = %d, body equal %v", get.Code, bytes.Equal(get.Body.Bytes(), tt.data))
			}
			if got := get.Header().Get("Content-Type"); got != tt.wantType {
				t.Errorf("GET content type = %q, want %q", got, tt.wantType)
			}
			if get.Header().Get("Location") != "" {
				t.Error("GET redirects")
			}
		})
	}
}

func TestPutPicture_ReplacesTheShopAddressAndTheOldObject(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	rec := w.do(t, call{
		method: "PUT", path: "/wishes/" + idPath(w.aliceWish1), owner: alice,
		body: `{"title":"Book","image_url":"https://shop.example/book.jpg"}`,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT wish = %d %s", rec.Code, rec.Body)
	}

	if rec := w.upload(t, alice, w.aliceWish1, picturetest.PNG(2, 2), ""); rec.Code != http.StatusOK {
		t.Fatalf("first upload = %d %s", rec.Code, rec.Body)
	}
	first := w.pictures.Keys()
	if got := w.wishOf(t, alice, w.aliceWish1); got.ImageURL != "" {
		t.Errorf("image_url = %q, want it replaced by the upload", got.ImageURL)
	}

	if rec := w.upload(t, alice, w.aliceWish1, picturetest.JPEG(2, 2), ""); rec.Code != http.StatusOK {
		t.Fatalf("second upload = %d %s", rec.Code, rec.Body)
	}
	second := w.pictures.Keys()
	if len(first) != 1 || len(second) != 1 || first[0] == second[0] {
		t.Fatalf("objects = %v then %v, want one each and the old one gone", first, second)
	}
	if got := w.wishOf(t, alice, w.aliceWish1).ImageKey; got != second[0] {
		t.Errorf("wish key = %q, want %q", got, second[0])
	}

	// An edit of the form keeps the picture.
	rec = w.do(t, call{method: "PUT", path: "/wishes/" + idPath(w.aliceWish1), owner: alice, body: `{"title":"Book"}`})
	if got := decodeBody[dto.Wish](t, rec); !got.HasPicture {
		t.Errorf("after an edit = %+v, want the picture kept", got)
	}
}

func TestPutPicture_RefusesWhatIsNoPicture(t *testing.T) {
	t.Parallel()
	over := bytes.Repeat([]byte{0}, picture.MaxBytes+1)
	tests := []struct {
		name     string
		data     []byte
		wantCode string
	}{
		{name: "empty", data: nil, wantCode: "required"},
		{name: "one byte over the limit", data: over, wantCode: "too_long"},
		{name: "text", data: []byte("hello"), wantCode: "invalid"},
		{name: "html", data: []byte("<!DOCTYPE html><script>alert(1)</script>"), wantCode: "invalid"},
		{name: "svg", data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), wantCode: "invalid"},
		{name: "a png header and nothing else", data: []byte("\x89PNG\r\n\x1a\n"), wantCode: "invalid"},
		{name: "a side over the limit", data: picturetest.WebPLossless(picture.MaxSide+1, 1), wantCode: "invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			// The content type claims an image: it makes no difference.
			rec := w.upload(t, alice, w.aliceWish1, tt.data, "image/png")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("PUT = %d %s, want 400", rec.Code, rec.Body)
			}
			if _, details := errorCode(t, rec); details["picture"] != tt.wantCode {
				t.Errorf("details = %v, want picture %s", details, tt.wantCode)
			}
			if keys := w.pictures.Keys(); len(keys) != 0 {
				t.Errorf("objects = %v, want none", keys)
			}
			if w.wishOf(t, alice, w.aliceWish1).ImageKey != "" {
				t.Error("the wish points at a picture")
			}
		})
	}
}

// A declared length over the limit is refused before the body is read.
func TestPutPicture_RefusesADeclaredSizeOverTheLimit(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut,
		Prefix+"/wishes/"+idPath(w.aliceWish1)+"/picture", &neverRead{t: t})
	req.ContentLength = picture.MaxBytes + 1
	req.Header.Set(ownerHeader, strconv.Itoa(alice))
	rec := httptest.NewRecorder()
	w.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT = %d %s, want 400", rec.Code, rec.Body)
	}
	if _, details := errorCode(t, rec); details["picture"] != "too_long" {
		t.Errorf("details = %v, want picture too_long", details)
	}
}

type neverRead struct{ t *testing.T }

func (n *neverRead) Read([]byte) (int, error) {
	n.t.Error("the body was read")
	return 0, errors.New("not to be read")
}

// A bad upload is refused the same way for a wish that is not the caller's,
// and the good one is not told apart from a missing wish.
func TestPutPicture_DoesNotTellAForeignWishFromAMissingOne(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	data := picturetest.PNG(2, 2)

	foreign := w.upload(t, alice, w.malloryWish, data, "")
	missing := w.upload(t, alice, 9999, data, "")
	if foreign.Code != http.StatusNotFound || foreign.Body.String() != missing.Body.String() {
		t.Fatalf("foreign = %d %q, missing = %d %q, want the same refusal",
			foreign.Code, foreign.Body, missing.Code, missing.Body)
	}
	// The other way round is the same refusal.
	if rec := w.upload(t, mallory, w.aliceWish1, data, ""); rec.Code != http.StatusNotFound || rec.Body.String() != missing.Body.String() {
		t.Errorf("mallory on alice's wish = %d %q, want the same refusal", rec.Code, rec.Body)
	}
	if keys := w.pictures.Keys(); len(keys) != 0 {
		t.Errorf("objects = %v, want none", keys)
	}
	if w.wishOf(t, mallory, w.malloryWish).ImageKey != "" {
		t.Error("a picture reached the wish of somebody else")
	}

	badForeign := w.upload(t, alice, w.malloryWish, []byte("hello"), "")
	badMissing := w.upload(t, alice, 9999, []byte("hello"), "")
	if badForeign.Code != http.StatusBadRequest || badForeign.Body.String() != badMissing.Body.String() {
		t.Errorf("bad upload: foreign = %d, missing = %d, want the same 400", badForeign.Code, badMissing.Code)
	}
}

func TestPutPicture_StoreFailures(t *testing.T) {
	t.Parallel()
	boom := errors.New("pq: connection to 10.1.2.3 refused, relation wishes")

	t.Run("object store down", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		w.pictures.PutErr = boom
		rec := w.upload(t, alice, w.aliceWish1, picturetest.PNG(2, 2), "")
		if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "10.1.2.3") {
			t.Fatalf("PUT = %d %s, want a 500 without the cause", rec.Code, rec.Body)
		}
		if w.wishOf(t, alice, w.aliceWish1).ImageKey != "" {
			t.Error("the wish points at a picture that was never stored")
		}
	})

	t.Run("row not saved removes the new object and keeps the old", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		if rec := w.upload(t, alice, w.aliceWish1, picturetest.PNG(2, 2), ""); rec.Code != 200 {
			t.Fatalf("first upload = %d", rec.Code)
		}
		old := w.pictures.Keys()
		w.fake.SetPictureErr = boom
		rec := w.upload(t, alice, w.aliceWish1, picturetest.JPEG(2, 2), "")
		if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "10.1.2.3") {
			t.Fatalf("PUT = %d %s, want a 500 without the cause", rec.Code, rec.Body)
		}
		if got := w.pictures.Keys(); !slices.Equal(got, old) {
			t.Errorf("objects = %v, want only the old one %v", got, old)
		}
		if got := w.wishOf(t, alice, w.aliceWish1).ImageKey; got != old[0] {
			t.Errorf("wish key = %q, want the old %q", got, old[0])
		}
	})

	t.Run("old object not removed does not fail the upload", func(t *testing.T) {
		t.Parallel()
		w := newWorld(t)
		if rec := w.upload(t, alice, w.aliceWish1, picturetest.PNG(2, 2), ""); rec.Code != 200 {
			t.Fatalf("first upload = %d", rec.Code)
		}
		w.pictures.DeleteErr = boom
		rec := w.upload(t, alice, w.aliceWish1, picturetest.JPEG(2, 2), "")
		if rec.Code != http.StatusOK {
			t.Fatalf("PUT = %d %s, want 200", rec.Code, rec.Body)
		}
	})
}

func TestDeletePicture(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	if rec := w.upload(t, alice, w.aliceWish1, picturetest.PNG(2, 2), ""); rec.Code != 200 {
		t.Fatalf("upload = %d", rec.Code)
	}
	path := "/wishes/" + idPath(w.aliceWish1) + "/picture"

	if rec := w.do(t, call{method: "DELETE", path: path, owner: alice}); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE = %d %s", rec.Code, rec.Body)
	}
	if keys := w.pictures.Keys(); len(keys) != 0 {
		t.Errorf("objects = %v, want none", keys)
	}
	if w.wishOf(t, alice, w.aliceWish1).ImageKey != "" {
		t.Error("the wish still points at a picture")
	}
	if rec := w.do(t, call{method: "GET", path: path, owner: alice}); rec.Code != http.StatusNotFound {
		t.Errorf("GET after delete = %d, want 404", rec.Code)
	}
	// Twice is fine.
	if rec := w.do(t, call{method: "DELETE", path: path, owner: alice}); rec.Code != http.StatusNoContent {
		t.Errorf("second DELETE = %d, want 204", rec.Code)
	}

	// A wish of somebody else and a missing one are one refusal.
	foreign := w.do(t, call{method: "DELETE", path: "/wishes/" + idPath(w.malloryWish) + "/picture", owner: alice})
	missing := w.do(t, call{method: "DELETE", path: "/wishes/9999/picture", owner: alice})
	if foreign.Code != http.StatusNotFound || foreign.Body.String() != missing.Body.String() {
		t.Errorf("foreign = %d, missing = %d, want the same 404", foreign.Code, missing.Code)
	}
}

func TestDeletingAWishOrAListDeletesItsPictures(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	for _, id := range []int64{w.aliceWish1, w.aliceWish2} {
		if rec := w.upload(t, alice, id, picturetest.PNG(2, 2), ""); rec.Code != 200 {
			t.Fatalf("upload = %d", rec.Code)
		}
	}
	if rec := w.upload(t, alice, w.aliceWish1, picturetest.PNG(2, 2), ""); rec.Code != 200 {
		t.Fatalf("upload = %d", rec.Code)
	}
	if got := len(w.pictures.Keys()); got != 2 {
		t.Fatalf("objects = %d, want 2", got)
	}

	if rec := w.do(t, call{method: "DELETE", path: "/wishes/" + idPath(w.aliceWish1), owner: alice}); rec.Code != 204 {
		t.Fatalf("delete wish = %d", rec.Code)
	}
	if got := len(w.pictures.Keys()); got != 1 {
		t.Errorf("objects after the wish = %d, want 1", got)
	}
	if rec := w.do(t, call{method: "DELETE", path: "/lists/" + idPath(w.aliceList), owner: alice}); rec.Code != 204 {
		t.Fatalf("delete list = %d", rec.Code)
	}
	if got := w.pictures.Keys(); len(got) != 0 {
		t.Errorf("objects after the list = %v, want none", got)
	}
}

// A failed removal does not fail the delete: the rows are gone.
func TestDeletingAWishSurvivesAnObjectStoreFailure(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	if rec := w.upload(t, alice, w.aliceWish1, picturetest.PNG(2, 2), ""); rec.Code != 200 {
		t.Fatalf("upload = %d", rec.Code)
	}
	w.pictures.DeleteErr = errors.New("gateway down")
	if rec := w.do(t, call{method: "DELETE", path: "/wishes/" + idPath(w.aliceWish1), owner: alice}); rec.Code != 204 {
		t.Fatalf("delete wish = %d, want 204", rec.Code)
	}
	if _, err := w.fake.Wish(t.Context(), alice, w.aliceWish1); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("Wish() error = %v, want the wish gone", err)
	}
}

func TestGetPicture_IsTheOwnersAlone(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	data := picturetest.PNG(2, 2)
	if rec := w.upload(t, alice, w.aliceWish1, data, ""); rec.Code != 200 {
		t.Fatalf("upload = %d", rec.Code)
	}
	path := "/wishes/" + idPath(w.aliceWish1) + "/picture"

	if rec := w.do(t, call{method: "GET", path: path}); rec.Code != http.StatusUnauthorized {
		t.Errorf("no owner = %d, want 401", rec.Code)
	} else if bytes.Contains(rec.Body.Bytes(), data) {
		t.Error("the 401 carries the picture")
	}
	other := w.do(t, call{method: "GET", path: path, owner: mallory})
	missing := w.do(t, call{method: "GET", path: "/wishes/9999/picture", owner: mallory})
	if other.Code != http.StatusNotFound || other.Body.String() != missing.Body.String() {
		t.Errorf("somebody else's = %d %q, missing = %d %q, want the same refusal",
			other.Code, other.Body, missing.Code, missing.Body)
	}
	// A wish of the caller without a picture is a refusal too.
	none := w.do(t, call{method: "GET", path: "/wishes/" + idPath(w.aliceWish2) + "/picture", owner: alice})
	if none.Code != http.StatusNotFound {
		t.Errorf("no picture = %d, want 404", none.Code)
	}
	bad := w.do(t, call{method: "GET", path: "/wishes/abc/picture", owner: alice})
	if bad.Code != http.StatusNotFound || bad.Body.String() != missing.Body.String() {
		t.Errorf("malformed id = %d %q, missing = %d %q, want the same refusal",
			bad.Code, bad.Body, missing.Code, missing.Body)
	}
}

// The owner learns that a picture exists, never where it is kept.
func TestTheObjectKeyNeverLeavesTheServer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	if rec := w.upload(t, alice, w.aliceWish1, picturetest.PNG(2, 2), ""); rec.Code != 200 {
		t.Fatalf("upload = %d", rec.Code)
	}
	key := w.pictures.Keys()[0]
	for _, path := range []string{
		"/wishes/" + idPath(w.aliceWish1),
		"/lists/" + idPath(w.aliceList),
		"/lists",
	} {
		rec := w.do(t, call{method: "GET", path: path, owner: alice})
		if rec.Code != 200 || strings.Contains(rec.Body.String(), key) || strings.Contains(rec.Body.String(), "pictures/") {
			t.Errorf("GET %s = %d, the body names the object: %s", path, rec.Code, rec.Body)
		}
	}
	rec := w.do(t, call{method: "GET", path: "/lists/" + idPath(w.aliceList), owner: alice})
	detail := decodeBody[dto.ListDetail](t, rec)
	var with, without int
	for _, wish := range detail.Wishes {
		if wish.HasPicture {
			with++
		} else {
			without++
		}
	}
	if with != 1 || without == 0 {
		t.Errorf("has_picture: %d with, %d without, want one with", with, without)
	}
}

func TestPictureRoutesWithoutAnObjectStore(t *testing.T) {
	t.Parallel()
	fake := newWorld(t).fake
	a, err := New(fake, fakeResolver, nil)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a.Register(mux, func(h http.Handler) http.Handler { return h })
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		req := httptest.NewRequestWithContext(t.Context(), method, Prefix+"/wishes/1/picture",
			bytes.NewReader(picturetest.PNG(1, 1)))
		req.Header.Set(ownerHeader, strconv.Itoa(alice))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want the refusal", method, rec.Code)
		}
	}
}

type brokenBody struct{}

func (brokenBody) Read([]byte) (int, error) { return 0, errors.New("connection reset") }

// A body that breaks half way is a refused upload, not a stored one.
func TestPutPicture_RefusesABrokenBody(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPut,
		Prefix+"/wishes/"+idPath(w.aliceWish1)+"/picture", brokenBody{})
	req.Header.Set(ownerHeader, strconv.Itoa(alice))
	rec := httptest.NewRecorder()
	w.h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("PUT = %d %s, want 400", rec.Code, rec.Body)
	}
	if keys := w.pictures.Keys(); len(keys) != 0 {
		t.Errorf("objects = %v, want none", keys)
	}
}
