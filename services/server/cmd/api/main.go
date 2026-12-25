package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/friesipayung/medhabit/services/server/internal/config"
	"github.com/friesipayung/medhabit/services/server/internal/db"
	"github.com/friesipayung/medhabit/services/server/internal/httpapi"
	"github.com/friesipayung/medhabit/services/server/internal/migrate"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("konfigurasi tidak valid", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if cfg.RunMigrations {
		migrateCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
		err := migrate.Up(migrateCtx, cfg.DatabaseURL)
		cancel()
		if err != nil {
			logger.Error("migrasi gagal", "err", err)
			os.Exit(1)
		}
		logger.Info("migrasi selesai")
	}

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database tidak dapat dibuka", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	api := httpapi.New(pool, cfg, logger)
	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("API mendengarkan", "addr", cfg.Addr(), "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		logger.Info("sinyal berhenti diterima")
	case err := <-errCh:
		logger.Error("server berhenti tak terduga", "err", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown gagal", "err", err)
		os.Exit(1)
	}
	logger.Info("API berhenti")
}
