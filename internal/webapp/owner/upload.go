// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/objectstore"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
)

// PicturePattern is the ServeMux pattern of the route that answers a wish's
// picture. It is not in Routes(): its answer is the raw bytes, which the
// response walk cannot describe, so internal/picture writes it and takes the
// access decision from PictureKey.
const PicturePattern = "GET " + Prefix + "/wishes/{id}/picture"

// cleanupTimeout bounds the removal of an object after the request is done
// with it. The request context may already be gone then.
const cleanupTimeout = 10 * time.Second

// Pictures is the write side of the object store, as far as the owner API uses
// it. *objectstore.Client satisfies it. Nothing is read through it: the bytes
// go out through internal/picture.
type Pictures interface {
	Put(ctx context.Context, key, contentType string, body []byte) error
	Delete(ctx context.Context, key string) error
}

// WithPictures turns on the upload of a wish's picture. Without it the two
// picture routes refuse like a wish that does not exist.
func WithPictures(p Pictures) Option {
	return func(a *API) { a.pictures = p }
}

// putPicture stores the body as the wish's picture. The body is the file
// itself: the type is found from its bytes and the content type and name the
// client sends are never read.
//
// The order keeps a failure from losing the picture the wish has: the new
// object is written first, the row is switched second, and the old object is
// removed last. A failure before the switch removes the new object again.
func (a *API) putPicture(r *http.Request, owner int64) (dto.Wish, error) {
	id, err := pathID(r)
	if err != nil {
		return dto.Wish{}, err
	}
	if a.pictures == nil {
		return dto.Wish{}, refusal
	}
	if r.ContentLength > picture.MaxBytes {
		return dto.Wish{}, fieldProblem("picture is too large", map[string]string{"picture": codeTooLong})
	}
	// The bytes are checked before the store is asked, so the answer to a bad
	// upload does not depend on whether the wish exists.
	img, err := picture.Inspect(r.Body)
	if err != nil {
		return dto.Wish{}, pictureProblem(err)
	}
	if _, err := a.store.Wish(r.Context(), owner, id); err != nil {
		return dto.Wish{}, fail(err)
	}
	key, err := picture.NewKey()
	if err != nil {
		return dto.Wish{}, err
	}
	if err := a.pictures.Put(r.Context(), key, img.Type, img.Data); err != nil {
		return dto.Wish{}, err
	}
	previous, err := a.store.SetWishPicture(r.Context(), owner, id, key)
	if err != nil {
		a.dropObject(r.Context(), key, "the upload was not saved")
		return dto.Wish{}, fail(err)
	}
	a.dropObject(r.Context(), previous, "the picture was replaced")
	wish, err := a.store.Wish(r.Context(), owner, id)
	if err != nil {
		return dto.Wish{}, fail(err)
	}
	return wishDTO(wish), nil
}

// deletePicture removes the wish's picture. A wish without one is answered
// like a wish with one: the call is idempotent.
func (a *API) deletePicture(r *http.Request, owner int64) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if a.pictures == nil {
		return refusal
	}
	previous, err := a.store.SetWishPicture(r.Context(), owner, id, "")
	if err != nil {
		return fail(err)
	}
	a.dropObject(r.Context(), previous, "the picture was removed")
	return nil
}

// PictureKey is the access check of GET /wishes/{id}/picture: who the owner
// is, and which object the wish of the path holds. A wish of somebody else and
// a wish that does not exist are the same refusal, and so is a malformed id.
// The key is empty for a wish without a picture.
func (a *API) PictureKey(r *http.Request) (string, error) {
	owner, err := a.authorize(r)
	if err != nil {
		return "", err
	}
	id, err := pathID(r)
	if err != nil {
		return "", err
	}
	wish, err := a.store.Wish(r.Context(), owner, id)
	if err != nil {
		return "", fail(err)
	}
	return wish.ImageKey, nil
}

// pictureProblem maps what picture.Inspect found to the stable field codes.
func pictureProblem(err error) error {
	code := codeInvalid
	message := "picture is not a supported image"
	switch {
	case errors.Is(err, picture.ErrEmpty):
		code, message = codeRequired, "picture is required"
	case errors.Is(err, picture.ErrTooLarge):
		code, message = codeTooLong, "picture is too large"
	}
	return fieldProblem(message, map[string]string{"picture": code})
}

// dropObject removes an object the wish no longer points at. The request is
// answered whether it works or not: an object that stays is a leak of space
// and the log says so, but the owner's action has succeeded. An empty key is
// no object, and an object that is gone already is fine.
func (a *API) dropObject(ctx context.Context, key, why string) {
	if key == "" || a.pictures == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()
	if err := a.pictures.Delete(ctx, key); err != nil && !errors.Is(err, objectstore.ErrNotFound) {
		a.logger.WarnContext(ctx, "picture object not removed", "reason", why, "error", err)
	}
}

// dropObjects does so for every key a deleted list held.
func (a *API) dropObjects(ctx context.Context, keys []string, why string) {
	if a.pictures == nil && len(keys) > 0 {
		a.logger.WarnContext(ctx, "picture objects left behind, no object store is configured", "pictures", len(keys))
		return
	}
	for _, key := range keys {
		a.dropObject(ctx, key, why)
	}
}
