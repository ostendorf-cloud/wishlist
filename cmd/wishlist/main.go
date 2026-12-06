// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ostendorf-cloud/govue/account"
	"github.com/ostendorf-cloud/govue/analytics"
	"github.com/ostendorf-cloud/govue/clientip"
	"github.com/ostendorf-cloud/govue/health"
	"github.com/ostendorf-cloud/govue/httpserver"
	"github.com/ostendorf-cloud/govue/logging"
	"github.com/ostendorf-cloud/govue/metrics"
	"github.com/ostendorf-cloud/govue/oidc"

	"github.com/ostendorf-cloud/wishlist/internal/accounts"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/guest"
	"github.com/ostendorf-cloud/wishlist/internal/mcp"
	"github.com/ostendorf-cloud/wishlist/internal/objectstore"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/preview"
	"github.com/ostendorf-cloud/wishlist/internal/usage"
	"github.com/ostendorf-cloud/wishlist/internal/webapp"
	"github.com/ostendorf-cloud/wishlist/internal/webapp/owner"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}

	logger := logging.New(os.Stdout, cfg.LogLevel)

	checks := health.New()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The pool is built at once and connects on first use. The schema is
	// applied in the background, retrying until the database is there, and
	// /readyz stays unready until it is.
	db, waitMigration, err := startDatabase(ctx, cfg.Database, logger, checks)
	if err != nil {
		return err
	}
	defer func() {
		stop()
		waitMigration()
		db.Close()
	}()

	registry := metrics.NewRegistry()
	events := usage.New(func(name, help string) func() {
		return metrics.NewCounter(registry, name, help)
	})
	ips := clientip.NewResolver(cfg.TrustedProxies)
	views, err := webapp.NewViews(cfg.Umami, cfg.SiteHostname(), ips, logger, nil,
		metrics.NewCounter(registry, "analytics_views_dropped_total",
			"Page views lost to a full queue or a shutdown before they reached Umami."))
	if err != nil {
		return fmt.Errorf("wishlist: %w", err)
	}
	// govue logs only failures, so the one startup line is ours. It names no
	// URL, which an operator may have put a secret into.
	if views.Enabled() {
		logger.Info("page view counting is on", "site_host", cfg.SiteHostname())
	} else {
		logger.Info("page view counting is off: UMAMI_URL and UMAMI_WEBSITE_ID are not set")
	}
	// The server has stopped by the time this runs: send the views still
	// queued, within a bound.
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), analyticsCloseTimeout)
		defer cancel()
		if err := closeResult(logger, views.Close(closeCtx)); err != nil {
			logger.Warn("closing the page view client failed", "error", err)
		}
	}()

	// The worker that writes the audit rows of refused MCP tokens outlives the
	// server: it ends after the listener has drained, and before the database
	// closes (this defer runs before the one above).
	workerCtx, endWorkers := context.WithCancel(context.Background())
	var workers sync.WaitGroup
	defer func() {
		endWorkers()
		workers.Wait()
	}()
	startWorker := func(run func(context.Context)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			run(workerCtx)
		}()
	}
	refusalsDropped := metrics.NewCounter(registry, "mcp_refusal_audits_dropped_total",
		"Audit rows of refused MCP tokens lost to a full queue.")
	refusalsLimited := metrics.NewCounter(registry, "mcp_refusal_audits_limited_total",
		"Audit rows of refused MCP tokens not recorded because the token was over 60 a minute. Refusals of unknown secrets share one key and count here too.")

	// Pictures stay off without an object store. The interface is left nil then,
	// never a nil *objectstore.Client, which would look configured.
	var pictures webapp.Pictures
	if cfg.ObjectStore.Enabled() {
		client, err := objectstore.New(pictureStoreConfig(cfg.ObjectStore))
		if err != nil {
			return fmt.Errorf("wishlist: %w", err)
		}
		pictures = client
		logPictureUploadOn(logger, cfg.ObjectStore.Endpoint, cfg.ObjectStore.Region, cfg.ObjectStore.Bucket)
	} else {
		logger.Info("picture upload is off: OBJECT_STORE_ENDPOINT is not set")
	}

	// The owner API gets the owner's side of the store and nothing else. The
	// sign in gets the credentials side.
	handler, err := buildHandler(logger, handlerDeps{
		owners:      events.Owner(db.Owners()),
		guests:      events.Guests(db.Guests()),
		accounts:    accounts.New(events.Accounts(db.Accounts())),
		identities:  accounts.NewIdentities(db.Accounts()),
		pictures:    pictures,
		mcpOwner:    events.MCPOwner(db.Owners()),
		mcpTokens:   events.MCPTokens(db.MCPTokens()),
		mcpWorker:   startWorker,
		mcpDropped:  refusalsDropped,
		mcpLimited:  refusalsLimited,
		cfg:         cfg,
		ips:         ips,
		views:       views,
		httpMetrics: metrics.NewHTTP(registry),
	})
	if err != nil {
		return err
	}

	return httpserver.RunMetrics(ctx, httpserver.Config{
		Addr:    cfg.Addr,
		Handler: handler,
		Logger:  logger,
		// Failing the readiness probe before the drain delay starts is what
		// lets a load balancer stop sending new requests before the server
		// stops accepting connections at all.
		BeforeShutdown: checks.Drain,
	}, httpserver.MetricsConfig{
		Addr:    cfg.MetricsAddr,
		Handler: buildMetricsHandler(checks, metrics.Handler(registry)),
	})
}

