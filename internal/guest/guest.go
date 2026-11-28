// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package guest is the HTTP API of a guest: whoever holds the share link of a
// list. It reads the list and its wishes and recognises the guest again on a
// later visit.
//
// Three rules shape it, all of them kept honest by tests in this package.
//
//   - The token in the path is the only way in. Nothing here reads a session,
//     so an owner who is signed in is a guest like any other.
//   - An unknown, a revoked, an archived and a malformed token are one answer,
//     byte for byte (refusal), and a refusal sets no cookie.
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

	"github.com/ostendorf-cloud/govue/api"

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
	GuestWishes(ctx context.Context, listID int64, guestKey string) ([]store.GuestWish, error)
}

var _ Store = (*store.GuestStore)(nil)

// Config is what the API needs from the wiring.
type Config struct {
	Store Store
	// AllowPlainHTTP drops the Secure attribute and the __Host- prefix of the
	// cookie, for local development over http.
	AllowPlainHTTP bool
	Logger         *slog.Logger
}

// API is the guest API.
type API struct {
	store  Store
	plain  bool
	logger *slog.Logger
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
	return &API{store: cfg.Store, plain: cfg.AllowPlainHTTP, logger: logger}, nil
}

// Pattern is the ServeMux pattern of the one route.
const Pattern = "GET " + Prefix + "/lists/{token}"

// Register mounts the routes on mux. wrap is the route chain the wiring owns:
// the rate limit and the origin check, and no session.
func (a *API) Register(mux *http.ServeMux, wrap func(http.Handler) http.Handler) {
	mux.Handle(Pattern, wrap(api.Handle(a.readList)))
}

// readList answers a guest's visit to a shared list.
func (a *API) readList(w http.ResponseWriter, r *http.Request) error {
	token := r.PathValue("token")
	// A token of the wrong shape cannot exist, so it never costs a query.
	if !sharetoken.Valid(token) {
		return refusal
	}
	list, err := a.store.ListByToken(r.Context(), token)
	if errors.Is(err, store.ErrNotFound) {
		return refusal
	}
	if err != nil {
		return err
	}

	key, returning := a.recognise(r)
	wishes, err := a.store.GuestWishes(r.Context(), list.ID, keyHash(key))
	if err != nil {
		return err
	}
	// Set on a success only, so a refusal never tells a guest anything and a
	// scanner of tokens gets no cookie for its trouble. Every visit renews it.
	a.remember(w, key)
	return api.Write(w, http.StatusOK, listResponse(list, wishes, returning))
}
