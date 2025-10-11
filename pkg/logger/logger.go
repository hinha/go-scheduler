package logger

import (
	"fmt"

	"go.uber.org/zap"
)

// Logger interface defines logging methods with structured logging support
type Logger interface {
	Info(message string, fields ...zap.Field)
	Error(message string, fields ...zap.Field)
	Debug(message string, fields ...zap.Field)
	Warn(message string, fields ...zap.Field)
	Fatal(message string, fields ...zap.Field)
	With(fields ...zap.Field) Logger
	Sync() error
	LogDB() *zap.Logger
	LogQueue() *AsynqLogger
	LogScheduler() *zap.Logger
	LogExecuteTask() *zap.Logger
	LogHTTP() *zap.Logger
}

// ZapLogger implements Logger interface using Zap
type ZapLogger struct {
	logger *zap.Logger
}

// NewLogger creates a new Zap logger instance
func NewLogger(env string, encoding string, level string) (Logger, error) {
	var config zap.Config

	// Configure based on environment
	if env == "production" || env == "release" {
		config = zap.NewProductionConfig()
		// Use JSON encoding for production
		if encoding == "" {
			encoding = "json"
		}
	} else {
		config = zap.NewDevelopmentConfig()
		// Use console encoding for development
		if encoding == "" {
			encoding = "console"
		}
	}

	// Override encoding if specified
	config.Encoding = encoding

	// Set log level
	if level != "" {
		var zapLevel zap.AtomicLevel
		if err := zapLevel.UnmarshalText([]byte(level)); err == nil {
			config.Level = zapLevel
		}
	}

	// Build logger
	zapLogger, err := config.Build(zap.AddCallerSkip(1), zap.AddStacktrace(zap.PanicLevel))
	if err != nil {
		return nil, fmt.Errorf("failed to build logger: %w", err)
	}

	return &ZapLogger{
		logger: zapLogger,
	}, nil
}

func (l *ZapLogger) LogDB() *zap.Logger {
	return l.logger.Named("db")
}

func (l *ZapLogger) LogQueue() *AsynqLogger {
	return NewAsynqLogger(l.logger.Named("queue"))
}

func (l *ZapLogger) LogScheduler() *zap.Logger {
	return l.logger.Named("scheduler")
}

func (l *ZapLogger) LogExecuteTask() *zap.Logger {
	return l.logger.Named("execute_task")
}

func (l *ZapLogger) LogHTTP() *zap.Logger {
	return l.logger.Named("http")
}

// Info logs informational messages with structured fields
func (l *ZapLogger) Info(message string, fields ...zap.Field) {
	l.logger.Info(message, fields...)
}

// Error logs error messages with structured fields
func (l *ZapLogger) Error(message string, fields ...zap.Field) {
	l.logger.Error(message, fields...)
}

// Debug logs debug messages with structured fields
func (l *ZapLogger) Debug(message string, fields ...zap.Field) {
	l.logger.Debug(message, fields...)
}

// Warn logs warning messages with structured fields
func (l *ZapLogger) Warn(message string, fields ...zap.Field) {
	l.logger.Warn(message, fields...)
}

// Fatal logs fatal messages and exits with structured fields
func (l *ZapLogger) Fatal(message string, fields ...zap.Field) {
	l.logger.Fatal(message, fields...)
}

// With creates a child logger with additional fields
func (l *ZapLogger) With(fields ...zap.Field) Logger {
	return &ZapLogger{
		logger: l.logger.With(fields...),
	}
}

// Sync flushes any buffered log entries
func (l *ZapLogger) Sync() error {
	return l.logger.Sync()
}

// FormatError formats an error with context
func FormatError(err error, context string) string {
	return fmt.Sprintf("%s: %v", context, err)
}
