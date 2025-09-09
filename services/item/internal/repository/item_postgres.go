package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/pushinmain/observe-e-comm/services/item/internal/domain/models"

	"go.uber.org/zap"
)

var (
	ErrNotFound = errors.New("item not found")
)

type ItemRepositoryDB struct {
	logger *zap.Logger
	db     *sqlx.DB
}

func NewItemRepositoryDB(logger *zap.Logger, db *sqlx.DB) *ItemRepositoryDB {
	return &ItemRepositoryDB{
		logger: logger,
		db:     db,
	}
}

// GetItemByID retrieves item from Postgres database.
func (r *ItemRepositoryDB) GetItemByID(ctx context.Context, id uuid.UUID) (*models.Item, error) {
	var item models.Item

	query := `
	SELECT * FROM items 
	WHERE id = $1;
	`
	row := r.db.QueryRowxContext(ctx, query, id)

	if err := row.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.AccountID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			r.logger.Warn("item not found", zap.Stringer("id", id))
			return nil, ErrNotFound
		}
		r.logger.Error("failed to scan item", zap.Stringer("id", id), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch item %s: %w", id, err)
	}

	r.logger.Debug("item fetched successfully", zap.Stringer("id", id))
	return &item, nil
}

// GetItems lists items stored in Postgres DB.
//
// Takes limit(int) and offset(int) as parameters for pagination.
// Default values: 0, 0.
func (r *ItemRepositoryDB) GetItems(ctx context.Context, limit, offset int) ([]*models.Item, error) {
	if limit < 0 {
		limit = 0
	}
	if offset < 0 {
		offset = 0
	}

	var items []*models.Item
	query := `
		SELECT id, name, description, price, account_id 
		FROM items 
		LIMIT $1 OFFSET $2;
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		r.logger.Error("failed to query items",
			zap.Int("limit", limit), zap.Int("offset", offset), zap.Error(err))
		return nil, fmt.Errorf("failed to fetch items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item models.Item
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.AccountID); err != nil {
			r.logger.Error("failed to scan item row", zap.Error(err))
			return nil, fmt.Errorf("scan error during fetch: %w", err)
		}
		items = append(items, &item)
	}

	if err := rows.Err(); err != nil {
		r.logger.Error("error during rows iteration", zap.Error(err))
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	if len(items) == 0 {
		r.logger.Debug("no items found for pagination", zap.Int("limit", limit), zap.Int("offset", offset))
	}

	r.logger.Debug("fetched items successfully", zap.Int("count", len(items)),
		zap.Int("limit", limit), zap.Int("offset", offset))

	return items, nil
}

func (r *ItemRepositoryDB) UpdateItem(ctx context.Context, id, name, description string, price float64, accountId int) ([]*models.Item, error)
func (r *ItemRepositoryDB) DeleteItem(ctx context.Context, itemID uuid.UUID, accountID int64) error
func (r *ItemRepositoryDB) SearchItems(ctx context.Context, query string, limit, offset int) ([]*models.Item, error)
