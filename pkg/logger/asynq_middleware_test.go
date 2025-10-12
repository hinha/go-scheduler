package logger

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

func TestAsynqMiddleware(t *testing.T) {
	tests := []struct {
		name           string
		taskType       string
		payload        interface{}
		handlerError   error
		expectedStatus string
	}{
		{
			name:           "Successful task processing",
			taskType:       "test:success",
			payload:        map[string]string{"key": "value"},
			handlerError:   nil,
			expectedStatus: "succeeded",
		},
		{
			name:           "Failed task processing",
			taskType:       "test:fail",
			payload:        map[string]string{"key": "value"},
			handlerError:   errors.New("task processing failed"),
			expectedStatus: "failed",
		},
		{
			name:           "Empty payload",
			taskType:       "test:empty",
			payload:        nil,
			handlerError:   nil,
			expectedStatus: "succeeded",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a logger
			logger, err := zap.NewDevelopment()
			if err != nil {
				t.Fatalf("Failed to create logger: %v", err)
			}

			// Create task payload
			var payloadBytes []byte
			if tt.payload != nil {
				payloadBytes, _ = json.Marshal(tt.payload)
			}

			// Create test task
			task := asynq.NewTask(tt.taskType, payloadBytes)

			// Create test handler
			handlerCalled := false
			testHandler := asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
				handlerCalled = true
				return tt.handlerError
			})

			// Apply middleware
			middleware := AsynqMiddleware(logger)
			wrappedHandler := middleware(testHandler)

			// Execute task
			err = wrappedHandler.ProcessTask(context.Background(), task)

			// Verify handler was called
			if !handlerCalled {
				t.Error("Handler was not called")
			}

			// Verify error matches
			if tt.handlerError != nil {
				if err == nil {
					t.Error("Expected error but got nil")
				} else if err.Error() != tt.handlerError.Error() {
					t.Errorf("Expected error '%v', got '%v'", tt.handlerError, err)
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestAsynqMiddlewareLogsTaskInfo(t *testing.T) {
	// Create a logger
	logger, err := zap.NewDevelopment()
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	// Create task with structured payload
	payload := map[string]interface{}{
		"schedule_id":  123,
		"execution_id": 456,
		"url":          "https://example.com",
	}
	payloadBytes, _ := json.Marshal(payload)
	task := asynq.NewTask("http:execute", payloadBytes)

	// Create test handler
	testHandler := asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
		return nil
	})

	// Apply middleware
	middleware := AsynqMiddleware(logger)
	wrappedHandler := middleware(testHandler)

	// Execute task
	err = wrappedHandler.ProcessTask(context.Background(), task)

	// Verify no error
	if err != nil {
		t.Errorf("Expected no error but got: %v", err)
	}
}

func TestAsynqMiddlewareWithPanic(t *testing.T) {
	// Create a logger
	logger, err := zap.NewDevelopment()
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	// Create test task
	task := asynq.NewTask("test:panic", nil)

	// Create handler that panics
	testHandler := asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
		panic("unexpected panic")
	})

	// Apply middleware
	middleware := AsynqMiddleware(logger)
	wrappedHandler := middleware(testHandler)

	// Test that panic is not caught by middleware (it should propagate)
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic but got none")
		}
	}()

	// Execute task - this should panic
	_ = wrappedHandler.ProcessTask(context.Background(), task)
}
