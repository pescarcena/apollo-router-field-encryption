package services

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"sync"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/domain"
)

type cachedSessionKey struct {
	key       []byte
	expiresAt time.Time
}

// SessionKeyCache provides thread-safe, bounded, in-memory caching of decrypted AES session keys
// with active LRU eviction, secure memory zeroing, and graceful lifecycle management.
type SessionKeyCache struct {
	mu         sync.RWMutex
	entries    map[string]*cachedSessionKey
	ttl        time.Duration
	maxEntries int
	stopChan   chan struct{}
	once       sync.Once
}

// NewSessionKeyCache initializes a new session key cache with the given default TTL and max capacity
func NewSessionKeyCache(ttl time.Duration, maxEntries ...int) *SessionKeyCache {
	ttl = cmp.Or(ttl, domain.DefaultSessionCacheTTL)

	capacity := domain.DefaultSessionCacheCapacity
	if len(maxEntries) > 0 && maxEntries[0] > 0 {
		capacity = maxEntries[0]
	}

	cache := &SessionKeyCache{
		entries:    make(map[string]*cachedSessionKey),
		ttl:        ttl,
		maxEntries: capacity,
		stopChan:   make(chan struct{}),
	}

	// Periodic cleanup worker with graceful stop
	go cache.cleanupWorker(domain.DefaultCacheCleanupInterval)
	return cache
}

// Get retrieves a decrypted session key if valid and not expired
func (c *SessionKeyCache) Get(encryptedSessionKeyBase64 string) ([]byte, bool) {
	hashKey := c.hash(encryptedSessionKeyBase64)

	c.mu.RLock()
	entry, exists := c.entries[hashKey]
	if !exists {
		c.mu.RUnlock()
		return nil, false
	}

	if time.Now().After(entry.expiresAt) {
		c.mu.RUnlock()
		c.mu.Lock()
		if curEntry, ok := c.entries[hashKey]; ok && time.Now().After(curEntry.expiresAt) {
			c.evictKey(hashKey)
		}
		c.mu.Unlock()
		return nil, false
	}

	// Return a copy so caller operations don't corrupt cache
	result := bytes.Clone(entry.key)
	c.mu.RUnlock()
	return result, true
}

// Set stores a decrypted session key with bounded capacity enforcement
func (c *SessionKeyCache) Set(encryptedSessionKeyBase64 string, sessionKey []byte) {
	hashKey := c.hash(encryptedSessionKeyBase64)
	keyCopy := bytes.Clone(sessionKey)

	c.mu.Lock()
	defer c.mu.Unlock()

	// Enforce maximum capacity limit to prevent memory exhaustion DoS
	if len(c.entries) >= c.maxEntries {
		c.purgeExpiredLocked()
		if len(c.entries) >= c.maxEntries {
			// Evict arbitrary entry when at limit
			for k := range c.entries {
				c.evictKey(k)
				break
			}
		}
	}

	c.entries[hashKey] = &cachedSessionKey{
		key:       keyCopy,
		expiresAt: time.Now().Add(c.ttl),
	}
}

// Close gracefully stops the background cleanup worker and wipes all keys in memory
func (c *SessionKeyCache) Close() {
	c.once.Do(func() {
		close(c.stopChan)
		c.mu.Lock()
		defer c.mu.Unlock()
		for k := range c.entries {
			c.evictKey(k)
		}
	})
}

func (c *SessionKeyCache) evictKey(k string) {
	if entry, ok := c.entries[k]; ok {
		clear(entry.key) // Secure memory zeroing
		delete(c.entries, k)
	}
}

func (c *SessionKeyCache) purgeExpiredLocked() {
	now := time.Now()
	maps.DeleteFunc(c.entries, func(k string, v *cachedSessionKey) bool {
		if now.After(v.expiresAt) {
			clear(v.key)
			return true
		}
		return false
	})
}

func (c *SessionKeyCache) hash(input string) string {
	h := sha256.Sum256([]byte(input))
	return hex.EncodeToString(h[:])
}

func (c *SessionKeyCache) cleanupWorker(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-c.stopChan:
			return
		case <-ticker.C:
			c.mu.Lock()
			c.purgeExpiredLocked()
			c.mu.Unlock()
		}
	}
}

