// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"encoding/hex"
	"errors"
	"sync"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

var errBoom = errors.New("boom")

// fakeTokens is an in memory token store. It keeps the rule of the real one:
// a mint revokes nothing, and a mint over the limit is store.ErrTokenLimit.
type fakeTokens struct {
	mu        sync.Mutex
	tokens    map[int64]store.MCPToken
	hashes    map[string]int64
	audit     []store.MCPAudit
	next      int64
	failAudit bool
}

func newFakeTokens() *fakeTokens {
	return &fakeTokens{tokens: map[int64]store.MCPToken{}, hashes: map[string]int64{}}
}

func (f *fakeTokens) CreateToken(_ context.Context, ownerID int64, name, scope string, expiresAt time.Time, hash []byte, limit int) (store.MCPToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	live := 0
	for _, t := range f.tokens {
		if t.OwnerID == ownerID && t.RevokedAt == nil {
			live++
		}
	}
	if live >= limit {
		return store.MCPToken{}, store.ErrTokenLimit
	}
	f.next++
	t := store.MCPToken{ID: f.next, OwnerID: ownerID, Name: name, Scope: scope, ExpiresAt: expiresAt, CreatedAt: now}
	f.tokens[t.ID] = t
	f.hashes[hex.EncodeToString(hash)] = t.ID
	return t, nil
}

func (f *fakeTokens) TokenByHash(_ context.Context, hash []byte) (store.MCPToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	id, ok := f.hashes[hex.EncodeToString(hash)]
	if !ok {
		return store.MCPToken{}, store.ErrNotFound
	}
	return f.tokens[id], nil
}

func (f *fakeTokens) LiveTokens(_ context.Context, ownerID int64) ([]store.MCPToken, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []store.MCPToken
	for id := int64(1); id <= f.next; id++ {
		if t := f.tokens[id]; t.OwnerID == ownerID && t.RevokedAt == nil {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeTokens) RevokeToken(_ context.Context, id int64, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.tokens[id]
	if !ok || t.RevokedAt != nil {
		return store.ErrNotFound
	}
	t.RevokedAt = &at
	f.tokens[id] = t
	return nil
}

func (f *fakeTokens) RecordAudit(_ context.Context, e store.MCPAudit) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failAudit {
		return errBoom
	}
	f.audit = append(f.audit, e)
	return nil
}

func (f *fakeTokens) rows() []store.MCPAudit {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]store.MCPAudit(nil), f.audit...)
}

// fakeOwner is an in memory owner store. Every read and write is scoped by the
// owner id, like the real one. A change runs its audit hook before it keeps
// anything, so a failing hook leaves no trace, like a rolled back transaction.
type fakeOwner struct {
	mu       sync.Mutex
	lists    map[int64]store.List
	wishes   map[int64]store.Wish
	nextWish int64
	// seen records the owner id of every call.
	seen []int64
	// err is returned by Lists and CreateWishAudited, before they touch
	// anything, like a store that is down.
	err error
}

func newFakeOwner() *fakeOwner {
	return &fakeOwner{lists: map[int64]store.List{}, wishes: map[int64]store.Wish{}}
}

// addList puts a list with a share token and the switch of reserving set, the
// two things a view must not carry.
func (f *fakeOwner) addList(id, ownerID int64, title string) {
	f.lists[id] = store.List{
		ID: id, OwnerID: ownerID, Title: title, ShareToken: "share-token-" + title,
		ReserveOpen: true, WishCount: 0,
	}
}

func (f *fakeOwner) owns(ownerID, listID int64) bool {
	l, ok := f.lists[listID]
	return ok && l.OwnerID == ownerID
}

func (f *fakeOwner) Lists(_ context.Context, ownerID int64, includeArchived bool) ([]store.List, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, ownerID)
	if f.err != nil {
		return nil, f.err
	}
	var out []store.List
	for id := int64(1); id <= int64(len(f.lists))+10; id++ {
		if l, ok := f.lists[id]; ok && l.OwnerID == ownerID && (includeArchived || !l.Archived) {
			for _, w := range f.wishes {
				if w.ListID == id && !w.Archived {
					l.WishCount++
				}
			}
			out = append(out, l)
		}
	}
	return out, nil
}

func (f *fakeOwner) List(_ context.Context, ownerID, listID int64) (store.List, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, ownerID)
	if !f.owns(ownerID, listID) {
		return store.List{}, store.ErrNotFound
	}
	return f.lists[listID], nil
}

func (f *fakeOwner) Wishes(_ context.Context, ownerID, listID int64, includeArchived bool) ([]store.Wish, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, ownerID)
	if !f.owns(ownerID, listID) {
		return nil, store.ErrNotFound
	}
	var out []store.Wish
	for id := int64(1); id <= f.nextWish; id++ {
		if w, ok := f.wishes[id]; ok && w.ListID == listID && (includeArchived || !w.Archived) {
			out = append(out, w)
		}
	}
	return out, nil
}

func (f *fakeOwner) Wish(_ context.Context, ownerID, wishID int64) (store.Wish, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, ownerID)
	return f.wish(ownerID, wishID)
}

func (f *fakeOwner) wish(ownerID, wishID int64) (store.Wish, error) {
	w, ok := f.wishes[wishID]
	if !ok || !f.owns(ownerID, w.ListID) {
		return store.Wish{}, store.ErrNotFound
	}
	return w, nil
}

func (f *fakeOwner) CreateWishAudited(ctx context.Context, ownerID, listID int64, in store.WishInput, audit store.AuditFunc) (store.Wish, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, ownerID)
	if f.err != nil {
		return store.Wish{}, f.err
	}
	if !f.owns(ownerID, listID) {
		return store.Wish{}, store.ErrNotFound
	}
	w := store.Wish{
		ID: f.nextWish + 1, ListID: listID, Title: in.Title, Description: in.Description, URL: in.URL,
		Shop: in.Shop, PriceCents: in.PriceCents, Currency: in.Currency, ImageURL: in.ImageURL,
		Priority: in.Priority, Quantity: in.Quantity, UpdatedAt: time.Unix(1_700_000_000, 0).UTC(),
	}
	if err := audit(ctx, formatID(w.ID)); err != nil {
		return store.Wish{}, err
	}
	f.nextWish = w.ID
	f.wishes[w.ID] = w
	return w, nil
}

func (f *fakeOwner) UpdateWishAudited(ctx context.Context, ownerID, wishID int64, in store.WishInput, audit store.AuditFunc) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, ownerID)
	w, err := f.wish(ownerID, wishID)
	if err != nil {
		return err
	}
	w.Title, w.Description, w.URL, w.Shop = in.Title, in.Description, in.URL, in.Shop
	w.PriceCents, w.Currency, w.ImageURL = in.PriceCents, in.Currency, in.ImageURL
	w.Priority, w.Quantity = in.Priority, in.Quantity
	if err := audit(ctx, formatID(wishID)); err != nil {
		return err
	}
	f.wishes[wishID] = w
	return nil
}

func (f *fakeOwner) DeleteWishAudited(ctx context.Context, ownerID, wishID int64, audit store.AuditFunc) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seen = append(f.seen, ownerID)
	w, err := f.wish(ownerID, wishID)
	if err != nil {
		return "", err
	}
	if err := audit(ctx, formatID(wishID)); err != nil {
		return "", err
	}
	delete(f.wishes, wishID)
	return w.ImageKey, nil
}

// fakePictures records the keys it was asked to delete.
type fakePictures struct {
	mu      sync.Mutex
	deleted []string
	err     error
}

func (f *fakePictures) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, key)
	return f.err
}
