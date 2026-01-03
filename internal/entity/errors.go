package entity

import "errors"

var (
	ErrDataBaseError = errors.New("DataBase Error")
	ErrRedisError    = errors.New("Redis Error")
	ErrNotFound      = errors.New("Not Found")
)
