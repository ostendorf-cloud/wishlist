// SPDX-License-Identifier: Apache-2.0

package httpserver

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/wishlist/internal/picture"
)

const (
	// MaxBodyBytes is the largest request body the server reads.
	MaxBodyBytes = 1 << 20
	// MaxPictureBodyBytes is the largest body of a picture upload. It is one byte over the picture
	// limit, so the handler can tell a picture of exactly the limit from one over it and answer 413.
	MaxPictureBodyBytes = picture.MaxBytes + 1

	headerRequestID = "X-Request-ID"
	headerCSRF      = "X-CSRF-Token"
)

// Middleware wraps a handler.
type Middleware func(http.Handler) http.Handler

// chain applies the middleware so that the first one is the outermost.
func chain(h http.Handler, mw ...Middleware) http.Handler {
	for _, m := range slices.Backward(mw) {
		h = m(h)
	}
	return h
}

type ctxKey int

const (
	keyRequestID ctxKey = iota
	keyLogger
	keyState
	keyLifecycle
)

// RequestID returns the ID of the request in ctx, or an empty string.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(keyRequestID).(string)
	return id
}

func loggerFrom(ctx context.Context) *slog.Logger {
	if l, ok := ctx.Value(keyLogger).(*slog.Logger); ok {
		return l
	}
	return slog.Default()
}

// recorder remembers the status and the size of an answer.
type recorder struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

func (r *recorder) WriteHeader(status int) {
	if !r.wroteHeader {
		r.status = status
		r.wroteHeader = true
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Write(b []byte) (int, error) {
	if !r.wroteHeader {
		r.WriteHeader(http.StatusOK)
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// Unwrap lets http.ResponseController reach the real writer.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// Hijack supports connection upgrades.
func (r *recorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("the response writer cannot be hijacked")
	}
	return h.Hijack()
}

// requestIDMiddleware sets the request ID and a logger that carries it. It keeps a plausible ID of
// the caller and makes a new one otherwise.
func requestIDMiddleware(logger *slog.Logger, newID func() string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(headerRequestID)
			if !validRequestID(id) {
				id = newID()
			}
			w.Header().Set(headerRequestID, id)
			ctx := context.WithValue(r.Context(), keyRequestID, id)
			ctx = context.WithValue(ctx, keyLogger, logger.With("request_id", id))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func validRequestID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.':
		default:
			return false
		}
	}
	return true
}

// NewRequestID makes a UUIDv7.
func NewRequestID() string {
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.NewString()
	}
	return id.String()
}

// methodLabel bounds the method to a fixed set before it becomes a label.
func methodLabel(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodOptions:
		return method
	default:
		return "other"
	}
}

// observeMiddleware logs one line per request and records the metrics. route gives the pattern of
// the router for the request. The line also carries the cause of an error answer, so an error is
// logged once.
func observeMiddleware(m *Metrics, route func(*http.Request) string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &recorder{ResponseWriter: w, status: http.StatusOK}
			st := &requestState{}
			r = r.WithContext(context.WithValue(r.Context(), keyState, st))
			// The deferred line also covers a handler that aborts the answer.
			defer logRequest(r, rec, st, start, m, route)
			next.ServeHTTP(rec, r)
		})
	}
}

// logRequest records the metrics and writes the one log line of a request. The line names the
// route, never the path: a path can hold a share token, and a query can hold anything.
func logRequest(r *http.Request, rec *recorder, st *requestState, start time.Time, m *Metrics, route func(*http.Request) string) {
	elapsed := time.Since(start)
	pattern := route(r)
	method := methodLabel(r.Method)
	m.observe(method, pattern, rec.status, elapsed)

	level := slog.LevelInfo
	switch {
	case rec.status == http.StatusServiceUnavailable:
		level = slog.LevelWarn
	case rec.status >= http.StatusInternalServerError:
		level = slog.LevelError
	}
	attrs := []slog.Attr{
		slog.String("method", method),
		slog.String("route", pattern),
		slog.Int("status", rec.status),
		slog.Int("bytes", rec.bytes),
		slog.Float64("duration_ms", float64(elapsed.Microseconds())/1000),
	}
	if st.err != nil && rec.status >= http.StatusInternalServerError {
		attrs = append(attrs, slog.String("error", st.err.Error()))
	}
	loggerFrom(r.Context()).LogAttrs(r.Context(), level, "request", attrs...)
}

