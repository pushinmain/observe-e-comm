package service

import (
	"context"
	"fmt"

	"github.com/IBM/sarama"
	"github.com/google/uuid"
	"github.com/pushinmain/observe-e-comm/services/item/internal/domain/models"
	repo "github.com/pushinmain/observe-e-comm/services/item/internal/repository/interfaces"

	"go.uber.org/zap"
)

type ItemService struct {
	logger   *zap.Logger
	repo     repo.ItemRepository
	producer sarama.AsyncProducer
}

func NewItemService(logger *zap.Logger, repo repo.ItemRepository, producer sarama.AsyncProducer) *ItemService {
	return &ItemService{
		logger:   logger,
		repo:     repo,
		producer: producer,
	}
}

func (s *ItemService) GetItemByID(ctx context.Context, id uuid.UUID) (*models.Item, error) {
	if id.String() == "" {
		s.logger.Error("empty id")
		return nil, fmt.Errorf("empty id")
	}

	item, err := s.repo.GetItemByID(ctx, id)
	if err != nil {
		s.logger.Warn("item not found")
		return nil, err
	}

	return item, nil
}

func (s *ItemService) GetItems(ctx context.Context, limit, offset int) ([]*models.Item, error) {
	items, err := s.repo.GetItems(ctx, limit, offset)
	if err != nil {
		s.logger.Error("failed to list items", zap.Error(err))
		return nil, err
	}

	if len(items) == 0 {
		s.logger.Warn("items db is probably empty")
		return items, fmt.Errorf("empty items db")
	}

	return items, nil
}

func (s *ItemService) UpdateItem(ctx context.Context, id, name, description string, price float64, accountId int) ([]*models.Item, error) {
	return s.repo.UpdateItem(ctx, id, name, description, price, accountId)
}

func (s *ItemService) DeleteItem(ctx context.Context, itemID uuid.UUID, accountID int64) error {
	return s.repo.DeleteItem(ctx, itemID, accountID)
}

// Search operations
func (s *ItemService) SearchItems(ctx context.Context, query string, limit, offset int) ([]*models.Item, error) {
	return s.repo.SearchItems(ctx, query, limit, offset)
}

// Kafka operations
func (s *ItemService) GetProducer() sarama.AsyncProducer {
	return s.producer
}
