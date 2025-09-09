package routes

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/pushinmain/observe-e-comm/services/auth/internal/handler/dto"
	handler "github.com/pushinmain/observe-e-comm/services/auth/internal/handler/http"
	"go.uber.org/zap"
)

type Router struct {
	Mux *chi.Mux
}

func SetupRoutes(
	h *handler.AuthHandler,
	logger *zap.Logger,
) *Router {
	r := chi.NewRouter()

	r.Route("/api", func(r chi.Router) {
		r.Post("/register", registerAdapter(h, logger))
		r.Post("/login", loginAdapter(h, logger))
		r.Post("/validate", validateUserAdapter(h, logger))
	})

	return &Router{
		Mux: r,
	}
}

// registerAdapter decodes JSON to *dto.RegisterRequest, calls handler.Register, and handles response/errors.
func registerAdapter(h *handler.AuthHandler, logger *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			logger.Error("Failed to decode register request", zap.Error(err))
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		resp, err := h.Register(r.Context(), &req)
		if err != nil {
			if isValidationError(err) {
				logger.Warn("Register validation failed", zap.Error(err))
				http.Error(w, err.Error(), http.StatusBadRequest)
			} else {
				logger.Error("Register handler failed", zap.Error(err))
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		writeJSONResponse(w, http.StatusCreated, resp)
	}
}

// loginAdapter for login.
func loginAdapter(h *handler.AuthHandler, logger *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			logger.Error("Failed to decode login request", zap.Error(err))
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		resp, err := h.Login(r.Context(), &req)
		if err != nil {
			if isValidationError(err) {
				logger.Warn("Login validation failed", zap.Error(err))
				http.Error(w, err.Error(), http.StatusBadRequest)
			} else {
				logger.Error("Login handler failed", zap.Error(err))
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		writeJSONResponse(w, http.StatusOK, resp)
	}
}

// validateUserAdapter for validate.
func validateUserAdapter(h *handler.AuthHandler, logger *zap.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req dto.ValidateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			logger.Error("Failed to decode validate request", zap.Error(err))
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		resp, err := h.ValidateUser(r.Context(), &req)
		if err != nil {
			if isValidationError(err) {
				logger.Warn("ValidateUser validation failed", zap.Error(err))
				http.Error(w, err.Error(), http.StatusBadRequest)
			} else {
				logger.Error("ValidateUser handler failed", zap.Error(err))
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
			return
		}

		writeJSONResponse(w, http.StatusOK, resp)
	}
}

// writeJSONResponse is a helper to serialize and write JSON (reusable across adapters).
func writeJSONResponse(w http.ResponseWriter, status int, resp interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		// In production, log this and perhaps write a fallback error.
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// isValidationError checks if err is a validation error (simple prefix check; use errors.Is for custom types).
func isValidationError(err error) bool {
	return strings.HasPrefix(err.Error(), "validation failed:")
}
