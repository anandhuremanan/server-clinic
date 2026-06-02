// pkg/logger/logger.go
package logger

import "go.uber.org/zap"

func New() *zap.Logger {
	logger, _ := zap.NewProduction()
	return logger
}
