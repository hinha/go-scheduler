package usecase

import (
	"context"
	"fmt"
	"github.com/hinha/go-scheduler/internal/domain"
)

// ResumeScheduleUsecase handles resuming a paused schedule
type ResumeScheduleUsecase struct {
	repo  domain.ScheduleRepository
	clock domain.Clock
}

// NewResumeScheduleUsecase creates a new instance of ResumeScheduleUsecase
func NewResumeScheduleUsecase(repo domain.ScheduleRepository, clock domain.Clock) *ResumeScheduleUsecase {
	return &ResumeScheduleUsecase{
		repo:  repo,
		clock: clock,
	}
}

// Execute resumes a paused schedule
func (uc *ResumeScheduleUsecase) Execute(ctx context.Context, scheduleID int64) error {
	// Fetch existing schedule
	schedule, err := uc.repo.FindByID(ctx, scheduleID)
	if err != nil {
		return fmt.Errorf("schedule not found: %w", err)
	}

	// Update status to active
	schedule.Status = domain.ScheduleStatusActive

	// Update timestamp
	schedule.UpdatedAt = uc.clock.Now()

	// Save to repository
	return uc.repo.Update(ctx, schedule)
}
