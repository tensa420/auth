package usecase

import (
	"auth/internal/entity"
	"context"

	"github.com/google/uuid"
)

func (u *AuthServiceUsecase) Login(ctx context.Context, logReq entity.LoginInfo) (string, error) {
	password, userUUID, err := u.repo.Login(ctx, logReq.Login)
	if err != nil {
		return "", err
	}
	sessionUUID := uuid.New().String()
	if logReq.Password == password {
		err = u.redis.Login(ctx, sessionUUID, userUUID)
		if err != nil {
			return "", entity.ErrRedisError
		}
	}
	return sessionUUID, nil
}
