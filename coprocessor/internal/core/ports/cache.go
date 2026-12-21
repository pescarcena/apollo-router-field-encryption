package ports

import (
	"context"
	"time"
)

// CacheStore abstracts access to encrypted key-value cache (Redis)
type CacheStore interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Ping(ctx context.Context) error
	Close() error
}
