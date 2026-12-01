// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ostendorf-cloud/govue/mcpauth"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

const pingBody = `{"jsonrpc":"2.0","id":1,"method":"ping"}`

// flush runs the worker over what is queued and returns when it has written
// it. A context that has ended makes Run drain once and return.
func (r *rig) flush() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r.srv.Run(ctx)
}

// refusedBy returns a secret the guard refuses for the reason, and the id of
// the token behind it (0 for an unknown secret).
func (r *rig) refusedBy(t *testing.T, reason mcpauth.RefusalReason) (secret string, tokenID int64) {
	t.Helper()
	switch reason {
	case mcpauth.ReasonUnknown:
		return SecretPrefix + strings.Repeat("a", 43), 0
	case mcpauth.ReasonRevoked:
		secret = r.mint(t, ownerA, "read")
		tok, err := r.tokens.CurrentToken(context.Background(), ownerA)
		if err != nil {
			t.Fatal(err)
		}
		if err := r.srv.Tokens().Revoke(context.Background(), ownerA); err != nil {
			t.Fatal(err)
		}
		return secret, tok.ID
	case mcpauth.ReasonExpired:
		secret = r.mint(t, ownerA, "read")
		tok, err := r.tokens.CurrentToken(context.Background(), ownerA)
		if err != nil {
			t.Fatal(err)
		}
		r.clock = r.clock.Add(48 * time.Hour)
		return secret, tok.ID
	}
	t.Fatalf("no setup for reason %q", reason)
	return "", 0
}

func TestARefusedTokenLeavesOneRowWithoutTheSecret(t *testing.T) {
	t.Parallel()
	tests := []struct {
		reason  mcpauth.RefusalReason
		wantRow bool
	}{
		{reason: mcpauth.ReasonRevoked, wantRow: true},
		{reason: mcpauth.ReasonExpired, wantRow: true},
		// An unknown secret names no token, so no row names one.
		{reason: mcpauth.ReasonUnknown, wantRow: false},
	}
	for _, tt := range tests {
		t.Run(string(tt.reason), func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			secret, id := r.refusedBy(t, tt.reason)
			if rec := r.post(secret, pingBody); rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", rec.Code)
			}
			if got := len(r.tokens.rows()); got != 0 {
				t.Fatalf("rows before the worker ran = %d, want 0: the hook must not write", got)
			}
			r.flush()
			rows := r.tokens.rows()
			if !tt.wantRow {
				if len(rows) != 0 {
					t.Fatalf("rows = %+v, want none", rows)
				}
				return
			}
			want := store.MCPAudit{TokenID: id, Tool: toolAuthenticate, Subject: string(tt.reason), Outcome: outcomeRefused}
			if len(rows) != 1 || rows[0] != want {
				t.Fatalf("rows = %+v, want [%+v]", rows, want)
			}
			if strings.Contains(rows[0].Subject+rows[0].Tool, secret) {
				t.Fatal("a row holds the secret")
			}
		})
	}
}

// The client sees the same answer whatever the reason, and whether or not the
// audit write works.
func TestTheAnswerToARefusedTokenDoesNotChange(t *testing.T) {
	t.Parallel()
	type answer struct {
		code   int
		body   string
		header http.Header
	}
	take := func(rec *httptest.ResponseRecorder) answer {
		return answer{rec.Code, rec.Body.String(), rec.Header().Clone()}
	}
	reasons := []mcpauth.RefusalReason{mcpauth.ReasonUnknown, mcpauth.ReasonRevoked, mcpauth.ReasonExpired}

	var first answer
	for i, reason := range reasons {
		for _, failing := range []bool{false, true} {
			r := newRig(t)
			r.tokens.failAudit = failing
			secret, _ := r.refusedBy(t, reason)
			got := take(r.post(secret, pingBody))
			r.flush()
			if got.code != http.StatusUnauthorized || got.header.Get("WWW-Authenticate") == "" {
				t.Fatalf("%s failing=%v: answer = %d %v", reason, failing, got.code, got.header)
			}
			if i == 0 && !failing {
				first = got
				continue
			}
			if got.code != first.code || got.body != first.body || got.header.Get("WWW-Authenticate") != first.header.Get("WWW-Authenticate") {
				t.Errorf("%s failing=%v: answer %d %q %v differs from %d %q %v", reason, failing,
					got.code, got.body, got.header, first.code, first.body, first.header)
			}
		}
	}
}

