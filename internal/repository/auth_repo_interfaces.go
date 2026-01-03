package repository

import (
	"auth/internal/entity"
	"context"
)

type AuthServiceRepository interface {
	Register(ctx context.Context, userUUID string, regInfo *entity.RegisterInfo) error
	GetUser(ctx context.Context, uuid string) (entity.User, error)
	Login(ctx context.Context, incomeLogin string) (string, string, error)
}
