package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/pescarcena/apollo-router-field-encryption/subgraph/internal/coprocessor"
	"github.com/pescarcena/apollo-router-field-encryption/subgraph/internal/domain"
	"github.com/pescarcena/apollo-router-field-encryption/subgraph/internal/repository"
)

var (
	usersLimitRegex   = regexp.MustCompile(`users\s*\(\s*limit\s*:\s*(\d+)`)
	usersOffsetRegex  = regexp.MustCompile(`offset\s*:\s*(\d+)`)
	userByIDRegex     = regexp.MustCompile(`user\s*\(\s*id\s*:\s*["']?([^"')\s]+)["']?`)
	accountByIDRegex  = regexp.MustCompile(`account\s*\(\s*id\s*:\s*["']?([^"')\s]+)["']?`)
	accsByOwnerRegex  = regexp.MustCompile(`(?:accountsByOwner|accounts)\s*\(\s*ownerId\s*:\s*["']?([^"')\s]+)["']?`)
)

// GraphQLHandler handles incoming GraphQL queries and coordinates database resolvers & FLE coprocessor
type GraphQLHandler struct {
	repo       repository.Repository
	coproc     coprocessor.Client
	sdlContent string
	logger     *slog.Logger
}

// NewGraphQLHandler creates a new GraphQL HTTP handler
func NewGraphQLHandler(repo repository.Repository, coproc coprocessor.Client, sdlContent string, logger *slog.Logger) *GraphQLHandler {
	return &GraphQLHandler{
		repo:       repo,
		coproc:     coproc,
		sdlContent: sdlContent,
		logger:     logger,
	}
}

func (h *GraphQLHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		h.handleSchema(w)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req domain.GraphQLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, "Invalid GraphQL request: "+err.Error())
		return
	}

	query := strings.TrimSpace(req.Query)
	if strings.Contains(query, "_service") && strings.Contains(query, "sdl") {
		h.handleFederatedSDL(w)
		return
	}

	requestedFields := domain.ParseRequestedFields(query)
	resolvedData, err := h.resolveQuery(r.Context(), query, requestedFields, req.Variables)
	if err != nil {
		h.logger.Error("Query resolution failed", "error", err)
		h.writeError(w, err.Error())
		return
	}

	h.processAndRespond(r.Context(), w, r, resolvedData)
}

func (h *GraphQLHandler) resolveQuery(ctx context.Context, query string, requestedFields map[string]bool, vars map[string]interface{}) (map[string]interface{}, error) {
	data := make(map[string]interface{})

	// 0. Federated _entities(representations: [...])
	if strings.Contains(query, "_entities") {
		entities := h.resolveEntities(ctx, query, requestedFields, vars)
		data["_entities"] = entities
		return data, nil
	}

	// 1. users(limit, offset)
	if strings.Contains(query, "users") {
		users, err := h.resolveUsers(ctx, query, requestedFields, vars)
		if err != nil {
			return nil, err
		}
		data["users"] = users
	}

	// 2. user(id: "...")
	if strings.Contains(query, "user(") || strings.Contains(query, "user ") {
		user, err := h.resolveUserByID(ctx, query, requestedFields, vars)
		if err != nil {
			return nil, err
		}
		data["user"] = user
	}

	// 3. account(id: "...")
	if strings.Contains(query, "account(") || strings.Contains(query, "account ") {
		account, err := h.resolveAccountByID(ctx, query, requestedFields, vars)
		if err != nil {
			return nil, err
		}
		data["account"] = account
	}

	// 4. accounts(ownerId: "...") or accountsByOwner(ownerId: "...")
	if strings.Contains(query, "ownerId") || strings.Contains(query, "accounts(") || strings.Contains(query, "accountsByOwner(") {
		accounts, err := h.resolveAccountsByOwner(ctx, query, requestedFields, vars)
		if err != nil {
			return nil, err
		}
		if strings.Contains(query, "accountsByOwner") {
			data["accountsByOwner"] = accounts
		} else {
			data["accounts"] = accounts
		}
	} else if strings.Contains(query, "accounts") {
		accounts, err := h.resolveAllAccounts(ctx, requestedFields)
		if err != nil {
			return nil, err
		}
		data["accounts"] = accounts
	}

	return data, nil
}

func (h *GraphQLHandler) resolveEntities(ctx context.Context, query string, fields map[string]bool, vars map[string]interface{}) []interface{} {
	var results []interface{}
	if vars == nil {
		return results
	}
	reps, ok := vars["representations"].([]interface{})
	if !ok {
		return results
	}

	for _, rep := range reps {
		m, ok := rep.(map[string]interface{})
		if !ok {
			continue
		}
		typename, _ := m["__typename"].(string)
		id := fmt.Sprintf("%v", m["id"])

		switch typename {
		case "User":
			u, err := h.repo.GetUserByID(ctx, id)
			if err == nil && u != nil {
				res := domain.FilterUserFields(*u, fields)
				res["__typename"] = "User"
				results = append(results, res)
			} else {
				results = append(results, nil)
			}
		case "Account":
			a, err := h.repo.GetAccountByID(ctx, id)
			if err == nil && a != nil {
				res := domain.FilterAccountFields(*a, fields)
				res["__typename"] = "Account"
				results = append(results, res)
			} else {
				results = append(results, nil)
			}
		default:
			results = append(results, nil)
		}
	}
	return results
}

