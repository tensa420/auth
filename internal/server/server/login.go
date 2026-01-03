package server

import (
	converter2 "auth/internal/server/converter"
	"auth/pkg/auth"
	"context"
)

func (s *Server) Login(ctx context.Context, req *auth.LoginRequest) (*auth.LoginResponse, error) {
	sessionUUID, err := s.usecase.Login(ctx, converter2.PbLoginReqToEntity(req))
	if err != nil {
		return &auth.LoginResponse{}, err
	}
	return &auth.LoginResponse{
		SessionUuid: sessionUUID,
	}, nil
}
