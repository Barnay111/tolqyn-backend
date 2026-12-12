// Package cache is an optional Redis-backed JSON cache for slow-changing reference data.
// Without Redis (or when it fails) every call simply misses, so the API keeps working.
package cache

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	rdb *redis.Client // nil: disabled
}

const prefix = "tolqyn:"

// Connect returns a cache; when addr is empty or Redis does not answer, caching is disabled.
func Connect(ctx context.Context, addr, password string) *Cache {
	if addr == "" {
		slog.Info("redis not configured, caching disabled")
		return &Cache{}
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr, Password: password, DialTimeout: 2 * time.Second, ReadTimeout: 2 * time.Second})
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := rdb.Ping(pingCtx).Err(); err != nil {
		slog.Warn("redis unavailable, caching disabled", "addr", addr, "error", err)
		_ = rdb.Close()
		return &Cache{}
	}
	return &Cache{rdb: rdb}
}

// Disabled returns a cache that never stores anything (tests).
func Disabled() *Cache { return &Cache{} }

func (c *Cache) Close() {
	if c.rdb != nil {
		_ = c.rdb.Close()
	}
}

// Remember returns the cached value of key or loads, stores and returns it.
func Remember[T any](ctx context.Context, c *Cache, key string, ttl time.Duration, load func(context.Context) (T, error)) (T, error) {
	if c.rdb != nil {
		if raw, err := c.rdb.Get(ctx, prefix+key).Bytes(); err == nil {
			var v T
			if json.Unmarshal(raw, &v) == nil {
				return v, nil
			}
		} else if err != redis.Nil {
			slog.Warn("cache read failed", "key", key, "error", err)
		}
	}
	v, err := load(ctx)
	if err != nil || c.rdb == nil {
		return v, err
	}
	if raw, err := json.Marshal(v); err == nil {
		if err := c.rdb.Set(ctx, prefix+key, raw, ttl).Err(); err != nil {
			slog.Warn("cache write failed", "key", key, "error", err)
		}
	}
	return v, nil
}
