package cache

import (
	"context"
	"crypto/tls"
	"errors"
	"strings"
	"time"

	"github.com/pescarcena/apollo-router-field-encryption/coprocessor/internal/core/ports"
	"github.com/redis/go-redis/v9"
)

type redisCacheStore struct {
	client *redis.Client
}

// NewRedisCacheStore creates a Redis CacheStore with high-throughput connection pool configuration
func NewRedisCacheStore(addr, password string, db int, useTLS bool, skipVerify bool) ports.CacheStore {
	opts := &redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		PoolSize:     200,
		MinIdleConns: 20,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  500 * time.Millisecond,
		WriteTimeout: 500 * time.Millisecond,
		PoolTimeout:  3 * time.Second,
	}

	if useTLS || strings.Contains(addr, ":6380") || strings.HasPrefix(addr, "rediss://") {
		hostOnly, _, _ := strings.Cut(strings.TrimPrefix(addr, "rediss://"), ":")
		opts.TLSConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			ServerName:         hostOnly,
			InsecureSkipVerify: skipVerify,
		}
	}

	rdb := redis.NewClient(opts)
	return &redisCacheStore{
		client: rdb,
	}
}

func (s *redisCacheStore) Get(ctx context.Context, key string) ([]byte, error) {
	val, err := s.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil // cache miss
	}
	return val, err
}

func (s *redisCacheStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return s.client.Set(ctx, key, value, ttl).Err()
}

func (s *redisCacheStore) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, key).Err()
}

func (s *redisCacheStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

func (s *redisCacheStore) Close() error {
	return s.client.Close()
}
