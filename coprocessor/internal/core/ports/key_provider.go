package ports

import (
	"context"
	"crypto/rsa"
)

// KeyProvider abstracts access to cryptographic keys stored in HashiCorp Vault, Azure KeyVault, MinIO, etc.
type KeyProvider interface {
	// GetRSAPrivateKey retrieves the RSA private key for the given appCode/keyID
	GetRSAPrivateKey(ctx context.Context, appCode string) (*rsa.PrivateKey, error)

	// GetRSAPublicKey retrieves the RSA public key for the given appCode/keyID
	GetRSAPublicKey(ctx context.Context, appCode string) (*rsa.PublicKey, error)

	// GetAESCacheKey retrieves the server-side symmetric key used for cache encryption at rest
	GetAESCacheKey(ctx context.Context, appCode string) ([]byte, error)

	// Close cleans up connections
	Close() error
}
