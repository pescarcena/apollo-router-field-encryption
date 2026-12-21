package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

func TestCryptoEngine_RSA_AES(t *testing.T) {
	engine := NewCryptoEngine()

	// 1. Generate RSA keypair
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}

	// 2. Generate random 32-byte AES-256 session key
	rawSessionKey := make([]byte, 32)
	if _, err := rand.Read(rawSessionKey); err != nil {
		t.Fatalf("failed to generate random session key: %v", err)
	}

	// 3. Client-side RSA-OAEP encrypt session key with public key
	hash := sha256.New()
	encryptedSessionKeyBytes, err := rsa.EncryptOAEP(hash, rand.Reader, &privKey.PublicKey, rawSessionKey, nil)
	if err != nil {
		t.Fatalf("failed to encrypt session key: %v", err)
	}
	encryptedSessionKeyBase64 := base64.StdEncoding.EncodeToString(encryptedSessionKeyBytes)

	// 4. Coprocessor-side decrypt session key
	decryptedSessionKey, err := engine.DecryptSessionKey(encryptedSessionKeyBase64, privKey)
	if err != nil {
		t.Fatalf("failed to decrypt session key: %v", err)
	}

	if string(decryptedSessionKey) != string(rawSessionKey) {
		t.Fatalf("decrypted session key does not match original!")
	}

	// 5. Test AES-GCM Encrypt & Decrypt
	plaintext := []byte("jsalinas@demobank.example")
	ciphertextBase64, err := engine.EncryptAESGCM(plaintext, decryptedSessionKey)
	if err != nil {
		t.Fatalf("failed to encrypt with AES-GCM: %v", err)
	}

	if ciphertextBase64 == string(plaintext) {
		t.Fatalf("ciphertext must not equal plaintext")
	}

	decryptedPlaintext, err := engine.DecryptAESGCM(ciphertextBase64, decryptedSessionKey)
	if err != nil {
		t.Fatalf("failed to decrypt AES-GCM: %v", err)
	}

	if string(decryptedPlaintext) != string(plaintext) {
		t.Fatalf("decrypted text '%s' does not match plaintext '%s'", string(decryptedPlaintext), string(plaintext))
	}
}
