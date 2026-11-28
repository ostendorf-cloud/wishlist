// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package picture_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ostendorf-cloud/govue/api"

	"github.com/ostendorf-cloud/wishlist/internal/objectstore"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/picture/picturetest"
)

const pattern = "GET /pictures/{name}"

// serve mounts the handler the way the wiring does, with a lookup that maps
// the path to a key.
func serve(t *testing.T, store *picturetest.Memory, keys map[string]string, lookupErr error) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	lookup := func(r *http.Request) (string, error) {
		if lookupErr != nil {
			return "", lookupErr
		}
		return keys[r.PathValue("name")], nil
	}
	picture.Register(mux, func(h http.Handler) http.Handler { return h }, pattern, store, lookup, nil)
	return mux
}

func get(h http.Handler, method, path string, header ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(context.Background(), method, path, nil)
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHandler_ServesTheBytesFromThisOrigin(t *testing.T) {
	t.Parallel()
	png := picturetest.PNG(2, 2)
	store := &picturetest.Memory{}
	// The store claims HTML: the content type is found from the bytes again.
	if err := store.Put(context.Background(), "pictures/k1", "text/html", png); err != nil {
		t.Fatal(err)
	}
	h := serve(t, store, map[string]string{"one": "pictures/k1"}, nil)

	for _, method := range []string{http.MethodGet, http.MethodHead} {
		rec := get(h, method, "/pictures/one")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d", method, rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != picture.TypePNG {
			t.Errorf("%s content type = %q", method, got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "private, no-cache" {
			t.Errorf("%s cache control = %q", method, got)
		}
		if rec.Header().Get("ETag") == "" {
			t.Errorf("%s: no ETag", method)
		}
		for _, name := range []string{"Location", "Content-Disposition", "Set-Cookie"} {
			if v := rec.Header().Get(name); v != "" {
				t.Errorf("%s: %s = %q", method, name, v)
			}
		}
	}
	if rec := get(h, http.MethodGet, "/pictures/one"); !bytes.Equal(rec.Body.Bytes(), png) {
		t.Fatal("body differs from the stored picture")
	}
}

func TestHandler_ConditionalRequest(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	if err := store.Put(context.Background(), "pictures/k1", "image/png", picturetest.PNG(1, 1)); err != nil {
		t.Fatal(err)
	}
	h := serve(t, store, map[string]string{"one": "pictures/k1"}, nil)
	etag := get(h, http.MethodGet, "/pictures/one").Header().Get("ETag")
	readsBefore := store.Gets()

	tests := []struct {
		name   string
		header string
		want   int
	}{
		{name: "same tag", header: etag, want: http.StatusNotModified},
		{name: "weak form of the tag", header: "W/" + etag, want: http.StatusNotModified},
		{name: "tag in a list", header: `"other", ` + etag, want: http.StatusNotModified},
		{name: "star", header: "*", want: http.StatusNotModified},
		{name: "other tag", header: `"other"`, want: http.StatusOK},
		{name: "empty", header: "", want: http.StatusOK},
	}
	// The subtests run one after another: they count the reads of the store.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(h, http.MethodGet, "/pictures/one", "If-None-Match", tt.header)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
			if tt.want == http.StatusNotModified {
				if rec.Body.Len() != 0 {
					t.Error("304 carries a body")
				}
				if rec.Header().Get("ETag") != etag {
					t.Errorf("304 ETag = %q", rec.Header().Get("ETag"))
				}
			}
		})
	}
	// A 304 never reads the store: the four 304 cases add no read.
	if got := store.Gets() - readsBefore; got != 2 {
		t.Errorf("reads during the table = %d, want 2 (the two full answers)", got)
	}
}

