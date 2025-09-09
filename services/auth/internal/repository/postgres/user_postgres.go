package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/pushinmain/observe-e-comm/services/auth/internal/domain/models"
	"go.uber.org/zap"
)

type UserRepositoryDB struct {
	db     *sqlx.DB
	logger *zap.Logger
}

func NewUserRepositoryDB(db *sqlx.DB, logger *zap.Logger) *UserRepositoryDB {
	return &UserRepositoryDB{db: db, logger: logger}
}

func (r *UserRepositoryDB) CreateUser(ctx context.Context, user models.User) (int64, error) {

	lowerFirstName := strings.TrimSpace(strings.ToLower(user.Firstname))
	lowerLastName := strings.TrimSpace(strings.ToLower(user.Lastname))
	createdAt := time.Now()

	err := r.db.QueryRowContext(ctx,
		`INSERT INTO users (first_name, last_name, email, password_hash, created_at) 
		 VALUES ($1, $2, $3, $4, $5) 
		 RETURNING id`,
		lowerFirstName, lowerLastName, user.Email, user.PassHash, createdAt,
	).Scan(&user.ID)

	if err != nil {
		return user.ID, err
	}
	return user.ID, nil
}

func (r *UserRepositoryDB) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	var u models.User
	err := r.db.QueryRow(`SELECT id, first_name, last_name, email, created_at, FROM users WHERE id=$1`, id).
		Scan(&u.ID, &u.Firstname, &u.Lastname, u.Email, u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepositoryDB) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User

	err := r.db.QueryRowContext(ctx,
		`SELECT id, first_name, last_name, email, password_hash, created_at FROM users WHERE email=$1`,
		email,
	).Scan(&u.ID, &u.Firstname, &u.Lastname, &u.Email, &u.PassHash, &u.CreatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		r.logger.Error("failed to get user by email", zap.Error(err))
		return nil, err
	}

	r.logger.Debug("User found",
		zap.Int64("id", u.ID),
		zap.String("db_email", u.Email))
	return &u, nil
}

func (r *UserRepositoryDB) ListUsers(ctx context.Context, limit, offset int) ([]models.User, error) {

	rows, err := r.db.Query(`SELECT id, first_name, last_name, email
	                         FROM users 
	                         ORDER BY created_at DESC 
	                         LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Firstname, &u.Lastname, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
