package entity

type User struct {
	Login               string
	Email               string
	UserUUID            string
	NotificationMethods []NotificationMethod
}
