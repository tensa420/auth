package usecase

import (
	"auth/internal/entity"
	"context"
)

func (u *AuthServiceUsecase) WhoAmI(ctx context.Context, sessionUUID string) (entity.User, error) {
	userUUID, err := u.redis.WhoAmI(ctx, sessionUUID)
	if err != nil {
		return entity.User{}, entity.ErrNotFound
	}
	userInfo, err := u.repo.GetUser(ctx, userUUID)
	if err != nil {
		return entity.User{}, entity.ErrNotFound
	}
	return entity.User{
		Login:    userInfo.Login,
		Email:    userInfo.Email,
		UserUUID: userUUID,
	}, nil
}
