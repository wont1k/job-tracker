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

	userStore := repository.NewUsersStore(db)
	authService := service.NewAuthService(userStore, cfg.JWTSecret)
	authHandler := handlers.NewHandlersAuth(authService)

	mux.HandleFunc("POST /auth/register", authHandler.Register)
	mux.HandleFunc("POST /auth/login", authHandler.Login)

	auth := middleware.Auth(authService)
	mux.Handle("GET /applications", auth(http.HandlerFunc(handler.GetAllApplication)))
	mux.Handle("POST /applications", auth(http.HandlerFunc(handler.CreateApplication)))
	mux.Handle("GET /applications/{id}", auth(http.HandlerFunc(handler.GetApplicationById)))
	mux.Handle("PUT /applications/{id}", auth(http.HandlerFunc(handler.UpdateApplication)))
	mux.Handle("DELETE /applications/{id}", auth(http.HandlerFunc(handler.DeleteApplication)))
	mux.HandleFunc("/auth/register", handlers.MethodNotAllowed("POST"))
	mux.HandleFunc("/auth/login", handlers.MethodNotAllowed("POST"))
	mux.HandleFunc("/applications", handlers.MethodNotAllowed("GET, HEAD, POST"))
	mux.HandleFunc("/applications/{id}", handlers.MethodNotAllowed("GET, HEAD, PUT, DELETE"))
	mux.HandleFunc("/", handlers.NotFound)

	stageStore := repository.NewStageStore(db)
	stageService := service.NewStageService(stageStore)
	stageHandler := handlers.NewHandlersStage(stageService)

	mux.Handle("POST /applications/{id}/stages", auth(http.HandlerFunc(stageHandler.CreateAndUpdateStage)))
	mux.HandleFunc("/applications/{id}/stages", handlers.MethodNotAllowed("POST"))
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
