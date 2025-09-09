package repository

import (
	"context"

	"github.com/pushinmain/observe-e-comm/services/auth/internal/domain/models"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user models.User) (int64, error)
	GetUserByID(ctx context.Context, id int) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	ListUsers(ctx context.Context, limit, offset int) ([]models.User, error)
}
