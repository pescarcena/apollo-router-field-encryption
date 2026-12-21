package coprocessor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Client defines the interface for communicating with the Field-Level Encryption Coprocessor
type Client interface {
	ProcessResponse(ctx context.Context, stage string, body map[string]interface{}, headers map[string]string, sdl string) (map[string]interface{}, error)
}

// HTTPClient implements Client using HTTP requests
type HTTPClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewHTTPClient creates a new coprocessor client instance
func NewHTTPClient(baseURL string) *HTTPClient {
	if baseURL == "" {
		baseURL = os.Getenv("COPROCESSOR_URL")
	}
	if baseURL == "" {
		baseURL = "http://apollo-router.apollo-system.svc.cluster.local:8081"
	}

	transport := &http.Transport{
		MaxIdleConns:        10000,
		MaxIdleConnsPerHost: 5000,
		MaxConnsPerHost:     10000,
		IdleConnTimeout:     90 * time.Second,
		DisableKeepAlives:   false,
	}

	return &HTTPClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Transport: transport,
			Timeout:   5 * time.Second,
		},
	}
}

type coprocessorRequestPayload struct {
	Version      int                 `json:"version"`
	Stage        string              `json:"stage"`
	ID           string              `json:"id"`
	Headers      map[string][]string `json:"headers"`
	Body         interface{}         `json:"body"`
	Context      map[string]interface{} `json:"context,omitempty"`
	SDL          string              `json:"sdl,omitempty"`
	SubgraphName string              `json:"subgraphName,omitempty"`
}

type coprocessorResponsePayload struct {
	Version int                    `json:"version"`
	Control string                 `json:"control"`
	Headers map[string][]string    `json:"headers,omitempty"`
	Body    map[string]interface{} `json:"body,omitempty"`
	Context map[string]interface{} `json:"context,omitempty"`
}

// ProcessResponse sends the GraphQL response to the coprocessor for Zero-Trust Field-Level Encryption
func (c *HTTPClient) ProcessResponse(
	ctx context.Context,
	stage string,
	body map[string]interface{},
	headers map[string]string,
	sdl string,
) (map[string]interface{}, error) {
	reqHeaders := make(map[string][]string, len(headers))
	for k, v := range headers {
		reqHeaders[k] = []string{v}
	}

	payload := coprocessorRequestPayload{
		Version:      1,
		Stage:        stage,
		ID:           "subgraph-req-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Headers:      reqHeaders,
		Body:         body,
		SDL:          sdl,
		SubgraphName: "accounts-subgraph",
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal coprocessor payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("create coprocessor request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call coprocessor: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("coprocessor returned HTTP %d", resp.StatusCode)
	}

	var coprocResp coprocessorResponsePayload
	if err := json.NewDecoder(resp.Body).Decode(&coprocResp); err != nil {
		return nil, fmt.Errorf("decode coprocessor response: %w", err)
	}

	if coprocResp.Body != nil {
		return coprocResp.Body, nil
	}

	return body, nil
}
