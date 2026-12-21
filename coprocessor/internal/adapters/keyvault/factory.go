package keyvault

import (
	"fmt"
	"strings"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/config"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/ports"
)

// NewKeyProviderFactory instantiates the appropriate KeyProvider based on configuration
func NewKeyProviderFactory(cfg *config.Config) (ports.KeyProvider, error) {
	provider := strings.ToLower(cfg.KeyProvider)
	switch provider {
	case "hashicorp", "vault":
		return NewHashiCorpVaultProvider(cfg)
	case "azure":
		return NewAzureKeyVaultProvider(cfg.AzureVaultURL, cfg.AzureClientID, cfg.AzureClientSecret, cfg.AzureTenantID)
	case "minio", "file", "s3":
		return NewMinIOKeyStoreProvider(cfg.KeyStorePath)
	default:
		return nil, fmt.Errorf("unsupported key provider '%s'. Must be one of: hashicorp, azure, minio", cfg.KeyProvider)
	}
}
