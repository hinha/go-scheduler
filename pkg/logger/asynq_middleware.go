package logger

import (
	"context"
	"encoding/json"
	"time"

	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

// AsynqMiddleware returns a middleware that logs Asynq task processing using Zap
// Similar to EchoMiddleware but for Asynq task handlers
func AsynqMiddleware(logger *zap.Logger) asynq.MiddlewareFunc {
	return func(next asynq.Handler) asynq.Handler {
		return asynq.HandlerFunc(func(ctx context.Context, t *asynq.Task) error {
			start := time.Now()

			// Get task information
			taskType := t.Type()
			var payload map[string]interface{}
			if len(t.Payload()) > 0 {
				_ = json.Unmarshal(t.Payload(), &payload)
			}
			if payload == nil {
				payload = make(map[string]interface{})
			}

			// Process the task
			err := next.ProcessTask(ctx, t)

			// Calculate duration
			duration := time.Since(start)

			// Determine log level based on error
			logLevel := zap.InfoLevel
			status := "succeeded"
			if err != nil {
				logLevel = zap.ErrorLevel
				status = "failed"
			}

			// Format timestamps
			timestamp := start.Format("2006/01/02 15:04:05.000")
			endTime := time.Now().Format("2006/01/02 15:04:05.000")

			// Prepare log fields
			fields := []zap.Field{
				zap.String("task_type", taskType),
				zap.String("status", status),
				zap.String("duration", duration.String()),
				zap.Any("payload", payload),
				zap.String("time", endTime),
				zap.String("timestamp", timestamp),
			}

			// Add error information if present
			if err != nil {
				fields = append(fields, zap.Error(err))
			}

			// Log based on level
			switch logLevel {
			case zap.ErrorLevel:
				logger.Error("Task processing completed", fields...)
			default:
				logger.Info("Task processing completed", fields...)
			}

			return err
		})
	}
}