// analyticsCloseTimeout bounds how long shutdown waits for queued page views
// to reach Umami.
const analyticsCloseTimeout = 5 * time.Second

// closeResult turns a missed shutdown deadline into a warning: views that
// did not reach Umami in time are lost, which is no failure. Other errors
// pass through to the caller.
func closeResult(logger *slog.Logger, err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		logger.Warn("page views still queued at shutdown were not sent", "error", err)
		return nil
	}
	return err
}

// handlerDeps is what the public handler is built from.
type handlerDeps struct {
	owners owner.Store
	// guests is the guest's side of the store. Nil mounts no guest route.
	guests   guest.Store
	accounts account.Store
	// identities maps a provider identity to an owner. Used only when cfg.OIDC
	// is set.
	identities auth.Identities
	// pictures is the object store of the uploaded pictures. Nil turns the
	// upload off.
	pictures webapp.Pictures
	// mcpOwner and mcpTokens are the sides of the store the MCP endpoint
	// uses. Both nil mounts no MCP route and no token route.
	mcpOwner  mcp.Owner
	mcpTokens mcp.Tokens
	// mcpWorker starts the background work of the MCP endpoint (the audit rows
	// of refused tokens) and owns its end. Nil starts nothing, so a test that
	// needs the rows starts the worker itself.
	mcpWorker func(run func(context.Context))
	// mcpDropped counts an audit row lost to a full queue. Nil counts nothing.
	mcpDropped func()
	// mcpLimited counts an audit row not recorded because its token was over
	// its bound. Nil counts nothing.
	mcpLimited func()
	cfg        config.Config
	// ips resolves the client address. Nil builds it from cfg.TrustedProxies.
	ips *clientip.Resolver
	// views counts page views. Nil counts nothing.
	views *analytics.Client
	// httpMetrics counts the requests by route pattern. Nil counts nothing.
	httpMetrics *metrics.HTTP
	// tune lets a test change the sign in's limits and clock. Nil in main.
	tune func(*auth.Config)
}

