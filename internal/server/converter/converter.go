package converter

import (
	"auth/internal/entity"
	"auth/pkg/auth"
)

func PbLoginReqToEntity(req *auth.LoginRequest) entity.LoginInfo {
	return entity.LoginInfo{
		Login:    req.Login,
		Password: req.Password,
	}
}
func PbRegInfoToEntity(req *auth.RegisterRequest) *entity.RegisterInfo {
	notifMethods := make([]*entity.NotificationMethod, 0)
	for _, value := range req.NotificationMethod {
		notifMethods = append(notifMethods, PbNotificationMethodToEntity(value))
	}
	return &entity.RegisterInfo{
		Login:               req.Login,
		Password:            req.Password,
		NotificationsMethod: notifMethods,
		Email:               req.Email,
	}
}
func PbNotificationMethodToEntity(pb *auth.NotificationMethod) *entity.NotificationMethod {
	return &entity.NotificationMethod{
		Target:       pb.Target,
		ProviderName: pb.ProviderName,
	}
}
