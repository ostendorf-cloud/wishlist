// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package usage

import (
	"context"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
	"github.com/ostendorf-cloud/wishlist/internal/guest"
	"github.com/ostendorf-cloud/wishlist/internal/mcp"
	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
)

// Each wrapper embeds the interface it wraps, so every method it does not
// count passes through untouched, and overrides the methods it does.

// Owner counts the writes of the owner API.
func (s *Set) Owner(next owner.Store) owner.Store {
	return countingOwner{Store: next, set: s}
}

type countingOwner struct {
	owner.Store
	set *Set
}

// CreateList counts a list that was created.
func (c countingOwner) CreateList(ctx context.Context, ownerID int64, in store.ListInput) (store.List, error) {
	list, err := c.Store.CreateList(ctx, ownerID, in)
	if err == nil {
		c.set.listsCreated()
	}
	return list, err
}

// CreateWish counts a wish that was created.
func (c countingOwner) CreateWish(ctx context.Context, ownerID, listID int64, in store.WishInput) (store.Wish, error) {
	wish, err := c.Store.CreateWish(ctx, ownerID, listID, in)
	if err == nil {
		c.set.wishesCreated()
	}
	return wish, err
}

// DeleteWish counts a wish that was deleted.
func (c countingOwner) DeleteWish(ctx context.Context, ownerID, wishID int64) (string, error) {
	key, err := c.Store.DeleteWish(ctx, ownerID, wishID)
	if err == nil {
		c.set.wishesDeleted()
	}
	return key, err
}

// SetShareToken counts a link that is set or rotated. An empty token turns the
// link off, which is not a link set.
func (c countingOwner) SetShareToken(ctx context.Context, ownerID, listID int64, token string) error {
	err := c.Store.SetShareToken(ctx, ownerID, listID, token)
	if err == nil && token != "" {
		c.set.shareTokensSet()
	}
	return err
}

// MCPOwner counts the wishes the MCP endpoint creates and deletes, into the
// same counters as the owner API.
func (s *Set) MCPOwner(next mcp.Owner) mcp.Owner {
	return countingMCPOwner{Owner: next, set: s}
}

type countingMCPOwner struct {
	mcp.Owner
	set *Set
}

// CreateWishAudited counts a wish that was created and recorded.
func (c countingMCPOwner) CreateWishAudited(ctx context.Context, ownerID, listID int64, in store.WishInput, audit store.AuditFunc) (store.Wish, error) {
	wish, err := c.Owner.CreateWishAudited(ctx, ownerID, listID, in, audit)
	if err == nil {
		c.set.wishesCreated()
	}
	return wish, err
}

// DeleteWishAudited counts a wish that was deleted and recorded.
func (c countingMCPOwner) DeleteWishAudited(ctx context.Context, ownerID, wishID int64, audit store.AuditFunc) (string, error) {
	key, err := c.Owner.DeleteWishAudited(ctx, ownerID, wishID, audit)
	if err == nil {
		c.set.wishesDeleted()
	}
	return key, err
}

// Guests counts the reservations of the guest API.
func (s *Set) Guests(next guest.Store) guest.Store {
	return countingGuests{Store: next, set: s}
}

type countingGuests struct {
	guest.Store
	set *Set
}

// Reserve counts a reservation that was written.
func (c countingGuests) Reserve(ctx context.Context, listID, wishID int64, guestKey, guestName, state string, quantity int) error {
	err := c.Store.Reserve(ctx, listID, wishID, guestKey, guestName, state, quantity)
	if err == nil {
		c.set.wishesReserved()
	}
	return err
}

// Accounts counts the accounts a signup creates.
func (s *Set) Accounts(next accounts.Backend) accounts.Backend {
	return countingAccounts{Backend: next, set: s}
}

type countingAccounts struct {
	accounts.Backend
	set *Set
}

// CreateAccount counts an account that was created.
func (c countingAccounts) CreateAccount(ctx context.Context, login, loginKey, passwordHash, totpSecret string) (store.Account, error) {
	account, err := c.Backend.CreateAccount(ctx, login, loginKey, passwordHash, totpSecret)
	if err == nil {
		c.set.accountsCreated()
	}
	return account, err
}

// MCPTokens counts the tokens the owner mints.
func (s *Set) MCPTokens(next mcp.Tokens) mcp.Tokens {
	return countingTokens{Tokens: next, set: s}
}

type countingTokens struct {
	mcp.Tokens
	set *Set
}

// CreateToken counts a token that was created.
func (c countingTokens) CreateToken(ctx context.Context, ownerID int64, name, scope string, expiresAt time.Time, hash []byte, limit int) (store.MCPToken, error) {
	token, err := c.Tokens.CreateToken(ctx, ownerID, name, scope, expiresAt, hash, limit)
	if err == nil {
		c.set.mcpTokensCreated()
	}
	return token, err
}
