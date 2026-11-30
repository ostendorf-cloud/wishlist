// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package store

// Against a real PostgreSQL, like db_test.go: the token rows of the MCP
// endpoint and the audit rows written inside a change.

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

func hashOf(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }

func TestAMintRevokesTheCurrentTokenOfThatOwnerOnly(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()
	f := seed(t, c)
	other, err := c.Owners().UpsertOwner(ctx, "subject-2", "bob", "Bob", "bob@example.invalid")
	if err != nil {
		t.Fatal(err)
	}
	tokens := c.MCPTokens()
	expires := time.Now().Add(24 * time.Hour)

	first, err := tokens.CreateToken(ctx, f.owner.ID, "laptop", "read", expires, hashOf(1))
	if err != nil {
		t.Fatalf("CreateToken() error = %v", err)
	}
	bobs, err := tokens.CreateToken(ctx, other.ID, "bob", "write", expires, hashOf(2))
	if err != nil {
		t.Fatalf("CreateToken() error = %v", err)
	}
	second, err := tokens.CreateToken(ctx, f.owner.ID, "laptop", "write", expires, hashOf(3))
	if err != nil {
		t.Fatalf("CreateToken() error = %v", err)
	}

	old, err := tokens.TokenByHash(ctx, hashOf(1))
	if err != nil {
		t.Fatalf("TokenByHash() error = %v", err)
	}
	if old.ID != first.ID || old.RevokedAt == nil {
		t.Errorf("first token = %+v, want revoked by the second mint", old)
	}
	cur, err := tokens.CurrentToken(ctx, f.owner.ID)
	if err != nil || cur.ID != second.ID || cur.Scope != "write" {
		t.Errorf("CurrentToken() = %+v, %v, want the second token", cur, err)
	}
	b, err := tokens.CurrentToken(ctx, other.ID)
	if err != nil || b.ID != bobs.ID || b.RevokedAt != nil {
		t.Errorf("CurrentToken(bob) = %+v, %v, want the untouched token of the other owner", b, err)
	}
}

func TestATokenCaseTable(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()
	f := seed(t, c)
	tokens := c.MCPTokens()
	expires := time.Now().Add(time.Hour)

	cases := []struct {
		name    string
		owner   int64
		scope   string
		hash    []byte
		wantErr error
		anyErr  bool
	}{
		{name: "unknown owner", owner: f.owner.ID + 1000, scope: "read", hash: hashOf(4), wantErr: ErrNotFound},
		{name: "unknown scope", owner: f.owner.ID, scope: "admin", hash: hashOf(5), anyErr: true},
		{name: "short hash", owner: f.owner.ID, scope: "read", hash: []byte{1, 2}, anyErr: true},
		{name: "valid", owner: f.owner.ID, scope: "read", hash: hashOf(6)},
	}
	for _, tc := range cases {
		_, err := tokens.CreateToken(ctx, tc.owner, "n", tc.scope, expires, tc.hash)
		switch {
		case tc.wantErr != nil && !errors.Is(err, tc.wantErr):
			t.Errorf("%s: error = %v, want %v", tc.name, err, tc.wantErr)
		case tc.anyErr && err == nil:
			t.Errorf("%s: error = nil, want an error", tc.name)
		case tc.wantErr == nil && !tc.anyErr && err != nil:
			t.Errorf("%s: error = %v, want nil", tc.name, err)
		}
	}
}

func TestRevokeTokenWorksOnce(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()
	f := seed(t, c)
	tokens := c.MCPTokens()

	tok, err := tokens.CreateToken(ctx, f.owner.ID, "n", "read", time.Now().Add(time.Hour), hashOf(7))
	if err != nil {
		t.Fatal(err)
	}
	if err := tokens.RevokeToken(ctx, tok.ID, time.Now()); err != nil {
		t.Fatalf("RevokeToken() error = %v", err)
	}
	if err := tokens.RevokeToken(ctx, tok.ID, time.Now()); !errors.Is(err, ErrNotFound) {
		t.Errorf("second RevokeToken() error = %v, want ErrNotFound", err)
	}
	if _, err := tokens.CurrentToken(ctx, f.owner.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("CurrentToken() error = %v, want ErrNotFound after a revoke", err)
	}
}

