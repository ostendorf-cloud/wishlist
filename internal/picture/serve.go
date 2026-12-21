// SPDX-License-Identifier: Apache-2.0

package picture

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/ostendorf-cloud/wishlist/internal/objectstore"
)

// Store is the object store as far as pictures use it. *objectstore.Client satisfies it, and
// picturetest.Memory is the fake of the tests.
type Store interface {
	Put(ctx context.Context, key, contentType string, body []byte) error
	Get(ctx context.Context, key string) (objectstore.Object, error)
	Delete(ctx context.Context, key string) error
}

// Getter is the read side of Store.
type Getter interface {
	Get(ctx context.Context, key string) (objectstore.Object, error)
}

// ErrNotFound is the one refusal of Serve: a wish without a picture and an object that is gone from
// the store cannot be told apart, and the caller answers both with the same 404.
var ErrNotFound = errors.New("picture not found")

// Response is a picture answer that Serve decided on.
type Response struct {
	// NotModified is set for the 304 answer, which has no body.
	NotModified bool
	// ETag is derived from the key, so the strong tag reveals nothing about the bytes.
	ETag string
	// Type is one of the accepted image types. Empty for a 304.
	Type string
	Body []byte
}

// Serve decides the answer for the picture under key, which the caller got from its access lookup.
// An empty key is a wish without a picture. The lookup runs first, so a deleted wish stops
// answering at once, and only then can If-None-Match end in a 304 without a read of the store.
//
// The key of a picture is random and made new on every upload, so the bytes under a key never
// change and the entity tag follows from the key alone. The content type is found from the bytes
// again, never taken from the store, and only the four accepted image types are sent.
func Serve(ctx context.Context, store Getter, key, ifNoneMatch string, logger *slog.Logger) (Response, error) {
	if key == "" {
		return Response{}, ErrNotFound
	}
	etag := entityTag(key)
	if matches(ifNoneMatch, etag) {
		return Response{NotModified: true, ETag: etag}, nil
	}
	obj, err := store.Get(ctx, key)
	if errors.Is(err, objectstore.ErrNotFound) {
		if logger != nil {
			logger.WarnContext(ctx, "picture object is missing")
		}
		return Response{}, ErrNotFound
	}
	if err != nil {
		return Response{}, err
	}
	typ := http.DetectContentType(obj.Body)
	switch typ {
	case TypeJPEG, TypePNG, TypeGIF, TypeWebP:
	default:
		return Response{}, errors.New("stored picture is no accepted image type")
	}
	return Response{ETag: etag, Type: typ, Body: obj.Body}, nil
}

// Write sends the answer. The headers are the same for every picture: nothing in them depends on
// who asks or on anything but the key and the bytes.
func (r Response) Write(w http.ResponseWriter) error {
	h := w.Header()
	// private: the picture of a signed in owner must not sit in a shared cache. no-cache: the
	// browser asks again, which runs the lookup.
	h.Set("Cache-Control", "private, no-cache")
	h.Set("ETag", r.ETag)
	h.Set("X-Content-Type-Options", "nosniff")
	if r.NotModified {
		w.WriteHeader(http.StatusNotModified)
		return nil
	}
	h.Set("Content-Type", r.Type)
	h.Set("Content-Disposition", "inline")
	h.Set("Content-Length", strconv.Itoa(len(r.Body)))
	w.WriteHeader(http.StatusOK)
	_, err := w.Write(r.Body)
	return err
}

// entityTag is derived from the key.
func entityTag(key string) string {
	sum := sha256.Sum256([]byte(key))
	return `"` + hex.EncodeToString(sum[:16]) + `"`
}

// matches reports whether an If-None-Match header names etag. The weak comparison of RFC 9110
// applies: a W/ prefix is ignored.
func matches(header, etag string) bool {
	for candidate := range strings.SplitSeq(header, ",") {
		candidate = strings.TrimPrefix(strings.TrimSpace(candidate), "W/")
		if candidate == "*" || candidate == etag {
			return true
		}
	}
	return false
}
