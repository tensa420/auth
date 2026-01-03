package server

import (
	"auth/pkg/auth"
	"context"
)

type Server interface {
	WhoAmI(ctx context.Context, req *auth.WhoAmIRequest) (*auth.WhoAmIResponse, error)
	Register(ctx context.Context, req *auth.RegisterRequest) (*auth.RegisterResponse, error)
	Login(ctx context.Context, req *auth.LoginRequest) (*auth.LoginResponse, error)
	GetUser(ctx context.Context, req *auth.GetUserRequest) (*auth.GetUserResponse, error)
}
