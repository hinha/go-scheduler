package postgres

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/hinha/go-scheduler/internal/domain"
	"github.com/lib/pq"
)

// ScheduleModel represents the schedule table model for GORM
type ScheduleModel struct {
	ID              int64          `gorm:"primaryKey;column:id"`
	Tenant          string         `gorm:"column:tenant;not null"`
	Name            string         `gorm:"column:name;not null"`
	Cron            string         `gorm:"column:cron;not null"`
	Timezone        string         `gorm:"column:tz;not null;default:UTC"`
	TargetType      string         `gorm:"column:target_type;not null;default:HTTP"`
	HTTPMethod      string         `gorm:"column:http_method"`
	HTTPURL         string         `gorm:"column:http_url"`
	HTTPHeaders     JSONB          `gorm:"column:http_headers;type:jsonb"`
	HTTPBody        []byte         `gorm:"column:http_body;type:bytea"`
	Queue           string         `gorm:"column:queue;not null;default:default"`
	MaxRetry        int            `gorm:"column:max_retry;not null;default:5"`
	AttemptTimeout  int64          `gorm:"column:attempt_timeout;not null;default:60000000000"` // stored as nanoseconds
	BackoffStrategy string         `gorm:"column:backoff;not null;default:exponential"`
	UniqueWindow    int64          `gorm:"column:unique_window"` // stored as nanoseconds
	Status          string         `gorm:"column:status;not null;default:ACTIVE"`
	Tags            pq.StringArray `gorm:"column:tags;type:text[]"`
	CreatedAt       time.Time      `gorm:"column:created_at;not null;default:now()"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;not null;default:now()"`
}

// TableName specifies the table name for ScheduleModel
func (ScheduleModel) TableName() string {
	return "schedules"
}

// ExecutionModel represents the execution table model for GORM
type ExecutionModel struct {
	ID             int64      `gorm:"primaryKey;column:id"`
	ScheduleID     int64      `gorm:"column:schedule_id;not null"`
	EnqueuedAt     time.Time  `gorm:"column:enqueued_at;not null"`
	StartedAt      *time.Time `gorm:"column:started_at"`
	FinishedAt     *time.Time `gorm:"column:finished_at"`
	Status         string     `gorm:"column:status;not null"`
	Attempt        int        `gorm:"column:attempt;not null"`
	HTTPCode       int        `gorm:"column:http_code"`
	HTTPDurationMs int        `gorm:"column:http_duration_ms"`
	ResponseBody   []byte     `gorm:"column:response_body;type:bytea"`
	ErrorMsg       string     `gorm:"column:error_msg"`
	WorkerID       string     `gorm:"column:worker_id"`
	TraceID        string     `gorm:"column:trace_id"`
	SourceType     string     `gorm:"column:source_type;not null"`
}

// TableName specifies the table name for ExecutionModel
func (ExecutionModel) TableName() string {
	return "executions"
}

// JSONB is a custom type for handling JSONB columns
type JSONB map[string]string

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// ToDomain converts ScheduleModel to domain.Schedule
func (m *ScheduleModel) ToDomain() *domain.Schedule {
	return &domain.Schedule{
		ID:              m.ID,
		Tenant:          m.Tenant,
		Name:            m.Name,
		Cron:            m.Cron,
		Timezone:        m.Timezone,
		TargetType:      m.TargetType,
		HTTPMethod:      m.HTTPMethod,
		HTTPURL:         m.HTTPURL,
		HTTPHeaders:     map[string]string(m.HTTPHeaders),
		HTTPBody:        m.HTTPBody,
		Queue:           m.Queue,
		MaxRetry:        m.MaxRetry,
		AttemptTimeout:  time.Duration(m.AttemptTimeout),
		BackoffStrategy: m.BackoffStrategy,
		UniqueWindow:    time.Duration(m.UniqueWindow),
		Status:          m.Status,
		Tags:            []string(m.Tags),
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

// FromDomain converts domain.Schedule to ScheduleModel
func (m *ScheduleModel) FromDomain(s *domain.Schedule) {
	m.ID = s.ID
	m.Tenant = s.Tenant
	m.Name = s.Name
	m.Cron = s.Cron
	m.Timezone = s.Timezone
	m.TargetType = s.TargetType
	m.HTTPMethod = s.HTTPMethod
	m.HTTPURL = s.HTTPURL
	m.HTTPHeaders = JSONB(s.HTTPHeaders)
	m.HTTPBody = s.HTTPBody
	m.Queue = s.Queue
	m.MaxRetry = s.MaxRetry
	m.AttemptTimeout = int64(s.AttemptTimeout)
	m.BackoffStrategy = s.BackoffStrategy
	m.UniqueWindow = int64(s.UniqueWindow)
	m.Status = s.Status
	m.Tags = pq.StringArray(s.Tags)
	m.CreatedAt = s.CreatedAt
	m.UpdatedAt = s.UpdatedAt
}

// ToDomain converts ExecutionModel to domain.Execution
func (m *ExecutionModel) ToDomain() *domain.Execution {
	return &domain.Execution{
		ID:             m.ID,
		ScheduleID:     m.ScheduleID,
		EnqueuedAt:     m.EnqueuedAt,
		StartedAt:      m.StartedAt,
		FinishedAt:     m.FinishedAt,
		Status:         m.Status,
		Attempt:        m.Attempt,
		HTTPCode:       m.HTTPCode,
		HTTPDurationMs: m.HTTPDurationMs,
		ResponseBody:   m.ResponseBody,
		ErrorMsg:       m.ErrorMsg,
		WorkerID:       m.WorkerID,
		TraceID:        m.TraceID,
		SourceType:     m.SourceType,
	}
}

// FromDomain converts domain.Execution to ExecutionModel
func (m *ExecutionModel) FromDomain(e *domain.Execution) {
	m.ID = e.ID
	m.ScheduleID = e.ScheduleID
	m.EnqueuedAt = e.EnqueuedAt
	m.StartedAt = e.StartedAt
	m.FinishedAt = e.FinishedAt
	m.Status = e.Status
	m.Attempt = e.Attempt
	m.HTTPCode = e.HTTPCode
	m.HTTPDurationMs = e.HTTPDurationMs
	m.ResponseBody = e.ResponseBody
	m.ErrorMsg = e.ErrorMsg
	m.WorkerID = e.WorkerID
	m.TraceID = e.TraceID
	m.SourceType = e.SourceType
}
