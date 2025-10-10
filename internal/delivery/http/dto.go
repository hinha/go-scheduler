package http

import (
	"time"

	"github.com/hinha/go-scheduler/internal/domain"
)

// CreateScheduleRequest represents the request to create a schedule
type CreateScheduleRequest struct {
	Tenant          string            `json:"tenant" example:"acme"`
	Name            string            `json:"name" example:"Daily Report"`
	Cron            string            `json:"cron" example:"0 9 * * *"`
	Timezone        string            `json:"timezone" example:"Asia/Jakarta"`
	TargetType      string            `json:"target_type" example:"http"`
	HTTPMethod      string            `json:"http_method" example:"POST"`
	HTTPURL         string            `json:"http_url" example:"https://api.example.com/webhook"`
	HTTPHeaders     map[string]string `json:"http_headers" swaggertype:"object"`
	HTTPBody        []byte            `json:"http_body" swaggertype:"string" example:"{\\"key\\":\\"value\\"}"`
	Queue           string            `json:"queue" example:"default"`
	MaxRetry        int               `json:"max_retry" example:"3"`
	AttemptTimeout  time.Duration     `json:"attempt_timeout" swaggertype:"integer" example:"30000000000"`
	BackoffStrategy string            `json:"backoff" example:"exponential"`
	UniqueWindow    time.Duration     `json:"unique_window" swaggertype:"integer" example:"3600000000000"`
	Tags            []string          `json:"tags" example:"report,daily"`
}

// UpdateScheduleRequest represents the request to update a schedule
type UpdateScheduleRequest struct {
	Tenant          string            `json:"tenant" example:"acme"`
	Name            string            `json:"name" example:"Daily Report Updated"`
	Cron            string            `json:"cron" example:"0 10 * * *"`
	Timezone        string            `json:"timezone" example:"Asia/Jakarta"`
	TargetType      string            `json:"target_type" example:"http"`
	HTTPMethod      string            `json:"http_method" example:"POST"`
	HTTPURL         string            `json:"http_url" example:"https://api.example.com/webhook"`
	HTTPHeaders     map[string]string `json:"http_headers" swaggertype:"object"`
	HTTPBody        []byte            `json:"http_body" swaggertype:"string" example:"{\\"key\\":\\"value\\"}"`
	Queue           string            `json:"queue" example:"default"`
	MaxRetry        int               `json:"max_retry" example:"3"`
	AttemptTimeout  time.Duration     `json:"attempt_timeout" swaggertype:"integer" example:"30000000000"`
	BackoffStrategy string            `json:"backoff" example:"exponential"`
	UniqueWindow    time.Duration     `json:"unique_window" swaggertype:"integer" example:"3600000000000"`
	Tags            []string          `json:"tags" example:"report,daily"`
}

// ScheduleResponse represents the response when creating/updating a schedule
type ScheduleResponse struct {
	ID              int64             `json:"id" example:"1"`
	Tenant          string            `json:"tenant" example:"acme"`
	Name            string            `json:"name" example:"Daily Report"`
	Cron            string            `json:"cron" example:"0 9 * * *"`
	Timezone        string            `json:"timezone" example:"Asia/Jakarta"`
	TargetType      string            `json:"target_type" example:"http"`
	HTTPMethod      string            `json:"http_method" example:"POST"`
	HTTPURL         string            `json:"http_url" example:"https://api.example.com/webhook"`
	HTTPHeaders     map[string]string `json:"http_headers" swaggertype:"object"`
	HTTPBody        []byte            `json:"http_body" swaggertype:"string"`
	Queue           string            `json:"queue" example:"default"`
	MaxRetry        int               `json:"max_retry" example:"3"`
	AttemptTimeout  time.Duration     `json:"attempt_timeout" swaggertype:"integer" example:"30000000000"`
	BackoffStrategy string            `json:"backoff" example:"exponential"`
	UniqueWindow    time.Duration     `json:"unique_window" swaggertype:"integer" example:"3600000000000"`
	Status          string            `json:"status" example:"ACTIVE"`
	Tags            []string          `json:"tags"`
	CreatedAt       time.Time         `json:"created_at" example:"2025-01-01T00:00:00Z"`
	UpdatedAt       time.Time         `json:"updated_at" example:"2025-01-01T00:00:00Z"`
}

// MessageResponse represents a simple message response
type MessageResponse struct {
	Message string `json:"message" example:"Operation completed successfully"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid request body"`
}

// ListSchedulesResponse represents the response for listing schedules
type ListSchedulesResponse struct {
	Schedules []domain.Schedule `json:"schedules"`
	Limit     int               `json:"limit" example:"10"`
	Offset    int               `json:"offset" example:"0"`
}

// ListExecutionsResponse represents the response for listing executions
type ListExecutionsResponse struct {
	Executions []domain.Execution `json:"executions"`
	Limit      int                `json:"limit" example:"10"`
	Offset     int                `json:"offset" example:"0"`
}
