package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/flayerlabs/flaunch-anti-bot/internal/config"
	"github.com/flayerlabs/flaunch-anti-bot/internal/models"
)

// TurnstileService interface for Cloudflare Turnstile verification
type TurnstileService interface {
	VerifyFromRequest(ctx context.Context, r *http.Request, token string) error
	VerifyToken(ctx context.Context, token, remoteAddr string) error
}

// SignerService interface for payload signing
type SignerService interface {
	SignPayload(walletAddress string) (*models.Payload, error)
}

// Handler handles HTTP requests
type Handler struct {
	turnstile TurnstileService
	signer    SignerService
	config    *config.Config
}

// New creates a new handler with the required services
func New(turnstile TurnstileService, signer SignerService, cfg *config.Config) *Handler {
	return &Handler{
		turnstile: turnstile,
		signer:    signer,
		config:    cfg,
	}
}

// GeneratePayload handles the payload generation endpoint
func (h *Handler) GeneratePayload(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	h.setCORSHeaders(w)

	// Handle preflight OPTIONS request
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Only allow POST requests
	if r.Method != http.MethodPost {
		h.respondWithError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	ctx := r.Context()

	// Parse request body
	var req models.PayloadRequest
	body, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error("Failed to read request body", "error", err, "remoteAddr", r.RemoteAddr)
		h.respondWithError(w, http.StatusBadRequest, "Failed to read request body")
		return
	}

	if err := json.Unmarshal(body, &req); err != nil {
		slog.Error("Failed to parse JSON", "error", err, "remoteAddr", r.RemoteAddr)
		h.respondWithError(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	// Validate required fields
	if req.Token == "" || req.WalletAddress == "" {
		slog.Warn("Missing required fields", "token", req.Token != "", "walletAddress", req.WalletAddress != "", "remoteAddr", r.RemoteAddr)
		h.respondWithError(w, http.StatusBadRequest, "Missing required fields: token and walletAddress")
		return
	}

	// Validate wallet address format (basic check)
	if !isValidEthereumAddress(req.WalletAddress) {
		slog.Warn("Invalid wallet address format", "walletAddress", req.WalletAddress, "remoteAddr", r.RemoteAddr)
		h.respondWithError(w, http.StatusBadRequest, "Invalid wallet address format")
		return
	}

	// Verify Turnstile token
	if err := h.turnstile.VerifyFromRequest(ctx, r, req.Token); err != nil {
		slog.Warn("Turnstile verification failed", "error", err, "walletAddress", req.WalletAddress, "remoteAddr", r.RemoteAddr)
		h.respondWithJSON(w, http.StatusOK, models.PayloadResponse{
			Success: false,
			Message: "Captcha verification failed",
			Payload: nil,
		})
		return
	}

	// Generate signed payload
	payload, err := h.signer.SignPayload(req.WalletAddress)
	if err != nil {
		slog.Error("Failed to sign payload", "error", err, "walletAddress", req.WalletAddress, "remoteAddr", r.RemoteAddr)
		h.respondWithError(w, http.StatusInternalServerError, "Failed to generate payload")
		return
	}

	slog.Info("Successfully generated payload", "walletAddress", req.WalletAddress, "remoteAddr", r.RemoteAddr, "deadline", payload.Deadline)

	// Return successful response
	h.respondWithJSON(w, http.StatusOK, models.PayloadResponse{
		Success: true,
		Message: "Payload generated successfully",
		Payload: payload,
	})
}

// HealthCheck handles health check requests
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

// setCORSHeaders sets CORS headers based on configuration
func (h *Handler) setCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", strings.Join(h.config.AllowedOrigins, ","))
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// respondWithJSON sends a JSON response
func (h *Handler) respondWithJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("Failed to encode JSON response", "error", err)
	}
}

// respondWithError sends an error response
func (h *Handler) respondWithError(w http.ResponseWriter, status int, message string) {
	h.respondWithJSON(w, status, models.PayloadResponse{
		Success: false,
		Message: message,
		Payload: nil,
	})
}

// isValidEthereumAddress performs basic validation of Ethereum address format
func isValidEthereumAddress(address string) bool {
	// Basic checks: starts with 0x and is 42 characters long
	if len(address) != 42 {
		return false
	}
	if !strings.HasPrefix(strings.ToLower(address), "0x") {
		return false
	}
	// Check if the rest are valid hex characters
	for _, c := range address[2:] {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