// recoverMiddleware turns a panic of a handler into a 500 answer. When the answer has begun
// already, it aborts the connection instead.
func recoverMiddleware() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer recoverPanic(w, r)
			next.ServeHTTP(w, r)
		})
	}
}

// recoverPanic must be deferred directly: recover only works there.
func recoverPanic(w http.ResponseWriter, r *http.Request) {
	v := recover()
	if v == nil {
		return
	}
	if v == http.ErrAbortHandler { //nolint:errorlint // recover returns the sentinel itself.
		panic(v)
	}
	loggerFrom(r.Context()).ErrorContext(r.Context(), "panic in handler", "panic", v, "stack", string(debug.Stack()))
	if rec, ok := w.(*recorder); ok && rec.wroteHeader {
		// A half written answer cannot be repaired: close the connection.
		panic(http.ErrAbortHandler)
	}
	WriteProblem(w, r, ErrInternal)
}

// hostMiddleware rejects a request whose Host is not allowed. An entry without a port matches every port.
func hostMiddleware(allowed []string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !hostAllowed(allowed, r.Host) {
				WriteProblem(w, r, ErrHostNotAllowed)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func hostAllowed(allowed []string, host string) bool {
	if host == "" {
		return false
	}
	host = strings.ToLower(host)
	name := host
	if h, _, err := net.SplitHostPort(host); err == nil {
		name = h
		if strings.Contains(h, ":") {
			name = "[" + h + "]" // An IPv6 address keeps its brackets, like the entry.
		}
	}
	for _, a := range allowed {
		if a == host {
			return true
		}
		if _, _, err := net.SplitHostPort(a); err != nil && a == name {
			return true // The entry has no port, so every port matches.
		}
	}
	return false
}

// securityHeadersMiddleware sets the headers for browsers on every answer. The API answers are
// private to the caller: no cache stores them.
func securityHeadersMiddleware() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			h.Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "same-origin")
			h.Set("Cache-Control", "no-store")
			next.ServeHTTP(w, r)
		})
	}
}

// corsMiddleware answers CORS requests with credentials for the allowed origins of the app, and for
// no other origin. On the real host the app and the API share one origin and need none of this.
func corsMiddleware(origins []string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			allowed := origin != "" && slices.Contains(origins, strings.ToLower(origin))
			// The answer depends on the Origin header, so a cache must know.
			w.Header().Add("Vary", "Origin")
			if allowed {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", origin)
				h.Set("Access-Control-Allow-Credentials", "true")
				h.Set("Access-Control-Expose-Headers", headerRequestID)
			}
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				if allowed {
					h := w.Header()
					h.Add("Vary", "Access-Control-Request-Method")
					h.Add("Vary", "Access-Control-Request-Headers")
					h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
					h.Set("Access-Control-Allow-Headers", "Content-Type, "+headerCSRF)
					h.Set("Access-Control-Max-Age", "600")
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// originMiddleware rejects a writing request without an allowed Origin header. Every browser sends
// Origin on a writing request, so a missing header is not a browser. The MCP endpoint is the one
// exception: its clients are programs with a bearer token, and they send no Origin. A request there
// that does carry one must still name an allowed origin, which keeps a web page that a DNS rebinding
// attack points at the server out.
func originMiddleware(origins []string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
				origin := r.Header.Get("Origin")
				if r.URL.Path == MCPPath && origin == "" {
					break
				}
				if !slices.Contains(origins, strings.ToLower(origin)) {
					WriteProblem(w, r, ErrOriginNotAllowed)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// isPictureUpload reports whether the request is the upload of a wish picture, the one route with a
// larger body.
func isPictureUpload(r *http.Request) bool {
	if r.Method != http.MethodPut {
		return false
	}
	rest, ok := strings.CutPrefix(r.URL.Path, APIBasePath+"/wishes/")
	if !ok {
		return false
	}
	id, ok := strings.CutSuffix(rest, "/picture")
	return ok && id != "" && !strings.Contains(id, "/")
}

// bodyLimitMiddleware caps the request body: 1 MiB, and for the upload of a picture the picture limit.
func bodyLimitMiddleware() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			limit := int64(MaxBodyBytes)
			if isPictureUpload(r) {
				limit = MaxPictureBodyBytes
			}
			r.Body = http.MaxBytesReader(w, r.Body, limit)
			next.ServeHTTP(w, r)
		})
	}
}

// lifecycleMiddleware lets a handler see that the server shuts down.
func lifecycleMiddleware(lc *Lifecycle) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), keyLifecycle, lc)))
		})
	}
}
