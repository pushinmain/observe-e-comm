package db

import (
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

func ConnectToDB(url string, logger *zap.Logger) (*sqlx.DB, error) {

	db, err := sqlx.Open("postgres", url)
	if err != nil {
		logger.Fatal("failed to open users database", zap.Error(err))
		return nil, err
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		logger.Fatal("failed to ping users database", zap.Error(err))
		return nil, err
	}

	logger.Info("successfully connected to users database")

	return db, nil
}
