// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package mcp

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file is the only one that speaks MCP. It adapts the official go-sdk
// (ADR 0002) and calls Server.describe and Server.invoke, nothing else.
//
// The SDK runs in its stateless mode with JSON responses: every POST gets a
// temporary session, there is no Mcp-Session-Id, no stream and no state to
// share between two requests. The handler asks for a server per request
// (serverFor), and that server is built from the token of that request.

// instructions is what a client may show its model after initialize.
const instructions = "Tools for the signed in owner's own wish lists: read them, add an item, " +
	"change one or remove one. Nothing here shows or can show what a guest did."

const (
	implName    = "wishlist"
	implVersion = "1"

	methodCall = "tools/call"
	// methodListen is the stream request of protocol 2026-07-28.
	methodListen = "subscriptions/listen"
)

// newHandler builds the SDK handler once. The options are the ones the
// transport needs:
//   - Stateless and JSONResponse: one POST, one JSON answer, no session.
//   - MaxRequestBodyBytes: the 64 KiB cap, answered with 413 by the SDK.
//   - CrossOriginProtection stays nil: the guard in front refuses every
//     request that carries an Origin header.
func (s *Server) newHandler() http.Handler {
	return sdk.NewStreamableHTTPHandler(s.serverFor, &sdk.StreamableHTTPOptions{
		Stateless:           true,
		JSONResponse:        true,
		Logger:              s.logger,
		MaxRequestBodyBytes: maxBody,
	})
}

// serve answers one POST. The guard has authenticated the token by now.
func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	// The SDK accepts a JSON-RPC batch when the request names no protocol
	// version or an older one than 2025-06-18. One HTTP request is one unit
	// of the call budget, so a batch would turn it into many calls. A batch
	// is refused here, before the SDK sees it.
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "unreadable request", http.StatusBadRequest)
		return
	}
	if first := bytes.TrimLeft(body, " \t\r\n"); len(first) > 0 && first[0] == '[' {
		http.Error(w, "batches are not supported", http.StatusBadRequest)
		return
	}
	// Protocol 2026-07-28 adds subscriptions/listen, which the SDK answers
	// with a stream that stays open. This server keeps no stream. The method
	// is read with the SDK's own decoder, so the adapter and the SDK read the
	// method the same way for every body. A decoder from encoding/json would
	// match keys by another rule and could name another method.
	if msg, err := jsonrpc.DecodeMessage(body); err == nil {
		if req, ok := msg.(*jsonrpc.Request); ok && req.Method == methodListen {
			http.Error(w, "streams are not supported", http.StatusBadRequest)
			return
		}
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	s.handler.ServeHTTP(w, r)
}

// serverFor builds the server of one request. The tools are the ones the
// scope of the token allows (describe), and every handler runs invoke with the
// context of this request, which carries the token the guard authenticated.
// The context the SDK passes to a handler is not used: the owner comes from
// the token of the request and from nowhere else.
func (s *Server) serverFor(r *http.Request) *sdk.Server {
	ctx := r.Context()
	srv := sdk.NewServer(&sdk.Implementation{Name: implName, Version: implVersion}, &sdk.ServerOptions{
		Instructions: instructions,
		Logger:       s.logger,
		// The default advertises logging and a tool list that notifies. This
		// server has neither.
		Capabilities: &sdk.ServerCapabilities{Tools: &sdk.ToolCapabilities{}},
	})
	registered := make(map[string]bool)
	for _, d := range s.describe(ctx) {
		registered[d.Name] = true
		srv.AddTool(sdkTool(d), s.handle(ctx, d.Name))
	}
	srv.AddReceivingMiddleware(s.unregistered(ctx, registered))
	return srv
}

// sdkTool maps a description to the SDK's tool. The hints are always sent,
// so a client never falls back to the SDK's default of destructive.
func sdkTool(d toolDescription) *sdk.Tool {
	destructive, openWorld := d.Annotations.Destructive, d.Annotations.OpenWorld
	return &sdk.Tool{
		Name:        d.Name,
		Description: d.Description,
		InputSchema: d.InputSchema,
		Annotations: &sdk.ToolAnnotations{
			ReadOnlyHint:    d.Annotations.ReadOnly,
			DestructiveHint: &destructive,
			IdempotentHint:  d.Annotations.Idempotent,
			OpenWorldHint:   &openWorld,
		},
	}
}

// handle is the handler of one tool. It passes the raw arguments to invoke,
// which decodes them strictly.
func (s *Server) handle(ctx context.Context, name string) sdk.ToolHandler {
	return func(_ context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
		res, err := s.invoke(ctx, name, req.Params.Arguments)
		if err != nil {
			s.logger.ErrorContext(ctx, "mcp call failed", "tool", name, "error", err)
			return nil, errors.New("internal error")
		}
		return sdkResult(res), nil
	}
}

// unregistered sends a call to a tool that is not on this server through
// invoke too. A tool the scope does not allow is refused there with its own
// audit row. A name that is no tool gets a row for "unknown" and then the SDK's
// own answer for an unknown tool.
func (s *Server) unregistered(ctx context.Context, registered map[string]bool) sdk.Middleware {
	return func(next sdk.MethodHandler) sdk.MethodHandler {
		return func(c context.Context, method string, req sdk.Request) (sdk.Result, error) {
			if method != methodCall {
				return next(c, method, req)
			}
			p, ok := req.GetParams().(*sdk.CallToolParamsRaw)
			if !ok || registered[p.Name] {
				return next(c, method, req)
			}
			res, err := s.invoke(ctx, p.Name, p.Arguments)
			switch {
			case errors.Is(err, errUnknownTool):
				return next(c, method, req)
			case err != nil:
				s.logger.ErrorContext(ctx, "mcp call failed", "tool", p.Name, "error", err)
				return nil, errors.New("internal error")
			}
			return sdkResult(res), nil
		}
	}
}

// sdkResult maps a toolResult to the SDK's. The typed value travels twice, as
// JSON text and as structured content, as before.
func sdkResult(res toolResult) *sdk.CallToolResult {
	out := &sdk.CallToolResult{StructuredContent: res.StructuredContent, IsError: res.IsError}
	for _, c := range res.Content {
		out.Content = append(out.Content, &sdk.TextContent{Text: c.Text})
	}
	return out
}
