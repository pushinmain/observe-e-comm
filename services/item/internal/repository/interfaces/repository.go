package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/pushinmain/observe-e-comm/services/item/internal/domain/models"
)

type ItemRepository interface {
	// Basic CRUD operations
	GetItemByID(ctx context.Context, id uuid.UUID) (*models.Item, error)
	GetItems(ctx context.Context, limit, offset int) ([]*models.Item, error)
	UpdateItem(ctx context.Context, id, name, description string, price float64, accountId int) ([]*models.Item, error)
	DeleteItem(ctx context.Context, itemID uuid.UUID, accountID int64) error
	// Search operations
	SearchItems(ctx context.Context, query string, limit, offset int) ([]*models.Item, error)
}
