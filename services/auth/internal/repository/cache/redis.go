package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-redis/redis"
	"go.uber.org/zap"
)

// TokensCache represents a struct
type TokensCache struct {
	redis    *redis.Client
	tokenTTL time.Duration
	logger   *zap.Logger
}

// TokenInfo represents stored token information
type TokenInfo struct {
	UserID    int64
	Email     string
	ExpiresAt time.Time
}

func NewRedisClient() *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	return client
}

func NewTokensCache(redis *redis.Client, tokenTTL time.Duration, logger *zap.Logger) *TokensCache {
	return &TokensCache{
		redis:    NewRedisClient(),
		tokenTTL: tokenTTL,
		logger:   logger,
	}
}

func (tc *TokensCache) SetToken(ctx context.Context, token string, userID int64, email string) {
	tc.logger.Info("setting new token in redis")

	tokenInfo := TokenInfo{
		UserID:    userID,
		Email:     email,
		ExpiresAt: time.Now().Add(tc.tokenTTL),
	}

	value, err := json.Marshal(&tokenInfo)
	if err != nil {
		tc.logger.Error("failed to marshal the value for redis")
	}

	tc.redis.Set(token, value, tc.tokenTTL)

	tc.logger.Debug("token stored in memory", zap.Int64("user_id", userID))
}

func (tc *TokensCache) GetToken(ctx context.Context, token string) (*TokenInfo, error) {
	var tokenInfo *TokenInfo

	value, err := tc.redis.Get(token).Bytes()
	if err != nil {
		tc.logger.Warn("internal redis error")
		return nil, err
	}

	if err := json.Unmarshal(value, &tokenInfo); err != nil {
		return nil, err
	}

	return tokenInfo, nil

}
func (tc *TokensCache) RemoveToken(ctx context.Context, token string) {
	tc.logger.Info("removing token from cache")

	tc.redis.Del(token)
	tc.logger.Debug("token removed from memory")

}
