package service

import "context"

// AuthServicer holds the business logic.
type AuthServicer interface {
	Login(ctx context.Context, email, password string) (token string, err error)
	Register(ctx context.Context, firstname, lastname, email, password string) (userID int64, err error)
	ValidateUser(ctx context.Context, token string) (userID int64, email string, err error)
}
