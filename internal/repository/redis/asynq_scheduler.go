package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/hinha/go-scheduler/internal/domain"
)

// AsynqSchedulerPort implements the SchedulerPort interface using Asynq
type AsynqSchedulerPort struct {
	client *asynq.Client
}

// NewAsynqSchedulerPort creates a new Asynq-based scheduler port
func NewAsynqSchedulerPort(client *asynq.Client) *AsynqSchedulerPort {
	return &AsynqSchedulerPort{
		client: client,
	}
}

func (a *AsynqSchedulerPort) EnqueueHTTP(ctx context.Context, schedule *domain.Schedule, executionID int64, sourceType string) error {
	// Prepare the payload
	payload := &domain.HTTPTaskPayload{
		ScheduleID:     schedule.ID,
		ExecutionID:    executionID,
		Tenant:         schedule.Tenant,
		URL:            schedule.HTTPURL,
		Method:         schedule.HTTPMethod,
		Headers:        schedule.HTTPHeaders,
		Body:           schedule.HTTPBody,
		Timeout:        int(schedule.AttemptTimeout.Seconds()),
		IdempotencyKey: fmt.Sprintf("%d_%d_%d", schedule.ID, executionID, time.Now().Unix()),
		SourceType:     sourceType,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal HTTP task payload: %w", err)
	}

	// Create the task
	task := asynq.NewTask("http:execute", payloadBytes)

	// Set options based on schedule configuration
	opts := []asynq.Option{
		asynq.Queue(fmt.Sprintf("%s:%s", schedule.Tenant, schedule.Queue)),
		asynq.MaxRetry(schedule.MaxRetry),
		asynq.Timeout(schedule.AttemptTimeout),
	}

	// Add unique option if unique window is set
	// Asynq requires unique TTL to be at least 1s
	if schedule.UniqueWindow >= time.Second {
		opts = append(opts, asynq.Unique(schedule.UniqueWindow))
	} else if schedule.UniqueWindow > 0 {
		// If unique window is less than 1 second, use 1 second as minimum
		opts = append(opts, asynq.Unique(time.Second))
	}

	// Enqueue the task
	info, err := a.client.Enqueue(task, opts...)
	if err != nil {
		return fmt.Errorf("failed to enqueue HTTP task: %w", err)
	}

	// Log the enqueued task info
	fmt.Printf("Enqueued task: %s for queue %s\n", info.ID, info.Queue)

	return nil
}
