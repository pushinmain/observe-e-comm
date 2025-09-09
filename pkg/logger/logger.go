package logger

import "go.uber.org/zap"

func SetupLogger() *zap.Logger {

	logger, err := zap.NewProduction()
	if err != nil {
		panic("failed to initialize logger")
	}
	defer logger.Sync()

	return logger
}
