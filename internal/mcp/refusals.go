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
	"github.com/ostendorf-cloud/govue/ratelimit"

	"github.com/ostendorf-cloud/wishlist/internal/store"
)

// A token the guard refuses (revoked or expired) leaves one mcp_audit row. The
// guard calls the hook inside the request, so the hook only hands the refusal
// to a bounded queue, and a worker (Server.Run) writes the row. A token has the
// same bound for these rows as for its tool call rows: 60 per minute, from the
// same limiter (see the hook).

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
	// ended. It covers the write in flight at that moment too.
	refusalDrainTimeout = 5 * time.Second
)

// refusalQueue holds the refusals between the hook and the worker.
type refusalQueue struct {
	items  chan mcpauth.Refusal
	tokens Tokens
	logger *slog.Logger
	// perToken is the limiter of the tool calls of a token, keyed by token id
	// like the guard keys it. A refused token makes no tool call, so the
	// refusal rows and the call rows of one token share one bound.
	perToken *ratelimit.Limiter
	// writeTimeout and drainTimeout are refusalWriteTimeout and
	// refusalDrainTimeout. A test shortens them.
	writeTimeout time.Duration
	drainTimeout time.Duration
	// onDrop is called once for every refusal dropped by a full queue, and
	// onLimit once for every refusal over the bound of its token. Nil is
	// allowed for both.
	onDrop  func()
	onLimit func()
	dropped atomic.Uint64
	limited atomic.Uint64
}

func newRefusalQueue(tokens Tokens, logger *slog.Logger, perToken *ratelimit.Limiter, onDrop, onLimit func()) *refusalQueue {
	return &refusalQueue{
		items: make(chan mcpauth.Refusal, refusalQueueSize), tokens: tokens, logger: logger,
		perToken: perToken, onDrop: onDrop, onLimit: onLimit,
		writeTimeout: refusalWriteTimeout, drainTimeout: refusalDrainTimeout,
	}
}

// hook is the guard's Config.OnRefusal. It does the same for every reason:
// one bucket take and one non blocking send. It never looks at the reason or
// at the request, so its run time says nothing about what was refused, and it
// holds neither the secret nor the hash, which the guard does not give it.
//
// A refusal over the bound of its token (60 a minute, the limit of the tool
// calls) is counted and never queued, so one token cannot fill the queue or
// the table. An unknown secret has an empty token id and shares one bucket,
// which only keeps guesses out of the queue: the drain would skip them.
func (q *refusalQueue) hook(_ *http.Request, f mcpauth.Refusal) error {
	if q.perToken != nil && !q.perToken.Allow(f.TokenID) {
		q.limited.Add(1)
		if q.onLimit != nil {
			q.onLimit()
		}
		return nil
	}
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

// run writes the queued refusals until ctx ends, then writes what is left.
// Every write, the one in flight when ctx ends included, runs under a context
// that ends drainTimeout after ctx did, so run returns within drainTimeout of
// that moment. The writes outlive the cancelled ctx for that long, so a
// shutdown still records the refusals queued before it.
func (q *refusalQueue) run(ctx context.Context) {
	wctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	stop := context.AfterFunc(ctx, func() { time.AfterFunc(q.drainTimeout, cancel) })
	defer stop()
	for {
		select {
		case f := <-q.items:
			q.write(wctx, f)
		case <-ctx.Done():
			q.drain(wctx)
			return
		}
	}
}

// drain writes what is queued until the queue is empty or wctx ends.
func (q *refusalQueue) drain(wctx context.Context) {
	for wctx.Err() == nil {
		select {
		case f := <-q.items:
			q.write(wctx, f)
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
	wctx, cancel := context.WithTimeout(ctx, q.writeTimeout)
	defer cancel()
	row := store.MCPAudit{TokenID: id, Tool: toolAuthenticate, Subject: string(f.Reason), Outcome: outcomeRefused}
	if err := q.tokens.RecordAudit(wctx, row); err != nil {
		q.logger.ErrorContext(ctx, "mcp refusal audit failed", "reason", string(f.Reason), "error", err)
	}
}

// Run writes the audit rows of refused tokens until ctx ends and then writes
// the rows still queued. It returns at most five seconds after ctx ended, a
// write in flight included. The wiring starts it once and waits for it before
// the database closes. Without it the queue fills and drops.
func (s *Server) Run(ctx context.Context) { s.refusals.run(ctx) }

// DroppedRefusals is the number of refusals dropped because the queue was full.
func (s *Server) DroppedRefusals() uint64 { return s.refusals.dropped.Load() }

// LimitedRefusals is the number of refusals left unrecorded because their
// token was over its bound of 60 a minute.
func (s *Server) LimitedRefusals() uint64 { return s.refusals.limited.Load() }
