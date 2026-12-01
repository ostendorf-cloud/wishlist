// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package store

// The API tokens of the MCP endpoint and their audit trail, in mcp_tokens and
// mcp_audit. internal/mcp adapts this to govue's mcpauth.Store. The type holds
// the pool and nothing else. It never touches lists, wishes or the guest side.

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MCPTokenStore is the tokens of the MCP endpoint. It holds the pool and
// nothing else.
type MCPTokenStore struct {
	pool *pgxpool.Pool
}

// MCPTokens returns the token side.
func (c *Core) MCPTokens() *MCPTokenStore { return &MCPTokenStore{pool: c.pool} }

// MCPToken is one row of mcp_tokens. It never holds the hash: no method of
// this type returns one.
type MCPToken struct {
	ID        int64
	OwnerID   int64
	Name      string
	Scope     string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

// MCPAudit is one row of mcp_audit. It names the token, the tool, the id of
// what the call named and the outcome (ok, refused or failed), never a client
// address and never the content of a wish.
type MCPAudit struct {
	TokenID int64
	Tool    string
	Subject string
	Outcome string
}

// txKey is the context key of the transaction a change runs in. A change that
// must be audited puts its transaction here, so RecordAudit writes the row
// into it: the change and its record commit or roll back together.
type txKey struct{}

// withTx returns ctx carrying tx.
func withTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

const tokenColumns = `id, owner_id, name, scope, expires_at, revoked_at, created_at`

func scanToken(row pgx.Row, t *MCPToken) error {
	return row.Scan(&t.ID, &t.OwnerID, &t.Name, &t.Scope, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt)
}

// ErrTokenLimit is what CreateToken returns when the owner already holds the
// most tokens that are not revoked.
var ErrTokenLimit = errors.New("token limit reached")

// CreateToken stores a token with the hash of its secret, in one transaction.
// It revokes nothing: an owner may hold up to limit tokens that are not
// revoked (an expired one counts until it is revoked), and a mint over that is
// ErrTokenLimit. It also removes the owner's tokens that were revoked more than
// 90 days ago, with their audit rows. An owner that does not exist is
// ErrNotFound.
func (s *MCPTokenStore) CreateToken(ctx context.Context, ownerID int64, name, scope string, expiresAt time.Time, hash []byte, limit int) (MCPToken, error) {
	var t MCPToken
	err := runTx(ctx, s.pool, func(tx pgx.Tx) error {
		// The owner row is locked, so two mints of one owner run one after the
		// other and the count below cannot be passed by a second mint.
		var id int64
		if err := tx.QueryRow(ctx, `select id from owners where id = $1 for update`, ownerID).Scan(&id); err != nil {
			return notFound(err)
		}
		if _, err := tx.Exec(ctx, `
			delete from mcp_tokens
			where owner_id = $1 and revoked_at < now() - interval '90 days'`,
			ownerID,
		); err != nil {
			return fmt.Errorf("remove old tokens: %w", err)
		}
		var live int
		if err := tx.QueryRow(ctx, `
			select count(*) from mcp_tokens where owner_id = $1 and revoked_at is null`,
			ownerID,
		).Scan(&live); err != nil {
			return fmt.Errorf("count live tokens: %w", err)
		}
		if live >= limit {
			return ErrTokenLimit
		}
		if err := scanToken(tx.QueryRow(ctx, `
			insert into mcp_tokens (owner_id, name, scope, token_hash, expires_at)
			values ($1, $2, $3, $4, $5)
			returning `+tokenColumns,
			ownerID, name, scope, hash, expiresAt,
		), &t); err != nil {
			return fmt.Errorf("insert: %w", err)
		}
		return nil
	})
	if err != nil {
		return MCPToken{}, fmt.Errorf("create token: %w", err)
	}
	return t, nil
}

// TokenByHash returns the token with this hash whatever its state, or
// ErrNotFound. The caller decides whether it is usable. The error never holds
// the hash.
func (s *MCPTokenStore) TokenByHash(ctx context.Context, hash []byte) (MCPToken, error) {
	var t MCPToken
	err := scanToken(s.pool.QueryRow(ctx, `
		select `+tokenColumns+`
		from mcp_tokens
		where token_hash = $1`,
		hash), &t)
	if err != nil {
		return MCPToken{}, fmt.Errorf("find token: %w", notFound(err))
	}
	return t, nil
}

// LiveTokens returns the tokens of the owner that are not revoked, expired or
// not, oldest first. It never returns another owner's token.
func (s *MCPTokenStore) LiveTokens(ctx context.Context, ownerID int64) ([]MCPToken, error) {
	rows, err := s.pool.Query(ctx, `
		select `+tokenColumns+`
		from mcp_tokens
		where owner_id = $1 and revoked_at is null
		order by id`,
		ownerID)
	if err != nil {
		return nil, fmt.Errorf("live tokens: %w", err)
	}
	defer rows.Close()
	var out []MCPToken
	for rows.Next() {
		var t MCPToken
		if err := scanToken(rows, &t); err != nil {
			return nil, fmt.Errorf("live tokens: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("live tokens: %w", err)
	}
	return out, nil
}

// RevokeToken sets the revocation time once. A token that is revoked already
// and one that does not exist are both ErrNotFound.
func (s *MCPTokenStore) RevokeToken(ctx context.Context, id int64, at time.Time) error {
	tag, err := s.pool.Exec(ctx, `
		update mcp_tokens set revoked_at = $2
		where id = $1 and revoked_at is null`,
		id, at)
	if err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// RecordAudit appends one audit row. It writes into the transaction the
// context carries, when it carries one (an audited change, see
// OwnerStore.CreateWishAudited), and into the pool otherwise.
func (s *MCPTokenStore) RecordAudit(ctx context.Context, e MCPAudit) error {
	const query = `insert into mcp_audit (token_id, tool, subject, outcome) values ($1, $2, $3, $4)`
	var err error
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		_, err = tx.Exec(ctx, query, e.TokenID, e.Tool, e.Subject, e.Outcome)
	} else {
		_, err = s.pool.Exec(ctx, query, e.TokenID, e.Tool, e.Subject, e.Outcome)
	}
	if err != nil {
		return fmt.Errorf("record audit: %w", err)
	}
	return nil
}
