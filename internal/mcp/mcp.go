// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package mcp is the MCP server of the owner's own wish lists, behind an API
// token (docs/adr/0002-mcp-server.md).
//
// Four rules shape it, all of them kept honest by tests in this package.
//
//   - Who the owner is comes from the token and from nowhere else: the owner id
//     of the token row the guard authenticated, never an argument of a tool.
//   - A tool takes the owner's side of the store and nothing else
//     (boundary_test.go). It reuses the rule bodies of the owner API for what a
//     wish may hold, so a wish means the same thing whichever way it came in.
//   - No tool can send a reservation, a guest or what a guest did. Every tool
//     returns a typed value from views.go, the tool table names the type, and
//     views_test.go walks it with internal/blindness.
//   - Every tool call writes one audit row, and a change writes it in its own
//     transaction, so a change that cannot be recorded does not happen.
//
// The protocol is the official go-sdk in its stateless mode with JSON
// responses: one POST, one answer, no streaming, no sessions, no batches.
// sdk.go is the only file that names the SDK. The guard in front (token,
// origin, limits) is govue's mcpauth.
package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/ostendorf-cloud/govue/clientip"
	"github.com/ostendorf-cloud/govue/mcpauth"
	"github.com/ostendorf-cloud/govue/ratelimit"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// Pattern is where the endpoint lives.
const Pattern = "/mcp"

// SecretPrefix starts every secret, so a person and a secret scanner can tell
// one from another credential.
const SecretPrefix = "wlt_"

// Scopes of a token. write includes read.
const (
	ScopeRead  mcpauth.Scope = "read"
	ScopeWrite mcpauth.Scope = "write"
)

// Outcomes of an audit row.
const (
	outcomeOK      = "ok"
	outcomeRefused = "refused"
	outcomeFailed  = "failed"
)

// MaxLiveTokens is the most tokens an owner may hold that are not revoked, one
// per client. An expired token counts until it is revoked. The 11th mint is
// refused (ADR 0002).
const MaxLiveTokens = 10

// The limits are constants on purpose: a setting nobody tunes is one more
// thing to get wrong (ADR 0002). A failed token check spends from the budget
// of the client address, a valid token from its own.
const (
	failedBurst = 10
	failedPer   = 15 * time.Minute
	callBurst   = 60
	callPer     = time.Minute
	limiterKeys = 10_000
	// maxBody bounds a request, for the guard (mcpauth.Config.MaxBodyBytes)
	// and for the adapter. The largest tool call is add_item or change_item:
	// the text fields of a wish hold at most about 8,500 characters, which is
	// under 35 KiB even at four bytes each. 64 KiB is the same cap the owner
	// API sets for its JSON bodies.
	maxBody = 64 << 10
)

// Owner is the owner's side of the store, as far as the tools use it.
// *store.OwnerStore satisfies it, and the wiring passes nothing else: the
// interface has no method of the guest side.
type Owner interface {
	Lists(ctx context.Context, ownerID int64, includeArchived bool) ([]store.List, error)
	List(ctx context.Context, ownerID, listID int64) (store.List, error)
	Wishes(ctx context.Context, ownerID, listID int64, includeArchived bool) ([]store.Wish, error)
	Wish(ctx context.Context, ownerID, wishID int64) (store.Wish, error)
	CreateWishAudited(ctx context.Context, ownerID, listID int64, in store.WishInput, audit store.AuditFunc) (store.Wish, error)
	UpdateWishAudited(ctx context.Context, ownerID, wishID int64, in store.WishInput, audit store.AuditFunc) error
	DeleteWishAudited(ctx context.Context, ownerID, wishID int64, audit store.AuditFunc) (string, error)
}

var _ Owner = (*store.OwnerStore)(nil)

// Pictures deletes the object of a removed wish's picture.
type Pictures interface {
	Delete(ctx context.Context, key string) error
}

