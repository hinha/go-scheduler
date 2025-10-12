package usecase

import (
	"context"
	"fmt"

	"github.com/hinha/go-scheduler/internal/domain"
)

// RunNowScheduleUsecase handles running a schedule immediately
type RunNowScheduleUsecase struct {
	scheduleRepo  domain.ScheduleRepository
	executionRepo domain.ExecutionRepository
	schedulerPort domain.SchedulerPort
	clock         domain.Clock
}

// NewRunNowScheduleUsecase creates a new instance of RunNowScheduleUsecase
func NewRunNowScheduleUsecase(
	scheduleRepo domain.ScheduleRepository,
	executionRepo domain.ExecutionRepository,
	schedulerPort domain.SchedulerPort,
	clock domain.Clock,
) *RunNowScheduleUsecase {
	return &RunNowScheduleUsecase{
		scheduleRepo:  scheduleRepo,
		executionRepo: executionRepo,
		schedulerPort: schedulerPort,
		clock:         clock,
	}
}

// Execute runs a schedule immediately bypassing cron
func (uc *RunNowScheduleUsecase) Execute(ctx context.Context, scheduleID int64) error {
	// Fetch the schedule
	schedule, err := uc.scheduleRepo.FindByID(ctx, scheduleID)
	if err != nil {
		return fmt.Errorf("schedule not found: %w", err)
	}

	// Create an execution record
	execution := &domain.Execution{
		ScheduleID: schedule.ID,
		EnqueuedAt: uc.clock.Now(),
		Status:     domain.ExecutionStatusEnqueued,
		Attempt:    1,
		SourceType: domain.ExecutionSourceTypeManual, // Mark as manual run
	}

	// Save the execution record
	err = uc.executionRepo.Create(ctx, execution)
	if err != nil {
		return fmt.Errorf("failed to create execution record: %w", err)
	}

	// Enqueue the HTTP task
	err = uc.schedulerPort.EnqueueHTTP(ctx, schedule, execution.ID, domain.ExecutionSourceTypeManual)
	if err != nil {
		return fmt.Errorf("failed to enqueue HTTP task: %w", err)
	}

	return nil
}
