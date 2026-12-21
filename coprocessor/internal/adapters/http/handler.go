package http

import (
	"cmp"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"log/slog"
	"net/http"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/domain"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/ports"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/services"
)

type Handler struct {
	coprocessorSvc *services.CoprocessorService
	keyProvider    ports.KeyProvider
	logger         *slog.Logger
	defaultAppCode string
}

func NewHandler(
	coprocessorSvc *services.CoprocessorService,
	keyProvider ports.KeyProvider,
	logger *slog.Logger,
	defaultAppCode string,
) *Handler {
	return &Handler{
		coprocessorSvc: coprocessorSvc,
		keyProvider:    keyProvider,
		logger:         logger,
		defaultAppCode: defaultAppCode,
	}
}

// HandleCoprocessor processes Apollo Router POST requests
func (h *Handler) HandleCoprocessor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Prevent DoS via unbounded body allocations (Max 10MB)
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)

	var req domain.CoprocessorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("Failed to decode coprocessor request JSON, enforcing Fail-Close policy", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(domain.CoprocessorResponse{
			Control: "continue",
			Body: map[string]any{
				"data": nil,
				"errors": []map[string]any{
					{
						"message": "Invalid request payload: coprocessor inspection aborted",
					},
				},
			},
		})
		return
	}

	resp, err := h.coprocessorSvc.ProcessRequest(r.Context(), &req)
	if err != nil {
		h.logger.Error("Security enforcement failure in coprocessor, enforcing Fail-Close policy", "error", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(domain.CoprocessorResponse{
			Control: "continue",
			Body: map[string]any{
				"data": nil,
				"errors": []map[string]any{
					{
						"message": "Access Denied: Field-Level Encryption verification failed",
					},
				},
			},
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

// HandleHealth provides liveness check
func (h *Handler) HandleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"UP"}`))
}

// HandleReady provides readiness check
func (h *Handler) HandleReady(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"READY"}`))
}

// HandlePublicKey returns the RSA public key for the requested appCode in PEM format
func (h *Handler) HandlePublicKey(w http.ResponseWriter, r *http.Request) {
	appCode := cmp.Or(r.URL.Query().Get("appCode"), h.defaultAppCode)

	pubKey, err := h.keyProvider.GetRSAPublicKey(r.Context(), appCode)
	if err != nil {
		h.logger.Error("Failed to get public key", "appCode", appCode, "error", err)
		http.Error(w, "Public key not found or unavailable", http.StatusNotFound)
		return
	}

	pubASN1, err := x509.MarshalPKIXPublicKey(pubKey)
	if err != nil {
		http.Error(w, "Failed to encode public key", http.StatusInternalServerError)
		return
	}

	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubASN1,
	})

	w.Header().Set("Content-Type", "application/x-pem-file")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pubPEM)
}

