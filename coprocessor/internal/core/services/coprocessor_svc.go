package services

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/domain"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/observability"
	"github.com/golang-jwt/jwt/v5"
)

// JWTValidator defines the contract for validating incoming JWT bearer tokens
type JWTValidator interface {
	ValidateToken(tokenString string) (jwt.MapClaims, error)
}

// CoprocessorService coordinates Zero-Trust authentication and Field-Level Encryption
type CoprocessorService struct {
	encryptionSvc  *EncryptionService
	cacheSvc       *CacheService
	jwtValidator   JWTValidator
	defaultAppCode string
	logger         *slog.Logger
}

// NewCoprocessorService initializes the service with injected dependencies
func NewCoprocessorService(
	encryptionSvc *EncryptionService,
	cacheSvc *CacheService,
	jwtValidator JWTValidator,
	defaultAppCode string,
	logger *slog.Logger,
) *CoprocessorService {
	return &CoprocessorService{
		encryptionSvc:  encryptionSvc,
		cacheSvc:       cacheSvc,
		jwtValidator:   jwtValidator,
		defaultAppCode: defaultAppCode,
		logger:         logger,
	}
}

// ProcessRequest executes the Zero-Trust FLE pipeline for Apollo Router requests
func (s *CoprocessorService) ProcessRequest(ctx context.Context, req *domain.CoprocessorRequest) (*domain.CoprocessorResponse, error) {
	start := time.Now()
	stageStr := string(req.Stage)

	s.logger.Debug("Received coprocessor request",
		"stage", req.Stage,
		"id", req.ID,
		"subgraph", req.SubgraphName,
	)

	// Dynamically learn @encrypted fields if SDL is provided by Router
	if req.SDL != "" {
		s.encryptionSvc.UpdateEncryptedFieldsFromSDL(req.SDL)
	}

	// Default response: continue without modifications
	resp := &domain.CoprocessorResponse{
		Version: 1,
		Control: "continue",
		Headers: req.Headers,
		Body:    req.Body,
		Context: req.Context,
	}

	if !s.isEncryptionStage(req.Stage) {
		return resp, nil
	}

	encryptedSessionKey, appCode, authHeader := s.extractHeaders(req)
	hasSensitiveFields := s.encryptionSvc.HasSensitiveFields(req.Body)

	// Step 1: Enforce Fail-Close policy for sensitive data
	if err := s.enforceZeroTrustPreconditions(hasSensitiveFields, authHeader, encryptedSessionKey, stageStr); err != nil {
		return nil, err
	}

	// Step 2: Validate JWT authentication if provided
	if err := s.validateAuthToken(authHeader, stageStr); err != nil {
		return nil, err
	}

	// Step 3: Handle non-sensitive passthrough
	if encryptedSessionKey == "" {
		s.logger.Debug("Non-sensitive data passthrough without encryption", "stage", req.Stage)
		observability.EncryptionTotal.WithLabelValues(stageStr, "non_sensitive_passthrough").Inc()
		return resp, nil
	}

	appCode = cmp.Or(appCode, s.defaultAppCode)

	// Step 4: Decrypt AES session key
	sessionKey, err := s.decryptSessionKey(ctx, appCode, encryptedSessionKey, stageStr)
	if err != nil {
		return nil, err
	}

	// Step 5: Encrypt sensitive response fields with AES-256-GCM
	encryptedBody, err := s.encryptResponseBody(req.Body, sessionKey, stageStr)
	if err != nil {
		return nil, err
	}

	resp.Body = encryptedBody
	observability.EncryptionTotal.WithLabelValues(stageStr, "success").Inc()
	observability.EncryptionDuration.WithLabelValues(stageStr).Observe(time.Since(start).Seconds())

	s.logger.Debug("Successfully encrypted response fields", "stage", req.Stage, "appCode", appCode)
	return resp, nil
}

func (s *CoprocessorService) isEncryptionStage(stage domain.Stage) bool {
	return stage == domain.StageSubgraphResponse || stage == domain.StageRouterResponse
}

