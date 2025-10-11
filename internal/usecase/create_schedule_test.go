package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hinha/go-scheduler/internal/domain"
)

// MockScheduleRepository is a mock implementation of domain.ScheduleRepository
type MockScheduleRepository struct {
	CreateFunc              func(ctx context.Context, schedule *domain.Schedule) error
	UpdateFunc              func(ctx context.Context, schedule *domain.Schedule) error
	FindByIDFunc            func(ctx context.Context, id int64) (*domain.Schedule, error)
	FindByTenantAndNameFunc func(ctx context.Context, tenant, name string) (*domain.Schedule, error)
	ListFunc                func(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*domain.Schedule, error)
	DeleteFunc              func(ctx context.Context, id int64) error
	ListActiveByTenantFunc  func(ctx context.Context, tenant string) ([]*domain.Schedule, error)
}

func (m *MockScheduleRepository) Create(ctx context.Context, schedule *domain.Schedule) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, schedule)
	}
	return nil
}

func (m *MockScheduleRepository) Update(ctx context.Context, schedule *domain.Schedule) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, schedule)
	}
	return nil
}

func (m *MockScheduleRepository) FindByID(ctx context.Context, id int64) (*domain.Schedule, error) {
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *MockScheduleRepository) FindByTenantAndName(ctx context.Context, tenant, name string) (*domain.Schedule, error) {
	if m.FindByTenantAndNameFunc != nil {
		return m.FindByTenantAndNameFunc(ctx, tenant, name)
	}
	return nil, domain.ErrNotFound
}

func (m *MockScheduleRepository) List(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*domain.Schedule, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, tenant, status, tags, limit, offset)
	}
	return nil, nil
}

func (m *MockScheduleRepository) Delete(ctx context.Context, id int64) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id)
	}
	return nil
}

func (m *MockScheduleRepository) ListActiveByTenant(ctx context.Context, tenant string) ([]*domain.Schedule, error) {
	if m.ListActiveByTenantFunc != nil {
		return m.ListActiveByTenantFunc(ctx, tenant)
	}
	return nil, nil
}

// MockClock is a mock implementation of domain.Clock
type MockClock struct {
	NowFunc func() time.Time
}

func (m *MockClock) Now() time.Time {
	if m.NowFunc != nil {
		return m.NowFunc()
	}
	return time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
}

func TestCreateScheduleUsecase_Execute(t *testing.T) {
	fixedTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		schedule  *domain.Schedule
		mockRepo  *MockScheduleRepository
		mockClock *MockClock
		wantErr   bool
		errMsg    string
	}{
		{
			name: "successful creation with defaults",
			schedule: &domain.Schedule{
				Tenant:     "test-tenant",
				Name:       "test-schedule",
				Cron:       "0 * * * *", // Valid cron expression
				TargetType: "HTTP",
				HTTPMethod: "POST",
				HTTPURL:    "https://example.com/webhook",
			},
			mockRepo: &MockScheduleRepository{
				FindByTenantAndNameFunc: func(ctx context.Context, tenant, name string) (*domain.Schedule, error) {
					return nil, domain.ErrNotFound
				},
				CreateFunc: func(ctx context.Context, schedule *domain.Schedule) error {
					// Verify defaults are set
					if schedule.Queue != "default" {
						t.Errorf("Expected Queue to be 'default', got '%s'", schedule.Queue)
					}
					if schedule.MaxRetry != 5 {
						t.Errorf("Expected MaxRetry to be 5, got %d", schedule.MaxRetry)
					}
					if schedule.AttemptTimeout != 60*time.Second {
						t.Errorf("Expected AttemptTimeout to be 60s, got %v", schedule.AttemptTimeout)
					}
					if schedule.BackoffStrategy != domain.BackoffExponential {
						t.Errorf("Expected BackoffStrategy to be 'exponential', got '%s'", schedule.BackoffStrategy)
					}
					if schedule.Status != domain.ScheduleStatusActive {
						t.Errorf("Expected Status to be 'ACTIVE', got '%s'", schedule.Status)
					}
					if !schedule.CreatedAt.Equal(fixedTime) {
						t.Errorf("Expected CreatedAt to be %v, got %v", fixedTime, schedule.CreatedAt)
					}
					if !schedule.UpdatedAt.Equal(fixedTime) {
						t.Errorf("Expected UpdatedAt to be %v, got %v", fixedTime, schedule.UpdatedAt)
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
			name: "invalid cron expression",
			schedule: &domain.Schedule{
				Tenant:     "test-tenant",
				Name:       "test-schedule",
				Cron:       "invalid cron",
				TargetType: "HTTP",
				HTTPMethod: "POST",
				HTTPURL:    "https://example.com/webhook",
			},
			mockRepo:  &MockScheduleRepository{},
			mockClock: &MockClock{},
			wantErr:   true,
			errMsg:    "invalid cron expression",
		},
		{
			name: "duplicate schedule name for tenant",
			schedule: &domain.Schedule{
				Tenant:     "test-tenant",
				Name:       "existing-schedule",
				Cron:       "0 * * * *",
				TargetType: "HTTP",
				HTTPMethod: "POST",
				HTTPURL:    "https://example.com/webhook",
			},
			mockRepo: &MockScheduleRepository{
				FindByTenantAndNameFunc: func(ctx context.Context, tenant, name string) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:     1,
						Tenant: tenant,
						Name:   name,
					}, nil
				},
			},
			mockClock: &MockClock{},
			wantErr:   true,
			errMsg:    "already exists",
		},
		{
			name: "repository error on create",
			schedule: &domain.Schedule{
				Tenant:     "test-tenant",
				Name:       "test-schedule",
				Cron:       "0 * * * *",
				TargetType: "HTTP",
				HTTPMethod: "POST",
				HTTPURL:    "https://example.com/webhook",
			},
			mockRepo: &MockScheduleRepository{
				FindByTenantAndNameFunc: func(ctx context.Context, tenant, name string) (*domain.Schedule, error) {
					return nil, domain.ErrNotFound
				},
				CreateFunc: func(ctx context.Context, schedule *domain.Schedule) error {
					return errors.New("database error")
				},
			},
			mockClock: &MockClock{
				NowFunc: func() time.Time {
					return fixedTime
				},
			},
			wantErr: true,
			errMsg:  "database error",
		},
		{
			name: "unique window less than 1 second is adjusted",
			schedule: &domain.Schedule{
				Tenant:       "test-tenant",
				Name:         "test-schedule",
				Cron:         "0 * * * *",
				TargetType:   "HTTP",
				HTTPMethod:   "POST",
				HTTPURL:      "https://example.com/webhook",
				UniqueWindow: 500 * time.Millisecond,
			},
			mockRepo: &MockScheduleRepository{
				FindByTenantAndNameFunc: func(ctx context.Context, tenant, name string) (*domain.Schedule, error) {
					return nil, domain.ErrNotFound
				},
				CreateFunc: func(ctx context.Context, schedule *domain.Schedule) error {
					if schedule.UniqueWindow != time.Second {
						t.Errorf("Expected UniqueWindow to be adjusted to 1s, got %v", schedule.UniqueWindow)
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewCreateScheduleUsecase(tt.mockRepo, tt.mockClock)
			err := uc.Execute(context.Background(), tt.schedule)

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

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
