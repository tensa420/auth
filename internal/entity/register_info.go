package entity

type RegisterInfo struct {
	Login               string
	Email               string
	Password            string
	NotificationsMethod []*NotificationMethod
}
