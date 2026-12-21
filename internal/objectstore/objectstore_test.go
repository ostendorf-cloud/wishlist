// SPDX-License-Identifier: Apache-2.0

package objectstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	testAccess = "AKIAIOSFODNN7EXAMPLE"                     //nolint:gosec // The example key of the AWS documentation.
	testSecret = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY" //nolint:gosec // The example secret of the AWS documentation.
)

// TestSignRequest_AWSVector runs the worked GET example of the AWS SigV4
// documentation (GET Object with a Range header). The signature is the
// published one, so the implementation is checked against AWS, not against
// itself.
func TestSignRequest_AWSVector(t *testing.T) {
	t.Parallel()
	emptyHash := sha256.Sum256(nil)
	payload := hex.EncodeToString(emptyHash[:])
	at := time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)
	headers := []sigHeader{
		{"host", "examplebucket.s3.amazonaws.com"},
		{"range", "bytes=0-9"},
		{"x-amz-content-sha256", payload},
		{"x-amz-date", "20130524T000000Z"},
	}
	got := signRequest(testAccess, testSecret, "us-east-1", http.MethodGet, "/test.txt", headers, payload, at)
	want := "AWS4-HMAC-SHA256 Credential=AKIAIOSFODNN7EXAMPLE/20130524/us-east-1/s3/aws4_request, " +
		"SignedHeaders=host;range;x-amz-content-sha256;x-amz-date, " +
		"Signature=f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"
	if got != want {
		t.Fatalf("authorization = %q, want %q", got, want)
	}
}

