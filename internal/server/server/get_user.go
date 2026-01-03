package server

import (
	"auth/internal/usecase/converter"
	"auth/pkg/auth"
	"context"
)

func (s *Server) GetUser(ctx context.Context, req *auth.GetUserRequest) (*auth.GetUserResponse, error) {
	user, err := s.usecase.GetUser(ctx, req.UserUuid)
	if err != nil {
		return &auth.GetUserResponse{}, err
	}
	return converter.EntityUserTOPB(user), nil
}
