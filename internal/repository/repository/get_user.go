package repository

import (
	"auth/internal/entity"
	"context"
	"errors"
)

func (r *AuthServiceRepository) GetUser(ctx context.Context, uuid string) (entity.User, error) {
	rows, err := r.pool.Query(ctx, "SELECT (login,email,notification_methods) FROM users WHERE (user_uuid) = $1", uuid)
	if err != nil {
		return entity.User{}, entity.ErrDataBaseError
	}
	defer rows.Close()

	user := entity.User{}

	err = rows.Scan(
		&user.Login,
		&user.Email,
		&user.NotificationMethods)
	if err != nil {
		return entity.User{}, errors.New("failed to scan values")
	}

	user.UserUUID = uuid

	return user, nil
}
