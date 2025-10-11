package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/hinha/go-scheduler/internal/domain"
	"gorm.io/gorm"
)

// PostgresScheduleRepository implements the ScheduleRepository interface using PostgreSQL
type PostgresScheduleRepository struct {
	db *gorm.DB
}

// NewPostgresScheduleRepository creates a new PostgreSQL-based schedule repository
func NewPostgresScheduleRepository(db *gorm.DB) *PostgresScheduleRepository {
	return &PostgresScheduleRepository{
		db: db,
	}
}

func (r *PostgresScheduleRepository) Create(ctx context.Context, schedule *domain.Schedule) error {
	model := &ScheduleModel{}
	model.FromDomain(schedule)

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return fmt.Errorf("failed to create schedule: %w", err)
	}

	schedule.ID = model.ID
	return nil
}

func (r *PostgresScheduleRepository) Update(ctx context.Context, schedule *domain.Schedule) error {
	model := &ScheduleModel{}
	model.FromDomain(schedule)

	result := r.db.WithContext(ctx).Model(&ScheduleModel{}).Where("id = ?", schedule.ID).Updates(model)
	if result.Error != nil {
		return fmt.Errorf("failed to update schedule: %w", result.Error)
	}

	return nil
}

func (r *PostgresScheduleRepository) FindByID(ctx context.Context, id int64) (*domain.Schedule, error) {
	var model ScheduleModel
	result := r.db.WithContext(ctx).First(&model, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("schedule not found")
		}
		return nil, fmt.Errorf("failed to find schedule by ID: %w", result.Error)
	}

	return model.ToDomain(), nil
}

func (r *PostgresScheduleRepository) FindByTenantAndName(ctx context.Context, tenant, name string) (*domain.Schedule, error) {
	var model ScheduleModel
	result := r.db.WithContext(ctx).Where("tenant = ? AND name = ?", tenant, name).First(&model)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to find schedule by tenant and name: %w", result.Error)
	}

	return model.ToDomain(), nil
}

func (r *PostgresScheduleRepository) List(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*domain.Schedule, error) {
	var models []ScheduleModel
	query := r.db.WithContext(ctx)

	if tenant != "" {
		query = query.Where("tenant = ?", tenant)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	query = query.Order("updated_at DESC").Limit(limit).Offset(offset)

	if err := query.Find(&models).Error; err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}

	schedules := make([]*domain.Schedule, len(models))
	for i, model := range models {
		schedules[i] = model.ToDomain()
	}

	return schedules, nil
}

func (r *PostgresScheduleRepository) Delete(ctx context.Context, id int64) error {
	result := r.db.WithContext(ctx).Delete(&ScheduleModel{}, id)
	if result.Error != nil {
		return fmt.Errorf("failed to delete schedule: %w", result.Error)
	}
	return nil
}

func (r *PostgresScheduleRepository) ListActiveByTenant(ctx context.Context, tenant string) ([]*domain.Schedule, error) {
	var models []ScheduleModel
	if err := r.db.WithContext(ctx).Where("tenant = ? AND status = ?", tenant, domain.ScheduleStatusActive).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("failed to list active schedules by tenant: %w", err)
	}

	schedules := make([]*domain.Schedule, len(models))
	for i, model := range models {
		schedules[i] = model.ToDomain()
	}

	return schedules, nil
}
