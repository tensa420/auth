package server

import (
	"auth/internal/server/converter"
	"auth/pkg/auth"
	"context"
)

func (s *Server) Register(ctx context.Context, req *auth.RegisterRequest) (*auth.RegisterResponse, error) {
	userUUID, err := s.usecase.Register(ctx, converter.PbRegInfoToEntity(req))
	if err != nil {
		return &auth.RegisterResponse{}, err
	}
	return &auth.RegisterResponse{UserUuid: userUUID}, nil
}
