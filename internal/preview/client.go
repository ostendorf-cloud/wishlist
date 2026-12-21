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
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"
)

const (
	maxURLLength = 2000
	maxRedirects = 5

	defaultTimeout       = 10 * time.Second
	defaultDialTimeout   = 3 * time.Second
	defaultTLSTimeout    = 5 * time.Second
	defaultHeaderTimeout = 5 * time.Second

	defaultMaxPage  = 1 << 20
	defaultMaxImage = 2 << 20

	userAgent = "wishlist-preview"
)

var (
	// ErrInvalidURL is a link that is not an http or https address of the allowed shape.
	ErrInvalidURL = errors.New("preview: invalid address")
	// ErrFetch is every failure to get a page: a blocked address, an unreachable host, a timeout, a
	// status other than 2xx, a wrong type and a body that is too large.
	ErrFetch = errors.New("preview: fetch failed")

	errBlocked = errors.New("address not allowed")
)

// Options configures a Client. The zero value is the production setting.
type Options struct {
	// Allow decides which addresses a connection may reach. It is Allowed when nil. Tests replace
	// it to reach an httptest server on loopback.
	Allow func(netip.Addr) bool
	// Timeout bounds the whole preview, the picture included.
	Timeout       time.Duration
	DialTimeout   time.Duration
	TLSTimeout    time.Duration
	HeaderTimeout time.Duration
	// MaxPage and MaxImage cap the bytes read of the page and of the picture.
	MaxPage  int64
	MaxImage int64
}

// Client fetches pages and pictures behind the guard. It is safe for concurrent use.
type Client struct {
	http     *http.Client
	timeout  time.Duration
	maxPage  int64
	maxImage int64
	// extraPort is one more port that a link may use. Only tests set it: httptest listens on a
	// random port.
	extraPort string
}

// New builds a Client. Its transport ignores the proxy settings of the environment, and its dialer
// refuses every address that Allow refuses at the moment of the connection, so a name that
// resolves to a private address, a redirect to one and a changing DNS answer are all refused.
func New(o Options) *Client {
	allow := o.Allow
	if allow == nil {
		allow = Allowed
	}
	c := &Client{}
	c.timeout = orDefault(o.Timeout, defaultTimeout)
	c.maxPage = orDefault(o.MaxPage, defaultMaxPage)
	c.maxImage = orDefault(o.MaxImage, defaultMaxImage)
	dialer := &net.Dialer{
		Timeout: orDefault(o.DialTimeout, defaultDialTimeout),
		Control: func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil || !allow(ap.Addr()) {
				return errBlocked
			}
			return nil
		},
	}
	c.http = &http.Client{
		Transport: &http.Transport{
			Proxy:                 nil,
			DialContext:           dialer.DialContext,
			ForceAttemptHTTP2:     true,
			TLSHandshakeTimeout:   orDefault(o.TLSTimeout, defaultTLSTimeout),
			ResponseHeaderTimeout: orDefault(o.HeaderTimeout, defaultHeaderTimeout),
			MaxIdleConns:          10,
			IdleConnTimeout:       30 * time.Second,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return fmt.Errorf("more than %d redirects", maxRedirects)
			}
			// The owner's link was valid and the fetch failed, so the cause must not match
			// ErrInvalidURL: it is quoted as text.
			if _, err := c.checkURL(req.URL.String()); err != nil {
				return fmt.Errorf("redirect refused: %v", err) //nolint:errorlint // The cause is not wrapped on purpose.
			}
			return nil
		},
	}
	return c
}

func orDefault[T int64 | time.Duration](v, def T) T {
	if v <= 0 {
		return def
	}
	return v
}

// checkURL parses a link and refuses what a preview may not fetch: another scheme than http and
// https, a user name, a port other than 80 and 443, an empty host and an address over 2000
// characters.
func (c *Client) checkURL(raw string) (*url.URL, error) {
	if len(raw) > maxURLLength {
		return nil, fmt.Errorf("%w: too long", ErrInvalidURL)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
	default:
		return nil, fmt.Errorf("%w: scheme %q", ErrInvalidURL, u.Scheme)
	}
	if u.User != nil {
		return nil, fmt.Errorf("%w: user info", ErrInvalidURL)
	}
	if u.Hostname() == "" {
		return nil, fmt.Errorf("%w: no host", ErrInvalidURL)
	}
	if p := u.Port(); p != "" && p != "80" && p != "443" && p != c.extraPort {
		return nil, fmt.Errorf("%w: port %s", ErrInvalidURL, p)
	}
	return u, nil
}

// CheckURL reports ErrInvalidURL for a link that a preview may not fetch. It makes no connection.
func CheckURL(raw string) error {
	_, err := (&Client{}).checkURL(raw)
	return err
}

// response is a body that was read within its cap.
type response struct {
	url         *url.URL
	contentType string
	mediaType   string
	body        []byte
}

// get fetches u and reads at most limit bytes of a 2xx answer whose media type is one of types.
func (c *Client) get(ctx context.Context, u *url.URL, accept, lang string, limit int64, types ...string) (response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return response{}, fmt.Errorf("%w: %w", ErrFetch, err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", accept)
	if lang != "" {
		req.Header.Set("Accept-Language", lang)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		// The error of the client quotes the whole address. The cause goes to the log, which names
		// the host only.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return response{}, fmt.Errorf("%w: %w", ErrFetch, err)
	}
	defer func() { _ = resp.Body.Close() }() // A read only body: there is nothing to flush.
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return response{}, fmt.Errorf("%w: status %d", ErrFetch, resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	mt, _, err := mime.ParseMediaType(ct)
	if err != nil || !contains(types, mt) {
		return response{}, fmt.Errorf("%w: content type %q", ErrFetch, ct)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return response{}, fmt.Errorf("%w: %w", ErrFetch, err)
	}
	if int64(len(body)) > limit {
		return response{}, fmt.Errorf("%w: body over %d bytes", ErrFetch, limit)
	}
	return response{url: resp.Request.URL, contentType: ct, mediaType: mt, body: body}, nil
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

type langKey struct{}

// WithAcceptLanguage returns a context that makes the page request carry the given
// Accept-Language value, so the shop answers in the language of the owner.
func WithAcceptLanguage(ctx context.Context, value string) context.Context {
	return context.WithValue(ctx, langKey{}, value)
}

func acceptLanguage(ctx context.Context) string {
	v, _ := ctx.Value(langKey{}).(string)
	if len(v) > 200 || strings.ContainsAny(v, "\r\n") {
		return ""
	}
	return v
}
