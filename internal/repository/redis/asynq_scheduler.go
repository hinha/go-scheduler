package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/hibiken/asynq"
	"github.com/hinha/go-scheduler/internal/domain"
)

// AsynqSchedulerPort implements the SchedulerPort interface using Asynq
type AsynqSchedulerPort struct {
	scheduler *asynq.Scheduler
	client    *asynq.Client
	// Track registered schedules to manage them
	registeredSchedules map[int64]string // map[scheduleID]entryID
	mu                  sync.RWMutex
}

// NewAsynqSchedulerPort creates a new Asynq-based scheduler port
func NewAsynqSchedulerPort(scheduler *asynq.Scheduler, client *asynq.Client) *AsynqSchedulerPort {
	return &AsynqSchedulerPort{
		scheduler:           scheduler,
		client:              client,
		registeredSchedules: make(map[int64]string),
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

	// Enqueue the task using client for immediate execution
	info, err := a.client.Enqueue(task, opts...)
	if err != nil {
		return fmt.Errorf("failed to enqueue HTTP task: %w", err)
	}

	// Log the enqueued task info
	fmt.Printf("Enqueued task: %s for queue %s\n", info.ID, info.Queue)

	return nil
}

// RegisterSchedule registers a schedule with the asynq.Scheduler
func (a *AsynqSchedulerPort) RegisterSchedule(ctx context.Context, schedule *domain.Schedule, executionRepo domain.ExecutionRepository) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Unregister existing entry if already registered
	if entryID, exists := a.registeredSchedules[schedule.ID]; exists {
		if err := a.scheduler.Unregister(entryID); err != nil {
			// Log error but continue to register new entry
			fmt.Printf("Warning: failed to unregister schedule %d: %v\n", schedule.ID, err)
		}
		delete(a.registeredSchedules, schedule.ID)
	}

	// Create a task that will be executed periodically
	// The task payload includes schedule info for the worker
	payload := &domain.HTTPTaskPayload{
		ScheduleID:     schedule.ID,
		ExecutionID:    0, // Will be set when the task is actually executed
		Tenant:         schedule.Tenant,
		URL:            schedule.HTTPURL,
		Method:         schedule.HTTPMethod,
		Headers:        schedule.HTTPHeaders,
		Body:           schedule.HTTPBody,
		Timeout:        int(schedule.AttemptTimeout.Seconds()),
		SourceType:     "cron",
		IdempotencyKey: fmt.Sprintf("%d_%d_%d", schedule.ID, schedule.ID, time.Now().Unix()),
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	task := asynq.NewTask("http:execute", payloadBytes)

	// Set options for the scheduled task
	opts := []asynq.Option{
		asynq.Queue(fmt.Sprintf("%s:%s", schedule.Tenant, schedule.Queue)),
		asynq.MaxRetry(schedule.MaxRetry),
		asynq.Timeout(schedule.AttemptTimeout),
	}

	// Add unique option if unique window is set
	if schedule.UniqueWindow >= time.Second {
		opts = append(opts, asynq.Unique(schedule.UniqueWindow))
	} else if schedule.UniqueWindow > 0 {
		opts = append(opts, asynq.Unique(time.Second))
	}

	// Register with scheduler using the cron expression and timezone
	// Note: Asynq's scheduler doesn't directly support timezone in Register
	// We need to convert the cron expression to include timezone
	cronSpec := schedule.Cron
	if schedule.Timezone != "" && schedule.Timezone != "UTC" {
		// Asynq uses CRON_TZ for timezone support
		cronSpec = fmt.Sprintf("CRON_TZ=%s %s", schedule.Timezone, schedule.Cron)
	}

	entryID, err := a.scheduler.Register(cronSpec, task, opts...)
	if err != nil {
		return fmt.Errorf("failed to register schedule with asynq.Scheduler: %w", err)
	}

	// Store the entry ID for later unregistration
	a.registeredSchedules[schedule.ID] = entryID

	return nil
}

// UnregisterSchedule unregisters a schedule from the asynq.Scheduler
func (a *AsynqSchedulerPort) UnregisterSchedule(scheduleID int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	entryID, exists := a.registeredSchedules[scheduleID]
	if !exists {
		// Already unregistered or never registered
		return nil
	}

	if err := a.scheduler.Unregister(entryID); err != nil {
		return fmt.Errorf("failed to unregister schedule %d: %w", scheduleID, err)
	}

	delete(a.registeredSchedules, scheduleID)
	fmt.Printf("Unregistered schedule %d (entry ID: %s)\n", scheduleID, entryID)

	return nil
}
