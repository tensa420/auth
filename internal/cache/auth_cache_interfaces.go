package cache

import "context"

type AuthServiceCache interface {
	Login(ctx context.Context, sessionUUID, userUUID string) error
	WhoAmI(ctx context.Context, sessionUUID string) (string, error)
}
