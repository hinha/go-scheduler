package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hinha/go-scheduler/internal/domain"
	"github.com/robfig/cron/v3"
)

// CreateScheduleUsecase handles the creation of a new schedule
type CreateScheduleUsecase struct {
	repo  domain.ScheduleRepository
	clock domain.Clock
}

// NewCreateScheduleUsecase creates a new instance of CreateScheduleUsecase
func NewCreateScheduleUsecase(repo domain.ScheduleRepository, clock domain.Clock) *CreateScheduleUsecase {
	return &CreateScheduleUsecase{
		repo:  repo,
		clock: clock,
	}
}

// Execute creates a new schedule with validation
func (uc *CreateScheduleUsecase) Execute(ctx context.Context, schedule *domain.Schedule) error {
	// Validate cron expression
	if _, err := cron.ParseStandard(schedule.Cron); err != nil {
		return fmt.Errorf("invalid cron expression: %w", err)
	}

	// Check if schedule with same tenant and name already exists
	existing, err := uc.repo.FindByTenantAndName(ctx, schedule.Tenant, schedule.Name)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("checking for existing schedule: %w", err)
	}
	if existing != nil {
		return fmt.Errorf("schedule with name '%s' already exists for tenant '%s'", schedule.Name, schedule.Tenant)
	}

	// Set default values if not provided
	if schedule.Queue == "" {
		schedule.Queue = "default"
	}
	if schedule.MaxRetry == 0 {
		schedule.MaxRetry = 5
	}
	if schedule.AttemptTimeout == 0 {
		schedule.AttemptTimeout = 60 * time.Second
	}
	if schedule.BackoffStrategy == "" {
		schedule.BackoffStrategy = domain.BackoffExponential
	}
	if schedule.Status == "" {
		schedule.Status = domain.ScheduleStatusActive
	}
	// Ensure UniqueWindow is at least 1 second if set, otherwise set to 0 (disabled)
	if schedule.UniqueWindow > 0 && schedule.UniqueWindow < time.Second {
		schedule.UniqueWindow = time.Second // Set minimum to 1 second as required by Asynq
	}

	// Set timestamps
	now := uc.clock.Now()
	schedule.CreatedAt = now
	schedule.UpdatedAt = now

	// Save to repository
	return uc.repo.Create(ctx, schedule)
}
