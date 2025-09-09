package service

import (
	"context"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
	"github.com/pushinmain/observe-e-comm/services/item/internal/domain/models"
)

// ItemServicer is the interface that wraps the basic item methods.
type ItemServicer interface {
	// Basic CRUD operations
	GetItemByID(ctx context.Context, id uuid.UUID) (*models.Item, error)
	GetItems(ctx context.Context, limit, offset int) ([]*models.Item, error)
	UpdateItem(ctx context.Context, id, name, description string, price float64, accountId int) ([]*models.Item, error)
	DeleteItem(ctx context.Context, itemID uuid.UUID, accountID int64) error
	// Search operations
	SearchItems(ctx context.Context, query string, limit, offset int) ([]*models.Item, error)
	// Kafka operations
	GetProducer() sarama.AsyncProducer
}
