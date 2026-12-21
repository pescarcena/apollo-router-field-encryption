package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/subgraph/internal/repository"
)

// HealthHandler provides Kubernetes liveness and readiness probe endpoints
type HealthHandler struct {
	repo repository.Repository
}

// NewHealthHandler creates a new health check handler
func NewHealthHandler(repo repository.Repository) *HealthHandler {
	return &HealthHandler{repo: repo}
}

func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status := "healthy"
	dbStatus := "connected"

	if err := h.repo.Ping(ctx); err != nil {
		status = "degraded"
		dbStatus = "disconnected: " + err.Error()
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":   status,
		"database": dbStatus,
		"service":  "subgraph",
	})
}
