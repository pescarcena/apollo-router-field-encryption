package ports

import (
	"crypto/rsa"
)

// CryptoEngine defines cryptographic primitives for RSA-OAEP and AES-256-GCM
type CryptoEngine interface {
	// DecryptSessionKey decrypts a base64 encoded RSA-OAEP ciphertext to get the raw AES-256 session key
	DecryptSessionKey(encryptedSessionKeyBase64 string, privateKey *rsa.PrivateKey) ([]byte, error)

	// EncryptAESGCM encrypts plaintext using AES-256-GCM with a random nonce and returns base64 ciphertext
	EncryptAESGCM(plaintext []byte, key []byte) (string, error)

	// DecryptAESGCM decrypts a base64 encoded AES-256-GCM ciphertext using the given key
	DecryptAESGCM(ciphertextBase64 string, key []byte) ([]byte, error)
}
