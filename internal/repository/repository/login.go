package repository

import (
	"context"
)

func (r *AuthServiceRepository) Login(ctx context.Context, incomeLogin string) (string, string, error) {
	var password string
	var userUUID string
	rows, err := r.pool.Query(ctx, "SELECT password,user_uuid FROM users WHERE (login) = $1", incomeLogin)
	if err != nil {
		return "", "", err
	}
	err = rows.Scan(&password, &userUUID)
	if err != nil {
		return "", "", err
	}
	return password, userUUID, nil
}