func (s *CoprocessorService) enforceZeroTrustPreconditions(hasSensitive bool, authHeader, sessionKey, stageStr string) error {
	if !hasSensitive {
		return nil
	}

	if authHeader == "" && s.jwtValidator != nil {
		s.logger.Warn("Unauthorized access to sensitive fields: missing Authorization header")
		observability.EncryptionTotal.WithLabelValues(stageStr, "unauthorized_no_token").Inc()
		return fmt.Errorf("%w: sensitive fields require Authorization header", domain.ErrUnauthorizedJWT)
	}

	if sessionKey == "" {
		s.logger.Warn("Blocked plaintext disclosure of sensitive fields: missing X-Encrypted-Session-Key")
		observability.EncryptionTotal.WithLabelValues(stageStr, "blocked_no_session_key").Inc()
		return fmt.Errorf("unauthorized: sensitive fields require %s", domain.HeaderEncryptedSessionKey)
	}

	return nil
}

func (s *CoprocessorService) validateAuthToken(authHeader, stageStr string) error {
	if authHeader == "" || s.jwtValidator == nil {
		return nil
	}

	claims, err := s.jwtValidator.ValidateToken(authHeader)
	if err != nil {
		s.logger.Warn("Unauthorized request: JWT verification failed", "error", err)
		observability.EncryptionTotal.WithLabelValues(stageStr, "unauthorized_jwt").Inc()
		return fmt.Errorf("%w: %v", domain.ErrUnauthorizedJWT, err)
	}

	s.logger.Debug("JWT token validated successfully",
		"sub", claims[domain.ClaimSubject],
		"app_code", claims[domain.ClaimAppCode],
	)
	return nil
}

func (s *CoprocessorService) decryptSessionKey(ctx context.Context, appCode, encryptedSessionKey, stageStr string) ([]byte, error) {
	sessionKey, err := s.encryptionSvc.DecryptSessionKey(ctx, appCode, encryptedSessionKey)
	if err != nil {
		s.logger.Error("Failed to decrypt session key", "error", err, "appCode", appCode)
		observability.EncryptionTotal.WithLabelValues(stageStr, "error_session_key").Inc()
		return nil, fmt.Errorf("session key decryption: %w", err)
	}
	return sessionKey, nil
}

func (s *CoprocessorService) encryptResponseBody(body map[string]any, sessionKey []byte, stageStr string) (map[string]any, error) {
	encryptedBody, err := s.encryptionSvc.EncryptResponseBody(body, sessionKey)
	if err != nil {
		s.logger.Error("Failed to encrypt response body", "error", err)
		observability.EncryptionTotal.WithLabelValues(stageStr, "error_encrypt_body").Inc()
		return nil, fmt.Errorf("response body encryption: %w", err)
	}
	return encryptedBody, nil
}

func (s *CoprocessorService) extractHeaders(req *domain.CoprocessorRequest) (sessionKey, appCode, authHeader string) {
	if req.Headers != nil {
		for k, v := range req.Headers {
			if len(v) == 0 {
				continue
			}
			switch strings.ToLower(k) {
			case strings.ToLower(domain.HeaderEncryptedSessionKey), "encrypted-session-key":
				sessionKey = v[0]
			case strings.ToLower(domain.HeaderAppCode), "x-app-code":
				appCode = v[0]
			case strings.ToLower(domain.HeaderAuthorization), "x-authorization":
				authHeader = v[0]
			}
		}
	}

	if req.Context == nil {
		return sessionKey, appCode, authHeader
	}

	if sessionKey == "" {
		sessionKey, _ = req.Context[strings.ToLower(domain.HeaderEncryptedSessionKey)].(string)
	}
	if appCode == "" {
		appCode, _ = req.Context[strings.ToLower(domain.HeaderAppCode)].(string)
	}
	if authHeader == "" {
		authHeader, _ = req.Context[strings.ToLower(domain.HeaderAuthorization)].(string)
	}

	return sessionKey, appCode, authHeader
}
