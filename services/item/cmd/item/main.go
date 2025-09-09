package main

import (
	"github.com/IBM/sarama"
	"github.com/pushinmain/observe-e-comm/pkg/logger"

	db "github.com/pushinmain/observe-e-comm/services/item/db/conn"
	"github.com/pushinmain/observe-e-comm/services/item/internal/config"
	handler "github.com/pushinmain/observe-e-comm/services/item/internal/handler/http"
	"github.com/pushinmain/observe-e-comm/services/item/internal/handler/routes"
	"github.com/pushinmain/observe-e-comm/services/item/internal/repository"
	"github.com/pushinmain/observe-e-comm/services/item/internal/server"
	"github.com/pushinmain/observe-e-comm/services/item/internal/service"
)

func main() {
	cfg := config.SetupConfig()
	logger := logger.SetupLogger()

	db, err := db.ConnectToDB(cfg.DBConfig.URL, logger)
	if err != nil {
		logger.Fatal("failed to connect to db")
	}
	defer db.Close()

	repo := repository.NewItemRepositoryDB(logger, db)

	kafkaAddr := []string{}
	p, err := sarama.NewAsyncProducer(kafkaAddr, &sarama.Config{})
	if err != nil {
		logger.Error("failed to create new kafka producer")
	}

	svc := service.NewItemService(logger, repo, p)
	h := handler.NewItemHandler(logger, svc)
	r := routes.SetupRoutes(h, logger)

	srv := server.NewServer(logger, cfg.HTTPConfig.Port, r)

	go srv.Run()
}
