// SPDX-License-Identifier: Apache-2.0

// Command server is the wishlist server: `serve`, `migrate`, `healthcheck`, `version` and
// `reset-password`, which gives a locked-out owner a new password.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ostendorf-cloud/wishlist/internal/app"
	"github.com/ostendorf-cloud/wishlist/internal/auth"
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

const usage = "usage: server <serve|migrate|healthcheck|version|--version>\n" +
	"       server reset-password [--remove-second-factor] <email>"

// versionLine is what `version` and `--version` print.
func versionLine() string { return fmt.Sprintf("wishlist %s (%s)", version, revision) }

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "reset-password" {
		return resetPassword(args[1:], stdout, stderr)
	}
	if len(args) != 1 {
		_, _ = fmt.Fprintln(stderr, usage)
		return 2
	}
	command := args[0]
	if command == "--version" {
		command = "version"
	}
	switch command {
	case "serve", "migrate", "healthcheck", "version":
	default:
		_, _ = fmt.Fprintln(stderr, usage)
		return 2
	}

	if command == "version" {
		_, _ = fmt.Fprintln(stdout, versionLine())
		return 0
	}

	ctx, stop := signalContext()
	defer stop()

	logger := slog.New(slog.NewJSONHandler(stdout, nil))
	if err := execute(ctx, command, stdout); err != nil {
		logger.ErrorContext(ctx, "command failed", "command", command, "error", err)
		return 1
	}
	return 0
}

// signalContext ends with the first signal, which starts a clean shutdown. After it the default
// action is back, so a second signal ends the process at once.
func signalContext() (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-ctx.Done()
		stop()
	}()
	return ctx, stop
}

// resetPassword runs `reset-password`. stdout gets the result and nothing else, because it holds
// the password. Log lines and errors go to stderr.
func resetPassword(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("reset-password", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { _, _ = fmt.Fprintln(stderr, usage) }
	removeSecondFactor := flags.Bool("remove-second-factor", false, "remove the second factor and its recovery codes")
	if err := flags.Parse(args); err != nil {
		return 2 // Parse has written the error and the usage.
	}
	// Parse stops at the first argument that is no flag, so a flag after the address counts here.
	if flags.NArg() != 1 || strings.TrimSpace(flags.Arg(0)) == "" {
		flags.Usage()
		return 2
	}

	ctx, stop := signalContext()
	defer stop()

	reset, err := resetOwner(ctx, stderr, flags.Arg(0), *removeSecondFactor)
	if err == nil {
		_, err = io.WriteString(stdout, resetReport(reset))
	}
	if err != nil {
		slog.New(slog.NewJSONHandler(stderr, nil)).ErrorContext(ctx, "command failed", "command", "reset-password", "error", err)
		return 1
	}
	return 0
}

func resetOwner(ctx context.Context, stderr io.Writer, email string, removeSecondFactor bool) (auth.PasswordReset, error) {
	cfg, err := config.Load(os.LookupEnv)
	if err != nil {
		return auth.PasswordReset{}, err
	}
	logger := slog.New(slog.NewJSONHandler(stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	pool, err := db.Connect(ctx, cfg.DatabaseURL.Reveal(), db.WithWait(dbwait.Default(cfg.DatabaseWait, logger)))
	if err != nil {
		return auth.PasswordReset{}, fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	return auth.ResetPassword(ctx, pool, email, removeSecondFactor, time.Now())
}

// resetReport is what `reset-password` prints after a reset.
func resetReport(r auth.PasswordReset) string {
	secondFactor := "The account has no second factor."
	switch {
	case r.SecondFactorOn:
		secondFactor = "The second factor is still on. Signing in needs a code."
	case r.SecondFactorRemoved:
		secondFactor = "The second factor and its recovery codes were removed."
	}
	lines := []string{
		fmt.Sprintf("New password for %s: %s", r.Email, r.Password),
		"It is not shown again. Ask the owner to change it after signing in.",
		"Every session was ended and every API token was revoked.",
		secondFactor,
	}
	if !r.HadPassword {
		lines = append(lines, "The account had no password before. The sign-in through the provider still works.")
	}
	return strings.Join(lines, "\n") + "\n"
}

func execute(ctx context.Context, command string, stdout io.Writer) error {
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
	logger := slog.New(slog.NewJSONHandler(stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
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
