package services

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/adapters/crypto"
)

type mockKeyProvider struct {
	privKey *rsa.PrivateKey
}

func (m *mockKeyProvider) GetRSAPrivateKey(ctx context.Context, appCode string) (*rsa.PrivateKey, error) {
	return m.privKey, nil
}

func (m *mockKeyProvider) GetRSAPublicKey(ctx context.Context, appCode string) (*rsa.PublicKey, error) {
	return &m.privKey.PublicKey, nil
}

func (m *mockKeyProvider) GetAESCacheKey(ctx context.Context, appCode string) ([]byte, error) {
	return make([]byte, 32), nil
}

func (m *mockKeyProvider) Close() error {
	return nil
}

func TestEncryptionService_EncryptResponseBody(t *testing.T) {
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate key: %v", err)
	}

	keyProv := &mockKeyProvider{privKey: privKey}
	engine := crypto.NewCryptoEngine()
	svc := NewEncryptionService(keyProv, engine)
	defer svc.Close()

	sessionKey := make([]byte, 32)
	_, _ = rand.Read(sessionKey)

	body := map[string]any{
		"data": map[string]any{
			"user": map[string]any{
				"id":      "1",
				"name":    "Jorge Salinas",
				"email":   "jsalinas@demobank.example",
				"ssn":     "PE-44892104",
				"phone":   "+51 987 654 321",
				"salary":  7500.50,
				"address": "Av. Las Camelias 790",
			},
		},
	}

	encryptedBody, err := svc.EncryptResponseBody(body, sessionKey)
	if err != nil {
		t.Fatalf("failed to encrypt body: %v", err)
	}

	dataMap := encryptedBody["data"].(map[string]any)
	userMap := dataMap["user"].(map[string]any)

	// id and name and address should NOT be encrypted
	if userMap["id"] != "1" {
		t.Errorf("id should remain '1', got %v", userMap["id"])
	}
	if userMap["name"] != "Jorge Salinas" {
		t.Errorf("name should remain 'Jorge Salinas', got %v", userMap["name"])
	}
	if userMap["address"] != "Av. Las Camelias 790" {
		t.Errorf("address should remain plain, got %v", userMap["address"])
	}

	// email, ssn, phone, salary MUST be encrypted
	if userMap["email"] == "jsalinas@demobank.example" {
		t.Errorf("email should be encrypted!")
	}
	if userMap["ssn"] == "PE-44892104" {
		t.Errorf("ssn should be encrypted!")
	}
	if userMap["phone"] == "+51 987 654 321" {
		t.Errorf("phone should be encrypted!")
	}
	if userMap["salary"] == 7500.50 {
		t.Errorf("salary should be encrypted!")
	}

	// Verify we can decrypt email back to original plaintext
	decryptedEmail, err := engine.DecryptAESGCM(userMap["email"].(string), sessionKey)
	if err != nil {
		t.Fatalf("failed to decrypt email: %v", err)
	}
	if string(decryptedEmail) != "jsalinas@demobank.example" {
		t.Errorf("expected decrypted email 'jsalinas@demobank.example', got '%s'", string(decryptedEmail))
	}

	// Verify salary decrypted matches JSON canonical representation
	decryptedSalary, err := engine.DecryptAESGCM(userMap["salary"].(string), sessionKey)
	if err != nil {
		t.Fatalf("failed to decrypt salary: %v", err)
	}
	if string(decryptedSalary) != "7500.5" {
		t.Errorf("expected decrypted salary '7500.5', got '%s'", string(decryptedSalary))
	}
}

func TestEncryptionService_DynamicSDL(t *testing.T) {
	keyProv := &mockKeyProvider{}
	engine := crypto.NewCryptoEngine()
	svc := NewEncryptionService(keyProv, engine)
	defer svc.Close()

	sdl := `
		type CreditCard {
			id: ID!
			panNumber: String! @encrypted
			cvv: String! @encrypted
			expirationDate: String!
		}
	`

	svc.UpdateEncryptedFieldsFromSDL(sdl)

	if !svc.isFieldEncrypted("panNumber") {
		t.Errorf("expected panNumber to be dynamically detected as @encrypted")
	}
	if !svc.isFieldEncrypted("cvv") {
		t.Errorf("expected cvv to be dynamically detected as @encrypted")
	}
	if svc.isFieldEncrypted("expirationDate") {
		t.Errorf("expected expirationDate to NOT be detected as @encrypted")
	}
}

func TestSessionKeyCache(t *testing.T) {
	cache := NewSessionKeyCache(100 * time.Millisecond)
	defer cache.Close()

	cipherB64 := "some-encrypted-session-key-base64"
	rawKey := []byte("01234567890123456789012345678901")

	cache.Set(cipherB64, rawKey)

	val, found := cache.Get(cipherB64)
	if !found {
		t.Fatalf("expected key to be found in cache")
	}
	if string(val) != string(rawKey) {
		t.Fatalf("expected cached key to match rawKey")
	}

	time.Sleep(150 * time.Millisecond)
	_, foundAfterExpiry := cache.Get(cipherB64)
	if foundAfterExpiry {
		t.Fatalf("expected expired key to NOT be found in cache")
	}
}

func BenchmarkEncryptResponseBody_100Records(b *testing.B) {
	keyProv := &mockKeyProvider{}
	engine := crypto.NewCryptoEngine()
	svc := NewEncryptionService(keyProv, engine)
	defer svc.Close()

	sessionKey := make([]byte, 32)
	_, _ = rand.Read(sessionKey)

	for b.Loop() {
		users := make([]any, 100)
		for j := range 100 {
			users[j] = map[string]any{
				"id":      "1",
				"name":    "Jorge Salinas",
				"email":   "jsalinas@demobank.example",
				"ssn":     "PE-44892104",
				"phone":   "+51 987 654 321",
				"salary":  7500.50,
				"address": "Av. Las Camelias 790",
			}
		}
		body := map[string]any{
			"data": map[string]any{
				"users": users,
			},
		}

		_, err := svc.EncryptResponseBody(body, sessionKey)
		if err != nil {
			b.Fatalf("benchmark failed: %v", err)
		}
	}
}

