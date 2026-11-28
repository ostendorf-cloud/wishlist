// Copyright 2026 Simon Ostendorf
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

	"github.com/ostendorf-cloud/govue/api"

	"github.com/ostendorf-cloud/wishlist/internal/objectstore"
)

// Reader is the read side of the object store, as far as serving uses it.
// *objectstore.Client satisfies it.
type Reader interface {
	Get(ctx context.Context, key string) (objectstore.Object, error)
}

// Lookup says which object a request may read. It is the access check: the
// owner API supplies one that resolves the signed in owner and the wish of the
// path. It returns an *api.Error to refuse, and an empty key for a wish without
// a picture.
type Lookup func(r *http.Request) (key string, err error)

// missing is the one answer for a wish without a picture, a refused request
// and an object that is gone.
var missing = api.NotFound("not found")

// Register mounts the picture handler on mux behind wrap, the route chain of
// the wiring (rate limit, CSRF, session). pattern is a ServeMux pattern.
func Register(mux *http.ServeMux, wrap func(http.Handler) http.Handler, pattern string, objects Reader, lookup Lookup, logger *slog.Logger) {
	mux.Handle(pattern, wrap(Handler(objects, lookup, logger)))
}

// Handler serves one picture from this origin: the bytes themselves, never a
// redirect to the store, which has no public address.
//
// The key of a picture is random and made new on every upload, so the bytes
// under a key never change and the entity tag follows from the key alone. A
// repeated request is answered with 304 before the store is read, and the
// lookup still runs first, so a deleted wish stops answering at once. The
// content type is found from the bytes again, never taken from the store, and
// only the four accepted image types are sent.
func Handler(objects Reader, lookup Lookup, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return api.Handle(func(w http.ResponseWriter, r *http.Request) error {
		key, err := lookup(r)
		if err != nil {
			return err
		}
		if key == "" {
			return missing
		}
		etag := entityTag(key)
		h := w.Header()
		validators := func() {
			// private: the picture of a signed in owner must not sit in a
			// shared cache. no-cache: the browser asks again, which runs the
			// lookup.
			h.Set("Cache-Control", "private, no-cache")
			h.Set("ETag", etag)
		}
		if matches(r.Header.Get("If-None-Match"), etag) {
			validators()
			w.WriteHeader(http.StatusNotModified)
			return nil
		}
		obj, err := objects.Get(r.Context(), key)
		if errors.Is(err, objectstore.ErrNotFound) {
			logger.WarnContext(r.Context(), "picture object is missing")
			return missing
		}
		if err != nil {
			return err
		}
		typ := http.DetectContentType(obj.Body)
		switch typ {
		case TypeJPEG, TypePNG, TypeGIF, TypeWebP:
		default:
			return errors.New("stored picture is no accepted image type")
		}
		validators()
		h.Set("Content-Type", typ)
		h.Set("Content-Length", strconv.Itoa(len(obj.Body)))
		// net/http drops the body of a HEAD answer.
		_, err = w.Write(obj.Body)
		return err
	})
}

// entityTag is derived from the key, so the strong tag reveals nothing about
// the bytes.
func entityTag(key string) string {
	sum := sha256.Sum256([]byte(key))
	return `"` + hex.EncodeToString(sum[:16]) + `"`
}

// matches reports whether an If-None-Match header names etag. The weak
// comparison of RFC 9110 applies: a W/ prefix is ignored.
func matches(header, etag string) bool {
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimPrefix(strings.TrimSpace(candidate), "W/")
		if candidate == "*" || candidate == etag {
			return true
		}
	}
	return false
}
