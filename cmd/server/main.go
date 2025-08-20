package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/flayerlabs/flaunch-anti-bot/internal/config"
	"github.com/flayerlabs/flaunch-anti-bot/internal/handler"
	"github.com/flayerlabs/flaunch-anti-bot/internal/service"
)

func main() {
	// Setup logging configuration
	config.SetupLogging()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Initialize services
	var turnstileService handler.TurnstileService = service.NewTurnstileService(cfg.TurnstileSecretKey)

	var signerService handler.SignerService
	signerService, err = service.NewSignerService(cfg.WalletPrivateKey, cfg.PayloadDeadline)
	if err != nil {
		slog.Error("Failed to initialize signer service", "error", err)
		os.Exit(1)
	}

	// Initialize handler
	h := handler.New(turnstileService, signerService, cfg)

	// Setup HTTP routes
	mux := http.NewServeMux()
	mux.HandleFunc("/generate-payload", h.GeneratePayload)
	mux.HandleFunc("/livez", h.HealthCheck)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		slog.Info("Starting server", "Port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server...")

	// Create a context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exited")
}
