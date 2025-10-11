package logger

import (
	"fmt"
	"os"

	"go.uber.org/zap"
)

// AsynqLogger is an adapter that implements asynq.Logger interface using zap.Logger
type AsynqLogger struct {
	logger *zap.Logger
}

// NewAsynqLogger creates a new AsynqLogger adapter
func NewAsynqLogger(logger *zap.Logger) *AsynqLogger {
	return &AsynqLogger{
		logger: logger,
	}
}

// Debug logs a message at Debug level.
func (l *AsynqLogger) Debug(args ...interface{}) {
	l.logger.Debug(fmt.Sprint(args...))
}

// Info logs a message at Info level.
func (l *AsynqLogger) Info(args ...interface{}) {
	l.logger.Info(fmt.Sprint(args...))
}

// Warn logs a message at Warning level.
func (l *AsynqLogger) Warn(args ...interface{}) {
	l.logger.Warn(fmt.Sprint(args...))
}

// Error logs a message at Error level.
func (l *AsynqLogger) Error(args ...interface{}) {
	l.logger.Error(fmt.Sprint(args...))
}

// Fatal logs a message at Fatal level and process will exit with status set to 1.
func (l *AsynqLogger) Fatal(args ...interface{}) {
	l.logger.Fatal(fmt.Sprint(args...))
	os.Exit(1)
}

// GetZapLogger returns the underlying zap.Logger
func (l *AsynqLogger) GetZapLogger() *zap.Logger {
	return l.logger
}