// Every reason takes the same step in the hook: one send into the queue. The
// hook cannot tell a row to write from one to skip, that is the drain's job.
func TestTheHookQueuesEveryReasonTheSameWay(t *testing.T) {
	t.Parallel()
	for _, reason := range []mcpauth.RefusalReason{mcpauth.ReasonUnknown, mcpauth.ReasonRevoked, mcpauth.ReasonExpired} {
		t.Run(string(reason), func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			f := mcpauth.Refusal{Reason: reason, TokenID: "1"}
			if reason == mcpauth.ReasonUnknown {
				f.TokenID = ""
			}
			before := len(r.srv.refusals.items)
			if err := r.srv.refusals.hook(httptest.NewRequestWithContext(t.Context(), http.MethodPost, Pattern, nil), f); err != nil {
				t.Fatalf("hook: %v", err)
			}
			if got := len(r.srv.refusals.items) - before; got != 1 {
				t.Fatalf("queued %d, want 1", got)
			}
			if r.srv.DroppedRefusals() != 0 {
				t.Fatal("a refusal was dropped on an empty queue")
			}
		})
	}
}

func TestAFullQueueDropsAndCountsAndNeverBlocks(t *testing.T) {
	t.Parallel()
	var counted atomic.Int64
	r := newRig(t)
	r.srv.refusals.onDrop = func() { counted.Add(1) }
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, Pattern, nil)
	reasons := []mcpauth.RefusalReason{mcpauth.ReasonRevoked, mcpauth.ReasonExpired, mcpauth.ReasonUnknown}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := range refusalQueueSize + 9 {
			_ = r.srv.refusals.hook(req, mcpauth.Refusal{Reason: reasons[i%len(reasons)], TokenID: "1"})
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the hook blocked on a full queue")
	}
	if got := r.srv.DroppedRefusals(); got != 9 {
		t.Errorf("dropped = %d, want 9", got)
	}
	if got := counted.Load(); got != 9 {
		t.Errorf("drop callback ran %d times, want 9", got)
	}

	// The request path is as fast on a full queue and answers the same.
	secret, _ := r.refusedBy(t, mcpauth.ReasonRevoked)
	if rec := r.post(secret, pingBody); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status on a full queue = %d, want 401", rec.Code)
	}
}

// The drain skips a refusal with no token id, whatever its reason, and writes
// every other one.
func TestTheDrainSkipsARefusalWithoutATokenID(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, Pattern, nil)
	for _, f := range []mcpauth.Refusal{
		{Reason: mcpauth.ReasonUnknown},
		{Reason: mcpauth.ReasonRevoked},
		{Reason: mcpauth.ReasonRevoked, TokenID: "3"},
		{Reason: mcpauth.ReasonExpired, TokenID: "4"},
	} {
		_ = r.srv.refusals.hook(req, f)
	}
	r.flush()
	rows := r.tokens.rows()
	if len(rows) != 2 || rows[0].TokenID != 3 || rows[0].Subject != "revoked" || rows[1].TokenID != 4 || rows[1].Subject != "expired" {
		t.Fatalf("rows = %+v, want one for token 3 (revoked) and one for token 4 (expired)", rows)
	}
}

func TestAFailedRefusalWriteIsLoggedAndTheWorkerGoesOn(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	secret, _ := r.refusedBy(t, mcpauth.ReasonRevoked)
	r.tokens.failAudit = true
	r.post(secret, pingBody)
	r.flush()
	r.tokens.mu.Lock()
	r.tokens.failAudit = false
	r.tokens.mu.Unlock()
	r.post(secret, pingBody)
	r.flush()
	if got := len(r.tokens.rows()); got != 1 {
		t.Fatalf("rows = %d, want 1 (the second refusal)", got)
	}
}