// Config configures New.
type Config struct {
	// Owner and Tokens are required.
	Owner  Owner
	Tokens Tokens
	// Pictures is optional. Without it a removed item leaves no object to
	// delete, because no picture can have been uploaded.
	Pictures Pictures
	// ClientIP resolves the address of the failure budget. Nil trusts no
	// proxy, so behind an ingress every client shares one budget: pass the
	// resolver the rest of the service uses.
	ClientIP *clientip.Resolver
	Logger   *slog.Logger
	// Now is the clock. Nil is time.Now.
	Now func() time.Time
	// OnRefusalDropped is called once for every refused token whose audit row
	// was dropped because the queue was full. Nil counts nothing, see
	// Server.DroppedRefusals.
	OnRefusalDropped func()
	// OnRefusalLimited is called once for every refused token whose audit row
	// was not recorded because its token was over 60 rows a minute. Nil counts
	// nothing, see Server.LimitedRefusals.
	OnRefusalLimited func()
}

// Server is the MCP endpoint and the owner's token service behind it.
type Server struct {
	guard    *mcpauth.Guard
	owner    Owner
	tokens   Tokens
	pictures Pictures
	logger   *slog.Logger
	tools    []tool
	// refusals queues the refused tokens for their audit rows, see refusals.go.
	refusals *refusalQueue
	// handler is the SDK's streamable HTTP handler, see sdk.go.
	handler http.Handler
}

// New builds the server. It takes no origin: a browser page is never a client
// of this endpoint, so the guard refuses every request that carries an Origin.
func New(cfg Config) (*Server, error) {
	switch {
	case cfg.Owner == nil:
		return nil, errors.New("mcp: owner store is required")
	case cfg.Tokens == nil:
		return nil, errors.New("mcp: token store is required")
	}
	logger := cfg.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	// mcpauth's Now does not reach the limiters, so they get the clock here.
	failed := ratelimit.New(failedBurst, failedPer, limiterKeys)
	calls := ratelimit.New(callBurst, callPer, limiterKeys)
	if cfg.Now != nil {
		failed.Now, calls.Now = cfg.Now, cfg.Now
	}
	// The refusal rows of a token share the limiter of its tool calls.
	refusals := newRefusalQueue(cfg.Tokens, logger, calls, cfg.OnRefusalDropped, cfg.OnRefusalLimited)
	guard, err := mcpauth.New(mcpauth.Config{
		Store:          guardStore{tokens: cfg.Tokens, limit: MaxLiveTokens},
		Logger:         logger,
		Prefix:         SecretPrefix,
		FailedAttempts: failed,
		ClientIP:       cfg.ClientIP,
		Calls:          calls,
		MaxBodyBytes:   maxBody,
		Covers:         covers,
		OnRefusal:      refusals.hook,
		Now:            cfg.Now,
	})
	if err != nil {
		return nil, fmt.Errorf("mcp: guard: %w", err)
	}
	s := &Server{guard: guard, owner: cfg.Owner, tokens: cfg.Tokens, pictures: cfg.Pictures, logger: logger, refusals: refusals}
	s.tools = s.toolTable()
	s.handler = s.newHandler()
	return s, nil
}

// covers is the scope rule: write includes read, and a scope covers itself.
func covers(held, need mcpauth.Scope) bool {
	switch need {
	case ScopeRead:
		return held == ScopeRead || held == ScopeWrite
	case ScopeWrite:
		return held == ScopeWrite
	}
	return false
}

// Tokens returns the service the owner API mints and revokes the token with.
func (s *Server) Tokens() *Service { return &Service{guard: s.guard, tokens: s.tokens} }

// Register mounts the endpoint on mux. wrap is the route chain the wiring
// owns (rate limit, access log). The guard sits inside it, so the access log
// names the route pattern and never a token.
func (s *Server) Register(mux *http.ServeMux, wrap func(http.Handler) http.Handler) {
	mux.Handle("POST "+Pattern, wrap(s.guard.Middleware(http.HandlerFunc(s.serve))))
	mux.Handle("GET "+Pattern, wrap(http.HandlerFunc(methodNotAllowed)))
}

// methodNotAllowed is the answer a stream request gets: this server keeps no
// stream, which the transport allows with a 405.
func methodNotAllowed(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Allow", http.MethodPost)
	w.WriteHeader(http.StatusMethodNotAllowed)
}
