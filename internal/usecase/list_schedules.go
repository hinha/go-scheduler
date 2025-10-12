package usecase

import (
	"context"
	"github.com/hinha/go-scheduler/internal/domain"
)

// ListSchedulesUsecase handles listing schedules
type ListSchedulesUsecase struct {
	repo domain.ScheduleRepository
}

// NewListSchedulesUsecase creates a new instance of ListSchedulesUsecase
func NewListSchedulesUsecase(repo domain.ScheduleRepository) *ListSchedulesUsecase {
	return &ListSchedulesUsecase{
		repo: repo,
	}
}

// Execute lists schedules with optional filters
func (uc *ListSchedulesUsecase) Execute(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*domain.Schedule, error) {
	return uc.repo.List(ctx, tenant, status, tags, limit, offset)
}
