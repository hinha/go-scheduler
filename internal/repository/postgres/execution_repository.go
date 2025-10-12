package postgres

import (
	"context"
	"fmt"

	"github.com/hinha/go-scheduler/internal/domain"
	"gorm.io/gorm"
)

// PostgresExecutionRepository implements the ExecutionRepository interface using PostgreSQL
type PostgresExecutionRepository struct {
	db *gorm.DB
}

// NewPostgresExecutionRepository creates a new PostgreSQL-based execution repository
func NewPostgresExecutionRepository(db *gorm.DB) *PostgresExecutionRepository {
	return &PostgresExecutionRepository{
		db: db,
	}
}

func (r *PostgresExecutionRepository) Create(ctx context.Context, execution *domain.Execution) error {
	model := &ExecutionModel{}
	model.FromDomain(execution)

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return fmt.Errorf("failed to create execution: %w", err)
	}

	execution.ID = model.ID
	return nil
}

func (r *PostgresExecutionRepository) Update(ctx context.Context, execution *domain.Execution) error {
	model := &ExecutionModel{}
	model.FromDomain(execution)

	result := r.db.WithContext(ctx).Model(&ExecutionModel{}).Where("id = ?", execution.ID).Updates(model)
	if result.Error != nil {
		return fmt.Errorf("failed to update execution: %w", result.Error)
	}

	return nil
}

func (r *PostgresExecutionRepository) ListByScheduleID(ctx context.Context, scheduleID int64, limit, offset int) ([]*domain.Execution, error) {
	var models []ExecutionModel
	if err := r.db.WithContext(ctx).
		Where("schedule_id = ?", scheduleID).
		Order("enqueued_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&models).Error; err != nil {
		return nil, fmt.Errorf("failed to list executions by schedule ID: %w", err)
	}

	executions := make([]*domain.Execution, len(models))
	for i, model := range models {
		executions[i] = model.ToDomain()
	}

	return executions, nil
}

func (r *PostgresExecutionRepository) FindByID(ctx context.Context, id int64) (*domain.Execution, error) {
	var model ExecutionModel
	result := r.db.WithContext(ctx).First(&model, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("execution not found")
		}
		return nil, fmt.Errorf("failed to find execution by ID: %w", result.Error)
	}

	return model.ToDomain(), nil
}

func (r *PostgresExecutionRepository) CountByScheduleID(ctx context.Context, scheduleID int64) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&ExecutionModel{}).Where("schedule_id = ?", scheduleID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count executions by schedule ID: %w", err)
	}

	return count, nil
}
