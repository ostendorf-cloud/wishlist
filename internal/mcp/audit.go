// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"context"
	"errors"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/problem"
	"github.com/ostendorf-cloud/wishlist/internal/token"
)

// The reasons a call is refused for a valid token.
const (
	reasonScope        = "scope"
	reasonNotFound     = "not_found"
	reasonInvalidInput = "invalid_input"
	reasonLimit        = "limit"
)

// refuse writes the refusal of a call to the audit of the owner. It keeps the time, the token, the
// tool and the reason, and never the arguments or the content of a wish. A failure to write is logged
// and does not change the answer of the call.
func (s *Server) refuse(ctx context.Context, tool, reason string) {
	sess, ok := auth.SessionFrom(ctx)
	ti, hasToken := tokenFrom(ctx)
	if !ok || !hasToken || s.opts.Q == nil {
		return
	}
	if s.opts.Refused != nil {
		s.opts.Refused.Inc()
	}
	id, err := token.NewID()
	if err != nil {
		s.opts.Logger.ErrorContext(ctx, "audit a refused call", "error", err)
		return
	}
	now := s.opts.Now()
	err = s.opts.Q.CreateMcpRefusal(ctx, sqlcgen.CreateMcpRefusalParams{
		ID: id, OwnerID: sess.OwnerID, TokenID: &ti.ID, TokenName: ti.Name, Tool: tool, Reason: reason, Now: now,
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		s.opts.Logger.ErrorContext(ctx, "audit a refused call", "error", err)
	}
}

// reasonByCode maps the codes of a refusal to its reason. A code that is not in it is a failure of the
// server, not a refusal.
var reasonByCode = map[gen.ErrorCode]string{
	gen.NotFound:         reasonNotFound,
	gen.ValidationFailed: reasonInvalidInput,
	gen.Conflict:         reasonLimit,
	gen.RateLimited:      reasonLimit,
	gen.PayloadTooLarge:  reasonLimit,
}

// reasonOf says why the owner service refused a call, or "" when it did not refuse but failed.
func reasonOf(err error) string {
	var p *problem.Error
	if !errors.As(err, &p) {
		return ""
	}
	return reasonByCode[p.Code]
}
