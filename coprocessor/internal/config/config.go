package config

import (
	"cmp"
	"os"
	"strconv"
)

type Config struct {
	Port              string
	MetricsPort       string
	KeyProvider       string
	VaultAddr         string
	VaultToken        string
	VaultNamespace    string
	VaultAuthMethod   string // "token", "kubernetes", "azure_msi"
	VaultK8sRole      string
	VaultK8sMount     string
	VaultCACert       string
	AzureVaultURL     string
	AzureClientID     string
	AzureClientSecret string
	AzureTenantID     string
	KeyStorePath      string
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	RedisTLS          bool
	RedisTLSSkipVerify bool
	DefaultAppCode    string
	JWKSURL           string
	JWTIssuer         string
	JWKSPollInterval  string
}

func LoadConfig() *Config {
	port := getEnv("PORT", "8081")
	metricsPort := getEnv("METRICS_PORT", "9091")
	keyProvider := getEnv("KEY_PROVIDER", "hashicorp")
	vaultAddr := getEnv("VAULT_ADDR", "http://vault.vault.svc.cluster.local:8200")
	vaultToken := getEnv("VAULT_TOKEN", "root-token")
	vaultNamespace := getEnv("VAULT_NAMESPACE", "")
	vaultAuthMethod := getEnv("VAULT_AUTH_METHOD", "token")
	vaultK8sRole := getEnv("VAULT_K8S_ROLE", "fle-coprocessor")
	vaultK8sMount := getEnv("VAULT_K8S_MOUNT", "kubernetes")
	vaultCACert := getEnv("VAULT_CACERT", "")
	azureVaultURL := getEnv("AZURE_VAULT_URL", "")
	azureClientID := getEnv("AZURE_CLIENT_ID", "")
	azureClientSecret := getEnv("AZURE_CLIENT_SECRET", "")
	azureTenantID := getEnv("AZURE_TENANT_ID", "")
	keyStorePath := getEnv("KEYSTORE_PATH", "/keys")
	redisAddr := getEnv("REDIS_ADDR", "redis.apollo-system.svc.cluster.local:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	redisDBStr := getEnv("REDIS_DB", "0")
	redisDB, _ := strconv.Atoi(redisDBStr)
	redisTLSStr := getEnv("REDIS_TLS", "false")
	redisTLS, _ := strconv.ParseBool(redisTLSStr)
	redisTLSSkipVerifyStr := getEnv("REDIS_TLS_SKIP_VERIFY", "false")
	redisTLSSkipVerify, _ := strconv.ParseBool(redisTLSSkipVerifyStr)
	defaultAppCode := getEnv("DEFAULT_APP_CODE", "APP-001")
	jwksURL := getEnv("JWKS_URL", "http://mock-auth.apollo-system.svc.cluster.local:8080/.well-known/jwks.json")
	jwtIssuer := getEnv("JWT_ISSUER", "")
	jwksPollInterval := getEnv("JWKS_POLL_INTERVAL", "3600s")

	return &Config{
		Port:               port,
		MetricsPort:        metricsPort,
		KeyProvider:        keyProvider,
		VaultAddr:          vaultAddr,
		VaultToken:         vaultToken,
		VaultNamespace:     vaultNamespace,
		VaultAuthMethod:    vaultAuthMethod,
		VaultK8sRole:       vaultK8sRole,
		VaultK8sMount:      vaultK8sMount,
		VaultCACert:        vaultCACert,
		AzureVaultURL:      azureVaultURL,
		AzureClientID:      azureClientID,
		AzureClientSecret:  azureClientSecret,
		AzureTenantID:      azureTenantID,
		KeyStorePath:       keyStorePath,
		RedisAddr:          redisAddr,
		RedisPassword:      redisPassword,
		RedisDB:            redisDB,
		RedisTLS:           redisTLS,
		RedisTLSSkipVerify: redisTLSSkipVerify,
		DefaultAppCode:     defaultAppCode,
		JWKSURL:            jwksURL,
		JWTIssuer:          jwtIssuer,
		JWKSPollInterval:  jwksPollInterval,
	}
}

func getEnv(key, defaultVal string) string {
	return cmp.Or(os.Getenv(key), defaultVal)
}
