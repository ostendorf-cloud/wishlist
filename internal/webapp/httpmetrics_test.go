// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package webapp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/govue/metrics"

	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

// scrape returns the text a Prometheus scrape of registry would get.
func scrape(t *testing.T, registry http.Handler) string {
	t.Helper()

	rec := httptest.NewRecorder()
	registry.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("scrape status = %d", rec.Code)
	}
	return rec.Body.String()
}

func TestHTTPMetricsCountByRoutePatternOnly(t *testing.T) {
	t.Parallel()

	registry := metrics.NewRegistry()
	h, err := Handler(Config{
		Store:       ownertest.New(),
		Owner:       func(*http.Request) (int64, bool) { return 1, true },
		Dist:        countingFS(),
		HTTPMetrics: metrics.NewHTTP(registry),
	})
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}

	for _, target := range []string{
		"/api/v1/owner/lists/424242",
		"/api/v1/owner/lists/424243",
		"/s/sharetokensecret",
		"/no/such/path/here",
		"/api/no/such/endpoint",
	} {
		visit(t, h, http.MethodGet, target, nil)
	}

	text := scrape(t, metrics.Handler(registry))
	for _, secret := range []string{"424242", "424243", "sharetokensecret", "no/such"} {
		if strings.Contains(text, secret) {
			t.Errorf("a scrape names %q, a path leaked into a label", secret)
		}
	}
	// The two list requests are one series, labelled by the pattern.
	want := `http_requests_total{method="GET",route="GET /api/v1/owner/lists/{id}",status="404"} 2`
	if !strings.Contains(text, want) {
		t.Errorf("a scrape lacks %q:\n%s", want, text)
	}
	if !strings.Contains(text, `route="/api/"`) {
		t.Errorf("a scrape lacks the /api/ catch all route:\n%s", text)
	}
	if !strings.Contains(text, `route="/"`) {
		t.Errorf("a scrape lacks the SPA catch all route:\n%s", text)
	}
}

func TestHTTPMetricsAreOptional(t *testing.T) {
	t.Parallel()

	h, err := Handler(Config{
		Store: ownertest.New(),
		Owner: func(*http.Request) (int64, bool) { return 1, true },
		Dist:  countingFS(),
	})
	if err != nil {
		t.Fatalf("Handler: %v", err)
	}
	if rec := visit(t, h, http.MethodGet, "/", nil); rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}
