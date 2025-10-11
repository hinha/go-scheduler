package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/hibiken/asynq"
	"github.com/hinha/go-scheduler/internal/domain"
	"go.uber.org/zap"
)

// HTTPTaskHandler handles HTTP tasks enqueued by Asynq
type HTTPTaskHandler struct {
	httpClient    *http.Client
	executionRepo domain.ExecutionRepository
	logger        *zap.Logger
}

// NewHTTPTaskHandler creates a new HTTPTaskHandler
func NewHTTPTaskHandler(
	executionRepo domain.ExecutionRepository,
	logger *zap.Logger,
) *HTTPTaskHandler {
	return &HTTPTaskHandler{
		httpClient: &http.Client{
			Timeout: 60 * time.Second, // Default timeout, will be overridden by task config
		},
		executionRepo: executionRepo,
		logger:        logger,
	}
}

// HandleHTTPTask processes an HTTP task
func (h *HTTPTaskHandler) HandleHTTPTask(ctx context.Context, t *asynq.Task) error {
	var payload domain.HTTPTaskPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		h.logger.Error("Failed to unmarshal HTTP task payload", zap.Error(err))
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	// Check if execution record exists (for scheduled tasks, ExecutionID might be 0)
	var execution *domain.Execution
	var err error
	
	if payload.ExecutionID > 0 {
		// Execution record already exists (manual run)
		execution, err = h.executionRepo.FindByID(ctx, payload.ExecutionID)
		if err != nil {
			h.logger.Error("Failed to get execution", zap.Int64("execution_id", payload.ExecutionID), zap.Error(err))
			return fmt.Errorf("failed to get execution: %w", err)
		}
	} else {
		// Create execution record for scheduled task
		execution = &domain.Execution{
			ScheduleID: payload.ScheduleID,
			EnqueuedAt: time.Now(),
			Status:     domain.ExecutionStatusEnqueued,
			Attempt:    1,
			SourceType: payload.SourceType,
		}
		
		if err := h.executionRepo.Create(ctx, execution); err != nil {
			h.logger.Error("Failed to create execution record",
				zap.Int64("schedule_id", payload.ScheduleID),
				zap.Error(err))
			return fmt.Errorf("failed to create execution: %w", err)
		}
		
		// Update payload with the new execution ID for logging purposes
		payload.ExecutionID = execution.ID
	}

	startTime := time.Now()
	execution.StartedAt = &startTime
	execution.Status = domain.ExecutionStatusSucceeded // Will be updated if there's an error

	body, _ := json.Marshal(payload.Body)
	// Create the HTTP request
	req, err := http.NewRequestWithContext(ctx, payload.Method, payload.URL, bytes.NewBuffer(body))
	if err != nil {
		h.logger.Error("Failed to create HTTP request", zap.Error(err))
		execution.Status = domain.ExecutionStatusFailed
		execution.ErrorMsg = err.Error()
		h.updateExecution(ctx, execution)
		return err
	}

	// Set headers
	for k, v := range payload.Headers {
		req.Header.Set(k, v)
	}

	// Set the timeout from the payload
	h.httpClient.Timeout = time.Duration(payload.Timeout) * time.Second

	// Add idempotency key if provided
	if payload.IdempotencyKey != "" {
		req.Header.Set("Idempotency-Key", payload.IdempotencyKey)
	}

	h.logger.Info("Executing HTTP request",
		zap.String("url", payload.URL),
		zap.String("method", payload.Method),
		zap.Int64("schedule_id", payload.ScheduleID),
		zap.Int64("execution_id", payload.ExecutionID))

	// Execute the HTTP request
	resp, err := h.httpClient.Do(req)
	if err != nil {
		h.logger.Error("HTTP request failed", zap.Error(err))
		execution.Status = domain.ExecutionStatusFailed
		execution.ErrorMsg = err.Error()
		h.updateExecution(ctx, execution)
		return err // Returning error will trigger retry based on asynq configuration
	}
	defer resp.Body.Close()

	// Read response body (truncated to 64KB as per requirements)
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024)) // 64KB
	if err != nil {
		h.logger.Error("Failed to read response body", zap.Error(err))
		// Continue execution even if we can't read the response body
		respBody = []byte{}
	}

	// Calculate duration
	duration := time.Since(startTime)

	// Update execution with response data
	finishedAt := time.Now()
	httpCode := resp.StatusCode
	execution.HTTPCode = &httpCode
	execution.HTTPDurationMs = int(duration.Milliseconds())
	execution.FinishedAt = &finishedAt
	execution.ResponseBody = respBody

	// Determine success/failure based on HTTP status code
	// According to requirements: 2xx = success, 4xx = no retry (except special cases), 5xx/network errors = retry
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		// Success
		execution.Status = domain.ExecutionStatusSucceeded
	} else if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		// Client error - typically don't retry, but some like 409/429 might be retried in a real system
		execution.Status = domain.ExecutionStatusFailed
		execution.ErrorMsg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		// Return error to indicate failure, but in a real system you might not want to retry 4xx
	} else if resp.StatusCode >= 500 {
		// Server error - retry
		execution.Status = domain.ExecutionStatusFailed // This will be retried by Asynq
		execution.ErrorMsg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		return fmt.Errorf("HTTP %d error", resp.StatusCode) // Returning error triggers retry
	}

	// Update execution in database
	h.updateExecution(ctx, execution)

	h.logger.Info("HTTP request completed",
		zap.Int("status_code", resp.StatusCode),
		zap.Duration("duration", duration),
		zap.Int64("schedule_id", payload.ScheduleID),
		zap.Int64("execution_id", payload.ExecutionID))

	return nil
}

// For now, we'll work with a new execution instance, but we'll need to update the repository interface
// to properly fetch and update execution records. For this implementation, we'll create a temporary
// execution with the ID and update the fields as needed.

// updateExecution updates an execution in the database
func (h *HTTPTaskHandler) updateExecution(ctx context.Context, execution *domain.Execution) {
	if err := h.executionRepo.Update(ctx, execution); err != nil {
		h.logger.Error("Failed to update execution", zap.Int64("execution_id", execution.ID), zap.Error(err))
	}
}
