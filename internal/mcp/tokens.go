// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/ostendorf-cloud/govue/mcpauth"

	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
)

// Tokens is the token side of the store, as far as this package uses it.
// *store.MCPTokenStore satisfies it.
type Tokens interface {
	CreateToken(ctx context.Context, ownerID int64, name, scope string, expiresAt time.Time, hash []byte) (store.MCPToken, error)
	TokenByHash(ctx context.Context, hash []byte) (store.MCPToken, error)
	CurrentToken(ctx context.Context, ownerID int64) (store.MCPToken, error)
	RevokeToken(ctx context.Context, id int64, at time.Time) error
	RecordAudit(ctx context.Context, e store.MCPAudit) error
}

var _ Tokens = (*store.MCPTokenStore)(nil)

// guardStore adapts Tokens to govue's mcpauth.Store. The token id and the
// owner id travel as decimal strings, the shape mcpauth wants.
type guardStore struct{ tokens Tokens }

var _ mcpauth.Store = guardStore{}

func formatID(id int64) string { return strconv.FormatInt(id, 10) }

func parseID(s string) (int64, error) {
	id, err := strconv.ParseInt(s, 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("id %q is not a row id", s)
	}
	return id, nil
}

func guardToken(t store.MCPToken) mcpauth.Token {
	return mcpauth.Token{
		ID:        formatID(t.ID),
		Owner:     formatID(t.OwnerID),
		Name:      t.Name,
		Scope:     mcpauth.Scope(t.Scope),
		ExpiresAt: t.ExpiresAt,
		RevokedAt: t.RevokedAt,
		CreatedAt: t.CreatedAt,
	}
}

// mapNotFound turns the store's miss into mcpauth's.
func mapNotFound(err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return mcpauth.ErrNotFound
	}
	return err
}

// Create stores a new token row and returns it with its id.
func (g guardStore) Create(ctx context.Context, t mcpauth.Token, hash []byte) (mcpauth.Token, error) {
	ownerID, err := parseID(t.Owner)
	if err != nil {
		return mcpauth.Token{}, fmt.Errorf("owner: %w", err)
	}
	got, err := g.tokens.CreateToken(ctx, ownerID, t.Name, string(t.Scope), t.ExpiresAt, hash)
	if err != nil {
		return mcpauth.Token{}, mapNotFound(err)
	}
	return guardToken(got), nil
}

// FindByHash returns the token with that secret hash, or mcpauth.ErrNotFound.
func (g guardStore) FindByHash(ctx context.Context, hash []byte) (mcpauth.Token, error) {
	got, err := g.tokens.TokenByHash(ctx, hash)
	if err != nil {
		return mcpauth.Token{}, mapNotFound(err)
	}
	return guardToken(got), nil
}

// Revoke marks the token revoked at the given time.
func (g guardStore) Revoke(ctx context.Context, id string, at time.Time) error {
	n, err := parseID(id)
	if err != nil {
		return mcpauth.ErrNotFound
	}
	return mapNotFound(g.tokens.RevokeToken(ctx, n, at))
}

// recorder writes the audit row of a change that went through. The outcome of
// such a row is always ok: a call that did not happen is recorded by the
// server with its own outcome.
type recorder struct{ tokens Tokens }

var _ mcpauth.Recorder = recorder{}

// Record writes the audit row of a change that went through.
func (r recorder) Record(ctx context.Context, e mcpauth.AuditEntry) error {
	id, err := parseID(e.TokenID)
	if err != nil {
		return fmt.Errorf("token: %w", err)
	}
	return r.tokens.RecordAudit(ctx, store.MCPAudit{TokenID: id, Tool: e.Action, Subject: e.Subject, Outcome: outcomeOK})
}

// Service is the owner's side of the token: it mints, reads and revokes the
// one token of an owner. It implements owner.Tokens, so the owner API gets
// the guard's mint and never builds a secret itself.
type Service struct {
	guard  *mcpauth.Guard
	tokens Tokens
}

var _ owner.Tokens = (*Service)(nil)

func info(t mcpauth.Token) owner.TokenInfo {
	return owner.TokenInfo{Name: t.Name, Scope: string(t.Scope), ExpiresAt: t.ExpiresAt, CreatedAt: t.CreatedAt}
}

// Mint replaces the owner's token with a new one and returns its secret.
func (s *Service) Mint(ctx context.Context, ownerID int64, name, scope string, lifetime time.Duration) (string, owner.TokenInfo, error) {
	// A token of a scope nobody covers would be valid and useless, so refuse it
	// here and not only in the owner API in front.
	if scope != string(ScopeRead) && scope != string(ScopeWrite) {
		return "", owner.TokenInfo{}, fmt.Errorf("mint: unknown scope %q", scope)
	}
	secret, t, err := s.guard.Mint(ctx, mcpauth.Token{Owner: formatID(ownerID), Name: name, Scope: mcpauth.Scope(scope)}, lifetime)
	if err != nil {
		return "", owner.TokenInfo{}, err
	}
	return secret, info(t), nil
}

// Current returns the token of the owner that is not revoked.
func (s *Service) Current(ctx context.Context, ownerID int64) (owner.TokenInfo, error) {
	t, err := s.tokens.CurrentToken(ctx, ownerID)
	if errors.Is(err, store.ErrNotFound) {
		return owner.TokenInfo{}, owner.ErrNoToken
	}
	if err != nil {
		return owner.TokenInfo{}, err
	}
	return info(guardToken(t)), nil
}

// Revoke ends the token of the owner.
func (s *Service) Revoke(ctx context.Context, ownerID int64) error {
	t, err := s.tokens.CurrentToken(ctx, ownerID)
	if errors.Is(err, store.ErrNotFound) {
		return owner.ErrNoToken
	}
	if err != nil {
		return err
	}
	if err := s.guard.Revoke(ctx, formatID(t.ID)); err != nil {
		if errors.Is(err, mcpauth.ErrNotFound) {
			return owner.ErrNoToken
		}
		return err
	}
	return nil
}
