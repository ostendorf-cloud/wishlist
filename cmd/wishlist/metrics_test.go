// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/govue/metrics"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/usage"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// TestBusinessEventsAndRequestsReachTheScrape wires the metrics the way run
// does and drives a signup and a new list through the real handler.
func TestBusinessEventsAndRequestsReachTheScrape(t *testing.T) {
	t.Parallel()

	registry := metrics.NewRegistry()
	events := usage.New(func(name, help string) func() {
		return metrics.NewCounter(registry, name, help)
	})
	h, err := buildHandler(slog.New(slog.DiscardHandler), handlerDeps{
		owners:      events.Owner(ownertest.New()),
		accounts:    accounts.New(events.Accounts(newFakeBackend())),
		cfg:         config.Config{RegistrationOpen: true, AllowPlainHTTP: true, Operator: testOperator},
		httpMetrics: metrics.NewHTTP(registry),
	})
	if err != nil {
		t.Fatal(err)
	}

	b := newBrowser(t, h)
	secret, rec := b.signup(testLogin)
	if rec.Code != http.StatusCreated {
		t.Fatalf("signup = %d %s", rec.Code, rec.Body)
	}
	if rec := b.post("/confirm", testLogin, testPassword, codeAt(t, secret, time.Now())); rec.Code != http.StatusOK {
		t.Fatalf("confirm = %d %s", rec.Code, rec.Body)
	}
	if rec := b.do(http.MethodPost, "/api/v1/owner/lists", map[string]any{"title": "Birthday"}, b.token()); rec.Code != http.StatusCreated {
		t.Fatalf("create list = %d %s", rec.Code, rec.Body)
	}

	scrape := httptest.NewRecorder()
	metrics.Handler(registry).ServeHTTP(scrape,
		httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	text := scrape.Body.String()
	for _, want := range []string{
		"wishlist_accounts_created_total 1\n",
		"wishlist_lists_created_total 1\n",
		`http_requests_total{method="POST",route="POST /api/v1/owner/lists",status="201"} 1`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("a scrape lacks %q:\n%s", want, text)
		}
	}
}
