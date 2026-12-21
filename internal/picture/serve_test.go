// SPDX-License-Identifier: Apache-2.0

package picture_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/objectstore"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/picture/picturetest"
)

// answer runs Serve and writes the result the way a handler does.
func answer(t *testing.T, store picture.Getter, key, ifNoneMatch string) (*httptest.ResponseRecorder, error) {
	t.Helper()
	res, err := picture.Serve(context.Background(), store, key, ifNoneMatch, nil)
	if err != nil {
		return nil, err
	}
	rec := httptest.NewRecorder()
	if err := res.Write(rec); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	return rec, nil
}

func TestServe_ServesTheBytes(t *testing.T) {
	t.Parallel()
	png := picturetest.PNG(2, 2)
	store := &picturetest.Memory{}
	// The store claims HTML: the content type is found from the bytes again.
	if err := store.Put(context.Background(), "pictures/k1", "text/html", png); err != nil {
		t.Fatal(err)
	}
	rec, err := answer(t, store, "pictures/k1", "")
	if err != nil {
		t.Fatalf("Serve() error = %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	want := map[string]string{
		"Content-Type":           picture.TypePNG,
		"Cache-Control":          "private, no-cache",
		"X-Content-Type-Options": "nosniff",
		"Content-Disposition":    "inline",
	}
	for name, v := range want {
		if got := rec.Header().Get(name); got != v {
			t.Errorf("%s = %q, want %q", name, got, v)
		}
	}
	if rec.Header().Get("ETag") == "" {
		t.Error("no ETag")
	}
	for _, name := range []string{"Location", "Set-Cookie"} {
		if v := rec.Header().Get(name); v != "" {
			t.Errorf("%s = %q", name, v)
		}
	}
	if !bytes.Equal(rec.Body.Bytes(), png) {
		t.Fatal("body differs from the stored picture")
	}
}

func TestServe_TheTagFollowsTheKey(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	for _, key := range []string{"pictures/a", "pictures/b"} {
		if err := store.Put(context.Background(), key, "image/png", picturetest.PNG(1, 1)); err != nil {
			t.Fatal(err)
		}
	}
	a, _ := answer(t, store, "pictures/a", "")
	a2, _ := answer(t, store, "pictures/a", "")
	b, _ := answer(t, store, "pictures/b", "")
	if a.Header().Get("ETag") != a2.Header().Get("ETag") {
		t.Error("the tag of one key changed")
	}
	if a.Header().Get("ETag") == b.Header().Get("ETag") {
		t.Error("two keys share a tag")
	}
}

func TestServe_ConditionalRequest(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	if err := store.Put(context.Background(), "pictures/k1", "image/png", picturetest.PNG(1, 1)); err != nil {
		t.Fatal(err)
	}
	first, err := answer(t, store, "pictures/k1", "")
	if err != nil {
		t.Fatal(err)
	}
	etag := first.Header().Get("ETag")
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
			rec, err := answer(t, store, "pictures/k1", tt.header)
			if err != nil {
				t.Fatalf("Serve() error = %v", err)
			}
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
				if rec.Header().Get("Cache-Control") != "private, no-cache" {
					t.Errorf("304 Cache-Control = %q", rec.Header().Get("Cache-Control"))
				}
			}
		})
	}
	// A 304 never reads the store: the four 304 cases add no read.
	if got := store.Gets() - readsBefore; got != 2 {
		t.Errorf("reads during the table = %d, want 2 (the two full answers)", got)
	}
}

func TestServe_Refusals(t *testing.T) {
	t.Parallel()
	store := &picturetest.Memory{}
	if err := store.Put(context.Background(), "pictures/html", "image/png", []byte("<script>alert(1)</script>")); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		store   picture.Getter
		key     string
		inm     string
		wantErr error
		anyErr  bool
	}{
		{name: "no picture on the wish", store: store, key: "", wantErr: picture.ErrNotFound},
		{name: "no picture, conditional", store: store, key: "", inm: "*", wantErr: picture.ErrNotFound},
		{name: "object is gone from the store", store: store, key: "pictures/gone", wantErr: picture.ErrNotFound},
		{name: "stored bytes are no image", store: store, key: "pictures/html", anyErr: true},
		{name: "store fails", store: &picturetest.Memory{GetErr: errors.New("gateway down")}, key: "pictures/k1", anyErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := picture.Serve(context.Background(), tt.store, tt.key, tt.inm, nil)
			if err == nil {
				t.Fatal("Serve() error = nil")
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("Serve() error = %v, want %v", err, tt.wantErr)
			}
			if tt.anyErr && errors.Is(err, picture.ErrNotFound) {
				t.Fatalf("Serve() error = %v, want a failure that is no 404", err)
			}
		})
	}
}

func TestServe_ReadsThroughTheRealClientType(t *testing.T) {
	t.Parallel()
	// *objectstore.Client has to satisfy the store interface.
	var _ picture.Store = (*objectstore.Client)(nil)
	var _ picture.Store = (*picturetest.Memory)(nil)
}
