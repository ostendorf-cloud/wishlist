// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package webapp

import (
	"net/http"
	"testing"
	"testing/fstest"

	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// probeMCP stands in for the MCP endpoint: one POST route that answers 200.
type probeMCP struct{}

func (probeMCP) Register(mux *http.ServeMux, wrap func(http.Handler) http.Handler) {
	mux.Handle("POST /mcp", wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))
}

func mcpHandler(t *testing.T, auth Auth, routes MCPRoutes) http.Handler {
	t.Helper()
	h, err := Handler(Config{
		Store: ownertest.New(),
		MCP:   routes,
		Owner: func(*http.Request) (int64, bool) { return 1, true },
		Auth:  auth,
		Dist:  fstest.MapFS{"index.html": {Data: []byte("<html>spa</html>")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// A bearer client has no cookie and no CSRF token, so the endpoint sits
// outside both checks. The token check is the endpoint's own.
func TestTheMCPRouteSkipsTheSessionAndTheCSRFCheck(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		header map[string]string
	}{
		{"no cookie", nil},
		{"a session cookie", map[string]string{"Cookie": "__Host-session=anything"}},
		{"a cross site origin", map[string]string{"Origin": "https://evil.example"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			auth := &countingAuth{}
			h := mcpHandler(t, auth, probeMCP{})
			rec := serve(t, h, "POST", "/mcp", "{}", tt.header)
			if rec.Code != http.StatusOK {
				t.Fatalf("POST /mcp = %d %s, want it to reach the endpoint", rec.Code, rec.Body)
			}
			if n := auth.sessions.Load(); n != 0 {
				t.Errorf("the session was read %d times for a bearer route", n)
			}
		})
	}
}

func TestWithoutMCPThereIsNoEndpoint(t *testing.T) {
	t.Parallel()
	h := mcpHandler(t, nil, nil)
	if rec := serve(t, h, "POST", "/mcp", "{}", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("POST /mcp = %d, want 404", rec.Code)
	}
}
