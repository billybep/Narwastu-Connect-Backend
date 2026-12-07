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

	"app/internal/auth"
	"app/internal/config"
	"app/internal/server"
	supabase "app/internal/storage"
	"app/pkg/repository"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	db, err := repository.OpenDBWithPool(cfg.DB.DSN(), repository.PoolConfig{
		MaxOpenConns:    cfg.DB.MaxOpenConns,
		MaxIdleConns:    cfg.DB.MaxIdleConns,
		ConnMaxLifetime: cfg.DB.ConnMaxLifetime,
		ConnMaxIdleTime: cfg.DB.ConnMaxIdleTime,
	})
	if err != nil {
		slog.Error("failed to connect database", "error", err)
		os.Exit(1)
	}
	if sqlDB, sqlErr := db.DB(); sqlErr == nil {
		defer func() {
			if closeErr := sqlDB.Close(); closeErr != nil {
				slog.Error("failed to close database pool", "error", closeErr)
			}
		}()
	}

	if cfg.DB.AutoMigrate {
		if err := server.RunAutoMigrate(db); err != nil {
			slog.Error("failed to run auto-migrate", "error", err)
			os.Exit(1)
		}
	}

	supabaseClient := supabase.NewClient(
		cfg.Supabase.URL+"/storage/v1",
		cfg.Supabase.Key,
		cfg.Supabase.Bucket,
	)
	slog.Info("supabase client initialized")

	firebaseClient, err := auth.NewFirebaseClient(
		cfg.Firebase.ServiceAccountJSON,
		cfg.Firebase.CredentialsFile,
	)
	if err != nil {
		slog.Error("failed to initialize firebase client", "error", err)
		os.Exit(1)
	}

	e := server.New(server.Dependencies{
		Config:   cfg,
		DB:       db,
		Supabase: supabaseClient,
		Firebase: firebaseClient,
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("starting HTTP server", "port", cfg.Port, "env", cfg.AppEnv)
		if err := e.Start(":" + cfg.Port); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server exited unexpectedly", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down HTTP server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(shutdownCtx); err != nil {
		slog.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}
	slog.Info("server shutdown complete")
}
