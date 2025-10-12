package redis

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/hibiken/asynq"
	"github.com/hinha/go-scheduler/internal/domain"
	"github.com/hinha/go-scheduler/pkg/config"
	"github.com/hinha/go-scheduler/pkg/generator"
)

// AsynqSchedulerPort implements the SchedulerPort interface using Asynq
type AsynqSchedulerPort struct {
	scheduler *asynq.Scheduler
	client    *asynq.Client
	inspector *asynq.Inspector
	// Track registered schedules to manage them
	registeredSchedules map[string]string // map[scheduleID]entryID
	mu                  sync.RWMutex
}

// NewAsynqSchedulerPort creates a new Asynq-based scheduler port
func NewAsynqSchedulerPort(scheduler *asynq.Scheduler, client *asynq.Client, inspector *asynq.Inspector) *AsynqSchedulerPort {
	return &AsynqSchedulerPort{
		scheduler:           scheduler,
		client:              client,
		inspector:           inspector,
		registeredSchedules: make(map[string]string),
	}
}

func (a *AsynqSchedulerPort) EnqueueHTTP(ctx context.Context, schedule *domain.Schedule, executionID int64, sourceType string) error {
	// Prepare the payload
	payload := &domain.HTTPTaskPayload{
		ScheduleID:     schedule.UUID,
		RefId:          schedule.ID,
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
	if entryID, exists := a.registeredSchedules[schedule.UUID]; exists {
		if err := a.scheduler.Unregister(entryID); err != nil {
			// Log error but continue to register new entry
			fmt.Printf("Warning: failed to unregister schedule %d: %v\n", schedule.UUID, err)
		}
		delete(a.registeredSchedules, schedule.UUID)
	}

	// Create a task that will be executed periodically
	// The task payload includes schedule info for the worker
	payload := &domain.HTTPTaskPayload{
		ScheduleID:     schedule.UUID,
		RefId:          schedule.ID,
		ExecutionID:    0, // Will be set when the task is actually executed
		Tenant:         schedule.Tenant,
		URL:            schedule.HTTPURL,
		Method:         schedule.HTTPMethod,
		Headers:        schedule.HTTPHeaders,
		Body:           schedule.HTTPBody,
		Timeout:        int(schedule.AttemptTimeout.Seconds()),
		SourceType:     "cron",
		IdempotencyKey: fmt.Sprintf("%d_%d", schedule.ID, time.Now().Unix()),
	}

	if ids, err := generator.GenerateUUIDv4(); err == nil {
		payload.JobID = ids
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	task := asynq.NewTask("http:execute", payloadBytes)

	picker := NewPicker(a.inspector, Threshold{
		PendingHigh:     config.AppCfg.Workers.ThresholdPending,
		LatencyHigh:     config.AppCfg.Workers.ThresholdLatency,
		UtilizationHigh: config.AppCfg.Workers.ThresholdUtilization,
	})

	qName, err := picker.PickQueue(ctx, "default", len(config.AppCfg.Workers.PartitionsID), schedule.UUID)
	if err != nil || qName == "" {
		// super-safe fallback: consistent hash
		qName = shardByKey("default", len(config.AppCfg.Workers.PartitionsID), schedule.UUID)
	}

	// Set options for the scheduled task
	opts := []asynq.Option{
		//asynq.Queue(fmt.Sprintf("%s:%s", schedule.Tenant, schedule.Queue)), // TODO - delete
		asynq.Queue(qName),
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
	a.registeredSchedules[schedule.UUID] = entryID

	return nil
}

// Cleanup unregisters all schedules from the asynq.Scheduler
func (a *AsynqSchedulerPort) Cleanup() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	for scheduleID, entryID := range a.registeredSchedules {
		if err := a.scheduler.Unregister(entryID); err != nil {
			return err
		}
		delete(a.registeredSchedules, scheduleID)
	}
	return nil
}

// UnregisterSchedule unregisters a schedule from the asynq.Scheduler
func (a *AsynqSchedulerPort) UnregisterSchedule(scheduleID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	entryID, exists := a.registeredSchedules[scheduleID]
	if !exists {
		// Already unregistered or never registered
		return nil
	}

	if err := a.scheduler.Unregister(entryID); err != nil {
		return fmt.Errorf("failed to unregister schedule %s: %w", scheduleID, err)
	}

	delete(a.registeredSchedules, scheduleID)

	return nil
}

func Propagate(prefix string, stages int) (string, error) {
	if stages <= 0 {
		return prefix + "-", fmt.Errorf("stages must be > 0")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(stages))) // 0..stages-1
	if err != nil {
		return prefix + "-", fmt.Errorf("rand: %w", err)
	}
	idx := int(n.Int64()) + 1 // 1..stages
	return fmt.Sprintf("%s-%d", prefix, idx), nil
}