func (h *GraphQLHandler) resolveUsers(ctx context.Context, query string, fields map[string]bool, vars map[string]interface{}) ([]map[string]interface{}, error) {
	limit := 20
	offset := 0

	if vars != nil {
		if l, ok := vars["limit"]; ok {
			if val, err := strconv.Atoi(fmt.Sprintf("%v", l)); err == nil && val > 0 {
				limit = val
			}
		}
		if o, ok := vars["offset"]; ok {
			if val, err := strconv.Atoi(fmt.Sprintf("%v", o)); err == nil && val >= 0 {
				offset = val
			}
		}
	}

	if match := usersLimitRegex.FindStringSubmatch(query); len(match) > 1 {
		if val, err := strconv.Atoi(match[1]); err == nil && val > 0 {
			limit = val
		}
	}
	if match := usersOffsetRegex.FindStringSubmatch(query); len(match) > 1 {
		if val, err := strconv.Atoi(match[1]); err == nil && val >= 0 {
			offset = val
		}
	}

	users, err := h.repo.GetUsers(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get users: %w", err)
	}

	result := make([]map[string]interface{}, 0, len(users))
	for _, u := range users {
		result = append(result, domain.FilterUserFields(u, fields))
	}
	return result, nil
}

func (h *GraphQLHandler) resolveUserByID(ctx context.Context, query string, fields map[string]bool, vars map[string]interface{}) (map[string]interface{}, error) {
	var id string
	if vars != nil {
		if v, ok := vars["id"]; ok {
			id = fmt.Sprintf("%v", v)
		}
	}
	if id == "" {
		match := userByIDRegex.FindStringSubmatch(query)
		if len(match) > 1 {
			id = match[1]
		}
	}
	if id == "" {
		id = "1"
	}

	user, err := h.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	if user == nil {
		return nil, nil
	}

	return domain.FilterUserFields(*user, fields), nil
}

func (h *GraphQLHandler) resolveAccountByID(ctx context.Context, query string, fields map[string]bool, vars map[string]interface{}) (map[string]interface{}, error) {
	var id string
	if vars != nil {
		if v, ok := vars["id"]; ok {
			id = fmt.Sprintf("%v", v)
		}
	}
	if id == "" {
		match := accountByIDRegex.FindStringSubmatch(query)
		if len(match) > 1 {
			id = match[1]
		}
	}
	if id == "" {
		id = "1"
	}

	acc, err := h.repo.GetAccountByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get account by id: %w", err)
	}
	if acc == nil {
		return nil, nil
	}

	return domain.FilterAccountFields(*acc, fields), nil
}

func (h *GraphQLHandler) resolveAccountsByOwner(ctx context.Context, query string, fields map[string]bool, vars map[string]interface{}) ([]map[string]interface{}, error) {
	var ownerID string
	if vars != nil {
		if v, ok := vars["ownerId"]; ok {
			ownerID = fmt.Sprintf("%v", v)
		}
	}
	if ownerID == "" {
		match := accsByOwnerRegex.FindStringSubmatch(query)
		if len(match) > 1 {
			ownerID = match[1]
		}
	}
	if ownerID == "" {
		ownerID = "1"
	}

	accs, err := h.repo.GetAccountsByOwnerID(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("get accounts by owner: %w", err)
	}

	result := make([]map[string]interface{}, 0, len(accs))
	for _, a := range accs {
		result = append(result, domain.FilterAccountFields(a, fields))
	}
	return result, nil
}

func (h *GraphQLHandler) resolveAllAccounts(ctx context.Context, fields map[string]bool) ([]map[string]interface{}, error) {
	accs, err := h.repo.GetAccountsByOwnerID(ctx, "1")
	if err != nil {
		return nil, fmt.Errorf("get default accounts: %w", err)
	}

	result := make([]map[string]interface{}, 0, len(accs))
	for _, a := range accs {
		result = append(result, domain.FilterAccountFields(a, fields))
	}
	return result, nil
}

func (h *GraphQLHandler) processAndRespond(ctx context.Context, w http.ResponseWriter, r *http.Request, resolvedData map[string]interface{}) {
	rawResponse := map[string]interface{}{"data": resolvedData}

	forwardHeaders := make(map[string]string)
	for k, v := range r.Header {
		if len(v) == 0 {
			continue
		}
		switch strings.ToLower(k) {
		case "x-encrypted-session-key", "encrypted-session-key":
			forwardHeaders[domain.HeaderEncryptedSessionKey] = v[0]
		case "app-code", "x-app-code":
			forwardHeaders[domain.HeaderAppCode] = v[0]
		case "authorization", "x-authorization":
			forwardHeaders[domain.HeaderAuthorization] = v[0]
		}
	}
	if forwardHeaders[domain.HeaderAppCode] == "" {
		forwardHeaders[domain.HeaderAppCode] = "APP-001"
	}

	finalResponse := rawResponse
	if h.coproc != nil {
		processed, err := h.coproc.ProcessResponse(ctx, "SubgraphResponse", rawResponse, forwardHeaders, h.sdlContent)
		if err != nil {
			h.logger.Warn("Coprocessor blocked response (Fail-Close enforced)", "error", err)
			h.writeGraphQLError(w, "Access Denied: sensitive fields require authenticated encryption session")
			return
		}
		if processed != nil {
			finalResponse = processed
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(finalResponse)
}

func (h *GraphQLHandler) handleFederatedSDL(w http.ResponseWriter) {
	resp := map[string]interface{}{
		"data": map[string]interface{}{
			"_service": map[string]interface{}{
				"sdl": h.sdlContent,
			},
		},
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *GraphQLHandler) handleSchema(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(h.sdlContent))
}

func (h *GraphQLHandler) writeError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(domain.GraphQLResponse{
		Errors: []domain.GraphQLError{{Message: message}},
	})
}

func (h *GraphQLHandler) writeGraphQLError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"data": nil,
		"errors": []domain.GraphQLError{
			{Message: message},
		},
	})
}
