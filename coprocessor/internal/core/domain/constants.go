package domain

import "time"

// HTTP Security and Request Headers
const (
	HeaderEncryptedSessionKey = "X-Encrypted-Session-Key"
	HeaderAppCode             = "APP-CODE"
	HeaderAuthorization       = "Authorization"
	HeaderContentType         = "Content-Type"
)

// Cryptographic and Security Constants
const (
	AES256KeySizeBytes = 32
	GCMNonceSizeBytes  = 12
	GCMTagSizeBytes    = 16
	DefaultRSAKeyBits  = 2048
)

// Cache and Service Defaults
const (
	DefaultSessionCacheCapacity = 10000
	DefaultSessionCacheTTL      = 5 * time.Minute
	DefaultCacheCleanupInterval = 30 * time.Second
	DefaultHTTPTimeout          = 5 * time.Second
)

// Standard JWT Claims & Values
const (
	ExpectedJWTIssuer   = "https://auth.demobank.example"
	ExpectedJWTAudience = "apollo-router"
	ClaimAppCode        = "app_code"
	ClaimTFP            = "tfp"
	ClaimRoles          = "roles"
	ClaimIssuer         = "iss"
	ClaimAudience       = "aud"
	ClaimSubject        = "sub"
)

// Sensitive PII Field Names (Directive @encrypted targets)
const (
	FieldEmail         = "email"
	FieldSSN           = "ssn"
	FieldPhone         = "phone"
	FieldSalary        = "salary"
	FieldAccountNumber = "accountNumber"
)

// SensitiveFieldsList contains all standard sensitive fields protected by FLE
var SensitiveFieldsList = []string{
	FieldEmail,
	FieldSSN,
	FieldPhone,
	FieldSalary,
	FieldAccountNumber,
}
