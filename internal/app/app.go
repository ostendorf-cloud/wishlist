// SPDX-License-Identifier: Apache-2.0

// Package app wires the services of the wishlist into one HTTP handler.
package app

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/wishlist/internal/api/gen"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/wishlist/internal/guest"
	"github.com/ostendorf-cloud/wishlist/internal/httpserver"
	"github.com/ostendorf-cloud/wishlist/internal/mcp"
	"github.com/ostendorf-cloud/wishlist/internal/metrics"
	"github.com/ostendorf-cloud/wishlist/internal/owner"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/preview"
)

// The three services are all called Service in their package, and an embedded field takes the name of
// its type. The aliases give the fields three names.
type (
	authHandlers  = auth.Service
	ownerHandlers = owner.Service
	guestHandlers = guest.Service
)

// Handlers implements every operation of the contract. The three services have no method in common.
type Handlers struct {
	*authHandlers
	*ownerHandlers
	*guestHandlers
}

var _ gen.StrictServerInterface = Handlers{}

// Options are the inputs of New.
type Options struct {
	Config    config.Config
	Pool      *pgxpool.Pool
	Logger    *slog.Logger
	Metrics   *httpserver.Metrics
	Lifecycle *httpserver.Lifecycle
	// Pictures is the object store of the wish pictures. Nil turns pictures off.
	Pictures picture.Store
	// Previewer fetches the page of a shop link. It is a preview.Client of the default options when nil.
	Previewer owner.Previewer
	// Now is the clock of the services. It is time.Now when nil.
	Now func() time.Time
}

// App is the assembled server side.
type App struct {
	// Handler serves the API below /api.
	Handler http.Handler
	// Auth is kept for the clean-up of expired sessions.
	Auth *auth.Service
	// Owner is kept for the clean-up of unused pictures.
	Owner *owner.Service
}

// New builds the handler of the API.
func New(opts Options) (*App, error) {
	cfg := opts.Config
	domain := metrics.New(opts.Metrics.Registry())
	cookies := auth.Cookies{Insecure: cfg.InsecureCookies, SessionTTL: cfg.SessionTTL}
	var oidcOptions *auth.OIDCOptions
	if o := cfg.OIDC; o.Enabled() {
		if len(cfg.AllowedOrigins) == 0 {
			return nil, fmt.Errorf("build the sign-in: OIDC needs an allowed origin to return to")
		}
		oidcOptions = &auth.OIDCOptions{
			Issuer: o.Issuer, ClientID: o.ClientID, ClientSecret: o.ClientSecret.Reveal(),
			Name: o.Name, RedirectURL: o.RedirectURL, AppOrigin: cfg.AllowedOrigins[0],
			RequiredClaim: o.RequiredClaim, RequiredValue: o.RequiredValue,
		}
	}
	authService, err := auth.New(auth.Options{
		DB: opts.Pool, Cookies: cookies, Logger: opts.Logger,
		Limiter:         auth.NewLimiter(cfg.AuthAttempts, cfg.AuthWindow, opts.Now),
		ClientIPHeader:  cfg.ClientIPHeader,
		AccountsCreated: domain.AccountsCreated,
		TOTPKey:         cfg.TOTPKeyValue(),
		TokenFailures:   domain.McpAuthFailures,
		Now:             opts.Now,
		OIDC:            oidcOptions,
		SignupEnabled:   cfg.SignupEnabled,
	})
	if err != nil {
		return nil, fmt.Errorf("build the sign-in: %w", err)
	}
	previewer := opts.Previewer
	if previewer == nil {
		previewer = preview.New(preview.Options{})
	}
	ownerService := owner.New(owner.Options{
		DB: opts.Pool, Metrics: domain, Pictures: opts.Pictures, Previewer: previewer, Account: authService,
		Logger: opts.Logger, Now: opts.Now,
	})
	mcpServer := mcp.NewServer(mcp.Options{
		Owner: ownerService, Q: sqlcgen.New(opts.Pool), Logger: opts.Logger, Refused: domain.McpRefusals, Now: opts.Now,
	})
	handler, err := httpserver.New(httpserver.Options{
		Logger:         opts.Logger,
		Metrics:        opts.Metrics,
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedHosts:   cfg.AllowedHosts,
		API: Handlers{
			authHandlers:  authService,
			ownerHandlers: ownerService,
			guestHandlers: guest.New(guest.Options{
				DB: opts.Pool, Cookies: cookies, Metrics: domain, Pictures: opts.Pictures, Logger: opts.Logger,
				Limiter:        auth.NewLimiter(cfg.GuestWrites, cfg.GuestWindow, opts.Now),
				ClientIPHeader: cfg.ClientIPHeader,
				Now:            opts.Now,
			}),
		},
		Sessions:  authService,
		MCP:       mcpServer.Handler(authService, httpserver.WriteProblem),
		Lifecycle: opts.Lifecycle,
	})
	if err != nil {
		return nil, err
	}
	return &App{Handler: handler, Auth: authService, Owner: ownerService}, nil
}
