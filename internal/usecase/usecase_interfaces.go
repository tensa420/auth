package usecase

import (
	"auth/internal/entity"
	"context"
)

type AuthServiceUsecase interface {
	GetUser(ctx context.Context, userUUID string) (entity.User, error)
	WhoAmI(ctx context.Context, sessionUUID string) (entity.User, error)
	Register(ctx context.Context, regReq *entity.RegisterInfo) (string, error)
	Login(ctx context.Context, logReq entity.LoginInfo) (string, error)
}
