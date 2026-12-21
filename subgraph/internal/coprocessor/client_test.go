package coprocessor

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPClient_ProcessResponse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req coprocessorRequestPayload
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		resp := coprocessorResponsePayload{
			Version: 1,
			Control: "continue",
			Body: map[string]interface{}{
				"data": map[string]interface{}{
					"users": []interface{}{
						map[string]interface{}{
							"id":    "1",
							"email": "ENCRYPTED_EMAIL",
						},
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer ts.Close()

	client := NewHTTPClient(ts.URL)
	ctx := context.Background()

	body := map[string]interface{}{
		"data": map[string]interface{}{
			"users": []interface{}{
				map[string]interface{}{
					"id":    "1",
					"email": "user@demobank.example",
				},
			},
		},
	}

	headers := map[string]string{
		"X-Encrypted-Session-Key": "test-key",
	}

	res, err := client.ProcessResponse(ctx, "SubgraphResponse", body, headers, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data, ok := res["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected data in response, got %v", res)
	}

	users, ok := data["users"].([]interface{})
	if !ok || len(users) == 0 {
		t.Fatalf("expected users in response, got %v", data)
	}

	u := users[0].(map[string]interface{})
	if u["email"] != "ENCRYPTED_EMAIL" {
		t.Errorf("expected ENCRYPTED_EMAIL, got %v", u["email"])
	}
}
