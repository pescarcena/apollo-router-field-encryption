package keyvault

import (
	"cmp"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/ports"
)

// MinIOKeyStoreProvider implements KeyProvider reading PEM files from MinIO / S3 mounted volume or storage
type MinIOKeyStoreProvider struct {
	basePath  string
	cacheLock sync.RWMutex
	privKeys  map[string]*rsa.PrivateKey
	pubKeys   map[string]*rsa.PublicKey
	cacheKeys map[string][]byte
}

// NewMinIOKeyStoreProvider creates a provider loading keys from a given basePath
func NewMinIOKeyStoreProvider(basePath string) (ports.KeyProvider, error) {
	basePath = cmp.Or(basePath, "/keys")

	return &MinIOKeyStoreProvider{
		basePath:  basePath,
		privKeys:  make(map[string]*rsa.PrivateKey),
		pubKeys:   make(map[string]*rsa.PublicKey),
		cacheKeys: make(map[string][]byte),
	}, nil
}

func (p *MinIOKeyStoreProvider) GetRSAPrivateKey(ctx context.Context, appCode string) (*rsa.PrivateKey, error) {
	if !validAppCodeRegex.MatchString(appCode) {
		return nil, fmt.Errorf("invalid appCode '%s': illegal characters detected", appCode)
	}

	p.cacheLock.RLock()
	if key, ok := p.privKeys[appCode]; ok {
		p.cacheLock.RUnlock()
		return key, nil
	}
	p.cacheLock.RUnlock()

	filePath := filepath.Join(p.basePath, fmt.Sprintf("%s_private.pem", appCode))
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key file from %s: %w", filePath, err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("failed to decode PEM block from private key file")
	}

	privKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		key, err8 := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err8 != nil {
			return nil, fmt.Errorf("failed to parse RSA private key: %w", err)
		}
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("parsed key is not an RSA private key")
		}
		privKey = rsaKey
	}

	p.cacheLock.Lock()
	if len(p.privKeys) >= maxCachedKeys {
		for k := range p.privKeys {
			delete(p.privKeys, k)
			delete(p.pubKeys, k)
			break
		}
	}
	p.privKeys[appCode] = privKey
	p.pubKeys[appCode] = &privKey.PublicKey
	p.cacheLock.Unlock()

	return privKey, nil
}

func (p *MinIOKeyStoreProvider) GetRSAPublicKey(ctx context.Context, appCode string) (*rsa.PublicKey, error) {
	p.cacheLock.RLock()
	if key, ok := p.pubKeys[appCode]; ok {
		p.cacheLock.RUnlock()
		return key, nil
	}
	p.cacheLock.RUnlock()

	privKey, err := p.GetRSAPrivateKey(ctx, appCode)
	if err != nil {
		return nil, err
	}
	return &privKey.PublicKey, nil
}

func (p *MinIOKeyStoreProvider) GetAESCacheKey(ctx context.Context, appCode string) ([]byte, error) {
	p.cacheLock.RLock()
	if key, ok := p.cacheKeys[appCode]; ok {
		p.cacheLock.RUnlock()
		return key, nil
	}
	p.cacheLock.RUnlock()

	filePath := filepath.Join(p.basePath, "cache_key.hex")
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read cache key file from %s: %w", filePath, err)
	}

	keyBytes, err := hex.DecodeString(string(data))
	if err != nil {
		return nil, fmt.Errorf("failed to decode hex cache key: %w", err)
	}

	if len(keyBytes) != 32 {
		return nil, fmt.Errorf("invalid cache key length: got %d bytes, expected 32 bytes", len(keyBytes))
	}

	p.cacheLock.Lock()
	if len(p.cacheKeys) >= maxCachedKeys {
		for k := range p.cacheKeys {
			delete(p.cacheKeys, k)
			break
		}
	}
	p.cacheKeys[appCode] = keyBytes
	p.cacheLock.Unlock()

	return keyBytes, nil
}

func (p *MinIOKeyStoreProvider) Close() error {
	p.cacheLock.Lock()
	defer p.cacheLock.Unlock()
	clear(p.privKeys)
	clear(p.pubKeys)
	clear(p.cacheKeys)
	return nil
}

