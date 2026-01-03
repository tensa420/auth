package server

import (
	"auth/pkg/auth"
	"context"
)

func (s *Server) WhoAmI(ctx context.Context, req *auth.WhoAmIRequest) (*auth.WhoAmIResponse, error) {
	response, err := s.usecase.WhoAmI(ctx, req.SessionUuid)
	if err != nil {
		return &auth.WhoAmIResponse{}, err
	}
	return &auth.WhoAmIResponse{
		Login:    response.Login,
		Email:    response.Email,
		UserUuid: response.UserUUID,
	}, nil
}
