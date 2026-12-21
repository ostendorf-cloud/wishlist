// SPDX-License-Identifier: Apache-2.0

package owner

import (
	"context"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

const (
	// MaxActiveTokens is how many tokens an owner has that are not revoked.
	MaxActiveTokens = 20
	// maxRefusals bounds the audit an answer holds.
	maxRefusals  = 100
	maxTokenName = 60
)

// errTokenLimit is the answer when an owner has all the tokens they may have.
var errTokenLimit = &problem.Error{
	Code: gen.Conflict, Title: "The limit of API tokens is reached",
	Detail: "Revoke a token that is not used any more, then create a new one.",
}

// ListApiTokens returns the tokens of the owner that are not revoked. It never returns a secret.
func (s *Service) ListApiTokens(ctx context.Context, _ gen.ListApiTokensRequestObject) (gen.ListApiTokensResponseObject, error) { //nolint:revive // The name is the one the generated server interface asks for.
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListApiTokens(ctx, owner)
	if err != nil {
		return nil, internal("list api tokens", err)
	}
	items := make([]gen.ApiToken, 0, len(rows))
	for _, r := range rows {
		items = append(items, gen.ApiToken{
			Id: r.ID, Name: r.Name, Scope: gen.ApiTokenScope(r.Scope), CreatedAt: r.CreatedAt.UTC(), LastUsedAt: utc(r.LastUsedAt),
		})
	}
	return gen.ListApiTokens200JSONResponse{Items: items}, nil
}

// CreateApiToken mints a token. The answer holds the secret, and nothing else ever does: the database
// keeps its hash.
func (s *Service) CreateApiToken(ctx context.Context, req gen.CreateApiTokenRequestObject) (gen.CreateApiTokenResponseObject, error) { //nolint:revive // The name is the one the generated server interface asks for.
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, problem.Invalid(problem.Field("body", gen.Required))
	}
	var fields []gen.FieldError
	name := checkText(&fields, "name", req.Body.Name, maxTokenName, true)
	scope := string(req.Body.Scope)
	if scope != auth.ScopeRead && scope != auth.ScopeWrite {
		fields = append(fields, problem.Field("scope", gen.InvalidFormat))
	}
	if len(fields) > 0 {
		return nil, problem.Invalid(fields...)
	}
	secret, err := auth.NewAPIToken()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	id, err := token.NewID()
	if err != nil {
		return nil, problem.ErrInternal.WithCause(err)
	}
	var created sqlcgen.CreateApiTokenRow
	// The lock on the owner makes two creates at once count one after the other.
	err = db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		if _, err := q.LockOwner(ctx, owner); err != nil {
			return internal("lock owner", err)
		}
		n, err := q.CountActiveApiTokens(ctx, owner)
		if err != nil {
			return internal("count api tokens", err)
		}
		if n >= MaxActiveTokens {
			return errTokenLimit
		}
		created, err = q.CreateApiToken(ctx, sqlcgen.CreateApiTokenParams{
			ID: id, OwnerID: owner, Name: name, TokenHash: token.Hash(secret), Scope: scope, Now: s.now(),
		})
		if err != nil {
			return internal("create api token", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.metrics.APITokens.Inc()
	return gen.CreateApiToken201JSONResponse{
		Id: created.ID, Name: created.Name, Scope: gen.ApiTokenScope(created.Scope), CreatedAt: created.CreatedAt.UTC(), Token: secret,
	}, nil
}

// RevokeApiToken ends a token of the owner. A token of another owner answers not found.
func (s *Service) RevokeApiToken(ctx context.Context, req gen.RevokeApiTokenRequestObject) (gen.RevokeApiTokenResponseObject, error) { //nolint:revive // The name is the one the generated server interface asks for.
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	n, err := s.q.RevokeApiToken(ctx, sqlcgen.RevokeApiTokenParams{ID: req.TokenId, OwnerID: owner, Now: ptr(s.now())})
	if err != nil {
		return nil, internal("revoke api token", err)
	}
	if n == 0 {
		return nil, problem.ErrNotFound
	}
	return gen.RevokeApiToken204Response{}, nil
}

// ListMcpRefusals returns the newest calls the MCP endpoint refused for a token of the owner.
func (s *Service) ListMcpRefusals(ctx context.Context, _ gen.ListMcpRefusalsRequestObject) (gen.ListMcpRefusalsResponseObject, error) {
	owner, err := ownerID(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListMcpRefusals(ctx, sqlcgen.ListMcpRefusalsParams{OwnerID: owner, MaxRows: maxRefusals})
	if err != nil {
		return nil, internal("list refusals", err)
	}
	items := make([]gen.McpRefusal, 0, len(rows))
	for _, r := range rows {
		items = append(items, gen.McpRefusal{
			Id: r.ID, TokenId: r.TokenID, TokenName: r.TokenName, Tool: r.Tool, Reason: r.Reason, CreatedAt: r.CreatedAt.UTC(),
		})
	}
	return gen.ListMcpRefusals200JSONResponse{Items: items}, nil
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}

func ptr[T any](v T) *T { return &v }
