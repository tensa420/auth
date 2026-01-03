package server

import (
	"auth/internal/usecase"
	"auth/pkg/auth"
)

type Server struct {
	auth.UnimplementedAuthServiceServer
	usecase usecase.AuthServiceUsecase
}

func NewServer(usecase usecase.AuthServiceUsecase) *Server {
	return &Server{
		usecase: usecase,
	}
}

var _ auth.AuthServiceServer = (*Server)(nil)
