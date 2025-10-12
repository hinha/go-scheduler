package domain

// HTTPTaskPayload represents the payload for HTTP tasks processed by Asynq workers
type HTTPTaskPayload struct {
	ScheduleID     string            `json:"schedule_id"`
	JobID          string            `json:"job_id"`
	RefId          int64             `json:"ref_id"`
	ExecutionID    int64             `json:"execution_id"`
	Tenant         string            `json:"tenant"`
	URL            string            `json:"url"`
	Method         string            `json:"method"`
	Headers        map[string]string `json:"headers"`
	Body           map[string]any    `json:"body"`
	Timeout        int               `json:"timeout"` // in seconds
	IdempotencyKey string            `json:"idempotency_key"`
	SourceType     string            `json:"source_type"` // cron or manual
}
