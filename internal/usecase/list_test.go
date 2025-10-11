package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hinha/go-scheduler/internal/domain"
)

func TestListSchedulesUsecase_Execute(t *testing.T) {
	tests := []struct {
		name     string
		tenant   string
		status   string
		tags     []string
		limit    int
		offset   int
		mockRepo *MockScheduleRepository
		wantErr  bool
		errMsg   string
	}{
		{
			name:   "successful list with no filters",
			tenant: "test-tenant",
			status: "",
			tags:   nil,
			limit:  10,
			offset: 0,
			mockRepo: &MockScheduleRepository{
				ListFunc: func(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*domain.Schedule, error) {
					return []*domain.Schedule{
						{
							ID:     1,
							Tenant: tenant,
							Name:   "schedule-1",
							Status: domain.ScheduleStatusActive,
						},
						{
							ID:     2,
							Tenant: tenant,
							Name:   "schedule-2",
							Status: domain.ScheduleStatusPaused,
						},
					}, nil
				},
			},
			wantErr: false,
		},
		{
			name:   "successful list with status filter",
			tenant: "test-tenant",
			status: domain.ScheduleStatusActive,
			tags:   nil,
			limit:  10,
			offset: 0,
			mockRepo: &MockScheduleRepository{
				ListFunc: func(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*domain.Schedule, error) {
					if status != domain.ScheduleStatusActive {
						t.Errorf("Expected status filter to be ACTIVE, got %s", status)
					}
					return []*domain.Schedule{
						{
							ID:     1,
							Tenant: tenant,
							Name:   "schedule-1",
							Status: domain.ScheduleStatusActive,
						},
					}, nil
				},
			},
			wantErr: false,
		},
		{
			name:   "successful list with tags filter",
			tenant: "test-tenant",
			status: "",
			tags:   []string{"important", "daily"},
			limit:  10,
			offset: 0,
			mockRepo: &MockScheduleRepository{
				ListFunc: func(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*domain.Schedule, error) {
					if len(tags) != 2 || tags[0] != "important" || tags[1] != "daily" {
						t.Errorf("Expected tags filter with 2 tags, got %v", tags)
					}
					return []*domain.Schedule{
						{
							ID:     1,
							Tenant: tenant,
							Name:   "schedule-1",
							Tags:   []string{"important", "daily"},
						},
					}, nil
				},
			},
			wantErr: false,
		},
		{
			name:   "successful list with pagination",
			tenant: "test-tenant",
			status: "",
			tags:   nil,
			limit:  5,
			offset: 10,
			mockRepo: &MockScheduleRepository{
				ListFunc: func(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*domain.Schedule, error) {
					if limit != 5 {
						t.Errorf("Expected limit to be 5, got %d", limit)
					}
					if offset != 10 {
						t.Errorf("Expected offset to be 10, got %d", offset)
					}
					return []*domain.Schedule{}, nil
				},
			},
			wantErr: false,
		},
		{
			name:   "repository error",
			tenant: "test-tenant",
			status: "",
			tags:   nil,
			limit:  10,
			offset: 0,
			mockRepo: &MockScheduleRepository{
				ListFunc: func(ctx context.Context, tenant string, status string, tags []string, limit, offset int) ([]*domain.Schedule, error) {
					return nil, errors.New("database error")
				},
			},
			wantErr: true,
			errMsg:  "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewListSchedulesUsecase(tt.mockRepo)
			result, err := uc.Execute(context.Background(), tt.tenant, tt.status, tt.tags, tt.limit, tt.offset)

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
				if result == nil {
					t.Errorf("Expected non-nil result")
				}
			}
		})
	}
}

func TestListExecutionsUsecase_Execute(t *testing.T) {
	tests := []struct {
		name          string
		scheduleID    int64
		limit         int
		offset        int
		mockRepo      *MockExecutionRepository
		expectedCount int
		wantErr       bool
		errMsg        string
	}{
		{
			name:       "successful list",
			scheduleID: 1,
			limit:      10,
			offset:     0,
			mockRepo: &MockExecutionRepository{
				ListByScheduleIDFunc: func(ctx context.Context, scheduleID int64, limit, offset int) ([]*domain.Execution, error) {
					return []*domain.Execution{
						{
							ID:         1,
							ScheduleID: scheduleID,
							Status:     domain.ExecutionStatusSucceeded,
							EnqueuedAt: time.Now(),
						},
						{
							ID:         2,
							ScheduleID: scheduleID,
							Status:     domain.ExecutionStatusFailed,
							EnqueuedAt: time.Now(),
						},
					}, nil
				},
			},
			expectedCount: 2,
			wantErr:       false,
		},
		{
			name:       "successful list with pagination",
			scheduleID: 1,
			limit:      5,
			offset:     10,
			mockRepo: &MockExecutionRepository{
				ListByScheduleIDFunc: func(ctx context.Context, scheduleID int64, limit, offset int) ([]*domain.Execution, error) {
					if limit != 5 {
						t.Errorf("Expected limit to be 5, got %d", limit)
					}
					if offset != 10 {
						t.Errorf("Expected offset to be 10, got %d", offset)
					}
					return []*domain.Execution{}, nil
				},
			},
			expectedCount: 0,
			wantErr:       false,
		},
		{
			name:       "empty result",
			scheduleID: 999,
			limit:      10,
			offset:     0,
			mockRepo: &MockExecutionRepository{
				ListByScheduleIDFunc: func(ctx context.Context, scheduleID int64, limit, offset int) ([]*domain.Execution, error) {
					return []*domain.Execution{}, nil
				},
			},
			expectedCount: 0,
			wantErr:       false,
		},
		{
			name:       "repository error",
			scheduleID: 1,
			limit:      10,
			offset:     0,
			mockRepo: &MockExecutionRepository{
				ListByScheduleIDFunc: func(ctx context.Context, scheduleID int64, limit, offset int) ([]*domain.Execution, error) {
					return nil, errors.New("database error")
				},
			},
			wantErr: true,
			errMsg:  "database error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc := NewListExecutionsUsecase(tt.mockRepo)
			result, err := uc.Execute(context.Background(), tt.scheduleID, tt.limit, tt.offset)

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
				if result == nil {
					t.Errorf("Expected non-nil result")
				}
				if len(result) != tt.expectedCount {
					t.Errorf("Expected %d results, got %d", tt.expectedCount, len(result))
				}
			}
		})
	}
}
