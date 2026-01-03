package cache_repository

import (
	"auth/internal/entity"
	"context"
)

func (c *AuthServiceCacheRepository) Login(ctx context.Context, sessionUUID, userUUID string) error {
	err := c.redis.SetWithTTL(ctx, sessionUUID, userUUID, 86400)
	if err != nil {
		return entity.ErrRedisError
	}
	return nil
}
