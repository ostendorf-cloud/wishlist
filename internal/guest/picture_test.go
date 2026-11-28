// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/picture/picturetest"
	"github.com/ostendorf-cloud/wishlist/internal/sharetoken"
)

func (w *world) picturePath(token, id string) string {
	return Prefix + "/lists/" + token + "/wishes/" + id + "/picture"
}

// getWith is getAs with request headers.
func (w *world) getWith(ownerID int64, path string, header http.Header) *httptest.ResponseRecorder {
	w.t.Helper()
	r := httptest.NewRequestWithContext(w.t.Context(), http.MethodGet, path, nil)
	if ownerID != 0 {
		r.Header.Set(ownerHeader, strconv.FormatInt(ownerID, 10))
	}
	for k, v := range header {
		r.Header[k] = v
	}
	rec := httptest.NewRecorder()
	w.mux.ServeHTTP(rec, r)
	return rec
}

func TestAGuestSeesThePictureOfAWishOnTheList(t *testing.T) {
	w := newWorld(t, false)
	rec := w.get(w.picturePath(w.token, "1"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	if want := picturetest.PNG(4, 4); !bytes.Equal(rec.Body.Bytes(), want) {
		t.Error("the body is not the stored picture")
	}
	h := rec.Header()
	// nosniff comes from the security headers of the public handler, which
	// internal/webapp's tests check on this route.
	if h.Get("Content-Type") != "image/png" || h.Get("Cache-Control") != "private, no-cache" || h.Get("ETag") == "" {
		t.Errorf("headers = %v", h)
	}
	if strings.Contains(h.Get("ETag"), bikeKey) {
		t.Errorf("ETag %q names the object key", h.Get("ETag"))
	}
}

func TestTheListSaysWhichWishesHaveAPicture(t *testing.T) {
	w := newWorld(t, false)
	var got List
	if err := json.Unmarshal(w.get(w.path(w.token)).Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Wishes) != 2 || !got.Wishes[0].HasPicture || got.Wishes[1].HasPicture {
		t.Errorf("wishes = %+v, want a picture on the bike only", got.Wishes)
	}
	if strings.Contains(w.get(w.path(w.token)).Body.String(), bikeKey) {
		t.Error("the list carries the object key")
	}
}

// TestAPictureViewLeavesNoTrace is the proof of the issue for the picture
// route: a view sets no cookie, reads no guest key, reaches no call of the
// store that writes (the interface has none) and changes nothing in the object
// store.
func TestAPictureViewLeavesNoTrace(t *testing.T) {
	w := newWorld(t, false)
	etag := w.get(w.picturePath(w.token, "1")).Header().Get("ETag")
	keys := w.pictures.Keys()

	views := []struct {
		name    string
		cookies []*http.Cookie
		header  http.Header
	}{
		{"first visit", nil, nil},
		{"known guest", []*http.Cookie{{Name: cookieName, Value: newKey()}}, nil},
		{"revalidation", nil, http.Header{"If-None-Match": {etag}}},
	}
	for _, v := range views {
		t.Run(v.name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, w.picturePath(w.token, "1"), nil)
			for _, c := range v.cookies {
				r.AddCookie(c)
			}
			for k, vals := range v.header {
				r.Header[k] = vals
			}
			rec := httptest.NewRecorder()
			w.mux.ServeHTTP(rec, r)
			if rec.Code != http.StatusOK && rec.Code != http.StatusNotModified {
				t.Fatalf("status = %d", rec.Code)
			}
			if got := rec.Header()["Set-Cookie"]; len(got) != 0 {
				t.Errorf("a view set %v", got)
			}
		})
	}
	if len(w.store.seen) != 0 {
		t.Errorf("a view looked at the wishes of a guest key: %v", w.store.seen)
	}
	if got := w.pictures.Keys(); strings.Join(got, ",") != strings.Join(keys, ",") {
		t.Errorf("object keys = %v, want %v", got, keys)
	}
}

func TestARevalidatedPictureIsNotReadFromTheStore(t *testing.T) {
	w := newWorld(t, false)
	etag := w.get(w.picturePath(w.token, "1")).Header().Get("ETag")
	before := w.pictures.Gets()
	rec := w.getWith(0, w.picturePath(w.token, "1"), http.Header{"If-None-Match": {etag}})
	if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Fatalf("status = %d, body %d bytes, want an empty 304", rec.Code, rec.Body.Len())
	}
	if w.pictures.Gets() != before {
		t.Error("a 304 read the object")
	}
}

