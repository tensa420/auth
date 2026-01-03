package usecase

import (
	"auth/internal/cache"
	"auth/internal/repository"
	"auth/pkg/auth"
)

type AuthServiceUsecase struct {
	redis cache.AuthServiceCache
	repo  repository.AuthServiceRepository
	auth.UnimplementedAuthServiceServer
}

func NewAuthServiceUsecase(red cache.AuthServiceCache, repo repository.AuthServiceRepository) *AuthServiceUsecase {
	return &AuthServiceUsecase{redis: red, repo: repo}
}
