package domain

import (
	"context"
	"time"
)

// SchedulerPort defines the interface for scheduling tasks to be enqueued
type SchedulerPort interface {
	EnqueueHTTP(ctx context.Context, schedule *Schedule, executionID int64, sourceType string) error
}

// Clock interface for time operations (for testing purposes)
type Clock interface {
	Now() time.Time
}

// StandardClock implements the Clock interface using standard time functions
type StandardClock struct{}

func (c *StandardClock) Now() time.Time {
	return time.Now()
}

// Signer interface for HMAC signing of payloads
type Signer interface {
	Sign(payload []byte) (string, error)
	Verify(payload []byte, signature string) bool
}
