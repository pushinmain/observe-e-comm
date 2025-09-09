package handler

import (
	"context"
	"fmt"

	"github.com/pushinmain/observe-e-comm/services/auth/internal/handler/dto"
	service "github.com/pushinmain/observe-e-comm/services/auth/internal/service/interfaces"
	"go.uber.org/zap"
)

type AuthHandler struct {
	authSvc service.AuthServicer
	logger  *zap.Logger
}

func NewAuthHandler(authsvc service.AuthServicer, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		authSvc: authsvc,
		logger:  logger,
	}
}

func (h *AuthHandler) Register(ctx context.Context, req *dto.RegisterRequest) (*dto.RegisterResponse, error) {
	if err := validateRegister(req); err != nil {
		return nil, err
	}

	userID, err := h.authSvc.Register(ctx, req.Firstname, req.Lastname, req.Email, req.Password)
	if err != nil {
		// TODO: add proper error handling.
		return nil, fmt.Errorf("")
	}

	return &dto.RegisterResponse{
		UserID: userID,
	}, nil
}

func (h *AuthHandler) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {

	if err := validateLogin(req); err != nil {
		return nil, err
	}
	token, err := h.authSvc.Login(ctx, req.Email, req.Password)
	if err != nil {
		// TODO: add proper error handling.
		return nil, fmt.Errorf("")
	}

	return &dto.LoginResponse{
		Token: token,
	}, nil
}

func (h *AuthHandler) ValidateUser(ctx context.Context, req *dto.ValidateUserRequest) (*dto.ValidateUserResponse, error) {
	if req.Token == "" {
		return nil, fmt.Errorf("")
	}

	userID, email, err := h.authSvc.ValidateUser(ctx, req.Token)
	if err != nil {
		return nil, fmt.Errorf("")
	}

	return &dto.ValidateUserResponse{
		UserID: userID,
		Email:  email,
		Valid:  true,
	}, nil
}

// Simple login validation rules.
func validateLogin(req *dto.LoginRequest) error {
	if req.Email == "" {
		return fmt.Errorf("")
	}

	if req.Password == "" {
		return fmt.Errorf("")
	}

	return nil
}

// Simple register validation rules.
func validateRegister(req *dto.RegisterRequest) error {
	if req.Email == "" {
		return fmt.Errorf("")
	}

	if req.Password == "" {
		return fmt.Errorf("")
	}

	return nil
}
