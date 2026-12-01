// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/ostendorf-cloud/govue/mcpauth"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// A token the guard refuses (revoked or expired) leaves one mcp_audit row. The
// guard calls the hook inside the request, so the hook only hands the refusal
// to a bounded queue, and a worker (Server.Run) writes the row.

const (
	// toolAuthenticate is the tool column of the row of a refused token. It is
	// no tool of the table, so it never collides with a call. The subject
	// column holds the reason and the outcome is outcomeRefused.
	toolAuthenticate = "authenticate"

	// refusalQueueSize bounds the refusals waiting for the worker. A refusal
	// that finds the queue full is dropped and counted, never waited for.
	refusalQueueSize = 256
	// refusalWriteTimeout bounds one row write of the worker.
	refusalWriteTimeout = 5 * time.Second
	// refusalDrainTimeout bounds how long Run keeps writing after its context
	// ended.
	refusalDrainTimeout = 5 * time.Second
)

// refusalQueue holds the refusals between the hook and the worker.
type refusalQueue struct {
	items  chan mcpauth.Refusal
	tokens Tokens
	logger *slog.Logger
	// onDrop is called once for every dropped refusal. Nil is allowed.
	onDrop  func()
	dropped atomic.Uint64
}

func newRefusalQueue(tokens Tokens, logger *slog.Logger, onDrop func()) *refusalQueue {
	return &refusalQueue{items: make(chan mcpauth.Refusal, refusalQueueSize), tokens: tokens, logger: logger, onDrop: onDrop}
}

// hook is the guard's Config.OnRefusal. It does the same for every reason:
// one non blocking send. It never looks at the reason or at the request, so
// its run time says nothing about what was refused, and it holds neither the
// secret nor the hash, which the guard does not give it.
func (q *refusalQueue) hook(_ *http.Request, f mcpauth.Refusal) error {
	select {
	case q.items <- f:
	default:
		q.dropped.Add(1)
		if q.onDrop != nil {
			q.onDrop()
		}
	}
	return nil
}

// run writes the queued refusals until ctx ends, then writes what is left
// within refusalDrainTimeout.
func (q *refusalQueue) run(ctx context.Context) {
	for {
		select {
		case f := <-q.items:
			q.write(ctx, f)
		case <-ctx.Done():
			q.drain(ctx)
			return
		}
	}
}

func (q *refusalQueue) drain(ctx context.Context) {
	deadline := time.Now().Add(refusalDrainTimeout)
	for time.Now().Before(deadline) {
		select {
		case f := <-q.items:
			q.write(ctx, f)
		default:
			return
		}
	}
}

// write records one refusal. A refusal with no token id writes nothing: the
// guard sends an empty id for a token it did not find (reason unknown), and a
// later reason of that kind (a blocked client) has none either. The filter is
// here and not in the hook, so the hook does the same work for every reason.
// An unknown secret has no token to name, and a row per guess would let a
// client fill the table.
func (q *refusalQueue) write(ctx context.Context, f mcpauth.Refusal) {
	if f.TokenID == "" {
		return
	}
	id, err := parseID(f.TokenID)
	if err != nil {
		q.logger.ErrorContext(ctx, "mcp refusal audit skipped", "error", err)
		return
	}
	// The write outlives a cancelled ctx, so a shutdown still records the
	// refusals that were queued before it.
	wctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), refusalWriteTimeout)
	defer cancel()
	row := store.MCPAudit{TokenID: id, Tool: toolAuthenticate, Subject: string(f.Reason), Outcome: outcomeRefused}
	if err := q.tokens.RecordAudit(wctx, row); err != nil {
		q.logger.ErrorContext(ctx, "mcp refusal audit failed", "reason", string(f.Reason), "error", err)
	}
}

// Run writes the audit rows of refused tokens until ctx ends and then writes
// the rows still queued, for at most five seconds. The wiring starts it once
// and waits for it before the database closes. Without it the queue fills and
// drops.
func (s *Server) Run(ctx context.Context) { s.refusals.run(ctx) }

// DroppedRefusals is the number of refusals dropped because the queue was full.
func (s *Server) DroppedRefusals() uint64 { return s.refusals.dropped.Load() }
