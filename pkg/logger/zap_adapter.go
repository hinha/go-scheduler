package logger

import (
	"fmt"
	"os"

	"go.uber.org/zap"
)

// ZapLogger is an adapter that implements asynq.Logger interface using zap.Logger
type ZapLogger struct {
	logger *zap.Logger
}

// NewZapLogger creates a new ZapLogger adapter
func NewZapLogger(logger *zap.Logger) *ZapLogger {
	return &ZapLogger{
		logger: logger,
	}
}

// Debug logs a message at Debug level.
func (l *ZapLogger) Debug(args ...interface{}) {
	l.logger.Debug(fmt.Sprint(args...))
}

// Info logs a message at Info level.
func (l *ZapLogger) Info(args ...interface{}) {
	l.logger.Info(fmt.Sprint(args...))
}

// Warn logs a message at Warning level.
func (l *ZapLogger) Warn(args ...interface{}) {
	l.logger.Warn(fmt.Sprint(args...))
}

// Error logs a message at Error level.
func (l *ZapLogger) Error(args ...interface{}) {
	l.logger.Error(fmt.Sprint(args...))
}

// Fatal logs a message at Fatal level and process will exit with status set to 1.
func (l *ZapLogger) Fatal(args ...interface{}) {
	l.logger.Fatal(fmt.Sprint(args...))
	os.Exit(1)
}
