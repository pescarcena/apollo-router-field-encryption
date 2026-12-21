package auth

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/domain"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/sync/singleflight"
)

// Sentinel authentication errors
var (
	ErrEmptyToken           = errors.New("empty authorization token")
	ErrInvalidClaims        = errors.New("token claims validation failed")
	ErrMissingIssuerClaim   = errors.New("token missing iss claim")
	ErrUntrustedIssuer      = errors.New("token issuer is untrusted")
	ErrUntrustedAudience    = errors.New("token audience is untrusted")
	ErrJWKFetchFailed       = errors.New("failed to fetch JWKS")
	ErrKeyNotFoundForKID    = errors.New("public key not found for kid")
	ErrInvalidSigningMethod = errors.New("unexpected signing method")
)

// Allowed audience values for Demo Bank services
var trustedAudiences = map[string]struct{}{
	"apollo-router":    {},
	"apollo-router-field-encryption": {},
	"demo-banking-app":  {},
	"account":          {},
}

// JWK represents a JSON Web Key
type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// JWKSResponse represents a JWKS endpoint response
type JWKSResponse struct {
	Keys []JWK `json:"keys"`
}

// JWTValidator manages JWKS caching and validates incoming JWT tokens
type JWTValidator struct {
	jwksURLs        []string
	expectedIssuers []string
	pollInterval    time.Duration
	httpClient      *http.Client
	cacheMutex      sync.RWMutex
	keysCache       map[string]*rsa.PublicKey
	lastFetched     time.Time
	lastMissRetry   time.Time
	sfGroup         singleflight.Group
}

// NewJWTValidator creates a new instance supporting comma-separated JWKS URLs, issuers, and custom poll interval
func NewJWTValidator(jwksURLRaw, expectedIssuerRaw, pollIntervalRaw string) *JWTValidator {
	var jwksURLs []string
	if jwksURLRaw == "" {
		jwksURLs = []string{"http://mock-auth.apollo-system.svc.cluster.local:8080/.well-known/jwks.json"}
	} else {
		for _, u := range strings.Split(jwksURLRaw, ",") {
			trimmed := strings.TrimSpace(u)
			if trimmed != "" {
				jwksURLs = append(jwksURLs, trimmed)
			}
		}
	}

	var expectedIssuers []string
	if expectedIssuerRaw != "" {
		for _, iss := range strings.Split(expectedIssuerRaw, ",") {
			trimmed := strings.TrimSpace(iss)
			if trimmed != "" {
				expectedIssuers = append(expectedIssuers, trimmed)
			}
		}
	}

	interval := 1 * time.Hour
	if pollIntervalRaw != "" {
		if d, err := time.ParseDuration(pollIntervalRaw); err == nil && d > 0 {
			interval = d
		}
	}

	return &JWTValidator{
		jwksURLs:        jwksURLs,
		expectedIssuers: expectedIssuers,
		pollInterval:    interval,
		httpClient:      &http.Client{Timeout: domain.DefaultHTTPTimeout},
		keysCache:       make(map[string]*rsa.PublicKey),
	}
}

func (v *JWTValidator) fetchJWKS() error {
	newKeys := make(map[string]*rsa.PublicKey)
	var fetchErrors []string

	for _, jwksURL := range v.jwksURLs {
		resp, err := v.httpClient.Get(jwksURL)
		if err != nil {
			fetchErrors = append(fetchErrors, fmt.Sprintf("%s: %v", jwksURL, err))
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			fetchErrors = append(fetchErrors, fmt.Sprintf("%s: HTTP %d", jwksURL, resp.StatusCode))
			continue
		}

		var jwks JWKSResponse
		if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
			resp.Body.Close()
			fetchErrors = append(fetchErrors, fmt.Sprintf("%s decode: %v", jwksURL, err))
			continue
		}
		resp.Body.Close()

		for _, k := range jwks.Keys {
			if k.Kty != "RSA" {
				continue
			}
			pubKey, err := parseRSAPublicKey(k.N, k.E)
			if err != nil {
				continue
			}
			newKeys[k.Kid] = pubKey
		}
	}

	if len(newKeys) == 0 && len(fetchErrors) > 0 {
		return fmt.Errorf("%w: %s", ErrJWKFetchFailed, strings.Join(fetchErrors, "; "))
	}

	v.cacheMutex.Lock()
	v.keysCache = newKeys
	v.lastFetched = time.Now()
	v.cacheMutex.Unlock()

	return nil
}

