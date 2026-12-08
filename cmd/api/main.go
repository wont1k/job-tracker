package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wont1k/job-tracker/internal/config"
	"github.com/wont1k/job-tracker/internal/database"
	"github.com/wont1k/job-tracker/internal/handlers"
	"github.com/wont1k/job-tracker/internal/middleware"
	"github.com/wont1k/job-tracker/internal/repository"
	"github.com/wont1k/job-tracker/internal/service"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer db.Close()
	slog.Info("connected to database")

	applicationStore := repository.NewApplicationStore(db)
	applicationService := service.NewApplicationService(applicationStore)
	handler := handlers.NewHandlers(applicationService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /applications", handler.GetAllApplication)
	mux.HandleFunc("POST /applications", handler.CreateApplication)
	mux.HandleFunc("GET /applications/{id}", handler.GetApplicationById)
	mux.HandleFunc("PUT /applications/{id}", handler.UpdateApplication)
	mux.HandleFunc("DELETE /applications/{id}", handler.DeleteApplication)

	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      middleware.Logging(middleware.Recover(mux)),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("starting server", "port", cfg.ServerPort)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("run server: %w", err)
	case <-ctx.Done():
		slog.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	slog.Info("shutdown complete")
	return nil
}
