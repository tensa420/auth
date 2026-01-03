package repository

import (
	"auth/internal/entity"
	"context"
)

func (r *AuthServiceRepository) Register(ctx context.Context, userUUID string, regInfo *entity.RegisterInfo) error {
	_, err := r.pool.Exec(ctx, "INSERT INTO users (login,email,password,notification_method) VALUES ($1,$2,$3,$4)", regInfo.Login, regInfo.Email, userUUID, regInfo.Password, regInfo.NotificationsMethod)
	if err != nil {
		return entity.ErrDataBaseError
	}
	return nil
}
