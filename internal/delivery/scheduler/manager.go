package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/hinha/go-scheduler/internal/domain"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

// SchedulerManager manages cron schedules and enqueues tasks
type SchedulerManager struct {
	scheduleRepo  domain.ScheduleRepository
	executionRepo domain.ExecutionRepository
	schedulerPort domain.SchedulerPort
	clock         domain.Clock
	logger        *zap.Logger

	// Map of cron entries per timezone
	cronEntries map[string]*cron.Cron
	mu          sync.RWMutex

	// For hot-reloading schedules
	reloadTicker *time.Ticker
	ctx          context.Context
	cancel       context.CancelFunc
}

// NewSchedulerManager creates a new SchedulerManager
func NewSchedulerManager(
	scheduleRepo domain.ScheduleRepository,
	executionRepo domain.ExecutionRepository,
	schedulerPort domain.SchedulerPort,
	clock domain.Clock,
	logger *zap.Logger,
) *SchedulerManager {
	ctx, cancel := context.WithCancel(context.Background())

	return &SchedulerManager{
		scheduleRepo:  scheduleRepo,
		executionRepo: executionRepo,
		schedulerPort: schedulerPort,
		clock:         clock,
		logger:        logger,
		cronEntries:   make(map[string]*cron.Cron),
		reloadTicker:  time.NewTicker(30 * time.Second), // Reload schedules every 30 seconds
		ctx:           ctx,
		cancel:        cancel,
	}
}

// Start starts the scheduler manager
func (sm *SchedulerManager) Start() error {
	sm.logger.Info("Starting scheduler manager")

	// Load all schedules initially
	if err := sm.loadSchedules(); err != nil {
		sm.logger.Error("Failed to load schedules", zap.Error(err))
		return fmt.Errorf("failed to load schedules: %w", err)
	}

	// Start the reload goroutine
	go sm.reloadLoop()

	return nil
}

// Stop stops the scheduler manager
func (sm *SchedulerManager) Stop() {
	sm.logger.Info("Stopping scheduler manager")
	sm.cancel()
	sm.reloadTicker.Stop()

	// Stop all cron instances
	sm.mu.Lock()
	defer sm.mu.Unlock()

	for tz, cronInstance := range sm.cronEntries {
		cronInstance.Stop()
		sm.logger.Info("Stopped cron instance", zap.String("timezone", tz))
	}
}

// reloadLoop runs continuously to reload schedules periodically
func (sm *SchedulerManager) reloadLoop() {
	for {
		select {
		case <-sm.ctx.Done():
			return
		case <-sm.reloadTicker.C:
			sm.logger.Info("Reloading schedules")
			if err := sm.loadSchedules(); err != nil {
				sm.logger.Error("Failed to reload schedules", zap.Error(err))
			}
		}
	}
}

// loadSchedules loads all active schedules from the database and registers them with cron
func (sm *SchedulerManager) loadSchedules() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Get all active schedules
	schedules, err := sm.getAllActiveSchedules()
	if err != nil {
		return fmt.Errorf("failed to get active schedules: %w", err)
	}

	// Create timezone-specific cron instances
	// Clear existing cron instances to avoid duplicates
	for _, cronInstance := range sm.cronEntries {
		cronInstance.Stop()
	}
	sm.cronEntries = make(map[string]*cron.Cron)

	// Group schedules by timezone
	schedulesByTz := make(map[string][]*domain.Schedule)
	for _, schedule := range schedules {
		if schedulesByTz[schedule.Timezone] == nil {
			schedulesByTz[schedule.Timezone] = make([]*domain.Schedule, 0)
		}
		schedulesByTz[schedule.Timezone] = append(schedulesByTz[schedule.Timezone], schedule)
	}

	// Create and start a cron instance for each timezone
	for tz, tzSchedules := range schedulesByTz {
		// Parse the timezone location
		location, err := time.LoadLocation(tz)
		if err != nil {
			sm.logger.Error("Invalid timezone", zap.String("timezone", tz), zap.Error(err))
			continue
		}

		// Create a new cron with the correct timezone location
		tzCron := cron.New(cron.WithLocation(location))

		// Add each schedule to this timezone's cron
		for _, schedule := range tzSchedules {
			if err := sm.addScheduleToCron(tzCron, schedule); err != nil {
				sm.logger.Error("Failed to add schedule to cron",
					zap.Int64("schedule_id", schedule.ID),
					zap.String("name", schedule.Name),
					zap.Error(err))
			} else {
				sm.logger.Info("Added schedule to cron",
					zap.Int64("schedule_id", schedule.ID),
					zap.String("name", schedule.Name),
					zap.String("cron", schedule.Cron),
					zap.String("timezone", schedule.Timezone))
			}
		}

		// Start the cron instance
		tzCron.Start()
		sm.cronEntries[tz] = tzCron
	}

	return nil
}

// getAllActiveSchedules retrieves all active schedules from all tenants
func (sm *SchedulerManager) getAllActiveSchedules() ([]*domain.Schedule, error) {
	// For now, we'll get all active schedules without tenant filtering
	// In a real implementation, you might want to add pagination or other logic
	schedules, err := sm.scheduleRepo.List(context.Background(), "", domain.ScheduleStatusActive, nil, 1000, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}

	return schedules, nil
}

// addScheduleToCron adds a schedule to the specified cron instance
func (sm *SchedulerManager) addScheduleToCron(cronInstance *cron.Cron, schedule *domain.Schedule) error {
	// Create a function that will be called when the cron fires
	jobFunc := func() {
		sm.executeSchedule(schedule)
	}

	// Add the job to cron
	_, err := cronInstance.AddFunc(schedule.Cron, jobFunc)
	if err != nil {
		return fmt.Errorf("failed to add cron function: %w", err)
	}

	return nil
}

// executeSchedule executes a schedule by creating an execution record and enqueuing the task
func (sm *SchedulerManager) executeSchedule(schedule *domain.Schedule) {
	ctx := context.Background()

	// Create an execution record
	execution := &domain.Execution{
		ScheduleID: schedule.ID,
		EnqueuedAt: sm.clock.Now(),
		Status:     domain.ExecutionStatusEnqueued,
		Attempt:    1,
		SourceType: domain.ExecutionSourceTypeCron, // Mark as cron-triggered
	}

	// Save the execution record
	if err := sm.executionRepo.Create(ctx, execution); err != nil {
		sm.logger.Error("Failed to create execution record",
			zap.Int64("schedule_id", schedule.ID),
			zap.String("name", schedule.Name),
			zap.Error(err))
		return
	}

	// Enqueue the HTTP task
	if err := sm.schedulerPort.EnqueueHTTP(ctx, schedule, execution.ID, domain.ExecutionSourceTypeCron); err != nil {
		sm.logger.Error("Failed to enqueue HTTP task",
			zap.Int64("schedule_id", schedule.ID),
			zap.String("name", schedule.Name),
			zap.Int64("execution_id", execution.ID),
			zap.Error(err))
		return
	}

	sm.logger.Info("Scheduled task enqueued",
		zap.Int64("schedule_id", schedule.ID),
		zap.String("name", schedule.Name),
		zap.Int64("execution_id", execution.ID),
		zap.String("cron", schedule.Cron))
}