func TestDeletingTheOwnerDeletesTokensAndAudit(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()
	f := seed(t, c)
	tokens := c.MCPTokens()

	tok, err := tokens.CreateToken(ctx, f.owner.ID, "n", "write", time.Now().Add(time.Hour), hashOf(8))
	if err != nil {
		t.Fatal(err)
	}
	if err := tokens.RecordAudit(ctx, MCPAudit{TokenID: tok.ID, Tool: "list_wishlists", Outcome: "ok"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.pool.Exec(ctx, `delete from owners where id = $1`, f.owner.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := c.pool.QueryRow(ctx, `select (select count(*) from mcp_tokens) + (select count(*) from mcp_audit)`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("%d token and audit rows left after the owner went, want 0", n)
	}
}

func TestAnAuditedChangeCommitsOrRollsBackWithItsRecord(t *testing.T) {
	c := newCore(t)
	ctx := t.Context()
	f := seed(t, c)
	tokens := c.MCPTokens()
	tok, err := tokens.CreateToken(ctx, f.owner.ID, "n", "write", time.Now().Add(time.Hour), hashOf(9))
	if err != nil {
		t.Fatal(err)
	}
	countWishes := func() int {
		t.Helper()
		var n int
		if err := c.pool.QueryRow(ctx, `select count(*) from wishes`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	countAudit := func() int {
		t.Helper()
		var n int
		if err := c.pool.QueryRow(ctx, `select count(*) from mcp_audit`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	in := WishInput{Title: "Lamp", Quantity: 1, Priority: 1}
	before := countWishes()

	good := func(ctx context.Context, subject string) error {
		return tokens.RecordAudit(ctx, MCPAudit{TokenID: tok.ID, Tool: "add_item", Subject: subject, Outcome: "ok"})
	}
	bad := func(ctx context.Context, _ string) error {
		return tokens.RecordAudit(ctx, MCPAudit{TokenID: tok.ID, Tool: "add_item", Outcome: "nonsense"})
	}

	if _, err := f.owners().CreateWishAudited(ctx, f.owner.ID, f.list.ID, in, bad); err == nil {
		t.Fatal("CreateWishAudited() with a failing audit error = nil, want an error")
	}
	if got := countWishes(); got != before {
		t.Errorf("wishes = %d after a failed audit, want %d: the change must roll back", got, before)
	}

	w, err := f.owners().CreateWishAudited(ctx, f.owner.ID, f.list.ID, in, good)
	if err != nil {
		t.Fatalf("CreateWishAudited() error = %v", err)
	}
	if got := countWishes(); got != before+1 {
		t.Errorf("wishes = %d, want %d", got, before+1)
	}
	if err := f.owners().UpdateWishAudited(ctx, f.owner.ID, w.ID, WishInput{Title: "Lamp 2", Quantity: 1, Priority: 1}, good); err != nil {
		t.Fatalf("UpdateWishAudited() error = %v", err)
	}
	if _, err := f.owners().DeleteWishAudited(ctx, f.owner.ID, w.ID, good); err != nil {
		t.Fatalf("DeleteWishAudited() error = %v", err)
	}
	if got := countAudit(); got != 3 {
		t.Errorf("audit rows = %d, want 3", got)
	}

	// A change that finds nothing writes no row.
	if err := f.owners().UpdateWishAudited(ctx, f.owner.ID, w.ID, in, good); !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateWishAudited() on a deleted wish error = %v, want ErrNotFound", err)
	}
	if got := countAudit(); got != 3 {
		t.Errorf("audit rows = %d after a refused change, want 3", got)
	}
}
