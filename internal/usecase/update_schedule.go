package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/hinha/go-scheduler/internal/domain"
	"github.com/robfig/cron/v3"
)

// UpdateScheduleUsecase handles the updating of an existing schedule
type UpdateScheduleUsecase struct {
	repo  domain.ScheduleRepository
	clock domain.Clock
}

// NewUpdateScheduleUsecase creates a new instance of UpdateScheduleUsecase
func NewUpdateScheduleUsecase(repo domain.ScheduleRepository, clock domain.Clock) *UpdateScheduleUsecase {
	return &UpdateScheduleUsecase{
		repo:  repo,
		clock: clock,
	}
}

// Execute updates an existing schedule with validation
func (uc *UpdateScheduleUsecase) Execute(ctx context.Context, schedule *domain.Schedule) error {
	// Validate cron expression
	if _, err := cron.ParseStandard(schedule.Cron); err != nil {
		return fmt.Errorf("invalid cron expression: %w", err)
	}

	// Fetch existing schedule to ensure it exists
	existing, err := uc.repo.FindByID(ctx, schedule.ID)
	if err != nil {
		return fmt.Errorf("schedule not found: %w", err)
	}

	// Prevent changing tenant or name (for now - in a real system you might want to be more flexible)
	if schedule.Tenant != existing.Tenant {
		return fmt.Errorf("tenant cannot be changed")
	}
	if schedule.Name != existing.Name {
		return fmt.Errorf("name cannot be changed")
	}

	// Update timestamps
	now := uc.clock.Now()
	schedule.UpdatedAt = now

	// Use the same created_at as the original
	schedule.CreatedAt = existing.CreatedAt

	// Ensure UniqueWindow is at least 1 second if set, otherwise keep as is
	if schedule.UniqueWindow > 0 && schedule.UniqueWindow < time.Second {
		schedule.UniqueWindow = time.Second // Set minimum to 1 second as required by Asynq
	}

	// Save to repository
	return uc.repo.Update(ctx, schedule)
}
