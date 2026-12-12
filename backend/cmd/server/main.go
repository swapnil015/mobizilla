// Command server runs the Mobizilla API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"mobizilla/backend/internal/auth"
	"mobizilla/backend/internal/config"
	"mobizilla/backend/internal/db"
	"mobizilla/backend/internal/httpx"
	"mobizilla/backend/internal/seed"
	"mobizilla/backend/internal/server"
	"mobizilla/backend/internal/tradein"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)
	if err := run(log); err != nil {
		log.Error("fatal", "err", err.Error())
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.CSRFSecretRandom {
		log.Warn("CSRF_SECRET not set: using a random per-process secret (development only; CSRF tokens reset on restart)")
	}
	if cfg.AnthropicAPIKey == "" {
		log.Info("ANTHROPIC_API_KEY not set: dAIno uses the rule-based assistant")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool, log); err != nil {
		return err
	}
	if err := tradein.Sync(ctx, pool); err != nil {
		return fmt.Errorf("sync trade-in models: %w", err)
	}
	if cfg.Seed {
		if err := seed.Run(ctx, pool, log); err != nil {
			return err
		}
	}
	auth.WarmDummyHash()

	limits := httpx.DefaultLimits()
	httpx.StartSweeper(ctx, time.Minute, limits.All()...)

	handler, store := server.New(server.Deps{Config: cfg, Pool: pool, Log: log, Limits: limits})
	store.StartJanitor(ctx, log)

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second, // chat may wait up to 20 s on Claude
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", srv.Addr, "env", cfg.Env)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Info("shutting down")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
