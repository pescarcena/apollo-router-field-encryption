package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/domain"
	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/ports"
)

type cryptoEngine struct{}

// NewCryptoEngine creates a new instance of CryptoEngine
func NewCryptoEngine() ports.CryptoEngine {
	return &cryptoEngine{}
}

// DecryptSessionKey decrypts a base64 encoded RSA-OAEP ciphertext using the RSA private key
func (e *cryptoEngine) DecryptSessionKey(encryptedSessionKeyBase64 string, privateKey *rsa.PrivateKey) ([]byte, error) {
	if privateKey == nil {
		return nil, domain.ErrNilPrivateKey
	}

	ciphertext, err := base64.StdEncoding.DecodeString(encryptedSessionKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("%w: base64 decode failed: %v", domain.ErrInvalidSessionKey, err)
	}

	hash := sha256.New()
	sessionKey, err := rsa.DecryptOAEP(hash, rand.Reader, privateKey, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: RSA-OAEP decryption failed: %v", domain.ErrSessionKeyDecryptFailed, err)
	}

	if len(sessionKey) != domain.AES256KeySizeBytes {
		return nil, fmt.Errorf("%w: got %d bytes, expected %d bytes for AES-256",
			domain.ErrInvalidSessionKey, len(sessionKey), domain.AES256KeySizeBytes)
	}

	return sessionKey, nil
}

// EncryptAESGCM encrypts plaintext using AES-256-GCM with a fresh 12-byte nonce prepended to ciphertext
func (e *cryptoEngine) EncryptAESGCM(plaintext []byte, key []byte) (string, error) {
	if len(key) != domain.AES256KeySizeBytes {
		return "", fmt.Errorf("invalid key length: got %d bytes, expected %d bytes for AES-256", len(key), domain.AES256KeySizeBytes)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM block: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate random nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptAESGCM decrypts a base64 encoded AES-256-GCM ciphertext (containing nonce + payload + tag)
func (e *cryptoEngine) DecryptAESGCM(ciphertextBase64 string, key []byte) ([]byte, error) {
	if len(key) != domain.AES256KeySizeBytes {
		return nil, fmt.Errorf("invalid key length: got %d bytes, expected %d bytes for AES-256", len(key), domain.AES256KeySizeBytes)
	}

	data, err := base64.StdEncoding.DecodeString(ciphertextBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to base64 decode ciphertext: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, domain.ErrDecryptionFailed
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrDecryptionFailed, err)
	}

	return plaintext, nil
}
