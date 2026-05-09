package service

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// redisTokenStore wraps a *redis.Client to implement the TokenStore interface.
// It stores refresh tokens as "refresh:token:{hex}" keys with refreshTokenTTL.
type redisTokenStore struct {
	client *redis.Client
}

// NewRedisTokenStore creates a TokenStore backed by a Redis client.
// Used in production wiring (cmd/server/main.go). Tests inject a mockTokenStore.
func NewRedisTokenStore(client *redis.Client) TokenStore {
	return &redisTokenStore{client: client}
}

func (r *redisTokenStore) StoreRefreshToken(ctx context.Context, tokenHex, userID string) error {
	key := refreshTokenKeyPfx + tokenHex // "refresh:token:" + hex
	return r.client.Set(ctx, key, userID, 7*24*time.Hour).Err()
}

func (r *redisTokenStore) GetRefreshToken(ctx context.Context, tokenHex string) (string, error) {
	key := refreshTokenKeyPfx + tokenHex // "refresh:token:" + hex
	return r.client.Get(ctx, key).Result()
}

func (r *redisTokenStore) DeleteRefreshToken(ctx context.Context, tokenHex string) error {
	key := refreshTokenKeyPfx + tokenHex // "refresh:token:" + hex
	return r.client.Del(ctx, key).Err()
}
