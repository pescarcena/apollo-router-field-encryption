package services

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/domain"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/ports"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/observability"
)

// Pre-compiled regex for extracting @encrypted field definitions from GraphQL SDL
var encryptedFieldRegex = regexp.MustCompile(`(?m)^\s*([a-zA-Z0-9_]+)\s*(\([^)]*\))?\s*:\s*[a-zA-Z0-9_!\[\]]+\s*@encrypted`)

// EncryptionService coordinates field-level encryption and key resolution
type EncryptionService struct {
	keyProvider     ports.KeyProvider
	cryptoEngine    ports.CryptoEngine
	cacheStore      ports.CacheStore
	sessionKeyCache *SessionKeyCache
	fieldMapPtr     atomic.Pointer[map[string]struct{}]
	fieldUpdateMu   sync.Mutex
}

// NewEncryptionService creates a new EncryptionService instance with default sensitive fields
func NewEncryptionService(keyProvider ports.KeyProvider, cryptoEngine ports.CryptoEngine, cacheStore ...ports.CacheStore) *EncryptionService {
	initialFields := map[string]struct{}{
		"email":         {},
		"ssn":           {},
		"phone":         {},
		"salary":        {},
		"accountnumber": {},
	}

	var cs ports.CacheStore
	if len(cacheStore) > 0 {
		cs = cacheStore[0]
	}

	s := &EncryptionService{
		keyProvider:     keyProvider,
		cryptoEngine:    cryptoEngine,
		cacheStore:      cs,
		sessionKeyCache: NewSessionKeyCache(domain.DefaultSessionCacheTTL, domain.DefaultSessionCacheCapacity),
	}
	s.fieldMapPtr.Store(&initialFields)
	return s
}

// SetCacheStore configures the L2 distributed cache store
func (s *EncryptionService) SetCacheStore(cs ports.CacheStore) {
	s.cacheStore = cs
}

// Helper to hash base64 session key for short Redis keys
func hashSessionKey(b64 string) string {
	if len(b64) <= 32 {
		return b64
	}
	// Use last 32 chars of session key (high entropy) for clean Redis key
	return b64[len(b64)-32:]
}

// UpdateEncryptedFieldsFromSDL parses GraphQL SDL to dynamically register all fields annotated with @encrypted
func (s *EncryptionService) UpdateEncryptedFieldsFromSDL(sdl string) {
	trimmedSDL := strings.TrimSpace(sdl)
	if trimmedSDL == "" {
		return
	}

	matches := encryptedFieldRegex.FindAllStringSubmatch(trimmedSDL, -1)
	if len(matches) == 0 {
		return
	}

	s.fieldUpdateMu.Lock()
	defer s.fieldUpdateMu.Unlock()

	// Clone existing map (copy-on-write pattern for lock-free reads)
	currentFields := *s.fieldMapPtr.Load()
	newFields := maps.Clone(currentFields)
	if newFields == nil {
		newFields = make(map[string]struct{}, len(matches))
	}

	for _, match := range matches {
		if len(match) > 1 {
			newFields[strings.ToLower(match[1])] = struct{}{}
		}
	}

	s.fieldMapPtr.Store(&newFields)
}

// DecryptSessionKey checks L1 in-memory cache, then L2 Redis cache, falling back to RSA-OAEP private key decryption
func (s *EncryptionService) DecryptSessionKey(ctx context.Context, appCode, encryptedSessionKeyBase64 string) ([]byte, error) {
	// 1. Check L1 in-memory cache (RAM: < 0.05ms)
	if cachedKey, hit := s.sessionKeyCache.Get(encryptedSessionKeyBase64); hit {
		observability.CacheOperations.WithLabelValues("session_l1_ram", "hit").Inc()
		return cachedKey, nil
	}
	observability.CacheOperations.WithLabelValues("session_l1_ram", "miss").Inc()

	// 2. Check L2 distributed Redis cache (Multi-Pod Cluster: ~0.8ms)
	if s.cacheStore != nil {
		redisKey := "session_key:" + hashSessionKey(encryptedSessionKeyBase64)
		if val, err := s.cacheStore.Get(ctx, redisKey); err == nil && len(val) > 0 {
			observability.CacheOperations.WithLabelValues("session_l2_redis", "hit").Inc()
			s.sessionKeyCache.Set(encryptedSessionKeyBase64, val) // populate L1
			return val, nil
		}
		observability.CacheOperations.WithLabelValues("session_l2_redis", "miss").Inc()
	}

	// 3. Cache miss (L3) -> Fetch RSA private key from KeyProvider (Vault / KeyVault)
	privKey, err := s.keyProvider.GetRSAPrivateKey(ctx, appCode)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to fetch key for app '%s': %v", domain.ErrPrivateKeyNotFound, appCode, err)
	}

	// 4. Decrypt RSA-OAEP
	sessionKey, err := s.cryptoEngine.DecryptSessionKey(encryptedSessionKeyBase64, privKey)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrSessionKeyDecryptFailed, err)
	}

	observability.SessionKeyDecryptions.Inc()

	// 5. Store in L1 RAM cache and L2 Redis cache with 15min TTL
	s.sessionKeyCache.Set(encryptedSessionKeyBase64, sessionKey)
	if s.cacheStore != nil {
		redisKey := "session_key:" + hashSessionKey(encryptedSessionKeyBase64)
		_ = s.cacheStore.Set(ctx, redisKey, sessionKey, 15*time.Minute)
		observability.CacheOperations.WithLabelValues("session_l2_redis", "set").Inc()
	}

	return sessionKey, nil
}

