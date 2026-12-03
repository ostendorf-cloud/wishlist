// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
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
		secret, tokenID = r.mintToken(t, ownerA, "read")
		if err := r.srv.Tokens().Revoke(context.Background(), ownerA, tokenID); err != nil {
			t.Fatal(err)
		}
		return secret, tokenID
	case mcpauth.ReasonExpired:
		secret, tokenID = r.mintToken(t, ownerA, "read")
		r.clock = r.clock.Add(48 * time.Hour)
		return secret, tokenID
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
			// One token each, so the bound of a token does not drop any.
			_ = r.srv.refusals.hook(req, mcpauth.Refusal{Reason: reasons[i%len(reasons)], TokenID: strconv.Itoa(i + 1)})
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

// A token has the bound of its tool calls for its refusal rows: callBurst a
// minute, from the same limiter and the same clock. A refusal over it is
// counted and never queued, another token is not touched, and the bound
// refills with the clock.
func TestRefusalRowsHaveTheBoundOfToolCalls(t *testing.T) {
	t.Parallel()
	var limited atomic.Int64
	r := newRig(t)
	r.srv.refusals.onLimit = func() { limited.Add(1) }
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, Pattern, nil)
	refuse := func(id string) {
		t.Helper()
		if err := r.srv.refusals.hook(req, mcpauth.Refusal{Reason: mcpauth.ReasonRevoked, TokenID: id}); err != nil {
			t.Fatalf("hook: %v", err)
		}
	}

	const over = 7
	for range callBurst + over {
		refuse("5")
	}
	if got := len(r.srv.refusals.items); got != callBurst {
		t.Fatalf("queued = %d, want %d", got, callBurst)
	}
	if got := r.srv.LimitedRefusals(); got != over {
		t.Errorf("limited = %d, want %d", got, over)
	}
	if got := limited.Load(); got != over {
		t.Errorf("limit callback ran %d times, want %d", got, over)
	}
	if got := r.srv.DroppedRefusals(); got != 0 {
		t.Errorf("dropped = %d, want 0: the queue was not full", got)
	}

	// Another token has its own bound.
	refuse("6")
	if got := len(r.srv.refusals.items); got != callBurst+1 {
		t.Errorf("queued after another token = %d, want %d", got, callBurst+1)
	}

	// The bound refills at the pace of the tool calls.
	r.clock = r.clock.Add(callPer)
	refuse("5")
	if got := len(r.srv.refusals.items); got != callBurst+2 {
		t.Errorf("queued after a minute = %d, want %d", got, callBurst+2)
	}

	r.flush()
	if got := len(r.tokens.rows()); got != callBurst+2 {
		t.Errorf("rows = %d, want %d", got, callBurst+2)
	}
}

// The same bound holds through the guard: a request with a revoked token goes
// through the hook once.
func TestARefusedRequestSpendsFromTheBoundOfItsToken(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	secret, _ := r.refusedBy(t, mcpauth.ReasonRevoked)
	// Every refusal spends from the failure budget of its address, and an
	// empty budget blocks the address before the token is read. Each request
	// comes from its own address, so the bound of the token is the one limit.
	for i := range callBurst + 3 {
		r.postFrom("192.0.2."+strconv.Itoa(i+1)+":4000", secret, pingBody)
	}
	if got := r.srv.LimitedRefusals(); got != 3 {
		t.Errorf("limited = %d, want 3", got)
	}
	r.flush()
	if got := len(r.tokens.rows()); got != callBurst {
		t.Errorf("rows = %d, want %d", got, callBurst)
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
		{Reason: mcpauth.ReasonBlocked},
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

// hangingTokens never finishes a row write on its own: it waits for the
// context of the write, like a database that does not answer.
type hangingTokens struct {
	Tokens
	started chan struct{}
}

func (h hangingTokens) RecordAudit(ctx context.Context, _ store.MCPAudit) error {
	select {
	case h.started <- struct{}{}:
	default:
	}
	<-ctx.Done()
	return ctx.Err()
}

// Run returns within the drain timeout of the end of its context, also when a
// write is in flight at that moment and has a longer timeout of its own.
func TestRunEndsWithinTheDrainTimeoutEvenWithAWriteInFlight(t *testing.T) {
	t.Parallel()
	const (
		drain = 150 * time.Millisecond
		write = 10 * time.Second
	)
	tokens := hangingTokens{Tokens: newFakeTokens(), started: make(chan struct{}, 1)}
	q := newRefusalQueue(tokens, slog.New(slog.DiscardHandler), nil, nil, nil)
	q.drainTimeout, q.writeTimeout = drain, write
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, Pattern, nil)
	for _, id := range []string{"1", "2", "3"} {
		_ = q.hook(req, mcpauth.Refusal{Reason: mcpauth.ReasonRevoked, TokenID: id})
	}

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		q.run(ctx)
	}()
	select {
	case <-tokens.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the worker never started a write")
	}
	cancelled := time.Now()
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("run did not return: the write in flight is not bounded")
	}
	if took := time.Since(cancelled); took > drain+drain {
		t.Errorf("run returned %v after the context ended, want about %v", took, drain)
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