// webappConfig connects the sign in to the public handler. Tests build the
// config here and weaken one part to prove a check notices.
func webappConfig(logger *slog.Logger, d handlerDeps) (webapp.Config, error) {
	dist, err := fs.Sub(distFS, "dist")
	if err != nil {
		return webapp.Config{}, fmt.Errorf("wishlist: %w", err)
	}
	// The imprint and the privacy page read the operator out of the page, see
	// operator.go. Nothing is served without one.
	dist, err = withOperator(dist, d.cfg.Operator)
	if err != nil {
		return webapp.Config{}, fmt.Errorf("wishlist: %w", err)
	}

	ips := d.ips
	if ips == nil {
		ips = clientip.NewResolver(d.cfg.TrustedProxies)
	}
	authCfg := auth.Config{
		Accounts:         d.accounts,
		ClientIPs:        ips,
		Logger:           logger,
		RegistrationOpen: d.cfg.RegistrationOpen,
		AllowPlainHTTP:   d.cfg.AllowPlainHTTP,
	}
	if d.cfg.OIDC.Enabled() {
		provider, err := oidc.New(oidc.Config{
			Issuer:       d.cfg.OIDC.Issuer,
			ClientID:     d.cfg.OIDC.ClientID,
			ClientSecret: d.cfg.OIDC.ClientSecret,
			RedirectURL:  d.cfg.SiteURL + auth.Prefix + "/oidc/callback",
		})
		if err != nil {
			return webapp.Config{}, fmt.Errorf("wishlist: %w", err)
		}
		authCfg.OIDC = &auth.OIDCConfig{
			Provider: provider,
			// The same form oidc.New keeps: the issuer is half of every
			// stored identity, so a trailing slash must not change it.
			Issuer:        strings.TrimRight(d.cfg.OIDC.Issuer, "/"),
			Identities:    d.identities,
			PostLogoutURL: d.cfg.SiteURL + "/login",
		}
	}
	if d.tune != nil {
		d.tune(&authCfg)
	}
	signIn, err := auth.New(authCfg)
	if err != nil {
		return webapp.Config{}, fmt.Errorf("wishlist: %w", err)
	}

	// A nil store must stay a nil interface: a typed nil would pass the check.
	var guests webapp.GuestRoutes
	if d.guests != nil {
		// Same rule: a nil object store stays a nil interface, no picture route.
		var readPictures picture.Reader
		if d.pictures != nil {
			readPictures = d.pictures
		}
		api, err := guest.New(guest.Config{
			Store:          d.guests,
			AllowPlainHTTP: d.cfg.AllowPlainHTTP,
			// Only to refuse the owner of a list on its own link.
			Owner:    resolveOwner(signIn),
			Pictures: readPictures,
			Logger:   logger,
		})
		if err != nil {
			return webapp.Config{}, fmt.Errorf("wishlist: %w", err)
		}
		guests = api
	}

	// Same rule: no store, no endpoint, and a nil stays a nil interface.
	var mcpRoutes webapp.MCPRoutes
	var mcpTokens owner.Tokens
	if d.mcpOwner != nil && d.mcpTokens != nil {
		var wishPictures mcp.Pictures
		if d.pictures != nil {
			wishPictures = d.pictures
		}
		srv, err := mcp.New(mcp.Config{
			Owner:    d.mcpOwner,
			Tokens:   d.mcpTokens,
			Pictures: wishPictures,
			ClientIP: ips,
			Logger:   logger,
			// A refusal's audit row is lost to a full queue, see internal/mcp.
			OnRefusalDropped: d.mcpDropped,
			OnRefusalLimited: d.mcpLimited,
		})
		if err != nil {
			return webapp.Config{}, fmt.Errorf("wishlist: %w", err)
		}
		if d.mcpWorker != nil {
			d.mcpWorker(srv.Run)
		}
		mcpRoutes = srv
		mcpTokens = srv.Tokens()
	}

	return webapp.Config{
		Store:     d.owners,
		MCP:       mcpRoutes,
		MCPTokens: mcpTokens,
		GuestAPI:  guests,
		Owner:     resolveOwner(signIn),
		// The link import. Its fetcher refuses every address that is not
		// public at connect time and takes the defaults for time and size.
		Previewer: preview.New(preview.Config{}),
		Pictures:  d.pictures,
		// Every unsafe request of a signed in session needs that session's
		// token. A request without a session carries no authority, and the
		// protector's origin check still applies to it.
		CSRFExpected: signIn.CSRFExpected(),
		Auth:         signIn,
		ClientIPs:    ips,
		Views:        d.views,
		HTTPMetrics:  d.httpMetrics,
		// The same proxies decide whether X-Forwarded-Proto is believed for HSTS.
		TrustedProxies: d.cfg.TrustedProxies,
		Dist:           dist,
		Logger:         logger,
	}, nil
}

// pictureStoreConfig is the client's config for the wish pictures. A Get reads
// back at most picture.MaxBytes, the largest object an upload can have stored,
// so no slack is needed.
func pictureStoreConfig(s config.ObjectStore) objectstore.Config {
	cfg := s.Client()
	cfg.MaxObjectBytes = picture.MaxBytes
	return cfg
}

// logPictureUploadOn names where pictures go. It takes the three plain fields
// and never the config value that holds the keys, so no secret can be on the
// path to the logger.
func logPictureUploadOn(logger *slog.Logger, endpoint, region, bucket string) {
	logger.Info("picture upload is on",
		"object_store_endpoint", endpoint,
		"object_store_region", region,
		"object_store_bucket", bucket)
}

// buildHandler serves the owner API, the account routes and the embedded SPA
// bundle, see internal/webapp. Health, readiness and metrics never live here;
// see buildMetricsHandler.
func buildHandler(logger *slog.Logger, d handlerDeps) (http.Handler, error) {
	cfg, err := webappConfig(logger, d)
	if err != nil {
		return nil, err
	}
	handler, err := webapp.Handler(cfg)
	if err != nil {
		return nil, fmt.Errorf("wishlist: %w", err)
	}
	return handler, nil
}

// buildMetricsHandler serves liveness, readiness and a Prometheus scrape on
// the second listener httpserver.RunMetrics opens, the metrics port: never on
// the public listener buildHandler builds, and never routed by the Helm
// chart's own Ingress or HTTPRoute.
func buildMetricsHandler(checks *health.Registry, scrape http.Handler) http.Handler {
	mux := http.NewServeMux()
	checks.Handle(mux)
	mux.Handle("GET /metrics", scrape)
	return mux
}
