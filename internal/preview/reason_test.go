// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestReasonOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"blocked address", fmt.Errorf("dial: %w", ErrBlocked), ReasonUnreachable},
		{"blocked address inside a timeout error", fmt.Errorf("%w: %w", ErrBlocked, context.DeadlineExceeded), ReasonUnreachable},
		{"invalid address", ErrInvalidURL, ReasonUnreachable},
		{"redirect refused", ErrRedirect, ReasonUnreachable},
		{"refused connection", &net.OpError{Op: "dial", Err: errors.New("connection refused")}, ReasonUnreachable},
		{"name that does not resolve", &net.DNSError{Err: "no such host", Name: "shop.example", IsNotFound: true}, ReasonUnreachable},
		{"deadline", context.DeadlineExceeded, ReasonTimeout},
		{"dial timeout", &net.OpError{Op: "dial", Err: os.ErrDeadlineExceeded}, ReasonTimeout},
		{"name lookup timeout", &net.DNSError{Err: "i/o timeout", IsTimeout: true}, ReasonTimeout},
		{"status", fmt.Errorf("%w: 404", ErrStatus), ReasonStatus},
		{"content type", fmt.Errorf("%w: %q", ErrContentType, "image/png"), ReasonNotAPage},
		{"anything else", errors.New("boom"), ReasonFailed},
		{"cancelled", context.Canceled, ReasonFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ReasonOf(tt.err); got != tt.want {
				t.Errorf("ReasonOf(%v) = %q, want %q", tt.err, got, tt.want)
			}
		})
	}
}

// A blocked address and a closed port are one reason, so the answer does not
// tell an internal host from a port nobody listens on.
func TestReasonOfARealFetch(t *testing.T) {
	t.Parallel()

	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/missing":
			http.NotFound(w, r)
		case "/image":
			w.Header().Set("Content-Type", "image/png")
		case "/silent":
			<-r.Context().Done()
		}
	}))
	t.Cleanup(page.Close)

	closed := httptest.NewServer(http.NotFoundHandler())
	closedURL := closed.URL
	closed.Close()

	tests := []struct {
		name    string
		fetcher *Fetcher
		link    string
		want    string
	}{
		{"error status", serverFetcher(t, page, Config{}), page.URL + "/missing", ReasonStatus},
		{"not a page", serverFetcher(t, page, Config{}), page.URL + "/image", ReasonNotAPage},
		{"slow shop", serverFetcher(t, page, Config{Timeout: 150 * time.Millisecond}), page.URL + "/silent", ReasonTimeout},
		{"closed port", serverFetcher(t, closedHandle(t, closedURL), Config{}), closedURL + "/", ReasonUnreachable},
		{"blocked address", New(Config{}), "http://127.0.0.1:80/", ReasonUnreachable},
		{"blocked metadata address", New(Config{}), "http://169.254.169.254/latest/meta-data/", ReasonUnreachable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, err := tt.fetcher.Preview(ctx, tt.link)
			if err == nil {
				t.Fatalf("Preview(%q) succeeded, want a failure", tt.link)
			}
			if got := ReasonOf(err); got != tt.want {
				t.Errorf("ReasonOf(%v) = %q, want %q", err, got, tt.want)
			}
		})
	}
}

// closedHandle stands in for the server that was closed: serverFetcher needs
// its address to allow the loopback port, and that is all it reads.
func closedHandle(t *testing.T, address string) *httptest.Server {
	t.Helper()
	return &httptest.Server{URL: address}
}
