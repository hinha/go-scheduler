package domain

import (
	"time"
)

// Schedule represents a scheduled task
type Schedule struct {
	ID              int64             `json:"id"`
	UUID            string            `json:"uuid"`
	Tenant          string            `json:"tenant"`
	Name            string            `json:"name"`
	Cron            string            `json:"cron"`
	Timezone        string            `json:"timezone"`
	TargetType      string            `json:"target_type"`
	HTTPMethod      string            `json:"http_method"`
	HTTPURL         string            `json:"http_url"`
	HTTPHeaders     map[string]string `json:"http_headers"`
	HTTPBody        map[string]any    `json:"http_body" swaggertype:"object"`
	Queue           string            `json:"queue"`
	MaxRetry        int               `json:"max_retry"`
	AttemptTimeout  time.Duration     `json:"attempt_timeout"`
	BackoffStrategy string            `json:"backoff"` // exponential or const
	UniqueWindow    time.Duration     `json:"unique_window"`
	Status          string            `json:"status"` // ACTIVE or PAUSED
	Tags            []string          `json:"tags"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// ScheduleStatus constants
const (
	ScheduleStatusActive = "ACTIVE"
	ScheduleStatusPaused = "PAUSED"
)

// BackoffStrategy constants
const (
	BackoffExponential = "exponential"
	BackoffConstant    = "const"
)
