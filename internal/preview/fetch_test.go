// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// serverFetcher returns a Fetcher that may connect to the loopback address of
// srv and nowhere else: every other address, and every other port, goes
// through the real guard. httptest listens on loopback, which the real guard
// refuses by design.
func serverFetcher(t *testing.T, srv *httptest.Server, cfg Config) *Fetcher {
	t.Helper()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	port := u.Port()
	control := func(network, address string, c syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(address)
		if err == nil && ap.Addr().IsLoopback() && fmt.Sprint(ap.Port()) == port {
			return nil
		}
		return guardControl(network, address, c)
	}
	return newFetcher(cfg, control)
}

func writeHTML(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprint(w, body)
}

func TestFetch(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/page":
			if r.Header.Get("User-Agent") != DefaultUserAgent {
				http.Error(w, "no agent", http.StatusBadRequest)
				return
			}
			writeHTML(w, "<title>Lamp</title>")
		case "/moved":
			http.Redirect(w, r, "/page", http.StatusFound)
		case "/missing":
			http.NotFound(w, r)
		case "/denied":
			http.Error(w, "bots are not welcome", http.StatusForbidden)
		case "/json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprint(w, `{"title":"Lamp"}`)
		case "/untyped":
			// A nil value stops net/http from sniffing a type.
			w.Header()["Content-Type"] = nil
			_, _ = w.Write([]byte("<title>Lamp</title>"))
		case "/latin1":
			w.Header().Set("Content-Type", "text/html; charset=ISO-8859-1")
			_, _ = w.Write([]byte("<title>Gr\xfc\xdfe</title>"))
		case "/cp1252":
			w.Header().Set("Content-Type", "text/html; charset=windows-1252")
			_, _ = w.Write([]byte("<title>12 \x80</title>"))
		}
	}))
	t.Cleanup(srv.Close)
	f := serverFetcher(t, srv, Config{})

	tests := []struct {
		name     string
		path     string
		wantBody string
		wantPath string
		wantErr  error
	}{
		{name: "plain page", path: "/page", wantBody: "<title>Lamp</title>", wantPath: "/page"},
		{name: "redirect is followed and reported", path: "/moved", wantBody: "<title>Lamp</title>", wantPath: "/page"},
		{name: "missing page", path: "/missing", wantErr: ErrStatus},
		{name: "shop blocks the request", path: "/denied", wantErr: ErrStatus},
		{name: "json answer", path: "/json", wantErr: ErrContentType},
		{name: "answer without a type", path: "/untyped", wantErr: ErrContentType},
		{name: "latin 1 page", path: "/latin1", wantBody: "<title>Grüße</title>", wantPath: "/latin1"},
		{name: "windows 1252 page", path: "/cp1252", wantBody: "<title>12 €</title>", wantPath: "/cp1252"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			page, err := f.Fetch(context.Background(), srv.URL+tt.path)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Fetch = %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if string(page.Body) != tt.wantBody {
				t.Errorf("body = %q, want %q", page.Body, tt.wantBody)
			}
			if page.URL.Path != tt.wantPath {
				t.Errorf("final path = %q, want %q", page.URL.Path, tt.wantPath)
			}
		})
	}
}

func TestFetchRefusesLinksThatAreNotWebAddresses(t *testing.T) {
	t.Parallel()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	t.Cleanup(srv.Close)
	f := serverFetcher(t, srv, Config{})

	tests := []struct {
		name string
		link string
	}{
		{"empty", ""},
		{"blank", "   "},
		{"no scheme", "example.com/lamp"},
		{"scheme relative", "//example.com/lamp"},
		{"ftp", "ftp://example.com/lamp"},
		{"file", "file:///etc/passwd"},
		{"javascript", "javascript:alert(1)"},
		{"data", "data:text/html,<title>x</title>"},
		{"gopher", "gopher://example.com/"},
		{"no host", "http:///lamp"},
		{"credentials", "https://user:secret@example.com/lamp"},
		{"user without password", "https://user@example.com/lamp"},
		{"control character", "https://example.com/\x7f\x00"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := f.Fetch(context.Background(), tt.link)
			if !errors.Is(err, ErrInvalidURL) {
				t.Errorf("Fetch(%q) = %v, want ErrInvalidURL", tt.link, err)
			}
		})
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("a refused link reached the server %d times", n)
	}
}