func TestHandler_Refusals(t *testing.T) {
	t.Parallel()
	notAnImage := "pictures/html"
	store := &picturetest.Memory{}
	if err := store.Put(context.Background(), notAnImage, "image/png", []byte("<script>alert(1)</script>")); err != nil {
		t.Fatal(err)
	}
	keys := map[string]string{"nopicture": "", "gone": "pictures/gone", "html": notAnImage}
	tests := []struct {
		name      string
		path      string
		lookupErr error
		want      int
		wantBody  string
	}{
		{name: "no picture on the wish", path: "/pictures/nopicture", want: http.StatusNotFound},
		{name: "object is gone from the store", path: "/pictures/gone", want: http.StatusNotFound},
		{name: "lookup refuses as unauthenticated", path: "/pictures/gone", lookupErr: api.Unauthenticated("log in first"), want: http.StatusUnauthorized},
		{name: "lookup refuses as not found", path: "/pictures/gone", lookupErr: api.NotFound("not found"), want: http.StatusNotFound},
		{name: "lookup fails", path: "/pictures/gone", lookupErr: errors.New("database down"), want: http.StatusInternalServerError},
		{name: "stored bytes are no image", path: "/pictures/html", want: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := get(serve(t, store, keys, tt.lookupErr), http.MethodGet, tt.path)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
			if rec.Header().Get("ETag") != "" {
				t.Error("a refusal carries an ETag")
			}
			if bytes.Contains(rec.Body.Bytes(), []byte("alert(1)")) || bytes.Contains(rec.Body.Bytes(), []byte("database down")) {
				t.Errorf("body leaks: %s", rec.Body)
			}
		})
	}
}

// TestHandler_NotFoundIsOneAnswer: a wish without a picture and a picture that
// is gone from the store cannot be told apart.
func TestHandler_NotFoundIsOneAnswer(t *testing.T) {
	t.Parallel()
	keys := map[string]string{"nopicture": "", "gone": "pictures/gone"}
	h := serve(t, &picturetest.Memory{}, keys, nil)
	a := get(h, http.MethodGet, "/pictures/nopicture")
	b := get(h, http.MethodGet, "/pictures/gone")
	if a.Code != http.StatusNotFound || b.Code != http.StatusNotFound {
		t.Fatalf("status = %d and %d", a.Code, b.Code)
	}
	if a.Body.String() != b.Body.String() {
		t.Fatalf("bodies differ: %q and %q", a.Body, b.Body)
	}
}

// TestHandler_NothingAnswersBeforeTheLookup proves the lookup is the access
// check: a request it refuses reads nothing from the store, even for a key the
// store holds.
func TestHandler_NothingAnswersBeforeTheLookup(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	if err := store.Put(context.Background(), "pictures/k1", "image/png", picturetest.PNG(1, 1)); err != nil {
		t.Fatal(err)
	}
	h := serve(t, store, map[string]string{"one": "pictures/k1"}, api.Unauthenticated("log in first"))
	rec := get(h, http.MethodGet, "/pictures/one", "If-None-Match", "*")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 even with a conditional header", rec.Code)
	}
	if store.Gets() != 0 {
		t.Fatalf("store read %d times", store.Gets())
	}
}

func TestHandler_OnlyGetAndHead(t *testing.T) {
	t.Parallel()
	h := serve(t, &picturetest.Memory{}, nil, nil)
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		if rec := get(h, method, "/pictures/one"); rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s status = %d, want 405", method, rec.Code)
		}
	}
}

func TestHandler_StoreFailureIs500WithoutDetail(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{GetErr: errors.New("gateway says secret detail")}
	h := serve(t, store, map[string]string{"one": "pictures/k1"}, nil)
	rec := get(h, http.MethodGet, "/pictures/one")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("secret detail")) {
		t.Fatalf("body leaks the cause: %s", rec.Body)
	}
}

func TestHandler_ReadsThroughTheRealClientType(t *testing.T) {
	t.Parallel()
	// *objectstore.Client has to satisfy the consumer side interface.
	var _ picture.Reader = (*objectstore.Client)(nil)
}
