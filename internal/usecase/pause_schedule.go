package usecase

import (
	"context"
	"fmt"
	"github.com/hinha/go-scheduler/internal/domain"
)

// PauseScheduleUsecase handles pausing a schedule
type PauseScheduleUsecase struct {
	repo  domain.ScheduleRepository
	clock domain.Clock
}

// NewPauseScheduleUsecase creates a new instance of PauseScheduleUsecase
func NewPauseScheduleUsecase(repo domain.ScheduleRepository, clock domain.Clock) *PauseScheduleUsecase {
	return &PauseScheduleUsecase{
		repo:  repo,
		clock: clock,
	}
}

// Execute pauses a schedule
func (uc *PauseScheduleUsecase) Execute(ctx context.Context, scheduleID int64) error {
	// Fetch existing schedule
	schedule, err := uc.repo.FindByID(ctx, scheduleID)
	if err != nil {
		return fmt.Errorf("schedule not found: %w", err)
	}

	// Update status to paused
	schedule.Status = domain.ScheduleStatusPaused

	// Update timestamp
	schedule.UpdatedAt = uc.clock.Now()

	// Save to repository
	return uc.repo.Update(ctx, schedule)
}
