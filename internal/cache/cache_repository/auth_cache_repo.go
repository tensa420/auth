package cache_repository

import "auth/platform/cache"

type AuthServiceCacheRepository struct {
	redis cache.RedisClient
}

func NewAuthServiceCacheRepository(redis cache.RedisClient) *AuthServiceCacheRepository {
	return &AuthServiceCacheRepository{redis: redis}
}
