package logger

import (
	"testing"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

// TestZapLoggerImplementsAsynqLogger verifies that ZapLogger implements asynq.Logger interface
func TestZapLoggerImplementsAsynqLogger(t *testing.T) {
	logger, err := zap.NewDevelopment()
	if err != nil {
		t.Fatalf("Failed to create zap logger: %v", err)
	}

	zapLogger := NewZapLogger(logger)

	// This will fail at compile time if ZapLogger doesn't implement asynq.Logger
	var _ asynq.Logger = zapLogger
}

// TestZapLoggerMethods tests that all logger methods can be called
func TestZapLoggerMethods(t *testing.T) {
	logger, err := zap.NewDevelopment()
	if err != nil {
		t.Fatalf("Failed to create zap logger: %v", err)
	}

	zapLogger := NewZapLogger(logger)

	// Test that methods can be called without panicking
	zapLogger.Debug("debug message")
	zapLogger.Info("info message")
	zapLogger.Warn("warn message")
	zapLogger.Error("error message")
	// Note: We don't test Fatal() as it would exit the process
}

// TestNewZapLogger tests the constructor
func TestNewZapLogger(t *testing.T) {
	logger, err := zap.NewDevelopment()
	if err != nil {
		t.Fatalf("Failed to create zap logger: %v", err)
	}

	zapLogger := NewZapLogger(logger)
	if zapLogger == nil {
		t.Fatal("NewZapLogger returned nil")
	}

	if zapLogger.logger != logger {
		t.Fatal("ZapLogger.logger field not set correctly")
	}
}
