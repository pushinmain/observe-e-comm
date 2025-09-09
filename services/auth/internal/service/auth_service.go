package service

import (
	"context"
	"fmt"
	"time"

	"github.com/pushinmain/observe-e-comm/services/auth/internal/domain/models"
	"github.com/pushinmain/observe-e-comm/services/auth/internal/lib/jwt"
	"github.com/pushinmain/observe-e-comm/services/auth/internal/repository/cache"
	repo "github.com/pushinmain/observe-e-comm/services/auth/internal/repository/interfaces"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// TokenInfo represents stored token information
type TokenInfo struct {
	UserID    int64
	Email     string
	ExpiresAt time.Time
}

// AuthService struct implements AuthServicer.
type AuthService struct {
	logger   *zap.Logger
	repo     repo.UserRepository
	cache    *cache.TokensCache
	tokenTTL time.Duration
}

func NewAuthService(
	logger *zap.Logger,
	repo repo.UserRepository,
	cache *cache.TokensCache,
	tokenTTL time.Duration,
) *AuthService {
	return &AuthService{
		logger:   logger,
		repo:     repo,
		tokenTTL: tokenTTL,
		cache:    cache,
	}
}

// Login checks if user with given credentials exists in the system and returns access token.
//
// If user exists, but password is incorrect, returns error.
// If user doesn't exist, returns error.
func (as *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	as.logger.Info("attempting to login user")

	user, err := as.repo.GetUserByEmail(ctx, email)
	if err != nil {
		// TODO: wrap error with errors.Is()
		as.logger.Error("user not found", zap.Error(err))
		return "", fmt.Errorf("USER_NOT_FOUND")
	}

	if err := bcrypt.CompareHashAndPassword(user.PassHash, []byte(password)); err != nil {
		as.logger.Error("invalid credentials", zap.Error(err))
		return "", fmt.Errorf("INVALID_CREDENTIALS")
	}

	as.logger.Info("user logged in successfully")

	token, err := jwt.NewToken(*user, as.tokenTTL)
	if err != nil {
		as.logger.Error("failed to generate token", zap.Error(err))
		return "", fmt.Errorf("TOKEN_GENERATION_FAILED")
	}

	// Store token in redis
	as.cache.SetToken(ctx, token, user.ID, user.Email)

	return token, nil
}

// Register registers a new user and returns the user ID
func (as *AuthService) Register(ctx context.Context, firstname, lastname, email, password string) (int64, error) {
	as.logger.Info("registering new user")

	passHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		as.logger.Error("failed to generate hash", zap.Error(err))
		return 0, err
	}

	timestamp := time.Now()

	user := models.User{
		Firstname: firstname,
		Lastname:  lastname,
		Email:     email,
		PassHash:  passHash,
		CreatedAt: timestamp,
	}

	id, err := as.repo.CreateUser(ctx, user)
	if err != nil {
		as.logger.Error("failed to save user", zap.Error(err))
		return 0, err
	}

	as.logger.Info("user registered successfully", zap.Int64("user_id", id))
	return id, nil
}

// ValidateUser validates a JWT token and returns user information
func (as *AuthService) ValidateUser(ctx context.Context, token string) (int64, string, error) {
	as.logger.Info("validating user token")

	// Check if token exists in memory store
	tokenInfo, err := as.cache.GetToken(ctx, token)
	if err != nil {
		as.logger.Error("token not found in cache")
		return 0, "", fmt.Errorf("INVALID_TOKEN")
	}

	// Check if token is expired
	if time.Now().After(tokenInfo.ExpiresAt) {
		as.logger.Error("token expired")
		// Remove expired token
		as.cache.RemoveToken(ctx, token)
		return 0, "", fmt.Errorf("TOKEN_EXPIRED")
	}

	as.logger.Info("token validated successfully", zap.Int64("user_id", tokenInfo.UserID))
	return tokenInfo.UserID, tokenInfo.Email, nil
}