// TestEveryPictureRefusalIsOneAnswer: a guest cannot tell a token that opens
// nothing, the own list of the owner, a wish of another list, a wish that does
// not exist, a malformed id and a wish without a picture apart.
func TestEveryPictureRefusalIsOneAnswer(t *testing.T) {
	w := newWorld(t, false)
	unknown, err := sharetoken.New()
	if err != nil {
		t.Fatal(err)
	}
	etag := w.get(w.picturePath(w.token, "1")).Header().Get("ETag")

	cases := []struct {
		name   string
		owner  int64
		token  string
		id     string
		header http.Header
	}{
		{"unknown token", 0, unknown, "1", nil},
		{"malformed token", 0, "abc", "1", nil},
		{"own list", ownerOfTheList, w.token, "1", nil},
		{"own list revalidated", ownerOfTheList, w.token, "1", http.Header{"If-None-Match": {etag}}},
		{"wish of another list", 0, w.token, "5", nil},
		{"no such wish", 0, w.token, "99", nil},
		{"wish without a picture", 0, w.token, "2", nil},
		{"id with letters", 0, w.token, "abc", nil},
		{"id zero", 0, w.token, "0", nil},
		{"negative id", 0, w.token, "-1", nil},
		{"id too large", 0, w.token, "99999999999999999999", nil},
		{"fractional id", 0, w.token, "1.5", nil},
	}
	var want *httptest.ResponseRecorder
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			rec := w.getWith(tt.owner, w.picturePath(tt.token, tt.id), tt.header)
			if rec.Code != http.StatusNotFound {
				t.Fatalf("status = %d, body %s, want 404", rec.Code, rec.Body)
			}
			if got := rec.Header()["Set-Cookie"]; len(got) != 0 {
				t.Errorf("a refusal set %v", got)
			}
			if want == nil {
				want = rec
				return
			}
			if rec.Body.String() != want.Body.String() {
				t.Errorf("body = %q, want %q", rec.Body, want.Body)
			}
			for _, h := range []string{"Content-Type", "Cache-Control", "Content-Length", "ETag"} {
				if rec.Header().Get(h) != want.Header().Get(h) {
					t.Errorf("%s = %q, want %q", h, rec.Header().Get(h), want.Header().Get(h))
				}
			}
		})
	}
	if want == nil || want.Body.Len() == 0 {
		t.Fatal("no refusal to compare")
	}
	if len(w.store.seen) != 0 {
		t.Errorf("the wishes were read: %v", w.store.seen)
	}
}

// TestThePictureRefusalIsTheAnswerOfTheList ties the two routes together: a
// guest who got the list refusal learns nothing more from the picture route.
func TestThePictureRefusalIsTheAnswerOfTheList(t *testing.T) {
	w := newWorld(t, false)
	unknown, err := sharetoken.New()
	if err != nil {
		t.Fatal(err)
	}
	list := w.get(w.path(unknown))
	pic := w.get(w.picturePath(unknown, "1"))
	if list.Code != pic.Code || list.Body.String() != pic.Body.String() {
		t.Errorf("picture refusal = %d %q, list refusal = %d %q", pic.Code, pic.Body, list.Code, list.Body)
	}
}

func TestAStoreFailureOnAPictureIsNotARefusal(t *testing.T) {
	w := newWorld(t, false)
	w.store.err = errors.New("connection refused to 10.0.0.5")
	rec := w.get(w.picturePath(w.token, "1"))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "10.0.0.5") ||
		len(rec.Header()["Set-Cookie"]) != 0 {
		t.Errorf("status %d body %q cookies %v, want a 500 without the cause and no cookie",
			rec.Code, rec.Body, rec.Header()["Set-Cookie"])
	}
}

func TestAMissingObjectIsARefusalAndAFailingStoreIsNot(t *testing.T) {
	w := newWorld(t, false)
	if err := w.pictures.Delete(t.Context(), bikeKey); err != nil {
		t.Fatal(err)
	}
	rec := w.get(w.picturePath(w.token, "1"))
	if rec.Code != http.StatusNotFound {
		t.Errorf("a missing object = %d, want 404", rec.Code)
	}
	w.pictures.GetErr = errors.New("gateway down at 10.0.0.6")
	rec = w.get(w.picturePath(w.token, "1"))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "10.0.0.6") {
		t.Errorf("a failing object store = %d %q, want a 500 without the cause", rec.Code, rec.Body)
	}
}

func TestOnlyReadingAPictureIsAllowed(t *testing.T) {
	w := newWorld(t, false)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		r := httptest.NewRequestWithContext(t.Context(), method, w.picturePath(w.token, "1"), strings.NewReader("{}"))
		rec := httptest.NewRecorder()
		w.mux.ServeHTTP(rec, r)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s = %d, want 405", method, rec.Code)
		}
	}
}

func TestWithoutAnObjectStoreThereIsNoPictureRoute(t *testing.T) {
	w := newWorld(t, false)
	a, err := New(Config{Store: w.store, Owner: signedInOwner})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a.Register(mux, func(h http.Handler) http.Handler { return h })
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, w.picturePath(w.token, "1"), nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}
