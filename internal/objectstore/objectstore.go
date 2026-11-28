// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

// Package objectstore keeps the pictures of wishes in an S3 compatible object
// store. It speaks only the three requests the service needs, PUT, GET and
// DELETE of one object, path style and signed with AWS SigV4: an SDK would
// drag a few hundred dependencies into the image for that. The store the
// deployment runs is SeaweedFS' S3 gateway, as in old_wishlist.
package objectstore

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"
)

var (
	// ErrNotFound is what Get and Delete return for a 404 from the gateway.
	ErrNotFound = errors.New("object not found")
	// ErrConfig is what New returns for a setting that cannot work.
	ErrConfig = errors.New("objectstore: invalid configuration")
	// ErrKey is what every operation returns for a key it refuses to send.
	ErrKey = errors.New("invalid object key")
)

const (
	// DefaultMaxObjectBytes is far above a wish picture and keeps a handful of
	// them inside the pod's memory limit.
	DefaultMaxObjectBytes = 16 << 20

	algorithm   = "AWS4-HMAC-SHA256"
	service     = "s3"
	terminator  = "aws4_request"
	amzDateForm = "20060102T150405Z"
	dateForm    = "20060102"

	// maxErrorBytes caps the XML error document; the gateway may answer a
	// broken request with anything, and only the error code is read from it.
	maxErrorBytes = 8 << 10
)

// Config configures a Client. Zero values get the defaults of New.
type Config struct {
	// Endpoint is the gateway with a scheme and without a bucket, path style,
	// e.g. http://s3.seaweedfs.svc.cluster.local:8333.
	Endpoint string
	// Region is the gateway's region, e.g. ac1. It is part of the signature,
	// so a wrong one fails every request.
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
	// MaxObjectBytes bounds one Get, so a broken gateway answering an endless
	// body cannot exhaust the pod's memory.
	MaxObjectBytes int64
	// HTTPClient replaces the default client with its 15 second timeout and
	// its refusal to follow redirects. A replacement should refuse them too.
	HTTPClient *http.Client
	// Now is injected by the signature tests.
	Now func() time.Time
}

// Client is safe for concurrent use.
type Client struct {
	scheme string
	host   string
	// basePath is a path prefix of the endpoint, without a trailing slash and
	// usually empty.
	basePath  string
	region    string
	bucket    string
	accessKey string
	secretKey string
	maxBytes  int64
	http      *http.Client
	now       func() time.Time
}

// Object is one stored picture with what the gateway says about it.
type Object struct {
	Body        []byte
	ContentType string
	// ETag is passed on as the gateway sent it, quotes included.
	ETag string
}

// New returns a client; it connects on the first request. Every refusal wraps
// ErrConfig and never repeats a credential.
func New(cfg Config) (*Client, error) {
	u, err := url.Parse(cfg.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("%w: endpoint is not a URL", ErrConfig)
	}
	if !u.IsAbs() || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("%w: endpoint must be an absolute http or https URL", ErrConfig)
	}
	// A query, fragment or user info in the endpoint would be sent unsigned or
	// not at all, so the signature would never match.
	if u.RawQuery != "" || u.Fragment != "" || u.User != nil {
		return nil, fmt.Errorf("%w: endpoint must be a plain scheme, host and path", ErrConfig)
	}
	if cfg.Region == "" {
		return nil, fmt.Errorf("%w: region must not be empty", ErrConfig)
	}
	if err := checkBucket(cfg.Bucket); err != nil {
		return nil, err
	}
	if cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, fmt.Errorf("%w: access key and secret key must not be empty", ErrConfig)
	}
	c := &Client{
		scheme:    u.Scheme,
		host:      u.Host,
		basePath:  strings.TrimSuffix(u.Path, "/"),
		region:    cfg.Region,
		bucket:    cfg.Bucket,
		accessKey: cfg.AccessKey,
		secretKey: cfg.SecretKey,
		maxBytes:  cfg.MaxObjectBytes,
		http:      cfg.HTTPClient,
		now:       cfg.Now,
	}
	if c.maxBytes <= 0 {
		c.maxBytes = DefaultMaxObjectBytes
	}
	if c.http == nil {
		c.http = &http.Client{
			Timeout: 15 * time.Second,
			// A redirect is an error status, never followed: the signed
			// request must not be replayed to another host.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
	}
	if c.now == nil {
		c.now = time.Now
	}
	return c, nil
}

// Put stores body under key, replacing what is there.
func (c *Client) Put(ctx context.Context, key, contentType string, body []byte) error {
	if contentType == "" {
		// A signed but unsent empty header would break the signature, and the
		// gateway needs a type to serve the picture back with.
		contentType = "application/octet-stream"
	}
	resp, err := c.send(ctx, http.MethodPut, "put", key, contentType, body)
	if err != nil {
		return err
	}
	defer drain(resp)
	return checkStatus("put", resp)
}

