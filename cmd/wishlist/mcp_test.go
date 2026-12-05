// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/mcp"
	"github.com/ostendorf-cloud/wishlist/internal/store"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// noTokens knows no token. The embedded interfaces stay nil: a call that
// reaches them is a wiring fault and panics the test.
type noTokens struct{ mcp.Tokens }

func (noTokens) TokenByHash(context.Context, []byte) (store.MCPToken, error) {
	return store.MCPToken{}, store.ErrNotFound
}

type noOwner struct{ mcp.Owner }

func mcpDeps(withMCP bool) handlerDeps {
	d := handlerDeps{
		owners:   ownertest.New(),
		accounts: accounts.New(newFakeBackend()),
		cfg:      config.Config{RegistrationOpen: true, Operator: testOperator},
	}
	if withMCP {
		d.mcpOwner = noOwner{}
		d.mcpTokens = noTokens{}
	}
	return d
}

func TestTheRefusalWorkerStartsWithTheEndpointOnly(t *testing.T) {
	for _, withMCP := range []bool{false, true} {
		started := 0
		d := mcpDeps(withMCP)
		d.mcpWorker = func(run func(context.Context)) {
			if run == nil {
				t.Error("the worker got no run function")
			}
			started++
		}
		if _, err := webappConfig(slog.New(slog.DiscardHandler), d); err != nil {
			t.Fatalf("webappConfig() error = %v", err)
		}
		if want := map[bool]int{false: 0, true: 1}[withMCP]; started != want {
			t.Errorf("withMCP=%v: workers started = %d, want %d", withMCP, started, want)
		}
	}
}

func TestTheMCPEndpointIsWiredBehindTheToken(t *testing.T) {
	tests := []struct {
		name       string
		withMCP    bool
		header     map[string]string
		wantStatus int
	}{
		{"off without the store sides", false, nil, http.StatusNotFound},
		{"no token", true, nil, http.StatusUnauthorized},
		{"an unknown token", true, map[string]string{"Authorization": "Bearer wlt_unknown"}, http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, err := buildHandler(slog.New(slog.DiscardHandler), mcpDeps(tt.withMCP))
			if err != nil {
				t.Fatalf("buildHandler() error = %v", err)
			}
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/mcp", strings.NewReader("{}"))
			for k, v := range tt.header {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("POST /mcp = %d %s, want %d", rec.Code, rec.Body, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusUnauthorized && rec.Header().Get("WWW-Authenticate") == "" {
				t.Error("a 401 carries no WWW-Authenticate header")
			}
		})
	}
}
