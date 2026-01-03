package usecase

import (
	"auth/internal/entity"
	"context"

	"github.com/google/uuid"
)

func (u *AuthServiceUsecase) Register(ctx context.Context, regReq *entity.RegisterInfo) (string, error) {
	userUUID := uuid.New().String()

	err := u.repo.Register(ctx, userUUID, regReq)
	if err != nil {
		return "", err
	}
	return userUUID, nil
}
