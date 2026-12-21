package keyvault

import (
	"context"
	"crypto/rsa"
	"errors"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/ports"
)

// AzureKeyVaultProvider implements KeyProvider for Azure Key Vault
type AzureKeyVaultProvider struct {
	vaultURL     string
	clientID     string
	clientSecret string
	tenantID     string
}

// NewAzureKeyVaultProvider creates a new Azure Key Vault KeyProvider
func NewAzureKeyVaultProvider(vaultURL, clientID, clientSecret, tenantID string) (ports.KeyProvider, error) {
	if vaultURL == "" {
		return nil, errors.New("azure vaultURL cannot be empty")
	}

	return &AzureKeyVaultProvider{
		vaultURL:     vaultURL,
		clientID:     clientID,
		clientSecret: clientSecret,
		tenantID:     tenantID,
	}, nil
}

func (p *AzureKeyVaultProvider) GetRSAPrivateKey(ctx context.Context, appCode string) (*rsa.PrivateKey, error) {
	// Azure Key Vault integration placeholder / SDK binding
	return nil, errors.New("azure key vault private key fetch not configured for current local environment")
}

func (p *AzureKeyVaultProvider) GetRSAPublicKey(ctx context.Context, appCode string) (*rsa.PublicKey, error) {
	return nil, errors.New("azure key vault public key fetch not configured for current local environment")
}

func (p *AzureKeyVaultProvider) GetAESCacheKey(ctx context.Context, appCode string) ([]byte, error) {
	return nil, errors.New("azure key vault secret fetch not configured for current local environment")
}

func (p *AzureKeyVaultProvider) Close() error {
	return nil
}
