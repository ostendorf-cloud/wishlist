// SPDX-License-Identifier: Apache-2.0

package httpserver_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/wishlist/internal/httpserver"
)

type pinger struct{ err error }

func (p pinger) Ping(context.Context) error { return p.err }

func TestMetricsPortServesProbesAndMetrics(t *testing.T) {
	t.Parallel()
	lc := httpserver.NewLifecycle()
	m := httpserver.NewMetrics()
	db := &pinger{}
	h := httpserver.NewMetricsHandler(m, db, lc)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
		return rec
	}

	if rec := get("/healthz"); rec.Code != http.StatusOK {
		t.Errorf("healthz = %d", rec.Code)
	}
	if rec := get("/readyz"); rec.Code != http.StatusOK {
		t.Errorf("readyz with a live database = %d", rec.Code)
	}
	if rec := get("/metrics"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "go_goroutines") {
		t.Errorf("metrics = %d", rec.Code)
	}

	db.err = errors.New("down")
	if rec := get("/readyz"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("readyz with a broken database = %d, want 503", rec.Code)
	}
	db.err = nil
	lc.Begin()
	if rec := get("/readyz"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("readyz while shutting down = %d, want 503", rec.Code)
	}
	if rec := get("/healthz"); rec.Code != http.StatusOK {
		t.Errorf("healthz while shutting down = %d, want 200: the process still lives", rec.Code)
	}
}
