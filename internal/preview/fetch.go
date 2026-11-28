// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package preview

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const (
	// DefaultTimeout bounds one fetch from the first byte sent to the last
	// byte read, name resolution included. A shop that is slower is not worth
	// a waiting request.
	DefaultTimeout = 8 * time.Second
	// DefaultMaxBytes caps what is read of a page, after decompression. Large
	// shops publish their product data late in a big page.
	DefaultMaxBytes = 2 << 20
	// DefaultUserAgent names the service, so a shop can see who is asking.
	DefaultUserAgent = "wishlist.ostendorf.cloud link preview"

	// maxRedirects is what a shop needs for a canonical address and a locale.
	maxRedirects = 3
	// maxHeaderBytes keeps a hostile server from feeding endless headers.
	maxHeaderBytes = 64 << 10
)

var (
	// ErrInvalidURL is a link that is not an absolute http or https address
	// with a host and without credentials. No connection was made.
	ErrInvalidURL = errors.New("preview: not a fetchable web address")
	// ErrRedirect is a redirect chain that is too long or leads to an
	// address that is not a fetchable web address.
	ErrRedirect = errors.New("preview: redirect refused")
	// ErrStatus is an answer other than 200.
	ErrStatus = errors.New("preview: unexpected status")
	// ErrContentType is an answer that is not an HTML document.
	ErrContentType = errors.New("preview: not an html document")
)

// htmlTypes are the media types worth scanning. Anything else is refused
// before the body is read.
var htmlTypes = map[string]bool{"text/html": true, "application/xhtml+xml": true}

// Config sets the limits of one Fetcher. The zero value is fine.
type Config struct {
	Timeout   time.Duration
	MaxBytes  int64
	UserAgent string
}

// Fetcher fetches pages. It is safe for concurrent use.
type Fetcher struct {
	cfg    Config
	client *http.Client
}

// Page is a fetched document, decoded to UTF-8.
type Page struct {
	// URL is the address that was finally served, after redirects. Relative
	// links in the document resolve against it.
	URL  *url.URL
	Body []byte
}

// New returns a Fetcher with the defaults filled in. Its dialer refuses every
// address that is not public, see guardControl.
func New(cfg Config) *Fetcher {
	return newFetcher(cfg, guardControl)
}

// newFetcher builds a Fetcher with its own address control. Only tests pass
// anything but guardControl: httptest listens on loopback, which the guard
// refuses.
func newFetcher(cfg Config, control func(network, address string, c syscall.RawConn) error) *Fetcher {
	if cfg.Timeout <= 0 {
		cfg.Timeout = DefaultTimeout
	}
	if cfg.MaxBytes <= 0 {
		cfg.MaxBytes = DefaultMaxBytes
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = DefaultUserAgent
	}
	// The Control hook sees every address before the connection is made. The
	// standard library calls it once per candidate address, so a name with
	// several answers is judged answer by answer, and it is the address that
	// is connected to that is judged, never a separate lookup.
	dialer := &net.Dialer{Control: control, Timeout: cfg.Timeout}
	return &Fetcher{
		cfg: cfg,
		client: &http.Client{
			Timeout: cfg.Timeout,
			Transport: &http.Transport{
				DialContext: dialer.DialContext,
				// No proxy: it would connect for us and hide the real
				// target from the guard.
				Proxy:                  nil,
				DisableKeepAlives:      true,
				ForceAttemptHTTP2:      true,
				TLSHandshakeTimeout:    cfg.Timeout,
				ResponseHeaderTimeout:  cfg.Timeout,
				MaxResponseHeaderBytes: maxHeaderBytes,
			},
			CheckRedirect: checkRedirect,
		},
	}
}

// target parses rawURL and refuses everything that is not a fetchable web
// address, before any connection is made. Credentials in the address are
// refused: they would be sent to the shop.
func target(rawURL string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}
	if scheme := strings.ToLower(u.Scheme); scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("%w: scheme %q", ErrInvalidURL, u.Scheme)
	}
	if u.Hostname() == "" {
		return nil, fmt.Errorf("%w: no host", ErrInvalidURL)
	}
	if u.User != nil {
		return nil, fmt.Errorf("%w: credentials in the address", ErrInvalidURL)
	}
	return u, nil
}

// checkRedirect bounds the chain and validates every hop. The dialer judges
// the address of the hop again when it connects.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > maxRedirects {
		return fmt.Errorf("%w: more than %d hops", ErrRedirect, maxRedirects)
	}
	if _, err := target(req.URL.String()); err != nil {
		return fmt.Errorf("%w: %w", ErrRedirect, err)
	}
	return nil
}

// Fetch gets the page at rawURL. The answer must be a 200 with an HTML media
// type. The body is cut at MaxBytes and converted to UTF-8, nothing more: it
// is untrusted text.
func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (Page, error) {
	u, err := target(rawURL)
	if err != nil {
		return Page{}, err
	}
	// The deadline covers name resolution, the connection and the body.
	ctx, cancel := context.WithTimeout(ctx, f.cfg.Timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Page{}, fmt.Errorf("preview: build request: %w", err)
	}
	req.Header.Set("User-Agent", f.cfg.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")
	req.Header.Set("Accept-Language", "de,en;q=0.8")

	resp, err := f.client.Do(req)
	if err != nil {
		return Page{}, fmt.Errorf("preview: fetch: %w", err)
	}
	defer func() { _ = resp.Body.Close() }() // a read only body, nothing to flush

	if resp.StatusCode != http.StatusOK {
		return Page{}, fmt.Errorf("%w: %d", ErrStatus, resp.StatusCode)
	}
	mediaType, params, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || !htmlTypes[mediaType] {
		return Page{}, fmt.Errorf("%w: %q", ErrContentType, resp.Header.Get("Content-Type"))
	}

	// Go decompresses a gzip answer itself, so the cap counts the bytes a
	// compression bomb would inflate to.
	body, err := io.ReadAll(io.LimitReader(resp.Body, f.cfg.MaxBytes))
	if err != nil {
		return Page{}, fmt.Errorf("preview: read body: %w", err)
	}
	final := u
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL
	}
	return Page{URL: final, Body: decode(body, params["charset"])}, nil
}