func TestEscapePath(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "unreserved stay", in: "/b/aZ09-_.~", want: "/b/aZ09-_.~"},
		{name: "slash stays", in: "/bucket/a/b", want: "/bucket/a/b"},
		{name: "space is %20", in: "/b/a b", want: "/b/a%20b"},
		{name: "plus is escaped", in: "/b/a+b", want: "/b/a%2Bb"},
		{name: "utf-8 per byte, upper case", in: "/b/ä", want: "/b/%C3%A4"},
		{name: "percent is escaped", in: "/b/100%", want: "/b/100%25"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := escapePath(tt.in); got != tt.want {
				t.Fatalf("escapePath(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestNew(t *testing.T) {
	t.Parallel()
	good := Config{Endpoint: "http://s3.example:8333", Region: "ac1", Bucket: "wishes", AccessKey: "a", SecretKey: "s"}
	tests := []struct {
		name   string
		mutate func(*Config)
		ok     bool
	}{
		{name: "valid", mutate: func(*Config) {}, ok: true},
		{name: "endpoint with path prefix", mutate: func(c *Config) { c.Endpoint = "https://s3.example/prefix/" }, ok: true},
		{name: "empty endpoint", mutate: func(c *Config) { c.Endpoint = "" }},
		{name: "no scheme", mutate: func(c *Config) { c.Endpoint = "s3.example:8333" }},
		{name: "ftp scheme", mutate: func(c *Config) { c.Endpoint = "ftp://s3.example" }},
		{name: "query in endpoint", mutate: func(c *Config) { c.Endpoint = "http://s3.example/?x=1" }},
		{name: "user info in endpoint", mutate: func(c *Config) { c.Endpoint = "http://u:p@s3.example" }},
		{name: "empty region", mutate: func(c *Config) { c.Region = "" }},
		{name: "empty bucket", mutate: func(c *Config) { c.Bucket = "" }},
		{name: "bucket with slash", mutate: func(c *Config) { c.Bucket = "a/b" }},
		{name: "empty access key", mutate: func(c *Config) { c.AccessKey = "" }},
		{name: "empty secret key", mutate: func(c *Config) { c.SecretKey = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg := good
			tt.mutate(&cfg)
			_, err := New(cfg)
			if tt.ok {
				if err != nil {
					t.Fatalf("New() error = %v", err)
				}
				return
			}
			if !errors.Is(err, ErrConfig) {
				t.Fatalf("New() error = %v, want ErrConfig", err)
			}
			if strings.Contains(err.Error(), good.SecretKey+"x") {
				t.Fatalf("error repeats a credential")
			}
		})
	}
}

// gateway is a fake S3 gateway. It verifies the signature of every request the
// way the real one does, from what it received, and keeps the objects.
type gateway struct {
	t       *testing.T
	mu      sync.Mutex
	objects map[string][]byte
	types   map[string]string
	last    *http.Request
	status  int // when set, every request answers it with an error document
	body    string
	now     time.Time
}

func newGateway(t *testing.T) (*gateway, *Client) {
	t.Helper()
	g := &gateway{
		t: t, objects: map[string][]byte{}, types: map[string]string{},
		now: time.Date(2026, 11, 28, 10, 30, 0, 0, time.UTC),
	}
	srv := httptest.NewServer(g)
	t.Cleanup(srv.Close)
	// A transport of its own: srv.Close closes the idle connections of the default
	// transport, which would break a request of a test that runs in parallel.
	tr := &http.Transport{}
	t.Cleanup(tr.CloseIdleConnections)
	c, err := New(Config{
		HTTPClient: &http.Client{Transport: tr, Timeout: 15 * time.Second},
		Endpoint:   srv.URL, Region: "ac1", Bucket: "wishes",
		AccessKey: testAccess, SecretKey: testSecret,
		MaxObjectBytes: 1024, Now: func() time.Time { return g.now },
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return g, c
}

func (g *gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.last = r.Clone(r.Context())
	body, _ := io.ReadAll(r.Body)

	sum := sha256.Sum256(body)
	hash := hex.EncodeToString(sum[:])
	if r.Header.Get("X-Amz-Content-Sha256") != hash {
		g.t.Errorf("payload hash header = %q, want %q", r.Header.Get("X-Amz-Content-Sha256"), hash)
	}
	signed := []sigHeader{
		{"host", r.Host},
		{"x-amz-content-sha256", hash},
		{"x-amz-date", r.Header.Get("X-Amz-Date")},
	}
	if ct := r.Header.Get("Content-Type"); ct != "" {
		signed = append(signed, sigHeader{"content-type", ct})
	}
	at, err := time.Parse(amzDateForm, r.Header.Get("X-Amz-Date"))
	if err != nil {
		g.t.Errorf("x-amz-date = %q: %v", r.Header.Get("X-Amz-Date"), err)
	}
	want := signRequest(testAccess, testSecret, "ac1", r.Method, r.URL.EscapedPath(), signed, hash, at)
	if got := r.Header.Get("Authorization"); got != want {
		g.t.Errorf("authorization = %q, want %q", got, want)
	}

	if g.status != 0 {
		w.WriteHeader(g.status)
		_, _ = io.WriteString(w, g.body)
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/wishes/")
	switch r.Method {
	case http.MethodPut:
		g.objects[key] = body
		g.types[key] = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
	case http.MethodGet:
		obj, ok := g.objects[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `<Error><Code>NoSuchKey</Code><Message>secret detail</Message></Error>`)
			return
		}
		w.Header().Set("Content-Type", g.types[key])
		w.Header().Set("ETag", `"abc"`)
		_, _ = w.Write(obj)
	case http.MethodDelete:
		delete(g.objects, key)
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func TestClient_RoundTrip(t *testing.T) {
	t.Parallel()
	g, c := newGateway(t)
	ctx := context.Background()
	payload := []byte("\x89PNG not really")

	if err := c.Put(ctx, "ab/cd.png", "image/png", payload); err != nil {
		t.Fatalf("Put() error = %v", err)
	}
	got, err := c.Get(ctx, "ab/cd.png")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !bytes.Equal(got.Body, payload) || got.ContentType != "image/png" || got.ETag != `"abc"` {
		t.Fatalf("Get() = %+v", got)
	}
	if err := c.Delete(ctx, "ab/cd.png"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := c.Get(ctx, "ab/cd.png"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get() after Delete error = %v, want ErrNotFound", err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.objects) != 0 {
		t.Fatalf("objects left: %d", len(g.objects))
	}
}

func TestClient_KeyIsEscapedAndSigned(t *testing.T) {
	t.Parallel()
	g, c := newGateway(t)
	// The gateway recomputes the signature from the escaped path it received,
	// so a space in the key only passes when sender and signer agree.
	if err := c.Put(context.Background(), "a b+c.png", "image/png", []byte("x")); err != nil {
		t.Fatalf("Put() error = %v", err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if got := g.last.URL.EscapedPath(); got != "/wishes/a%20b%2Bc.png" {
		t.Fatalf("path = %q", got)
	}
}

func TestClient_PutWithoutContentTypeSendsOctetStream(t *testing.T) {
	t.Parallel()
	g, c := newGateway(t)
	if err := c.Put(context.Background(), "k", "", []byte("x")); err != nil {
		t.Fatalf("Put() error = %v", err)
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if got := g.types["k"]; got != "application/octet-stream" {
		t.Fatalf("content type = %q", got)
	}
}

func TestClient_InvalidKeys(t *testing.T) {
	t.Parallel()
	_, c := newGateway(t)
	tests := []struct {
		name string
		key  string
	}{
		{name: "empty", key: ""},
		{name: "leading slash", key: "/a"},
		{name: "dot dot", key: "a/../b"},
		{name: "backslash", key: `a\b`},
		{name: "newline", key: "a\nb"},
		{name: "nul", key: "a\x00b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			if err := c.Put(ctx, tt.key, "image/png", []byte("x")); !errors.Is(err, ErrKey) {
				t.Errorf("Put() error = %v, want ErrKey", err)
			}
			if _, err := c.Get(ctx, tt.key); !errors.Is(err, ErrKey) {
				t.Errorf("Get() error = %v, want ErrKey", err)
			}
			if err := c.Delete(ctx, tt.key); !errors.Is(err, ErrKey) {
				t.Errorf("Delete() error = %v, want ErrKey", err)
			}
		})
	}
}

func TestClient_GatewayErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		status       int
		body         string
		wantNotFound bool
		wantInErr    string
		wantNotInErr string
	}{
		{name: "not found", status: 404, body: `<Error><Code>NoSuchKey</Code></Error>`, wantNotFound: true, wantInErr: "NoSuchKey"},
		{name: "forbidden with code", status: 403, body: `<Error><Code>SignatureDoesNotMatch</Code><Message>leak</Message></Error>`, wantInErr: "SignatureDoesNotMatch", wantNotInErr: "leak"},
		{name: "server error without document", status: 500, body: "boom", wantInErr: "500", wantNotInErr: "boom"},
		{name: "odd code is dropped", status: 400, body: `<Error><Code>bad code!</Code></Error>`, wantInErr: "400", wantNotInErr: "bad code"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g, c := newGateway(t)
			g.status, g.body = tt.status, tt.body
			ctx := context.Background()
			errs := map[string]error{
				"put":    c.Put(ctx, "k", "image/png", []byte("x")),
				"delete": c.Delete(ctx, "k"),
			}
			_, errs["get"] = c.Get(ctx, "k")
			for op, err := range errs {
				if err == nil {
					t.Fatalf("%s: error = nil", op)
				}
				if errors.Is(err, ErrNotFound) != tt.wantNotFound {
					t.Errorf("%s: ErrNotFound = %v, want %v", op, !tt.wantNotFound, tt.wantNotFound)
				}
				if !strings.Contains(err.Error(), tt.wantInErr) {
					t.Errorf("%s: error %q lacks %q", op, err, tt.wantInErr)
				}
				if tt.wantNotInErr != "" && strings.Contains(err.Error(), tt.wantNotInErr) {
					t.Errorf("%s: error %q leaks %q", op, err, tt.wantNotInErr)
				}
			}
		})
	}
}

func TestClient_GetRefusesAnObjectOverTheLimit(t *testing.T) {
	t.Parallel()
	g, c := newGateway(t)
	g.objects["big"] = bytes.Repeat([]byte("x"), 1025)
	g.objects["edge"] = bytes.Repeat([]byte("x"), 1024)
	if _, err := c.Get(context.Background(), "big"); err == nil {
		t.Fatal("Get() of an object over the limit: error = nil")
	}
	got, err := c.Get(context.Background(), "edge")
	if err != nil || len(got.Body) != 1024 {
		t.Fatalf("Get() at the limit = %d bytes, %v", len(got.Body), err)
	}
}

func TestClient_CanceledContext(t *testing.T) {
	t.Parallel()
	_, c := newGateway(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.Put(ctx, "k", "image/png", []byte("x")); !errors.Is(err, context.Canceled) {
		t.Fatalf("Put() error = %v, want context.Canceled", err)
	}
}

func TestClient_TransportErrorDoesNotRepeatTheURL(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.NotFoundHandler())
	endpoint := srv.URL
	srv.Close()
	c, err := New(Config{Endpoint: endpoint, Region: "ac1", Bucket: "wishes", AccessKey: testAccess, SecretKey: testSecret})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	err = c.Delete(context.Background(), "secret-key-name")
	if err == nil {
		t.Fatal("Delete() against a closed port: error = nil")
	}
	if strings.Contains(err.Error(), "secret-key-name") {
		t.Fatalf("error repeats the key: %v", err)
	}
}

// TestClient_RedirectIsNotFollowed proves a signed request is never replayed
// to the host a gateway redirects to.
func TestClient_RedirectIsNotFollowed(t *testing.T) {
	t.Parallel()
	var hits atomic.Int32
	elsewhere := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		hits.Add(1)
	}))
	t.Cleanup(elsewhere.Close)
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, elsewhere.URL+r.URL.Path, http.StatusTemporaryRedirect) //nolint:gosec // The test server redirects on purpose.
	}))
	t.Cleanup(redirector.Close)
	c, err := New(Config{Endpoint: redirector.URL, Region: "ac1", Bucket: "wishes", AccessKey: testAccess, SecretKey: testSecret})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	ctx := context.Background()
	calls := map[string]func() error{
		"put":    func() error { return c.Put(ctx, "k", "image/png", []byte("x")) },
		"get":    func() error { _, err := c.Get(ctx, "k"); return err },
		"delete": func() error { return c.Delete(ctx, "k") },
	}
	for name, call := range calls {
		if err := call(); err == nil || !strings.Contains(err.Error(), "status 307") {
			t.Errorf("%s: error = %v, want status 307", name, err)
		}
	}
	if n := hits.Load(); n != 0 {
		t.Fatalf("the redirect target received %d requests, want 0", n)
	}
}
