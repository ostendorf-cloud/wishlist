// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/dto"
)

// The token of the MCP endpoint is minted and revoked here, behind the owner's
// session, and nowhere else: a token cannot mint another one. The secret is in
// the answer of the mint and never again.

// Limits of a token request.
const (
	maxTokenName     = 100
	defaultTokenDays = 90
	maxTokenDays     = 365
)

// Scopes of a token. internal/mcp holds the rule that write includes read.
const (
	ScopeRead  = "read"
	ScopeWrite = "write"
)

// ErrNoToken is what Tokens returns when the owner has no token that is not
// revoked.
var ErrNoToken = errors.New("no token")

// TokenInfo is a token as the owner reads it. It has no secret and no hash.
type TokenInfo struct {
	Name      string
	Scope     string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// Tokens is the owner's token, as far as this API uses it. internal/mcp
// implements it. It takes the owner id from the caller, which got it from the
// Resolver, so a request body can never name another owner.
type Tokens interface {
	// Mint revokes the owner's live token, creates a new one and returns its
	// secret, which is never stored in the clear.
	Mint(ctx context.Context, ownerID int64, name, scope string, lifetime time.Duration) (secret string, info TokenInfo, err error)
	// Current returns the live token or ErrNoToken.
	Current(ctx context.Context, ownerID int64) (TokenInfo, error)
	// Revoke ends the live token or returns ErrNoToken.
	Revoke(ctx context.Context, ownerID int64) error
}

// WithTokens turns on the token routes. Without it they refuse like a row that
// does not exist.
func WithTokens(t Tokens) Option {
	return func(a *API) { a.tokens = t }
}

func (a *API) tokenDTO(i TokenInfo) dto.MCPToken {
	return dto.MCPToken{
		Name:      i.Name,
		Scope:     i.Scope,
		ExpiresAt: i.ExpiresAt,
		CreatedAt: i.CreatedAt,
		Expired:   !a.now().Before(i.ExpiresAt),
	}
}

func (a *API) getToken(r *http.Request, owner int64) (dto.MCPTokenStatus, error) {
	if a.tokens == nil {
		return dto.MCPTokenStatus{}, refusal
	}
	info, err := a.tokens.Current(r.Context(), owner)
	if errors.Is(err, ErrNoToken) {
		return dto.MCPTokenStatus{}, nil
	}
	if err != nil {
		return dto.MCPTokenStatus{}, err
	}
	t := a.tokenDTO(info)
	return dto.MCPTokenStatus{Token: &t}, nil
}

func (a *API) mintToken(r *http.Request, owner int64) (dto.MCPTokenCreated, error) {
	if a.tokens == nil {
		return dto.MCPTokenCreated{}, refusal
	}
	var req dto.MCPTokenRequest
	if err := decode(r, &req); err != nil {
		return dto.MCPTokenCreated{}, err
	}
	name, scope, lifetime, err := tokenInput(req)
	if err != nil {
		return dto.MCPTokenCreated{}, err
	}
	secret, info, err := a.tokens.Mint(r.Context(), owner, name, scope, lifetime)
	if err != nil {
		return dto.MCPTokenCreated{}, fail(err)
	}
	return dto.MCPTokenCreated{Secret: secret, Token: a.tokenDTO(info)}, nil
}

func (a *API) revokeToken(r *http.Request, owner int64) error {
	if a.tokens == nil {
		return refusal
	}
	err := a.tokens.Revoke(r.Context(), owner)
	if errors.Is(err, ErrNoToken) {
		return refusal
	}
	return fail(err)
}

// tokenInput validates a mint request. It never reads the store.
func tokenInput(req dto.MCPTokenRequest) (name, scope string, lifetime time.Duration, err error) {
	f := fieldErrors{}
	name = text(f, "name", req.Name, maxTokenName, true)
	scope = req.Scope
	switch scope {
	case ScopeRead, ScopeWrite:
	case "":
		f["scope"] = codeRequired
	default:
		f["scope"] = codeInvalid
	}
	days := defaultTokenDays
	if req.ExpiresInDays != nil {
		days = *req.ExpiresInDays
		if days < 1 || days > maxTokenDays {
			f["expires_in_days"] = codeInvalid
		}
	}
	return name, scope, time.Duration(days) * 24 * time.Hour, f.err()
}