func TestFetchAcceptsMixedCaseSchemes(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { writeHTML(w, "ok") }))
	t.Cleanup(srv.Close)
	f := serverFetcher(t, srv, Config{})
	if _, err := f.Fetch(context.Background(), "HTTP"+strings.TrimPrefix(srv.URL, "http")); err != nil {
		t.Errorf("Fetch with an upper case scheme = %v", err)
	}
}

func TestFetchRedirects(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var hop int
		if _, err := fmt.Sscanf(r.URL.Path, "/hop/%d", &hop); err == nil {
			http.Redirect(w, r, fmt.Sprintf("/hop/%d", hop+1), http.StatusFound)
			return
		}
		switch r.URL.Path {
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		case "/to-metadata":
			http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
		case "/to-private":
			http.Redirect(w, r, "http://10.0.0.1/admin", http.StatusFound)
		case "/to-loopback-other-port":
			http.Redirect(w, r, "http://127.0.0.1:1/", http.StatusFound)
		case "/to-v6-loopback":
			http.Redirect(w, r, "http://[::1]/", http.StatusFound)
		case "/to-mapped":
			http.Redirect(w, r, "http://[::ffff:127.0.0.1]/", http.StatusFound)
		case "/to-odd-port":
			http.Redirect(w, r, "http://93.184.216.34:6379/", http.StatusFound)
		case "/to-ftp":
			w.Header().Set("Location", "ftp://example.com/file")
			w.WriteHeader(http.StatusFound)
		case "/to-file":
			w.Header().Set("Location", "file:///etc/passwd")
			w.WriteHeader(http.StatusFound)
		case "/to-credentials":
			w.Header().Set("Location", "http://user:pw@example.com/")
			w.WriteHeader(http.StatusFound)
		}
	}))
	t.Cleanup(srv.Close)
	f := serverFetcher(t, srv, Config{})

	tests := []struct {
		name    string
		path    string
		wantErr error
	}{
		{name: "loop", path: "/loop", wantErr: ErrRedirect},
		{name: "chain that never ends", path: "/hop/0", wantErr: ErrRedirect},
		{name: "scheme ftp", path: "/to-ftp", wantErr: ErrRedirect},
		{name: "scheme file", path: "/to-file", wantErr: ErrRedirect},
		{name: "credentials", path: "/to-credentials", wantErr: ErrRedirect},
		{name: "cloud metadata address", path: "/to-metadata", wantErr: ErrBlocked},
		{name: "private address", path: "/to-private", wantErr: ErrBlocked},
		{name: "loopback on another port", path: "/to-loopback-other-port", wantErr: ErrBlocked},
		{name: "ipv6 loopback", path: "/to-v6-loopback", wantErr: ErrBlocked},
		{name: "ipv4 mapped loopback", path: "/to-mapped", wantErr: ErrBlocked},
		{name: "public address on a service port", path: "/to-odd-port", wantErr: ErrBlocked},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := f.Fetch(context.Background(), srv.URL+tt.path)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Fetch(%s) = %v, want %v", tt.path, err, tt.wantErr)
			}
		})
	}
}

// The cap is exactly maxRedirects hops: the last one is followed, the next is
// not.
func TestFetchRedirectCapBoundary(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var left int
		if _, err := fmt.Sscanf(r.URL.Path, "/left/%d", &left); err != nil {
			http.NotFound(w, r)
			return
		}
		if left == 0 {
			writeHTML(w, "arrived")
			return
		}
		http.Redirect(w, r, fmt.Sprintf("/left/%d", left-1), http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	f := serverFetcher(t, srv, Config{})

	tests := []struct {
		name    string
		hops    int
		wantErr error
	}{
		{"no redirect", 0, nil},
		{"at the cap", maxRedirects, nil},
		{"one over the cap", maxRedirects + 1, ErrRedirect},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := f.Fetch(context.Background(), fmt.Sprintf("%s/left/%d", srv.URL, tt.hops))
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Fetch with %d hops = %v, want %v", tt.hops, err, tt.wantErr)
			}
		})
	}
}

