package domain

import "errors"

// Sentinel Domain Errors
var (
	ErrInvalidSessionKey        = errors.New("invalid or malformed session key")
	ErrSessionKeyDecryptFailed  = errors.New("failed to decrypt session key with RSA-OAEP")
	ErrInvalidAppCode           = errors.New("invalid appCode: illegal characters or format")
	ErrUnauthorizedJWT          = errors.New("unauthorized: missing or invalid JWT session token")
	ErrPrivateKeyNotFound       = errors.New("private key not found for application")
	ErrPublicKeyNotFound        = errors.New("public key not found for application")
	ErrEncryptionFailed         = errors.New("field encryption failed")
	ErrDecryptionFailed         = errors.New("field decryption failed")
	ErrNilPrivateKey            = errors.New("private key cannot be nil")
)
