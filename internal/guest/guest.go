// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package guest is the HTTP API of a guest: whoever holds the share link of a
// list. It reads the list and its wishes, takes and releases a wish, pledges to
// and withdraws from a group gift, writes and deletes a comment, and recognises the guest again on a later visit.
//
// Three rules shape it, all of them kept honest by tests in this package.
//
//   - The token in the path is the only way in. A session is read for one
//     purpose: the owner of a list is refused on its own link, so the owner
//     testing the link cannot see what was taken (blindness). Everybody else,
//     signed in or not, is a guest like any other.
//   - An unknown, a revoked, an archived, a malformed and an own list token are
//     one answer, byte for byte (refusal), and a refusal sets no cookie.
//   - A guest is a random key in a cookie of their own (identity.go). The
//     store sees a hash of it, never the cookie value.
//
// The package sits outside internal/webapp on purpose: the handler layer of the
// owner API may not reach the guest side of the store (AGENTS.md).
package guest

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/ostendorf-cloud/govue/api"

	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/sharetoken"
	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// Prefix is where the guest API lives.
const Prefix = "/api/v1/guest"

// refusal is the one answer for every token that opens nothing. It is a single
// value, so the bytes cannot differ.
var refusal = api.NotFound("not found")

// Store is the guest's side of the store, as far as this API uses it.
// *store.GuestStore satisfies it.
type Store interface {
	ListByToken(ctx context.Context, token string) (store.GuestList, error)
	WishOnList(ctx context.Context, listID, wishID int64) (store.Wish, error)
	GuestWishes(ctx context.Context, listID int64, guestKey string) ([]store.GuestWish, error)
	Reserve(ctx context.Context, listID, wishID int64, guestKey, guestName, state string, quantity int, amountCents *int64) error
	Release(ctx context.Context, listID, wishID int64, guestKey string) error
	Pledge(ctx context.Context, listID, wishID int64, guestKey, guestName string, amountCents int64) error
	Withdraw(ctx context.Context, listID, wishID int64, guestKey string) error
	GuestComments(ctx context.Context, listID int64, guestKey string) (map[int64][]store.Comment, error)
	AddGuestComment(ctx context.Context, listID, wishID int64, guestKey, author, body, visibility string) error
	CountGuestComments(ctx context.Context, listID int64, guestKey string, window time.Duration) (int, error)
	DeleteComment(ctx context.Context, listID, commentID int64, guestKey string) error
}

var _ Store = (*store.GuestStore)(nil)

// Config is what the API needs from the wiring.
type Config struct {
	Store Store
	// AllowPlainHTTP drops the Secure attribute and the __Host- prefix of the
	// cookie, for local development over http.
	AllowPlainHTTP bool
	// Owner says who is signed in on a request, the same resolver the owner API
	// uses. It is used for one thing: refusing the owner of a list on its own
	// link. Nil means nobody is ever an owner here.
	Owner func(r *http.Request) (ownerID int64, ok bool)
	// Pictures reads the stored pictures. Nil mounts no picture route.
	Pictures picture.Reader
	Logger   *slog.Logger
}

// API is the guest API.
type API struct {
	store    Store
	plain    bool
	owner    func(r *http.Request) (int64, bool)
	pictures picture.Reader
	logger   *slog.Logger
}

// New builds the API.
func New(cfg Config) (*API, error) {
	if cfg.Store == nil {
		return nil, errors.New("guest api: store is required")
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	owner := cfg.Owner
	if owner == nil {
		owner = func(*http.Request) (int64, bool) { return 0, false }
	}
	return &API{store: cfg.Store, plain: cfg.AllowPlainHTTP, owner: owner, pictures: cfg.Pictures, logger: logger}, nil
}

// The ServeMux patterns of the routes. Every one carries the share token, and
// the writes name the guest's own entry: there is no route that reads or
// changes somebody else's.
const (
	PatternList      = "GET " + Prefix + "/lists/{token}"
	PatternReserve   = "PUT " + Prefix + "/lists/{token}/wishes/{id}/reservation"
	PatternRelease   = "DELETE " + Prefix + "/lists/{token}/wishes/{id}/reservation"
	PatternPledge    = "PUT " + Prefix + "/lists/{token}/wishes/{id}/pledge"
	PatternWithdraw  = "DELETE " + Prefix + "/lists/{token}/wishes/{id}/pledge"
	PatternComment   = "POST " + Prefix + "/lists/{token}/wishes/{id}/comments"
	PatternUncomment = "DELETE " + Prefix + "/lists/{token}/comments/{id}"
)

// Register mounts the routes on mux. wrap is the route chain the wiring owns:
// the rate limit, the origin check and the session middleware. Only the owner
// check of enter looks at the session.
func (a *API) Register(mux *http.ServeMux, wrap func(http.Handler) http.Handler) {
	mux.Handle(PatternList, wrap(api.Handle(a.readList)))
	mux.Handle(PatternReserve, wrap(api.Handle(a.reserve)))
	mux.Handle(PatternRelease, wrap(api.Handle(a.release)))
	mux.Handle(PatternPledge, wrap(api.Handle(a.pledge)))
	mux.Handle(PatternWithdraw, wrap(api.Handle(a.withdraw)))
	mux.Handle(PatternComment, wrap(api.Handle(a.comment)))
	mux.Handle(PatternUncomment, wrap(api.Handle(a.uncomment)))
	a.registerPicture(mux, wrap)
}

// enter opens the list a request names, or refuses. Every route starts here,
// so the refusals are the same everywhere: a token of the wrong shape cannot
// exist and never costs a query, and the owner testing their own link gets the
// answer of an unknown token, before any key is made, so no cookie is set and
// no wish is read or written. A body is read after this, so a bad body cannot
// tell a real token from an unknown one.
func (a *API) enter(r *http.Request) (store.GuestList, error) {
	token := r.PathValue("token")
	if !sharetoken.Valid(token) {
		return store.GuestList{}, refusal
	}
	list, err := a.store.ListByToken(r.Context(), token)
	if errors.Is(err, store.ErrNotFound) {
		return store.GuestList{}, refusal
	}
	if err != nil {
		return store.GuestList{}, err
	}
	// The owner testing their own link is the likeliest way the blindness would
	// be lost.
	if id, ok := a.owner(r); ok && id == list.OwnerID {
		return store.GuestList{}, refusal
	}
	return list, nil
}

// readList answers a guest's visit to a shared list.
func (a *API) readList(w http.ResponseWriter, r *http.Request) error {
	list, err := a.enter(r)
	if err != nil {
		return err
	}

	key, returning := a.recognise(r)
	hash := keyHash(key)
	wishes, err := a.store.GuestWishes(r.Context(), list.ID, hash)
	if err != nil {
		return err
	}
	comments, err := a.store.GuestComments(r.Context(), list.ID, hash)
	if err != nil {
		return err
	}
	// Set on a success only, so a refusal never tells a guest anything and a
	// scanner of tokens gets no cookie for its trouble. Every visit renews it.
	a.remember(w, key)
	return api.Write(w, http.StatusOK, listResponse(list, wishes, comments, returning))
}