func TestFetchCutsTheBodyAtTheCap(t *testing.T) {
	t.Parallel()
	const limit = 1024
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/big":
			writeHTML(w, strings.Repeat("a", 4*limit))
		case "/bomb":
			// A few hundred bytes on the wire, ten megabytes inflated.
			var buf bytes.Buffer
			zw := gzip.NewWriter(&buf)
			_, _ = zw.Write(bytes.Repeat([]byte("a"), 10<<20))
			_ = zw.Close()
			w.Header().Set("Content-Type", "text/html")
			w.Header().Set("Content-Encoding", "gzip")
			_, _ = w.Write(buf.Bytes())
		}
	}))
	t.Cleanup(srv.Close)
	f := serverFetcher(t, srv, Config{MaxBytes: limit})

	for _, path := range []string{"/big", "/bomb"} {
		t.Run(strings.TrimPrefix(path, "/"), func(t *testing.T) {
			t.Parallel()
			page, err := f.Fetch(context.Background(), srv.URL+path)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Body) != limit {
				t.Errorf("read %d bytes, want exactly %d", len(page.Body), limit)
			}
		})
	}
}

func TestFetchStopsAtTheDeadline(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/silent":
			// Nothing is sent until the client gives up.
			select {
			case <-r.Context().Done():
			case <-release:
			}
		case "/stalled":
			// The headers arrive, the body never ends.
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("<title>Lamp</title>"))
			if err := http.NewResponseController(w).Flush(); err != nil {
				return
			}
			select {
			case <-r.Context().Done():
			case <-release:
			}
		}
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(release) })
	f := serverFetcher(t, srv, Config{Timeout: 150 * time.Millisecond})

	for _, path := range []string{"/silent", "/stalled"} {
		t.Run(strings.TrimPrefix(path, "/"), func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			_, err := f.Fetch(context.Background(), srv.URL+path)
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Fetch = %v, want a deadline error", err)
			}
			if took := time.Since(start); took > 5*time.Second {
				t.Errorf("Fetch took %s, the deadline did not hold", took)
			}
		})
	}
}

func TestFetchHonoursACancelledContext(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { writeHTML(w, "ok") }))
	t.Cleanup(srv.Close)
	f := serverFetcher(t, srv, Config{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.Fetch(ctx, srv.URL); !errors.Is(err, context.Canceled) {
		t.Errorf("Fetch with a cancelled context = %v, want context.Canceled", err)
	}
}

// New is the production constructor. The address check has to refuse on the
// ports the port rule allows, so these links name port 80 or 443. The dialer's
// Control hook runs before the connection is made, so nothing is sent and no
// server is needed. A regression in CheckAddr turns a refusal into a real
// connect attempt, which fails with a different error.
func TestNewRefusesBlockedAddressesOnWebPorts(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, link string }{
		{"loopback http", "http://127.0.0.1/"},
		{"loopback https", "https://127.0.0.1/"},
		{"loopback name", "http://localhost/"},
		{"loopback name https", "https://localhost/"},
		{"loopback v6", "http://[::1]/"},
		{"mapped loopback", "http://[::ffff:127.0.0.1]/"},
		{"mapped loopback hex", "http://[::ffff:7f00:1]/"},
		{"mapped loopback https", "https://[::ffff:127.0.0.1]/"},
		{"unspecified", "http://0.0.0.0/"},
		{"metadata", "http://169.254.169.254/latest/meta-data/"},
		{"metadata https", "https://169.254.169.254/"},
		{"mapped metadata", "http://[::ffff:169.254.169.254]/"},
		{"private", "http://10.0.0.5/"},
		{"unique local", "http://[fd00::1]/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, err := New(Config{}).Fetch(ctx, tt.link)
			if !errors.Is(err, ErrBlocked) {
				t.Errorf("Fetch(%s) = %v, want ErrBlocked", tt.link, err)
			}
		})
	}
}

// The httptest server listens on a port that is neither 80 nor 443, so the
// port rule refuses these links before the address check runs. They pin the
// port rule only: TestNewRefusesBlockedAddressesOnWebPorts pins the address
// check.
func TestNewRefusesLoopbackAtConnectTime(t *testing.T) {
	t.Parallel()
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		writeHTML(w, "secret")
	}))
	t.Cleanup(srv.Close)

	for name, link := range map[string]string{
		"literal address": srv.URL,
		"name":            strings.Replace(srv.URL, "127.0.0.1", "localhost", 1),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := New(Config{}).Fetch(context.Background(), link)
			if !errors.Is(err, ErrBlocked) {
				t.Errorf("Fetch(%s) = %v, want ErrBlocked", link, err)
			}
		})
	}
	if n := hits.Load(); n != 0 {
		t.Errorf("the guard let %d requests through", n)
	}
}
