package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/hinha/go-scheduler/internal/domain"
	"go.uber.org/zap"
)

// SchedulerManager manages schedules using asynq.Scheduler
type SchedulerManager struct {
	scheduleRepo  domain.ScheduleRepository
	executionRepo domain.ExecutionRepository
	schedulerPort SchedulerPortExtended
	clock         domain.Clock
	logger        *zap.Logger

	mu sync.RWMutex

	// For hot-reloading schedules
	reloadTicker *time.Ticker
	ctx          context.Context
	cancel       context.CancelFunc
}

// SchedulerPortExtended extends the base SchedulerPort with schedule registration
type SchedulerPortExtended interface {
	domain.SchedulerPort
	RegisterSchedule(ctx context.Context, schedule *domain.Schedule, executionRepo domain.ExecutionRepository) error
	UnregisterSchedule(scheduleID int64) error
}

// NewSchedulerManager creates a new SchedulerManager
func NewSchedulerManager(
	scheduleRepo domain.ScheduleRepository,
	executionRepo domain.ExecutionRepository,
	schedulerPort SchedulerPortExtended,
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

// loadSchedules loads all active schedules from the database and registers them with asynq.Scheduler
func (sm *SchedulerManager) loadSchedules() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Get all active schedules
	schedules, err := sm.getAllActiveSchedules()
	if err != nil {
		return fmt.Errorf("failed to get active schedules: %w", err)
	}

	// Register each schedule with asynq.Scheduler
	for _, schedule := range schedules {
		if err := sm.schedulerPort.RegisterSchedule(sm.ctx, schedule, sm.executionRepo); err != nil {
			sm.logger.Error("Failed to register schedule",
				zap.Int64("schedule_id", schedule.ID),
				zap.String("name", schedule.Name),
				zap.Error(err))
		} else {
			sm.logger.Info("Registered schedule",
				zap.Int64("schedule_id", schedule.ID),
				zap.String("name", schedule.Name),
				zap.String("cron", schedule.Cron),
				zap.String("timezone", schedule.Timezone))
		}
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