// EncryptResponseBody walks the GraphQL response body map and encrypts all @encrypted fields with AES-256-GCM in-place
func (s *EncryptionService) EncryptResponseBody(body map[string]any, sessionKey []byte) (map[string]any, error) {
	if body == nil {
		return body, nil
	}

	dataVal, exists := body["data"]
	if !exists || dataVal == nil {
		return body, nil
	}

	// Initialize cipher.AEAD once per response/sessionKey instead of per field
	block, err := aes.NewCipher(sessionKey)
	if err != nil {
		return nil, fmt.Errorf("%w: aes cipher init failed: %v", domain.ErrEncryptionFailed, err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("%w: gcm init failed: %v", domain.ErrEncryptionFailed, err)
	}

	modifiedData, err := s.encryptNodeInPlace(dataVal, aead)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrEncryptionFailed, err)
	}

	body["data"] = modifiedData
	return body, nil
}

// encryptNodeInPlace mutates maps and slices in place, avoiding heap allocations of millions of maps
func (s *EncryptionService) encryptNodeInPlace(node any, aead cipher.AEAD) (any, error) {
	switch v := node.(type) {
	case map[string]any:
		for k, val := range v {
			if s.isFieldEncrypted(k) {
				encryptedVal, err := s.encryptValueAEAD(val, aead)
				if err != nil {
					return nil, fmt.Errorf("failed to encrypt field '%s': %w", k, err)
				}
				v[k] = encryptedVal
				continue
			}

			child, err := s.encryptNodeInPlace(val, aead)
			if err != nil {
				return nil, err
			}
			v[k] = child
		}
		return v, nil

	case []any:
		for i, item := range v {
			child, err := s.encryptNodeInPlace(item, aead)
			if err != nil {
				return nil, err
			}
			v[i] = child
		}
		return v, nil

	default:
		return node, nil
	}
}

// HasSensitiveFields recursively checks if the response body contains any @encrypted fields with non-null values
func (s *EncryptionService) HasSensitiveFields(body map[string]any) bool {
	if body == nil {
		return false
	}
	dataVal, exists := body["data"]
	if !exists || dataVal == nil {
		return false
	}
	return s.hasSensitiveNode(dataVal)
}

func (s *EncryptionService) hasSensitiveNode(node any) bool {
	switch v := node.(type) {
	case map[string]any:
		for k, val := range v {
			if s.isFieldEncrypted(k) && val != nil && val != "" {
				return true
			}
			if s.hasSensitiveNode(val) {
				return true
			}
		}
	case []any:
		for _, item := range v {
			if s.hasSensitiveNode(item) {
				return true
			}
		}
	}
	return false
}

// isFieldEncrypted provides a Lock-Free, zero-contention check across concurrent goroutines
func (s *EncryptionService) isFieldEncrypted(fieldName string) bool {
	fields := *s.fieldMapPtr.Load()
	_, exists := fields[strings.ToLower(fieldName)]
	return exists
}

var noncePool = sync.Pool{
	New: func() any {
		b := make([]byte, 12)
		return &b
	},
}

func (s *EncryptionService) encryptValueAEAD(val any, aead cipher.AEAD) (string, error) {
	if val == nil {
		return "", nil
	}

	var plaintext []byte
	switch v := val.(type) {
	case string:
		plaintext = []byte(v)
	case []byte:
		plaintext = v
	default:
		// Preserve exact canonical JSON representation without float precision loss
		var err error
		plaintext, err = json.Marshal(v)
		if err != nil {
			return "", fmt.Errorf("marshal field value: %w", err)
		}
	}

	noncePtr := noncePool.Get().(*[]byte)
	nonce := *noncePtr
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		noncePool.Put(noncePtr)
		return "", fmt.Errorf("failed to generate random nonce: %w", err)
	}

	ciphertext := aead.Seal(nonce, nonce, plaintext, nil)
	encoded := base64.StdEncoding.EncodeToString(ciphertext)
	noncePool.Put(noncePtr)
	return encoded, nil
}

// Close gracefully stops the background session cache cleaner
func (s *EncryptionService) Close() {
	if s.sessionKeyCache != nil {
		s.sessionKeyCache.Close()
	}
}

