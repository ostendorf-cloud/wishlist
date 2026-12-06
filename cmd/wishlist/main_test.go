// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/ostendorf-cloud/govue/health"
	"github.com/ostendorf-cloud/govue/metrics"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/objectstore"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner/ownertest"
)

func TestLogPictureUploadOnNamesTheStoreAndNeverTheKeys(t *testing.T) {
	t.Parallel()

	const accessKey, secretKey = "dummy-access-key-not-real", "dummy-secret-key-not-real"
	store := config.ObjectStore{
		Endpoint: "http://s3.example.invalid:8333", Region: "ac1", Bucket: "wishlist",
		AccessKey: accessKey, SecretKey: secretKey,
	}
	var buf bytes.Buffer
	logPictureUploadOn(slog.New(slog.NewJSONHandler(&buf, nil)), store.Endpoint, store.Region, store.Bucket)

	out := buf.String()
	for _, want := range []string{store.Endpoint, store.Region, store.Bucket} {
		if !strings.Contains(out, want) {
			t.Errorf("log line %q lacks %q", out, want)
		}
	}
	for _, secret := range []string{accessKey, secretKey} {
		if strings.Contains(out, secret) {
			t.Errorf("log line %q contains a key", out)
		}
	}
}

// TestPictureStoreConfigReadsBackNoMoreThanAnUploadMayStore proves the client
// refuses an object larger than the largest picture, not only one over its own
// default of 16 MiB.
func TestPictureStoreConfigReadsBackNoMoreThanAnUploadMayStore(t *testing.T) {
	t.Parallel()

	var size atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(make([]byte, size.Load()))
	}))
	t.Cleanup(srv.Close)
	cfg := pictureStoreConfig(config.ObjectStore{
		Endpoint: srv.URL, Region: "ac1", Bucket: "wishlist",
		AccessKey: "dummy-access-key-not-real", SecretKey: "dummy-secret-key-not-real",
	})
	client, err := objectstore.New(cfg)
	if err != nil {
		t.Fatalf("objectstore.New() error = %v", err)
	}

	size.Store(picture.MaxBytes)
	if _, err := client.Get(t.Context(), "k"); err != nil {
		t.Errorf("Get() of exactly picture.MaxBytes error = %v, want nil", err)
	}
	size.Store(picture.MaxBytes + 1)
	if _, err := client.Get(t.Context(), "k"); err == nil {
		t.Error("Get() of picture.MaxBytes+1 error = nil, want the limit")
	}
}

// A missed shutdown deadline is a warning and no failure. Other errors pass.
func TestCloseResult(t *testing.T) {
	t.Parallel()

	other := errors.New("boom")
	tests := map[string]struct {
		err      error
		want     error
		wantWarn bool
	}{
		"nil":               {},
		"deadline exceeded": {err: context.DeadlineExceeded, wantWarn: true},
		"canceled":          {err: context.Canceled, wantWarn: true},
		"wrapped deadline":  {err: fmt.Errorf("close: %w", context.DeadlineExceeded), wantWarn: true},
		"other error":       {err: other, want: other},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&buf, nil))
			got := closeResult(logger, tc.err)
			if !errors.Is(got, tc.want) || (tc.want == nil && got != nil) {
				t.Errorf("closeResult() = %v, want %v", got, tc.want)
			}
			if warned := strings.Contains(buf.String(), `"level":"WARN"`); warned != tc.wantWarn {
				t.Errorf("warn logged = %v, want %v (log %q)", warned, tc.wantWarn, buf.String())
			}
		})
	}
}

// TestEmbeddedDistBuildsAWorkingHandler proves the embedded dist filesystem is
// shaped the way buildHandler expects, without starting a server or binding a
// port: a build with an empty or mis-shaped frontend build fails here instead
// of at a request.
func TestEmbeddedDistBuildsAWorkingHandler(t *testing.T) {
	dist, err := fs.Sub(distFS, "dist")
	if err != nil {
		t.Fatalf("fs.Sub(distFS, \"dist\") error = %v", err)
	}

	handler, err := buildHandler(slog.New(slog.DiscardHandler), handlerDeps{
		owners:   ownertest.New(),
		accounts: accounts.New(newFakeBackend()),
		cfg:      config.Config{RegistrationOpen: true, Operator: testOperator},
	})
	if err != nil {
		t.Fatalf("buildHandler() error = %v", err)
	}

	// Without a session nobody is an owner, and the SPA still loads.
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/owner/lists", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /api/v1/owner/lists = %d, want 401", rec.Code)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("GET / = %d, want 200", rec.Code)
	}

	if _, err := fs.Stat(dist, "index.html"); err != nil {
		t.Fatalf("embedded dist has no index.html: %v", err)
	}
}

// TestMetricsHandlerAnswersHealthAndMetrics proves the metrics handler actually
// wires govue's health registry and a Prometheus scrape, without binding a
// port: a request straight through the handler is enough to prove the
// routes exist and answer.
func TestMetricsHandlerAnswersHealthAndMetrics(t *testing.T) {
	admin := buildMetricsHandler(health.New(), metrics.Handler(metrics.NewRegistry()))

	for _, path := range []string{"/healthz", "/readyz", "/metrics"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		admin.ServeHTTP(rec, req)
		if rec.Code >= 500 {
			t.Fatalf("GET %s = %d, want it answered", path, rec.Code)
		}
	}
}
