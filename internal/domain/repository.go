package domain

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("not found")

// ScheduleRepository defines the interface for schedule persistence
type ScheduleRepository interface {
	Create(ctx context.Context, schedule *Schedule) error
	Update(ctx context.Context, schedule *Schedule) error
	FindByID(ctx context.Context, id int64) (*Schedule, error)
	FindByTenantAndName(ctx context.Context, tenant, name string) (*Schedule, error)
	List(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*Schedule, error)
	Delete(ctx context.Context, id int64) error
	ListActiveByTenant(ctx context.Context, tenant string) ([]*Schedule, error)
}

// ExecutionRepository defines the interface for execution persistence
type ExecutionRepository interface {
	Create(ctx context.Context, execution *Execution) error
	Update(ctx context.Context, execution *Execution) error
	FindByID(ctx context.Context, id int64) (*Execution, error)
	ListByScheduleID(ctx context.Context, scheduleID int64, limit, offset int) ([]*Execution, error)
	CountByScheduleID(ctx context.Context, scheduleID int64) (int64, error)
}
