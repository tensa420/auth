package usecase

import (
	"auth/internal/entity"
	"context"
)

func (u *AuthServiceUsecase) GetUser(ctx context.Context, userUUID string) (entity.User, error) {
	user, err := u.repo.GetUser(ctx, userUUID)
	if err != nil {
		return entity.User{}, entity.ErrNotFound
	}
	return user, nil
}
