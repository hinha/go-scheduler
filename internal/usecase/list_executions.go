package usecase

import (
	"context"
	"github.com/hinha/go-scheduler/internal/domain"
)

// ListExecutionsUsecase handles listing executions for a schedule
type ListExecutionsUsecase struct {
	repo domain.ExecutionRepository
}

// NewListExecutionsUsecase creates a new instance of ListExecutionsUsecase
func NewListExecutionsUsecase(repo domain.ExecutionRepository) *ListExecutionsUsecase {
	return &ListExecutionsUsecase{
		repo: repo,
	}
}

// Execute lists executions for a schedule
func (uc *ListExecutionsUsecase) Execute(ctx context.Context, scheduleID int64, limit, offset int) ([]*domain.Execution, error) {
	return uc.repo.ListByScheduleID(ctx, scheduleID, limit, offset)
}
