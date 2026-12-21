package domain

// Stage represents the lifecycle stage in Apollo Router
type Stage string

const (
	StageRouterRequest    Stage = "RouterRequest"
	StageRouterResponse   Stage = "RouterResponse"
	StageSubgraphRequest  Stage = "SubgraphRequest"
	StageSubgraphResponse Stage = "SubgraphResponse"
)

// CoprocessorRequest represents the JSON payload sent by Apollo Router
type CoprocessorRequest struct {
	Version           int              `json:"version"`
	Stage             Stage            `json:"stage"`
	ID                string           `json:"id,omitempty"`
	Control           any              `json:"control,omitempty"`
	Headers           map[string][]string `json:"headers,omitempty"`
	Body              map[string]any   `json:"body,omitempty"`
	Context           map[string]any   `json:"context,omitempty"`
	SubgraphName      string           `json:"subgraphName,omitempty"`
	SubgraphRequestID string           `json:"subgraphRequestId,omitempty"`
	SDL               string           `json:"sdl,omitempty"`
}

// CoprocessorResponse represents the JSON payload returned to Apollo Router
type CoprocessorResponse struct {
	Version int                 `json:"version,omitempty"`
	Control any                 `json:"control"`
	Headers map[string][]string `json:"headers,omitempty"`
	Body    map[string]any      `json:"body,omitempty"`
	Context map[string]any      `json:"context,omitempty"`
}

// ControlBreak is used when terminating the pipeline early
type ControlBreak struct {
	Break int `json:"break"`
}
