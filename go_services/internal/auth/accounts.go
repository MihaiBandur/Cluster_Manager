package auth

import (
	"context"
	"errors"
)

type Account struct {
	UID      string
	Username string
	Role     Role
	IsActive bool
}

var ErrAccountNotFound = errors.New("Contul nu a fost identtificate de catre serviciul de autentificare")

type AccountDirectory interface {
	FindAccount(ctx context.Context, token, uid string) (Account, error)
}
