// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package webapp

import (
	"bytes"
	"net/http"
	"strconv"
	"testing"
	"testing/fstest"

	"github.com/ostendorf-cloud/wishlist/internal/picture/picturetest"
	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// pictureHandler builds the handler for owner 1 with one wish, with or without
// an object store.
func pictureHandler(t *testing.T, pictures Pictures) (h http.Handler, wishID int64) {
	t.Helper()
	fake := ownertest.New()
	list, err := fake.CreateList(t.Context(), 1, store.ListInput{Title: "Birthday"})
	if err != nil {
		t.Fatal(err)
	}
	wish, err := fake.CreateWish(t.Context(), 1, list.ID, store.WishInput{Title: "Book"})
	if err != nil {
		t.Fatal(err)
	}
	h, err = Handler(Config{
		Store:    fake,
		Owner:    func(*http.Request) (int64, bool) { return 1, true },
		Pictures: pictures,
		Dist:     fstest.MapFS{"index.html": {Data: []byte("<html>spa</html>")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h, wish.ID
}

func TestAnObjectStoreMountsTheUploadAndTheReadRoute(t *testing.T) {
	t.Parallel()
	h, id := pictureHandler(t, &picturetest.Memory{})
	path := owner.Prefix + "/wishes/" + strconv.FormatInt(id, 10) + "/picture"
	data := picturetest.PNG(2, 2)

	if rec := serve(t, h, http.MethodGet, path, "", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("GET before the upload = %d, want 404", rec.Code)
	}
	if rec := serve(t, h, http.MethodPut, path, string(data), nil); rec.Code != http.StatusOK {
		t.Fatalf("PUT = %d %s", rec.Code, rec.Body)
	}
	rec := serve(t, h, http.MethodGet, path, "", nil)
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), data) {
		t.Fatalf("GET = %d, bytes equal %v", rec.Code, bytes.Equal(rec.Body.Bytes(), data))
	}
	// The route sits inside the chain: the policy headers are on it, and the
	// browser may not sniff the bytes into anything else.
	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Errorf("Content-Type = %q, want image/png", got)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
}

func TestWithoutAnObjectStoreThePictureRoutesAreAnUnknownEndpoint(t *testing.T) {
	t.Parallel()
	h, id := pictureHandler(t, nil)
	path := owner.Prefix + "/wishes/" + strconv.FormatInt(id, 10) + "/picture"
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		if rec := serve(t, h, method, path, string(picturetest.PNG(1, 1)), nil); rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s = %d %s, want a refusal", method, rec.Code, rec.Body)
		}
	}
}

func TestAnUploadNeedsTheSessionsToken(t *testing.T) {
	t.Parallel()
	fake := ownertest.New()
	list, err := fake.CreateList(t.Context(), 1, store.ListInput{Title: "Birthday"})
	if err != nil {
		t.Fatal(err)
	}
	wish, err := fake.CreateWish(t.Context(), 1, list.ID, store.WishInput{Title: "Book"})
	if err != nil {
		t.Fatal(err)
	}
	memory := &picturetest.Memory{}
	h, err := Handler(Config{
		Store:        fake,
		Owner:        func(*http.Request) (int64, bool) { return 1, true },
		Pictures:     memory,
		Dist:         fstest.MapFS{"index.html": {Data: []byte("<html>spa</html>")}},
		CSRFExpected: func(*http.Request) (string, bool) { return sessionToken, true },
	})
	if err != nil {
		t.Fatal(err)
	}
	path := owner.Prefix + "/wishes/" + strconv.FormatInt(wish.ID, 10) + "/picture"
	body := string(picturetest.PNG(2, 2))

	if rec := serve(t, h, http.MethodPut, path, body, nil); rec.Code != http.StatusForbidden {
		t.Errorf("PUT without the token = %d, want 403", rec.Code)
	}
	if rec := serve(t, h, http.MethodDelete, path, "", nil); rec.Code != http.StatusForbidden {
		t.Errorf("DELETE without the token = %d, want 403", rec.Code)
	}
	if keys := memory.Keys(); len(keys) != 0 {
		t.Errorf("objects = %v, want none", keys)
	}
	if rec := serve(t, h, http.MethodPut, path, body, map[string]string{"X-CSRF-Token": sessionToken}); rec.Code != http.StatusOK {
		t.Errorf("PUT with the token = %d %s, want 200", rec.Code, rec.Body)
	}
}
