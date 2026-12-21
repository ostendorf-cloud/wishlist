// SPDX-License-Identifier: Apache-2.0

// Package httpserver builds the HTTP side of the server: the router, the middleware, the health
// endpoints and the metrics.
package httpserver

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/reqctx"
)

const (
	// APIBasePath is where the API is mounted. The host of the app routes this prefix to the server.
	APIBasePath = "/api"
	// MCPPath is where the MCP endpoint is mounted. API tokens are valid here and nowhere else.
	MCPPath           = APIBasePath + "/mcp"
	readHeaderTimeout = 10 * time.Second
	idleTimeout       = 2 * time.Minute
	readyTimeout      = 2 * time.Second
	bodyTimeout       = 30 * time.Second
)

// Pinger checks that a backing service answers.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Authenticator finds the session of a request.
type Authenticator interface {
	Authenticate(ctx context.Context, r *http.Request) (auth.Session, error)
}

// Options are the inputs of the API handler.
type Options struct {
	Logger         *slog.Logger
	Metrics        *Metrics
	AllowedOrigins []string
	AllowedHosts   []string
	// API answers the operations of the contract.
	API gen.StrictServerInterface
	// Sessions authenticates the operations that need a session.
	Sessions Authenticator
	// MCP serves the MCP endpoint at MCPPath. It checks the API token itself. Nil leaves the path to
	// the contract, which answers not found.
	MCP http.Handler
	// NewID makes a request ID. The default is a UUIDv7.
	NewID func() string
	// Lifecycle tells the handlers about the shutdown. The default never ends.
	Lifecycle *Lifecycle
}

// New builds the handler of the API below APIBasePath, with its middleware.
func New(opts Options) (http.Handler, error) {
	if opts.Logger == nil {
		opts.Logger = slog.New(slog.DiscardHandler)
	}
	if opts.NewID == nil {
		opts.NewID = NewRequestID
	}
	if opts.Lifecycle == nil {
		opts.Lifecycle = NewLifecycle()
	}
	spec, err := gen.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load the embedded contract: %w", err)
	}
	requirements := securityOf(spec)

	strict := gen.NewStrictHandlerWithOptions(opts.API, []gen.StrictMiddlewareFunc{
		contextMiddleware(), securityMiddleware(requirements, opts.Sessions),
	}, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  requestError,
		ResponseErrorHandlerFunc: WriteProblem,
	})
	mux := http.NewServeMux()
	handler := gen.HandlerWithOptions(strict, gen.StdHTTPServerOptions{
		BaseURL:    APIBasePath,
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			requestError(w, r, err)
		},
	})
	// A path or a method the contract does not know gets the problem answer, not the plain text of the mux.
	root := http.NewServeMux()
	if opts.MCP != nil {
		root.Handle(MCPPath, opts.MCP)
	}
	root.HandleFunc(APIBasePath+"/", func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern == "" {
			WriteProblem(w, r, ErrNotFound)
			return
		}
		handler.ServeHTTP(w, r)
	})
	root.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { WriteProblem(w, r, ErrNotFound) })

	route := func(r *http.Request) string {
		if opts.MCP != nil && r.URL.Path == MCPPath {
			return MCPPath
		}
		if _, pattern := mux.Handler(r); pattern != "" {
			return pattern
		}
		return "unmatched"
	}
	return chain(root,
		recoverMiddleware(),
		requestIDMiddleware(opts.Logger, opts.NewID),
		observeMiddleware(opts.Metrics, route),
		hostMiddleware(opts.AllowedHosts),
		securityHeadersMiddleware(),
		corsMiddleware(opts.AllowedOrigins),
		originMiddleware(opts.AllowedOrigins),
		bodyLimitMiddleware(),
		lifecycleMiddleware(opts.Lifecycle),
	), nil
}

// NewServer wraps a handler in the server with the timeouts of the API.
func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       bodyTimeout,
		WriteTimeout:      bodyTimeout,
		IdleTimeout:       idleTimeout,
	}
}

// NewMetricsHandler serves health, readiness and the metrics. They are on a port of their own, so
// the ingress never routes them to the internet.
func NewMetricsHandler(m *Metrics, db Pinger, lc *Lifecycle) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /readyz", readyz(db, lc))
	mux.Handle("GET /metrics", m.Handler())
	return mux
}

// requirement says what an operation needs from the caller.
type requirement struct {
	session bool
	csrf    bool
}

// securityOf reads, for every operation of the contract, whether it needs a session and a CSRF token.
// The contract is the one place that says so: a new operation needs no code here.
func securityOf(spec *openapi3.T) map[string]requirement {
	out := map[string]requirement{}
	for _, item := range spec.Paths.Map() {
		for _, op := range item.Operations() {
			var req requirement
			if op.Security != nil {
				for _, alt := range *op.Security {
					_, req.session = alt["session"]
					_, req.csrf = alt["csrf"]
				}
			}
			out[op.OperationID] = req
		}
	}
	return out
}

// contextMiddleware hands the writer and the request to the handlers, which need them for cookies.
func contextMiddleware() gen.StrictMiddlewareFunc {
	return func(next gen.StrictHandlerFunc, _ string) gen.StrictHandlerFunc {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, args any) (any, error) {
			return next(reqctx.With(ctx, w, r), w, r, args)
		}
	}
}

// securityMiddleware answers 401 for an operation that needs a session and has none, and 403 for a
// writing operation without the CSRF token of the session. The handler then reads the session from
// the context.
func securityMiddleware(reqs map[string]requirement, sessions Authenticator) gen.StrictMiddlewareFunc {
	return func(next gen.StrictHandlerFunc, operationID string) gen.StrictHandlerFunc {
		req, known := reqs[operationID]
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, args any) (any, error) {
			if !known {
				// A contract without security for this operation: refuse rather than guess.
				return nil, ErrInternal
			}
			if req.session {
				sess, err := sessions.Authenticate(ctx, r)
				if err != nil {
					return nil, err
				}
				if req.csrf {
					if err := auth.CheckCSRF(r, sess); err != nil {
						return nil, err
					}
				}
				ctx = auth.WithSession(ctx, sess)
			}
			return next(ctx, w, r, args)
		}
	}
}
