package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hinha/go-scheduler/internal/domain"
)

// MockExecutionRepository is a mock implementation of domain.ExecutionRepository
type MockExecutionRepository struct {
	CreateFunc           func(ctx context.Context, execution *domain.Execution) error
	UpdateFunc           func(ctx context.Context, execution *domain.Execution) error
	FindByIDFunc         func(ctx context.Context, id int64) (*domain.Execution, error)
	ListByScheduleIDFunc func(ctx context.Context, scheduleID int64, limit, offset int) ([]*domain.Execution, error)
	CountByScheduleIDFunc func(ctx context.Context, scheduleID int64) (int64, error)
}

func (m *MockExecutionRepository) Create(ctx context.Context, execution *domain.Execution) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, execution)
	}
	return nil
}

func (m *MockExecutionRepository) Update(ctx context.Context, execution *domain.Execution) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, execution)
	}
	return nil
}

func (m *MockExecutionRepository) FindByID(ctx context.Context, id int64) (*domain.Execution, error) {
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockExecutionRepository) ListByScheduleID(ctx context.Context, scheduleID int64, limit, offset int) ([]*domain.Execution, error) {
	if m.ListByScheduleIDFunc != nil {
		return m.ListByScheduleIDFunc(ctx, scheduleID, limit, offset)
	}
	return nil, nil
}

func (m *MockExecutionRepository) CountByScheduleID(ctx context.Context, scheduleID int64) (int64, error) {
	if m.CountByScheduleIDFunc != nil {
		return m.CountByScheduleIDFunc(ctx, scheduleID)
	}
	return 0, nil
}

// MockSchedulerPort is a mock implementation of domain.SchedulerPort
type MockSchedulerPort struct {
	EnqueueHTTPFunc func(ctx context.Context, schedule *domain.Schedule, executionID int64, sourceType string) error
}

func (m *MockSchedulerPort) EnqueueHTTP(ctx context.Context, schedule *domain.Schedule, executionID int64, sourceType string) error {
	if m.EnqueueHTTPFunc != nil {
		return m.EnqueueHTTPFunc(ctx, schedule, executionID, sourceType)
	}
	return nil
}

func TestRunNowScheduleUsecase_Execute(t *testing.T) {
	fixedTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		scheduleID    int64
		mockSchedule  *MockScheduleRepository
		mockExecution *MockExecutionRepository
		mockScheduler *MockSchedulerPort
		mockClock     *MockClock
		wantErr       bool
		errMsg        string
	}{
		{
			name:       "successful run now",
			scheduleID: 1,
			mockSchedule: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:         id,
						Tenant:     "test-tenant",
						Name:       "test-schedule",
						Cron:       "0 * * * *",
						TargetType: "HTTP",
						HTTPMethod: "POST",
						HTTPURL:    "https://example.com/webhook",
						Status:     domain.ScheduleStatusActive,
					}, nil
				},
			},
			mockExecution: &MockExecutionRepository{
				CreateFunc: func(ctx context.Context, execution *domain.Execution) error {
					if execution.ScheduleID != 1 {
						t.Errorf("Expected ScheduleID to be 1, got %d", execution.ScheduleID)
					}
					if execution.Status != domain.ExecutionStatusEnqueued {
						t.Errorf("Expected Status to be ENQUEUED, got %s", execution.Status)
					}
					if execution.Attempt != 1 {
						t.Errorf("Expected Attempt to be 1, got %d", execution.Attempt)
					}
					if execution.SourceType != domain.ExecutionSourceTypeManual {
						t.Errorf("Expected SourceType to be manual, got %s", execution.SourceType)
					}
					if !execution.EnqueuedAt.Equal(fixedTime) {
						t.Errorf("Expected EnqueuedAt to be %v, got %v", fixedTime, execution.EnqueuedAt)
					}
					return nil
				},
			},
			mockScheduler: &MockSchedulerPort{
				EnqueueHTTPFunc: func(ctx context.Context, schedule *domain.Schedule, executionID int64, sourceType string) error {
					if sourceType != domain.ExecutionSourceTypeManual {
						t.Errorf("Expected sourceType to be manual, got %s", sourceType)
					}
					return nil
				},
			},
			mockClock: &MockClock{
				NowFunc: func() time.Time {
					return fixedTime
				},
			},
			wantErr: false,
		},
		{
			name:       "schedule not found",
			scheduleID: 999,
			mockSchedule: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return nil, domain.ErrNotFound
				},
			},
			mockExecution: &MockExecutionRepository{},
			mockScheduler: &MockSchedulerPort{},
			mockClock:     &MockClock{},
			wantErr:       true,
			errMsg:        "schedule not found",
		},
		{
			name:       "execution creation fails",
			scheduleID: 1,
			mockSchedule: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:         id,
						Tenant:     "test-tenant",
						Name:       "test-schedule",
						Status:     domain.ScheduleStatusActive,
					}, nil
				},
			},
			mockExecution: &MockExecutionRepository{
				CreateFunc: func(ctx context.Context, execution *domain.Execution) error {
					return errors.New("database error")
				},
			},
			mockScheduler: &MockSchedulerPort{},
			mockClock: &MockClock{
				NowFunc: func() time.Time {
					return fixedTime
				},
			},
			wantErr: true,
			errMsg:  "failed to create execution record",
		},
		{
			name:       "enqueue fails",
			scheduleID: 1,
			mockSchedule: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:         id,
						Tenant:     "test-tenant",
						Name:       "test-schedule",
						Status:     domain.ScheduleStatusActive,
					}, nil
				},
			},
			mockExecution: &MockExecutionRepository{
				CreateFunc: func(ctx context.Context, execution *domain.Execution) error {
					return nil
				},
			},
			mockScheduler: &MockSchedulerPort{
				EnqueueHTTPFunc: func(ctx context.Context, schedule *domain.Schedule, executionID int64, sourceType string) error {
					return errors.New("queue error")
				},
			},
			mockClock: &MockClock{
				NowFunc: func() time.Time {
					return fixedTime
				},
			},
			wantErr: true,
			errMsg:  "failed to enqueue HTTP task",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewRunNowScheduleUsecase(tt.mockSchedule, tt.mockExecution, tt.mockScheduler, tt.mockClock)
			err := uc.Execute(context.Background(), tt.scheduleID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error containing '%s', got nil", tt.errMsg)
					return
				}
				if tt.errMsg != "" && !contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got %v", err)
				}
			}
		})
	}
}
