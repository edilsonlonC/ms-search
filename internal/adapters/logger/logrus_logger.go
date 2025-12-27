package logger

import (
	domain_logger "ms-search-products/internal/core/domain/logger"

	"github.com/sirupsen/logrus"
)

type LogrusLogger struct {
	Logger *logrus.Logger
}

func (l *LogrusLogger) Info(args ...any) {
	l.Logger.Info(args...)
}

func (l *LogrusLogger) Error(args ...any) {
	l.Logger.Error(args...)
}

func NewLogger() domain_logger.Logger {
	return &LogrusLogger{
		Logger: logrus.New(),
	}
}
