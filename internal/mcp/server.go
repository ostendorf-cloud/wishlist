// SPDX-License-Identifier: Apache-2.0

// Package mcp serves the Model Context Protocol on /api/mcp, behind the API tokens of an owner. A
// client reads the lists and wishes of the owner, and with a token of the scope write it changes them.
//
// The endpoint is as blind as the rest of the owner side: it never learns what guests took or
// pledged. The package calls the owner service, which holds no guest query, and imports nothing of
// the guest side except the SDK, the owner service, the sign-in package and the token queries of
// sqlcgen. No tool result names a reservation or a pledge, and the schemas of the tools are checked
// for it. Tests in package blindness enforce all of it.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/owner"
)

const serverName = "wishlist"

// Options configures a Server.
type Options struct {
	Owner  *owner.Service
	Q      *sqlcgen.Queries
	Logger *slog.Logger
	// Refused counts the calls refused for a valid token. Nil counts nothing.
	Refused interface{ Inc() }
	// Version is the version the server reports to a client.
	Version string
	// Now is the clock. It is time.Now when nil.
	Now func() time.Time
}

// Server is the MCP server of the wishlist. It holds no state of a client: every request is served on
// its own, so any replica can answer any request.
type Server struct {
	opts Options
	sdk  *sdk.Server
	// writeTools holds the names of the tools that change data. A token of the scope read may not call them.
	writeTools map[string]bool
}

// NewServer builds the server and registers its tools.
func NewServer(opts Options) *Server {
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Version == "" {
		opts.Version = "dev"
	}
	s := &Server{opts: opts, writeTools: map[string]bool{}}
	s.sdk = sdk.NewServer(&sdk.Implementation{Name: serverName, Version: opts.Version}, &sdk.ServerOptions{
		Instructions: "Reads and changes the lists and wishes of one owner. A token of the scope read has the read tools only.",
	})
	s.registerTools()
	s.sdk.AddReceivingMiddleware(s.hideWriteTools)
	return s
}

// hideWriteTools removes the write tools from the list that a token of the scope read gets. A call to
// one of them is refused and audited all the same.
func (s *Server) hideWriteTools(next sdk.MethodHandler) sdk.MethodHandler {
	return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
		res, err := next(ctx, method, req)
		if err != nil || method != "tools/list" {
			return res, err
		}
		list, ok := res.(*sdk.ListToolsResult)
		ti, signedIn := tokenFrom(ctx)
		if !ok || !signedIn || ti.CanWrite() {
			return res, nil
		}
		kept := make([]*sdk.Tool, 0, len(list.Tools))
		for _, t := range list.Tools {
			if !s.writeTools[t.Name] {
				kept = append(kept, t)
			}
		}
		out := *list
		out.Tools = kept
		return &out, nil
	}
}

// ToolSchemas returns the definition of every tool as a client reads it: the name and the input and
// output schemas as JSON. The blindness guard walks them.
func ToolSchemas() (map[string][]byte, error) {
	srv := NewServer(Options{})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	serverTransport, clientTransport := sdk.NewInMemoryTransports()
	serverSession, err := srv.sdk.Connect(ctx, serverTransport, nil)
	if err != nil {
		return nil, fmt.Errorf("connect the server: %w", err)
	}
	defer func() { _ = serverSession.Close() }()
	client := sdk.NewClient(&sdk.Implementation{Name: "schemas", Version: "0"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		return nil, fmt.Errorf("connect the client: %w", err)
	}
	defer func() { _ = session.Close() }()

	out := map[string][]byte{}
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			return nil, fmt.Errorf("list the tools: %w", err)
		}
		raw, err := json.Marshal(map[string]any{"inputSchema": tool.InputSchema, "outputSchema": tool.OutputSchema})
		if err != nil {
			return nil, fmt.Errorf("marshal the schemas of %s: %w", tool.Name, err)
		}
		out[tool.Name] = raw
	}
	return out, nil
}
