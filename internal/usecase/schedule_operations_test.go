package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hinha/go-scheduler/internal/domain"
)

func TestPauseScheduleUsecase_Execute(t *testing.T) {
	fixedTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	createdTime := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		scheduleID int64
		mockRepo   *MockScheduleRepository
		mockClock  *MockClock
		wantErr    bool
		errMsg     string
	}{
		{
			name:       "successful pause",
			scheduleID: 1,
			mockRepo: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:        id,
						Tenant:    "test-tenant",
						Name:      "test-schedule",
						Status:    domain.ScheduleStatusActive,
						CreatedAt: createdTime,
						UpdatedAt: createdTime,
					}, nil
				},
				UpdateFunc: func(ctx context.Context, schedule *domain.Schedule) error {
					if schedule.Status != domain.ScheduleStatusPaused {
						t.Errorf("Expected Status to be PAUSED, got %s", schedule.Status)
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
			name:       "schedule not found",
			scheduleID: 999,
			mockRepo: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return nil, domain.ErrNotFound
				},
			},
			mockClock: &MockClock{},
			wantErr:   true,
			errMsg:    "schedule not found",
		},
		{
			name:       "update fails",
			scheduleID: 1,
			mockRepo: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:     id,
						Status: domain.ScheduleStatusActive,
					}, nil
				},
				UpdateFunc: func(ctx context.Context, schedule *domain.Schedule) error {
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewPauseScheduleUsecase(tt.mockRepo, tt.mockClock)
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

func TestResumeScheduleUsecase_Execute(t *testing.T) {
	fixedTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	createdTime := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		scheduleID int64
		mockRepo   *MockScheduleRepository
		mockClock  *MockClock
		wantErr    bool
		errMsg     string
	}{
		{
			name:       "successful resume",
			scheduleID: 1,
			mockRepo: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:        id,
						Tenant:    "test-tenant",
						Name:      "test-schedule",
						Status:    domain.ScheduleStatusPaused,
						CreatedAt: createdTime,
						UpdatedAt: createdTime,
					}, nil
				},
				UpdateFunc: func(ctx context.Context, schedule *domain.Schedule) error {
					if schedule.Status != domain.ScheduleStatusActive {
						t.Errorf("Expected Status to be ACTIVE, got %s", schedule.Status)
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
			name:       "schedule not found",
			scheduleID: 999,
			mockRepo: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return nil, domain.ErrNotFound
				},
			},
			mockClock: &MockClock{},
			wantErr:   true,
			errMsg:    "schedule not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewResumeScheduleUsecase(tt.mockRepo, tt.mockClock)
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

func TestUpdateScheduleUsecase_Execute(t *testing.T) {
	fixedTime := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	createdTime := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name      string
		schedule  *domain.Schedule
		mockRepo  *MockScheduleRepository
		mockClock *MockClock
		wantErr   bool
		errMsg    string
	}{
		{
			name: "successful update",
			schedule: &domain.Schedule{
				ID:         1,
				Tenant:     "test-tenant",
				Name:       "test-schedule",
				Cron:       "0 */2 * * *", // Updated cron
				TargetType: "HTTP",
				HTTPMethod: "POST",
				HTTPURL:    "https://example.com/webhook-updated",
			},
			mockRepo: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:        id,
						Tenant:    "test-tenant",
						Name:      "test-schedule",
						Cron:      "0 * * * *",
						CreatedAt: createdTime,
						UpdatedAt: createdTime,
					}, nil
				},
				UpdateFunc: func(ctx context.Context, schedule *domain.Schedule) error {
					if schedule.Cron != "0 */2 * * *" {
						t.Errorf("Expected Cron to be updated, got %s", schedule.Cron)
					}
					if !schedule.UpdatedAt.Equal(fixedTime) {
						t.Errorf("Expected UpdatedAt to be %v, got %v", fixedTime, schedule.UpdatedAt)
					}
					if !schedule.CreatedAt.Equal(createdTime) {
						t.Errorf("Expected CreatedAt to remain %v, got %v", createdTime, schedule.CreatedAt)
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
				ID:     1,
				Tenant: "test-tenant",
				Name:   "test-schedule",
				Cron:   "invalid cron",
			},
			mockRepo:  &MockScheduleRepository{},
			mockClock: &MockClock{},
			wantErr:   true,
			errMsg:    "invalid cron expression",
		},
		{
			name: "schedule not found",
			schedule: &domain.Schedule{
				ID:     999,
				Tenant: "test-tenant",
				Name:   "test-schedule",
				Cron:   "0 * * * *",
			},
			mockRepo: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return nil, domain.ErrNotFound
				},
			},
			mockClock: &MockClock{},
			wantErr:   true,
			errMsg:    "schedule not found",
		},
		{
			name: "cannot change tenant",
			schedule: &domain.Schedule{
				ID:     1,
				Tenant: "different-tenant",
				Name:   "test-schedule",
				Cron:   "0 * * * *",
			},
			mockRepo: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:        id,
						Tenant:    "test-tenant",
						Name:      "test-schedule",
						CreatedAt: createdTime,
					}, nil
				},
			},
			mockClock: &MockClock{},
			wantErr:   true,
			errMsg:    "tenant cannot be changed",
		},
		{
			name: "cannot change name",
			schedule: &domain.Schedule{
				ID:     1,
				Tenant: "test-tenant",
				Name:   "different-name",
				Cron:   "0 * * * *",
			},
			mockRepo: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:        id,
						Tenant:    "test-tenant",
						Name:      "test-schedule",
						CreatedAt: createdTime,
					}, nil
				},
			},
			mockClock: &MockClock{},
			wantErr:   true,
			errMsg:    "name cannot be changed",
		},
		{
			name: "unique window adjustment",
			schedule: &domain.Schedule{
				ID:           1,
				Tenant:       "test-tenant",
				Name:         "test-schedule",
				Cron:         "0 * * * *",
				UniqueWindow: 500 * time.Millisecond,
			},
			mockRepo: &MockScheduleRepository{
				FindByIDFunc: func(ctx context.Context, id int64) (*domain.Schedule, error) {
					return &domain.Schedule{
						ID:        id,
						Tenant:    "test-tenant",
						Name:      "test-schedule",
						CreatedAt: createdTime,
					}, nil
				},
				UpdateFunc: func(ctx context.Context, schedule *domain.Schedule) error {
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
			uc := NewUpdateScheduleUsecase(tt.mockRepo, tt.mockClock)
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
