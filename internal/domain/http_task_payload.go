package domain

// HTTPTaskPayload represents the payload for HTTP tasks processed by Asynq workers
type HTTPTaskPayload struct {
	ScheduleID     int64             `json:"schedule_id"`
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
