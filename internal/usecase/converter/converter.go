package converter

import (
	"auth/internal/entity"
	"auth/pkg/auth"
)

func PbRegisterReqToEntity(pb *auth.RegisterRequest) *entity.RegisterInfo {
	notifMethods := make([]*entity.NotificationMethod, 0)
	for _, val := range pb.NotificationMethod {
		notifMethods = append(notifMethods, PbNotificationMethodToEntity(val))
	}
	return &entity.RegisterInfo{
		Login:               pb.Login,
		Email:               pb.Email,
		Password:            pb.Password,
		NotificationsMethod: notifMethods,
	}
}

func EntityUserTOPB(e entity.User) *auth.GetUserResponse {
	notifMethods := make([]*auth.NotificationMethod, 0)
	for _, val := range e.NotificationMethods {
		notifMethods = append(notifMethods, EntityNotificationMethodToPB(val))
	}
	return &auth.GetUserResponse{
		Login:              e.Login,
		Email:              e.Email,
		UserUuid:           e.UserUUID,
		NotificationMethod: notifMethods,
	}
}

func PbNotificationMethodToEntity(pb *auth.NotificationMethod) *entity.NotificationMethod {
	return &entity.NotificationMethod{
		Target:       pb.Target,
		ProviderName: pb.ProviderName,
	}
}
func EntityNotificationMethodToPB(method entity.NotificationMethod) *auth.NotificationMethod {
	return &auth.NotificationMethod{
		Target:       method.Target,
		ProviderName: method.ProviderName,
	}
}
