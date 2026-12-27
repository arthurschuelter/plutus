package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	symbolsKey        = "plutus:symbols:latest"
	DefaultSymbolsTTL = 12 * time.Hour
	redisPingTimeout  = 2 * time.Second
)

// RedisCache is a Redis-backed symbol cache.
type RedisCache interface {
	SymbolCache
	InvalidateSymbols(ctx context.Context) error
	Close() error
}

// Redis caches the latest symbol quotes.
type Redis struct {
	client *redis.Client
	key    string
	ttl    time.Duration
}

// NewRedis wraps client with a quote cache that expires after ttl.
func NewRedis(client *redis.Client, ttl time.Duration) *Redis {
	if ttl <= 0 {
		ttl = DefaultSymbolsTTL
	}
	return &Redis{client: client, key: symbolsKey, ttl: ttl}
}

// ConnectRedis connects to Redis and verifies the connection.
func ConnectRedis(ctx context.Context, addr, password string, ttl time.Duration) (RedisCache, error) {
	client := redis.NewClient(&redis.Options{Addr: addr, Password: password})
	pingCtx, cancel := context.WithTimeout(ctx, redisPingTimeout)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return NewRedis(client, ttl), nil
}

// Close closes the Redis client.
func (r *Redis) Close() error {
	return r.client.Close()
}

// Symbols loads cached quotes and reports whether the cache contained them.
func (r *Redis) Symbols(ctx context.Context) ([]Symbol, bool, error) {
	data, err := r.client.Get(ctx, r.key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get cached symbols: %w", err)
	}
	var symbols []Symbol
	if err := json.Unmarshal(data, &symbols); err != nil {
		return nil, false, fmt.Errorf("decode cached symbols: %w", err)
	}
	return symbols, true, nil
}

// SetSymbols stores quotes in the cache until they expire.
func (r *Redis) SetSymbols(ctx context.Context, symbols []Symbol) error {
	data, err := json.Marshal(symbols)
	if err != nil {
		return fmt.Errorf("encode symbols: %w", err)
	}
	if err := r.client.Set(ctx, r.key, data, r.ttl).Err(); err != nil {
		return fmt.Errorf("set cached symbols: %w", err)
	}
	return nil
}

// InvalidateSymbols removes cached quotes.
func (r *Redis) InvalidateSymbols(ctx context.Context) error {
	if err := r.client.Del(ctx, r.key).Err(); err != nil {
		return fmt.Errorf("invalidate cached symbols: %w", err)
	}
	return nil
}
