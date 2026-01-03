package cache_repository

import (
	"auth/internal/entity"
	"context"
)

func (c *AuthServiceCacheRepository) WhoAmI(ctx context.Context, sessionUUID string) (string, error) {
	userUUID, err := c.redis.Get(ctx, sessionUUID)
	if err != nil {
		return "", entity.ErrRedisError
	}
	return string(userUUID), nil
}