// Get returns the object under key, at most MaxObjectBytes of it.
func (c *Client) Get(ctx context.Context, key string) (Object, error) {
	resp, err := c.send(ctx, http.MethodGet, "get", key, "", nil)
	if err != nil {
		return Object{}, err
	}
	defer drain(resp)
	if err := checkStatus("get", resp); err != nil {
		return Object{}, err
	}
	if resp.ContentLength > c.maxBytes {
		return Object{}, fmt.Errorf("objectstore get: %d bytes announced, limit is %d", resp.ContentLength, c.maxBytes)
	}
	// One byte more than allowed is read, to tell a full object from a
	// truncated one without trusting Content-Length.
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBytes+1))
	if err != nil {
		return Object{}, fmt.Errorf("objectstore get: %w", err)
	}
	if int64(len(body)) > c.maxBytes {
		return Object{}, fmt.Errorf("objectstore get: larger than the limit of %d bytes", c.maxBytes)
	}
	return Object{Body: body, ContentType: resp.Header.Get("Content-Type"), ETag: resp.Header.Get("ETag")}, nil
}

// Delete removes the object under key.
func (c *Client) Delete(ctx context.Context, key string) error {
	resp, err := c.send(ctx, http.MethodDelete, "delete", key, "", nil)
	if err != nil {
		return err
	}
	defer drain(resp)
	return checkStatus("delete", resp)
}

// send signs and sends one request. The invalid key never reaches the message:
// it may carry the control characters it was rejected for.
func (c *Client) send(ctx context.Context, method, op, key, contentType string, body []byte) (*http.Response, error) {
	if err := checkKey(key); err != nil {
		return nil, fmt.Errorf("objectstore %s: %w", op, err)
	}
	u := &url.URL{Scheme: c.scheme, Host: c.host, Path: c.basePath + "/" + c.bucket + "/" + key}
	// RawPath carries the S3 escaping; url would otherwise apply its own, which
	// leaves characters unescaped that S3 escapes before signing.
	u.RawPath = escapePath(u.Path)

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("objectstore %s: %w", op, err)
	}
	// The path is taken back off the request, not from the URL above: what is
	// signed is then exactly what goes into the request line, whatever url
	// decided to do with the escaping.
	escapedPath := req.URL.EscapedPath()
	// An empty body hashes to the empty payload hash, which is what GET and
	// DELETE have to sign.
	sum := sha256.Sum256(body)
	payloadHash := hex.EncodeToString(sum[:])

	// One reading of the clock for the header and the signature: a tick
	// between them would make the gateway reject the request.
	now := c.now().UTC()
	// Host is not set on the request: net/http takes it from the URL, so the
	// signed value and the sent one cannot drift apart.
	signed := []sigHeader{{"host", u.Host}, {"x-amz-content-sha256", payloadHash}, {"x-amz-date", now.Format(amzDateForm)}}
	if contentType != "" {
		signed = append(signed, sigHeader{"content-type", contentType})
	}
	for _, h := range signed {
		if h.name != "host" {
			req.Header.Set(h.name, h.value)
		}
	}
	req.Header.Set("Authorization", signRequest(c.accessKey, c.secretKey, c.region, method, escapedPath, signed, payloadHash, now))

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("objectstore %s: %w", op, scrub(err))
	}
	return resp, nil
}

// scrub drops the request URL from transport errors: it repeats the bucket and
// key, which the caller already knows, and makes the message twice as long.
func scrub(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return fmt.Errorf("%s: %w", urlErr.Op, urlErr.Err)
	}
	return err
}

func drain(resp *http.Response) {
	// Reading the rest lets net/http reuse the connection.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorBytes))
	_ = resp.Body.Close()
}

// s3Error is the gateway's error document. Only the code is taken from it: the
// message can echo the request and has no place in a log.
type s3Error struct {
	Code string `xml:"Code"`
}

// checkStatus turns a non 2xx answer into an error, 404 into ErrNotFound.
func checkStatus(op string, resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	detail := fmt.Sprintf("status %d", resp.StatusCode)
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBytes))
	var doc s3Error
	if xml.Unmarshal(raw, &doc) == nil {
		if code := sanitizeCode(doc.Code); code != "" {
			detail += ", code " + code
		}
	}
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("objectstore %s: %s: %w", op, detail, ErrNotFound)
	}
	return fmt.Errorf("objectstore %s: %s", op, detail)
}

