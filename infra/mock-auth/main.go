package main

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	signingKey *rsa.PrivateKey
	keyID      = "demo-auth-key-1"
)

func init() {
	var err error
	signingKey, err = rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(fmt.Sprintf("failed to generate RSA key for JWKS: %v", err))
	}
}

type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
}

type JWKSResponse struct {
	Keys []JWK `json:"keys"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "UP"})
	})

	// RFC 7517 JWKS Endpoint
	http.HandleFunc("/.well-known/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		pub := &signingKey.PublicKey
		nStr := base64.RawURLEncoding.EncodeToString(pub.N.Bytes())
		eStr := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes())

		jwks := JWKSResponse{
			Keys: []JWK{
				{
					Kty: "RSA",
					Use: "sig",
					Kid: keyID,
					Alg: "RS256",
					N:   nStr,
					E:   eStr,
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(jwks)
	})

	// Token Issuer Endpoint
	http.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		appCode := r.URL.Query().Get("appCode")
		if appCode == "" {
			appCode = "APP-001"
		}
		sub := r.URL.Query().Get("sub")
		if sub == "" {
			sub = "jsalinas"
		}

		now := time.Now()
		claims := jwt.MapClaims{
			"iss":      "https://auth.demobank.example",
			"sub":      sub,
			"aud":      "apollo-router",
			"app_code": appCode,
			"roles":    []string{"user", "analyst"},
			"iat":      now.Unix(),
			"exp":      now.Add(2 * time.Hour).Unix(),
		}

		token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		token.Header["kid"] = keyID

		tokenString, err := token.SignedString(signingKey)
		if err != nil {
			logger.Error("Failed to sign JWT", "error", err)
			http.Error(w, "Failed to sign token", http.StatusInternalServerError)
			return
		}

		resp := TokenResponse{
			AccessToken: tokenString,
			TokenType:   "Bearer",
			ExpiresIn:   7200,
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(resp)
	})

	logger.Info("Starting Mock JWKS & Identity Provider", "port", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		logger.Error("Mock Auth Server error", "error", err)
	}
}
