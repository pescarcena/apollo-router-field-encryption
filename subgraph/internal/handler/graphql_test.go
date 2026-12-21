package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pescarcena/apollo-router-field-encryption/subgraph/internal/domain"
)

type mockRepository struct {
	users []domain.User
}

func (m *mockRepository) GetUsers(ctx context.Context, limit, offset int) ([]domain.User, error) {
	return m.users, nil
}

func (m *mockRepository) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	for _, u := range m.users {
		if u.ID == id {
			return &u, nil
		}
	}
	return nil, nil
}

func (m *mockRepository) GetAccountByID(ctx context.Context, id string) (*domain.Account, error) {
	return nil, nil
}

func (m *mockRepository) GetAccountsByOwnerID(ctx context.Context, ownerID string) ([]domain.Account, error) {
	return nil, nil
}

func (m *mockRepository) Ping(ctx context.Context) error {
	return nil
}

func (m *mockRepository) Close() error {
	return nil
}

type mockCoprocessorClient struct{}

func (m *mockCoprocessorClient) ProcessResponse(ctx context.Context, stage string, body map[string]interface{}, headers map[string]string, sdl string) (map[string]interface{}, error) {
	return body, nil
}

func TestGraphQLHandler_ServeHTTP(t *testing.T) {
	repo := &mockRepository{
		users: []domain.User{
			{
				ID:      "1",
				Name:    "Valeria Ortega",
				Email:   "vortega@demobank.example",
				Address: "Calle Las Begonias 415",
			},
		},
	}
	coproc := &mockCoprocessorClient{}
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))

	handler := NewGraphQLHandler(repo, coproc, "type Query { users: [User] }", logger)

	reqBody := `{"query": "query { users { id name } }"}`
	req := httptest.NewRequest(http.MethodPost, "/graphql", bytes.NewBufferString(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	data, ok := result["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected data key in response: %v", result)
	}

	users, ok := data["users"].([]interface{})
	if !ok || len(users) == 0 {
		t.Fatalf("expected users in response: %v", data)
	}

	user := users[0].(map[string]interface{})
	if user["name"] != "Valeria Ortega" {
		t.Errorf("expected Valeria Ortega, got %v", user["name"])
	}
}
