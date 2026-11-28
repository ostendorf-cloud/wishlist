// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package guest

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/sharetoken"
	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// PicturePattern is the ServeMux pattern of the route that answers the picture
// of a wish on a shared list. Like the owner's route it is mounted through
// internal/picture, which writes the bytes.
const PicturePattern = "GET " + Prefix + "/lists/{token}/wishes/{id}/picture"

// pictureKey is the access check of PicturePattern: which object the wish of
// the path holds, when the token opens the list the wish is on.
//
// It follows the rules of readList and reads less. Every refusal is the one
// value (a token that opens nothing, the own list of the owner, a wish that is
// not on the list, a malformed id), and the check reads no guest key, makes no
// key and sets no cookie, so a view of a picture leaves nothing behind that
// the owner could read. The key is empty for a wish without a picture, which
// internal/picture answers with the same 404.
func (a *API) pictureKey(r *http.Request) (string, error) {
	token := r.PathValue("token")
	if !sharetoken.Valid(token) {
		return "", refusal
	}
	list, err := a.store.ListByToken(r.Context(), token)
	if errors.Is(err, store.ErrNotFound) {
		return "", refusal
	}
	if err != nil {
		return "", err
	}
	if id, ok := a.owner(r); ok && id == list.OwnerID {
		return "", refusal
	}
	wishID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || wishID < 1 {
		return "", refusal
	}
	wish, err := a.store.WishOnList(r.Context(), list.ID, wishID)
	if errors.Is(err, store.ErrNotFound) {
		return "", refusal
	}
	if err != nil {
		return "", err
	}
	return wish.ImageKey, nil
}

// registerPicture mounts the picture route. Without an object store the route
// does not exist and a guest sees no picture at all.
func (a *API) registerPicture(mux *http.ServeMux, wrap func(http.Handler) http.Handler) {
	if a.pictures == nil {
		return
	}
	picture.Register(mux, wrap, PicturePattern, a.pictures, a.pictureKey, a.logger)
}
