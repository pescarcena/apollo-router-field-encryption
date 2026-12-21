package keyvault

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/config"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/ports"
	"golang.org/x/sync/singleflight"
)

const maxCachedKeys = 1000

var validAppCodeRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{2,64}$`)

type HashiCorpVaultProvider struct {
	addr        string
	namespace   string
	authMethod  string
	token       string
	k8sRole     string
	k8sMount    string
	httpClient  *http.Client
	cacheMutex  sync.RWMutex
	privKeys    map[string]*rsa.PrivateKey
	pubKeys     map[string]*rsa.PublicKey
	cacheKeys   map[string][]byte
	tokenExpiry time.Time
	sfAuthGroup singleflight.Group
}

type vaultResponse struct {
	Data struct {
		Data map[string]any `json:"data"`
	} `json:"data"`
}

type vaultAuthResponse struct {
	Auth struct {
		ClientToken   string `json:"client_token"`
		LeaseDuration int    `json:"lease_duration"`
		Renewable     bool   `json:"renewable"`
	} `json:"auth"`
}

// NewHashiCorpVaultProvider creates a new HashiCorp Vault KeyProvider with enterprise capabilities
func NewHashiCorpVaultProvider(cfg *config.Config) (ports.KeyProvider, error) {
	addr := cmp.Or(cfg.VaultAddr, "http://localhost:8200")

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
	}

	if cfg.VaultCACert != "" {
		caCert, err := os.ReadFile(cfg.VaultCACert)
		if err == nil {
			caCertPool := x509.NewCertPool()
			caCertPool.AppendCertsFromPEM(caCert)
			tlsConfig.RootCAs = caCertPool
		}
	}

	transport := &http.Transport{
		TLSClientConfig:     tlsConfig,
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 50,
		IdleConnTimeout:     90 * time.Second,
	}

	provider := &HashiCorpVaultProvider{
		addr:        strings.TrimRight(addr, "/"),
		namespace:   cfg.VaultNamespace,
		authMethod:  cfg.VaultAuthMethod,
		token:       cfg.VaultToken,
		k8sRole:     cfg.VaultK8sRole,
		k8sMount:    cfg.VaultK8sMount,
		httpClient:  &http.Client{Timeout: 5 * time.Second, Transport: transport},
		privKeys:    make(map[string]*rsa.PrivateKey),
		pubKeys:     make(map[string]*rsa.PublicKey),
		cacheKeys:   make(map[string][]byte),
	}

	return provider, nil
}

func (p *HashiCorpVaultProvider) ensureAuthenticated(ctx context.Context) error {
	if p.authMethod == "token" {
		return nil
	}

	p.cacheMutex.RLock()
	hasValidToken := p.token != "" && time.Now().Before(p.tokenExpiry)
	p.cacheMutex.RUnlock()

	if hasValidToken {
		return nil
	}

	// Use singleflight to perform a single K8s auth request without blocking readers
	_, err, _ := p.sfAuthGroup.Do("vault_k8s_auth", func() (any, error) {
		p.cacheMutex.RLock()
		if p.token != "" && time.Now().Before(p.tokenExpiry) {
			p.cacheMutex.RUnlock()
			return nil, nil
		}
		p.cacheMutex.RUnlock()

		if p.authMethod == "kubernetes" {
			jwtPath := "/var/run/secrets/kubernetes.io/serviceaccount/token"
			jwtBytes, err := os.ReadFile(jwtPath)
			if err != nil {
				p.cacheMutex.RLock()
				tok := p.token
				p.cacheMutex.RUnlock()
				if tok != "" {
					return nil, nil
				}
				return nil, fmt.Errorf("failed to read serviceaccount token from %s: %w", jwtPath, err)
			}

			loginURL := fmt.Sprintf("%s/v1/auth/%s/login", p.addr, p.k8sMount)
			payload := map[string]string{
				"role": p.k8sRole,
				"jwt":  strings.TrimSpace(string(jwtBytes)),
			}
			bodyBytes, _ := json.Marshal(payload)

			req, err := http.NewRequestWithContext(ctx, http.MethodPost, loginURL, bytes.NewReader(bodyBytes))
			if err != nil {
				return nil, err
			}
			if p.namespace != "" {
				req.Header.Set("X-Vault-Namespace", p.namespace)
			}

			resp, err := p.httpClient.Do(req)
			if err != nil {
				return nil, fmt.Errorf("failed to authenticate with vault kubernetes auth: %w", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				return nil, fmt.Errorf("vault kubernetes auth failed with status %d", resp.StatusCode)
			}

			var authResp vaultAuthResponse
			if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
				return nil, err
			}

			p.cacheMutex.Lock()
			p.token = authResp.Auth.ClientToken
			p.tokenExpiry = time.Now().Add(time.Duration(authResp.Auth.LeaseDuration-60) * time.Second)
			p.cacheMutex.Unlock()
			return nil, nil
		}

		return nil, nil
	})

	return err
}

func (p *HashiCorpVaultProvider) fetchSecret(ctx context.Context, appCode string) (map[string]any, error) {
	// Strict Path Traversal Prevention
	if !validAppCodeRegex.MatchString(appCode) {
		return nil, fmt.Errorf("invalid appCode '%s': characters must match [a-zA-Z0-9_-]", appCode)
	}

	if err := p.ensureAuthenticated(ctx); err != nil {
		return nil, err
	}

	urlStr := fmt.Sprintf("%s/v1/secret/data/keys/%s", p.addr, url.PathEscape(appCode))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create vault request: %w", err)
	}

	p.cacheMutex.RLock()
	tok := p.token
	p.cacheMutex.RUnlock()

	req.Header.Set("X-Vault-Token", tok)
	if p.namespace != "" {
		req.Header.Set("X-Vault-Namespace", p.namespace)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call vault API at %s: %w", urlStr, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("vault API returned status: %d", resp.StatusCode)
	}

	var vResp vaultResponse
	if err := json.NewDecoder(resp.Body).Decode(&vResp); err != nil {
		return nil, fmt.Errorf("failed to decode vault response: %w", err)
	}

	return vResp.Data.Data, nil
}

func (p *HashiCorpVaultProvider) GetRSAPrivateKey(ctx context.Context, appCode string) (*rsa.PrivateKey, error) {
	p.cacheMutex.RLock()
	if key, ok := p.privKeys[appCode]; ok {
		p.cacheMutex.RUnlock()
		return key, nil
	}
	p.cacheMutex.RUnlock()

	data, err := p.fetchSecret(ctx, appCode)
	if err != nil {
		return nil, err
	}

	privPEMStr, ok := data["private_key"].(string)
	if !ok || privPEMStr == "" {
		return nil, fmt.Errorf("private_key not found in vault secret for appCode %s", appCode)
	}

	block, _ := pem.Decode([]byte(privPEMStr))
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing private key")
	}

	privKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		key, err8 := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err8 != nil {
			return nil, fmt.Errorf("failed to parse RSA private key (PKCS1 & PKCS8): %w", err)
		}
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("parsed key is not an RSA private key")
		}
		privKey = rsaKey
	}

	p.cacheMutex.Lock()
	if len(p.privKeys) >= maxCachedKeys {
		// Evict oldest or reset to bound memory
		for k := range p.privKeys {
			delete(p.privKeys, k)
			delete(p.pubKeys, k)
			break
		}
	}
	p.privKeys[appCode] = privKey
	p.pubKeys[appCode] = &privKey.PublicKey
	p.cacheMutex.Unlock()

	return privKey, nil
}

func (p *HashiCorpVaultProvider) GetRSAPublicKey(ctx context.Context, appCode string) (*rsa.PublicKey, error) {
	p.cacheMutex.RLock()
	if key, ok := p.pubKeys[appCode]; ok {
		p.cacheMutex.RUnlock()
		return key, nil
	}
	p.cacheMutex.RUnlock()

	privKey, err := p.GetRSAPrivateKey(ctx, appCode)
	if err != nil {
		return nil, err
	}
	return &privKey.PublicKey, nil
}

func (p *HashiCorpVaultProvider) GetAESCacheKey(ctx context.Context, appCode string) ([]byte, error) {
	p.cacheMutex.RLock()
	if key, ok := p.cacheKeys[appCode]; ok {
		p.cacheMutex.RUnlock()
		return key, nil
	}
	p.cacheMutex.RUnlock()

	data, err := p.fetchSecret(ctx, appCode)
	if err != nil {
		return nil, err
	}

	cacheKeyHex, ok := data["cache_key"].(string)
	if !ok || cacheKeyHex == "" {
		return nil, fmt.Errorf("cache_key not found in vault secret for appCode %s", appCode)
	}

	keyBytes, err := hex.DecodeString(cacheKeyHex)
	if err != nil {
		return nil, fmt.Errorf("failed to decode hex cache key: %w", err)
	}

	if len(keyBytes) != 32 {
		return nil, fmt.Errorf("invalid cache key length: got %d bytes, expected 32 bytes", len(keyBytes))
	}

	p.cacheMutex.Lock()
	if len(p.cacheKeys) >= maxCachedKeys {
		for k := range p.cacheKeys {
			delete(p.cacheKeys, k)
			break
		}
	}
	p.cacheKeys[appCode] = keyBytes
	p.cacheMutex.Unlock()

	return keyBytes, nil
}

func (p *HashiCorpVaultProvider) Close() error {
	p.cacheMutex.Lock()
	defer p.cacheMutex.Unlock()
	clear(p.privKeys)
	clear(p.pubKeys)
	clear(p.cacheKeys)
	return nil
}

