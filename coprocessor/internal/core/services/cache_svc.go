package services

import (
	"context"
	"fmt"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/ports"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/observability"
)

type CacheService struct {
	cacheStore   ports.CacheStore
	keyProvider  ports.KeyProvider
	cryptoEngine ports.CryptoEngine
}

func NewCacheService(cacheStore ports.CacheStore, keyProvider ports.KeyProvider, cryptoEngine ports.CryptoEngine) *CacheService {
	return &CacheService{
		cacheStore:   cacheStore,
		keyProvider:  keyProvider,
		cryptoEngine: cryptoEngine,
	}
}

// SetEncrypted encrypts the value using the server-side AES key and writes to Redis
func (s *CacheService) SetEncrypted(ctx context.Context, appCode, key string, value []byte, ttl time.Duration) error {
	cacheKey, err := s.keyProvider.GetAESCacheKey(ctx, appCode)
	if err != nil {
		observability.CacheOperations.WithLabelValues("set", "error").Inc()
		return fmt.Errorf("failed to get cache key: %w", err)
	}

	encryptedBase64, err := s.cryptoEngine.EncryptAESGCM(value, cacheKey)
	if err != nil {
		observability.CacheOperations.WithLabelValues("set", "error").Inc()
		return fmt.Errorf("failed to encrypt cache value: %w", err)
	}

	err = s.cacheStore.Set(ctx, key, []byte(encryptedBase64), ttl)
	if err != nil {
		observability.CacheOperations.WithLabelValues("set", "error").Inc()
		return err
	}

	observability.CacheOperations.WithLabelValues("set", "success").Inc()
	return nil
}

// GetEncrypted retrieves the encrypted value from Redis and decrypts it with the server-side AES key
func (s *CacheService) GetEncrypted(ctx context.Context, appCode, key string) ([]byte, error) {
	encryptedBytes, err := s.cacheStore.Get(ctx, key)
	if err != nil {
		observability.CacheOperations.WithLabelValues("get", "error").Inc()
		return nil, err
	}
	if encryptedBytes == nil {
		observability.CacheOperations.WithLabelValues("get", "miss").Inc()
		return nil, nil // cache miss
	}

	cacheKey, err := s.keyProvider.GetAESCacheKey(ctx, appCode)
	if err != nil {
		observability.CacheOperations.WithLabelValues("get", "error").Inc()
		return nil, fmt.Errorf("failed to get cache key: %w", err)
	}

	decrypted, err := s.cryptoEngine.DecryptAESGCM(string(encryptedBytes), cacheKey)
	if err != nil {
		observability.CacheOperations.WithLabelValues("get", "decrypt_fail_miss").Inc()
		// If decryption fails, treat as cache miss
		return nil, nil
	}

	observability.CacheOperations.WithLabelValues("get", "hit").Inc()
	return decrypted, nil
}