// sanitizeCode keeps an error code only if it looks like one, so nothing else
// from the document can end up in a log.
func sanitizeCode(code string) string {
	if code == "" || len(code) > 64 {
		return ""
	}
	for _, r := range code {
		if !isAlnum(r) {
			return ""
		}
	}
	return code
}

func isAlnum(r rune) bool {
	return 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9'
}

// checkKey is the last line of defence. The caller builds keys from random
// bytes, never from anything a person sent, but a key that leaves the bucket
// prefix or smuggles a control character into the request line must never
// reach the gateway.
func checkKey(key string) error {
	switch {
	case key == "":
		return fmt.Errorf("%w: empty", ErrKey)
	case strings.HasPrefix(key, "/"):
		return fmt.Errorf("%w: starts with a slash", ErrKey)
	case strings.Contains(key, ".."):
		return fmt.Errorf("%w: contains a parent segment", ErrKey)
	case strings.ContainsRune(key, '\\'):
		return fmt.Errorf("%w: contains a backslash", ErrKey)
	}
	for _, r := range key {
		if unicode.IsControl(r) {
			return fmt.Errorf("%w: contains a control character", ErrKey)
		}
	}
	return nil
}

// checkBucket rejects a name that would have to be escaped in the path or
// could add a path segment of its own.
func checkBucket(bucket string) error {
	if bucket == "" {
		return fmt.Errorf("%w: bucket must not be empty", ErrConfig)
	}
	for _, r := range bucket {
		if !isAlnum(r) && r != '-' && r != '.' && r != '_' {
			return fmt.Errorf("%w: bucket must be letters, digits, dash, dot or underscore", ErrConfig)
		}
	}
	return nil
}

const upperhex = "0123456789ABCDEF"

// escapePath encodes a path the way S3 signs it: RFC 3986 unreserved
// characters stay, the slashes between segments stay, and everything else
// becomes an upper case %XX per UTF-8 byte, a space therefore %20 and never
// the + that url.QueryEscape would write.
func escapePath(path string) string {
	var b strings.Builder
	b.Grow(len(path) + 16)
	for i := 0; i < len(path); i++ {
		switch c := path[i]; {
		case 'A' <= c && c <= 'Z', 'a' <= c && c <= 'z', '0' <= c && c <= '9',
			c == '-', c == '_', c == '.', c == '~', c == '/':
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(upperhex[c>>4])
			b.WriteByte(upperhex[c&0x0f])
		}
	}
	return b.String()
}

// sigHeader is one header that goes into the signature.
type sigHeader struct{ name, value string }

// canonicalRequest builds the canonical request of SigV4. No request of this
// client carries a query, so the canonical query string is always empty.
func canonicalRequest(method, escapedPath string, headers []sigHeader, payloadHash string) string {
	sorted := slices.Clone(headers)
	slices.SortFunc(sorted, func(a, b sigHeader) int { return strings.Compare(a.name, b.name) })

	var b strings.Builder
	b.WriteString(method)
	b.WriteString("\n")
	b.WriteString(escapedPath)
	b.WriteString("\n\n")
	names := make([]string, 0, len(sorted))
	for _, h := range sorted {
		b.WriteString(h.name)
		b.WriteString(":")
		b.WriteString(strings.TrimSpace(h.value))
		b.WriteString("\n")
		names = append(names, h.name)
	}
	b.WriteString("\n")
	b.WriteString(strings.Join(names, ";"))
	b.WriteString("\n")
	b.WriteString(payloadHash)
	return b.String()
}

// signRequest returns the Authorization header value for one request.
func signRequest(accessKey, secretKey, region, method, escapedPath string, headers []sigHeader, payloadHash string, t time.Time) string {
	amzDate := t.Format(amzDateForm)
	scope := t.Format(dateForm) + "/" + region + "/" + service + "/" + terminator

	canonical := canonicalRequest(method, escapedPath, headers, payloadHash)
	hashed := sha256.Sum256([]byte(canonical))
	stringToSign := strings.Join([]string{algorithm, amzDate, scope, hex.EncodeToString(hashed[:])}, "\n")

	key := hmacSHA256([]byte("AWS4"+secretKey), t.Format(dateForm))
	key = hmacSHA256(key, region)
	key = hmacSHA256(key, service)
	key = hmacSHA256(key, terminator)
	signature := hex.EncodeToString(hmacSHA256(key, stringToSign))

	names := make([]string, 0, len(headers))
	for _, h := range headers {
		names = append(names, h.name)
	}
	slices.Sort(names)
	return fmt.Sprintf("%s Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		algorithm, accessKey, scope, strings.Join(names, ";"), signature)
}

func hmacSHA256(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}
