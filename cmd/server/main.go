// SPDX-License-Identifier: Apache-2.0

// Command server is the wishlist server: `serve`, `migrate`, `healthcheck` and `version`.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/app"
	"github.com/ostendorf-cloud/wishlist/internal/config"
	"github.com/ostendorf-cloud/wishlist/internal/db"
	"github.com/ostendorf-cloud/wishlist/internal/dbwait"
	"github.com/ostendorf-cloud/wishlist/internal/httpserver"
	"github.com/ostendorf-cloud/wishlist/internal/objectstore"
	"github.com/ostendorf-cloud/wishlist/internal/picture"
)

// Set by the linker: -X main.version=... -X main.revision=...
var (
	version  = "dev"
	revision = "unknown"
)

// cleanupInterval is how often expired sessions and unused pictures are deleted.
const cleanupInterval = 10 * time.Minute

const usage = "usage: server <serve|migrate|healthcheck|version|--version>"

// versionLine is what `version` and `--version` print.
func versionLine() string { return fmt.Sprintf("wishlist %s (%s)", version, revision) }

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	command := args[0]
	if command == "--version" {
		command = "version"
	}
	switch command {
	case "serve", "migrate", "healthcheck", "version":
	default:
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}

	if command == "version" {
		fmt.Println(versionLine())
		return 0
	}

	// The first signal starts a clean shutdown. After it the default action is back, so a second
	// signal ends the process at once.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	go func() {
		<-ctx.Done()
		stop()
	}()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := execute(ctx, command); err != nil {
		logger.ErrorContext(ctx, "command failed", "command", command, "error", err)
		return 1
	}
	return 0
}

func execute(ctx context.Context, command string) error {
	if command == "healthcheck" {
		addr, err := config.LoadMetricsAddr(os.LookupEnv)
		if err != nil {
			return err
		}
		return httpserver.Healthcheck(ctx, addr)
	}

	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	logger.InfoContext(ctx, "starting", "command", command, "version", version, "revision", revision)

	wait := db.WithWait(dbwait.Default(cfg.DatabaseWait, logger))
	if command == "migrate" {
		return db.Migrate(ctx, cfg.DatabaseURL.Reveal(), logger, wait)
	}
	return serve(ctx, logger, cfg, wait)
}

func serve(ctx context.Context, logger *slog.Logger, cfg config.Config, wait db.Option) error {
	if err := cfg.ValidateServe(); err != nil {
		return err
	}
	pool, err := db.Connect(ctx, cfg.DatabaseURL.Reveal(), wait)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	pictures, err := newPictureStore(cfg.ObjectStore)
	if err != nil {
		return err
	}
	if pictures == nil {
		logger.Info("pictures are off: no object store is configured")
	}
	if !cfg.SignupEnabled && !cfg.OIDC.Enabled() {
		logger.Info("nobody can create an account: sign-up is closed and no OpenID Connect provider is set")
	}

	lifecycle := httpserver.NewLifecycle()
	metrics := httpserver.NewMetrics()
	server, err := app.New(app.Options{
		Config: cfg, Pool: pool, Logger: logger, Metrics: metrics, Lifecycle: lifecycle, Pictures: pictures,
	})
	if err != nil {
		return err
	}

	api, err := httpserver.Listen(ctx, httpserver.NewServer(cfg.ListenAddr, server.Handler))
	if err != nil {
		return err
	}
	ops, err := httpserver.Listen(ctx, httpserver.NewMetricsServer(cfg.MetricsAddr, httpserver.NewMetricsHandler(metrics, pool, lifecycle)))
	if err != nil {
		_ = api.Listener.Close()
		return err
	}

	// The clean-up of expired sessions and of unused pictures runs until the shutdown begins.
	cleanupCtx, stopCleanup := context.WithCancel(ctx)
	var cleanups sync.WaitGroup
	cleanups.Go(func() { server.Auth.RunCleanup(cleanupCtx, cleanupInterval) })
	cleanups.Go(func() { server.Owner.RunImageCleanup(cleanupCtx, cleanupInterval) })
	defer func() {
		stopCleanup()
		cleanups.Wait()
	}()

	err = httpserver.Run(ctx, logger, httpserver.ShutdownTimeout, cfg.ShutdownDrainDelay, lifecycle, api, ops)
	if err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("run servers: %w", err)
	}
	return nil
}

// newPictureStore builds the client of the object store. It returns nil without an error when the
// settings turn pictures off. The nil is a nil interface, which the services check.
func newPictureStore(cfg config.ObjectStore) (picture.Store, error) {
	if !cfg.Enabled() {
		return nil, nil //nolint:nilnil // Nil store means pictures are off.
	}
	client, err := objectstore.New(objectstore.Config{
		Endpoint: cfg.Endpoint, Region: cfg.Region, Bucket: cfg.Bucket,
		AccessKey: cfg.AccessKey.Reveal(), SecretKey: cfg.SecretKey.Reveal(),
	})
	if err != nil {
		return nil, fmt.Errorf("object store: %w", err)
	}
	return client, nil
}
