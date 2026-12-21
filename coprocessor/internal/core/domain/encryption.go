package domain

// EncryptedPayload represents encrypted text with metadata
type EncryptedPayload struct {
	Ciphertext string `json:"ciphertext"`
	Algorithm  string `json:"algorithm"`
	KeyID      string `json:"keyId,omitempty"`
}

// SessionKeyContext contains key metadata passed in request headers
type SessionKeyContext struct {
	AppCode             string
	EncryptedSessionKey string
	SessionKey          []byte
}
