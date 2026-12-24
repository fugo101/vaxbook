// Command vaxbook is the single VaxBook binary (SAD §4): it applies migrations at
// startup and serves the HTTP API.
//
//	vaxbook              run the server (configured by VAXBOOK_* env vars)
//	vaxbook healthcheck  exit 0 if the local server's /healthz answers 200
//	                     (for container health checks; the image has no curl)
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fugo101/vaxbook/apps/api/internal/consent"
	"github.com/fugo101/vaxbook/apps/api/internal/httpapi"
	"github.com/fugo101/vaxbook/apps/api/internal/identity"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/clock"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/config"
	"github.com/fugo101/vaxbook/apps/api/internal/platform/logging"
	"github.com/fugo101/vaxbook/apps/api/internal/profiles"
	"github.com/fugo101/vaxbook/apps/api/internal/rulesource"
	"github.com/fugo101/vaxbook/apps/api/internal/store"
	"github.com/fugo101/vaxbook/apps/web"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "vaxbook:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}
	// Load and validate the snapshot before opening the database. Only dev
	// permits an illustrative snapshot (SAD §5.8 "Delivery to the browser").
	rules, err := rulesource.Embedded(cfg.Env)
	if err != nil {
		return err
	}
	webFiles := web.Files()
	if err := requireWeb(webFiles, cfg.Env); err != nil {
		return err
	}
	// The engine's today is the calendar date in Asia/Ho_Chi_Minh (SAD
	// §5.1): a binary without zone data stops here.
	zone, err := profiles.LoadZone()
	if err != nil {
		return err
	}
	logger := logging.New(os.Stdout, cfg.LogLevel)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if err := store.Migrate(ctx, db, logger); err != nil {
		return err
	}
	client := store.NewClient(db)

	var mailer identity.Mailer
	switch cfg.Mailer {
	case "console": // config allows it only in dev
		mailer = identity.ConsoleMailer{Logger: logger}
	default:
		return fmt.Errorf("mailer %q is not implemented", cfg.Mailer)
	}

	consents := consent.New(client, clock.Real{}, consent.Current(), profiles.DeleteAll)
	handler, err := httpapi.NewHandler(httpapi.Options{
		AppHost:  cfg.AppHost,
		Identity: identity.New(client, mailer, clock.Real{}, cfg.OTPPepper, profiles.DeleteAll, consent.DeleteRecords),
		Consent:  consents,
		Profiles: profiles.New(client, clock.Real{}, consents, zone),
		Ping:     db.PingContext,
		Logger:   logger,
		RuleSet:  func() *rulesource.Current { return rules },
		Web:      webFiles,
	})
	if err != nil {
		return err
	}

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
		// No BaseContext from the signal context: SIGTERM must let in-flight
		// requests finish (Shutdown drains them), not cancel their DB work.
	}

	// Listen before logging, so the log names the bound address (a port of 0
	// gets a free one; the shutdown test relies on it).
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.HTTPAddr)
	if err != nil {
		return err
	}
	errc := make(chan error, 1)
	go func() {
		logger.Info("listening", slog.String("addr", ln.Addr().String()), slog.String("env", string(cfg.Env)))
		errc <- srv.Serve(ln)
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// requireWeb refuses to start without the web app. Only dev runs without it,
// for work on the API alone.
func requireWeb(files fs.FS, env config.Env) error {
	if env != config.EnvDev && !httpapi.HasWeb(files) {
		return errors.New("no web build is embedded (run `task build`); only VAXBOOK_ENV=dev starts without one")
	}
	return nil
}

// healthcheck calls /healthz on the local listener.
func healthcheck() int {
	addr := os.Getenv("VAXBOOK_HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		return 1
	}
	if host == "" {
		host = "127.0.0.1"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	// The target is this process's own listener, from its own configuration.
	url := "http://" + net.JoinHostPort(host, port) + "/healthz"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil) //nolint:gosec // G704: not user-controlled
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		return 1
	}
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // G704: not user-controlled
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		return 1
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "healthcheck: status", resp.StatusCode)
		return 1
	}
	return 0
}
