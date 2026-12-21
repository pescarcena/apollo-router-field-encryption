package http

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/adapters/crypto"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/domain"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/services"
)

type dummyKeyProvider struct{}

func (d *dummyKeyProvider) GetRSAPrivateKey(ctx context.Context, appCode string) (*rsa.PrivateKey, error) {
	return nil, nil
}
func (d *dummyKeyProvider) GetRSAPublicKey(ctx context.Context, appCode string) (*rsa.PublicKey, error) {
	return nil, nil
}
func (d *dummyKeyProvider) GetAESCacheKey(ctx context.Context, appCode string) ([]byte, error) {
	return make([]byte, 32), nil
}
func (d *dummyKeyProvider) Close() error {
	return nil
}

func setupTestHandler() *Handler {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	keyProv := &dummyKeyProvider{}
	engine := crypto.NewCryptoEngine()
	encSvc := services.NewEncryptionService(keyProv, engine)
	coprocSvc := services.NewCoprocessorService(encSvc, nil, nil, "APP-001", logger)
	return NewHandler(coprocSvc, keyProv, logger, "APP-001")
}

func TestHandler_HandleCoprocessor_InvalidJSON_FailClose(t *testing.T) {
	handler := setupTestHandler()

	// Malformed JSON
	reqBody := bytes.NewReader([]byte(`{"stage": "SubgraphResponse", "invalid_json`))
	req := httptest.NewRequest(http.MethodPost, "/", reqBody)
	w := httptest.NewRecorder()

	handler.HandleCoprocessor(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200 with fail-close body, got %d", w.Code)
	}

	var resp domain.CoprocessorResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Control != "continue" {
		t.Errorf("expected control 'continue', got %v", resp.Control)
	}

	// Verify fail-close body
	if resp.Body == nil {
		t.Fatalf("expected fail-close body, got nil")
	}
	if resp.Body["data"] != nil {
		t.Errorf("expected data to be null in fail-close body, got %v", resp.Body["data"])
	}
	errorsList, ok := resp.Body["errors"].([]any)
	if !ok || len(errorsList) == 0 {
		t.Fatalf("expected non-empty errors in fail-close body")
	}
}

func TestHandler_HandleHealth_Ready(t *testing.T) {
	handler := setupTestHandler()

	// Health
	reqHealth := httptest.NewRequest(http.MethodGet, "/health", nil)
	wHealth := httptest.NewRecorder()
	handler.HandleHealth(wHealth, reqHealth)
	if wHealth.Code != http.StatusOK || !bytes.Contains(wHealth.Body.Bytes(), []byte("UP")) {
		t.Errorf("health check failed: %v", wHealth.Body.String())
	}

	// Ready
	reqReady := httptest.NewRequest(http.MethodGet, "/ready", nil)
	wReady := httptest.NewRecorder()
	handler.HandleReady(wReady, reqReady)
	if wReady.Code != http.StatusOK || !bytes.Contains(wReady.Body.Bytes(), []byte("READY")) {
		t.Errorf("ready check failed: %v", wReady.Body.String())
	}
}
