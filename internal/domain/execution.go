package domain

import (
	"time"
)

// Execution represents a single execution of a scheduled task
type Execution struct {
	ID             int64      `json:"id"`
	ScheduleID     int64      `json:"schedule_id"`
	EnqueuedAt     time.Time  `json:"enqueued_at"`
	StartedAt      *time.Time `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at"`
	Status         string     `json:"status"` // ENQUEUED/SUCCEEDED/FAILED/RETRIED
	Attempt        int        `json:"attempt"`
	HTTPCode       int        `json:"http_code"`
	HTTPDurationMs int        `json:"http_duration_ms"`
	ResponseBody   []byte     `json:"response_body"`
	ErrorMsg       string     `json:"error_msg"`
	WorkerID       string     `json:"worker_id"`
	TraceID        string     `json:"trace_id"`
	SourceType     string     `json:"source_type"` // cron/manual
}

// ExecutionStatus constants
const (
	ExecutionStatusEnqueued  = "ENQUEUED"
	ExecutionStatusSucceeded = "SUCCEEDED"
	ExecutionStatusFailed    = "FAILED"
	ExecutionStatusRetried   = "RETRIED"
)

// ExecutionSourceType constants
const (
	ExecutionSourceTypeCron   = "cron"
	ExecutionSourceTypeManual = "manual"
)