func parseRSAPublicKey(nStr, eStr string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nStr)
	if err != nil {
		return nil, fmt.Errorf("decode modulus: %w", err)
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eStr)
	if err != nil {
		return nil, fmt.Errorf("decode exponent: %w", err)
	}

	var eInt int
	for _, b := range eBytes {
		eInt = (eInt << 8) | int(b)
	}

	return &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: eInt,
	}, nil
}

// ValidateToken parses, verifies signature against JWKS, and validates standard claims
func (v *JWTValidator) ValidateToken(tokenString string) (jwt.MapClaims, error) {
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")
	tokenString = strings.TrimSpace(tokenString)
	if tokenString == "" {
		return nil, ErrEmptyToken
	}

	if err := v.ensureJWKSCached(); err != nil {
		return nil, err
	}

	token, err := jwt.Parse(tokenString, v.keyFunc)
	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidClaims
	}

	if err := v.validateClaims(claims); err != nil {
		return nil, err
	}

	return claims, nil
}

func (v *JWTValidator) ensureJWKSCached() error {
	v.cacheMutex.RLock()
	needFetch := len(v.keysCache) == 0 || time.Since(v.lastFetched) > v.pollInterval
	v.cacheMutex.RUnlock()

	if !needFetch {
		return nil
	}

	// Singleflight: All concurrent requests share a single HTTP fetch operation
	_, err, _ := v.sfGroup.Do("fetch_jwks", func() (any, error) {
		return nil, v.fetchJWKS()
	})
	return err
}

func (v *JWTValidator) keyFunc(token *jwt.Token) (any, error) {
	if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
		return nil, fmt.Errorf("%w: %v", ErrInvalidSigningMethod, token.Header["alg"])
	}

	kid, _ := token.Header["kid"].(string)
	v.cacheMutex.RLock()
	key, ok := v.keysCache[kid]
	lastMiss := v.lastMissRetry
	v.cacheMutex.RUnlock()

	if ok {
		return key, nil
	}

	// Rate-limit re-fetching on unknown KID (1-minute cooldown against amplification DoS)
	if time.Since(lastMiss) > 1*time.Minute {
		v.cacheMutex.Lock()
		v.lastMissRetry = time.Now()
		v.cacheMutex.Unlock()

		_ = v.ensureJWKSCached()

		v.cacheMutex.RLock()
		key, ok = v.keysCache[kid]
		v.cacheMutex.RUnlock()
		if ok {
			return key, nil
		}
	}

	return nil, fmt.Errorf("%w: %s", ErrKeyNotFoundForKID, kid)
}

func (v *JWTValidator) validateClaims(claims jwt.MapClaims) error {
	iss, ok := claims[domain.ClaimIssuer].(string)
	if !ok || iss == "" {
		return ErrMissingIssuerClaim
	}

	if !v.isTrustedIssuer(iss) {
		return fmt.Errorf("%w: '%s'", ErrUntrustedIssuer, iss)
	}

	if !isTrustedAudience(claims[domain.ClaimAudience]) {
		return fmt.Errorf("%w: '%v'", ErrUntrustedAudience, claims[domain.ClaimAudience])
	}

	return nil
}

func (v *JWTValidator) isTrustedIssuer(iss string) bool {
	if iss == domain.ExpectedJWTIssuer {
		return true
	}
	for _, expected := range v.expectedIssuers {
		if expected != "" && (iss == expected || strings.Contains(iss, expected)) {
			return true
		}
	}
	return strings.Contains(iss, "/realms/demo-b2c") || strings.Contains(iss, "onmicrosoft.com")
}

func isTrustedAudience(audVal any) bool {
	switch aud := audVal.(type) {
	case string:
		_, found := trustedAudiences[aud]
		return found
	case []any:
		for _, item := range aud {
			if str, ok := item.(string); ok {
				if _, found := trustedAudiences[str]; found {
					return true
				}
			}
		}
	case []string:
		for _, str := range aud {
			if _, found := trustedAudiences[str]; found {
				return true
			}
		}
	}
	return false
}

