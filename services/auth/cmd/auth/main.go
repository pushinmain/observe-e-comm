package main

import (
	"github.com/pushinmain/observe-e-comm/pkg/logger"
	db "github.com/pushinmain/observe-e-comm/services/auth/db/conn"
	"github.com/pushinmain/observe-e-comm/services/auth/internal/config"
	handler "github.com/pushinmain/observe-e-comm/services/auth/internal/handler/http"
	"github.com/pushinmain/observe-e-comm/services/auth/internal/handler/routes"
	"github.com/pushinmain/observe-e-comm/services/auth/internal/repository/cache"
	repository "github.com/pushinmain/observe-e-comm/services/auth/internal/repository/postgres"
	"github.com/pushinmain/observe-e-comm/services/auth/internal/server"
	"github.com/pushinmain/observe-e-comm/services/auth/internal/service"
	"go.uber.org/zap"
)

func main() {
	cfg := config.SetupConfig()
	logger := logger.SetupLogger()

	db, err := db.ConnectToDB(cfg.DBConfig.URL, logger)
	if err != nil {
		logger.Fatal("failed to connect to db")
	}

	repo := repository.NewUserRepositoryDB(db, logger)

	cache := cache.NewTokensCache(cache.NewRedisClient(), cfg.TokenTTL, logger)

	svc := service.NewAuthService(
		logger,
		repo,
		cache,
		cfg.TokenTTL,
	)

	handler := handler.NewAuthHandler(svc, logger)

	r := routes.SetupRoutes(handler, logger)

	logger.Info("initializing the auth server")
	srv := server.NewServer(r, cfg.HTTPConfig.Port, logger)

	logger.Info("starting the auth server on port", zap.String("port", cfg.HTTPConfig.Port))

	if err := srv.Run(); err != nil {
		logger.Fatal("")
	}
}
