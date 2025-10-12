package postgres

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DurationInterval is a custom type to handle PostgreSQL INTERVAL to time.Duration conversion
type DurationInterval struct {
	time.Duration
}

// Scan implements the sql.Scanner interface for PostgreSQL INTERVAL
func (di *DurationInterval) Scan(value interface{}) error {
	if value == nil {
		di.Duration = 0
		return nil
	}

	switch v := value.(type) {
	case time.Duration:
		di.Duration = v
		return nil
	case string:
		// Parse PostgreSQL interval string format (like "00:00:00")
		parts := strings.Split(v, ":")
		if len(parts) == 3 {
			hours, err := strconv.Atoi(parts[0])
			if err != nil {
				return err
			}
			minutes, err := strconv.Atoi(parts[1])
			if err != nil {
				return err
			}
			secondsStr := parts[2]
			// Handle seconds with decimal part (e.g., "00:00:30.5")
			secondParts := strings.Split(secondsStr, ".")
			seconds, err := strconv.Atoi(secondParts[0])
			if err != nil {
				return err
			}

			totalDuration := time.Hour*time.Duration(hours) +
				time.Minute*time.Duration(minutes) +
				time.Second*time.Duration(seconds)

			// Handle fractional seconds if present
			if len(secondParts) > 1 {
				fraction := secondParts[1]
				if len(fraction) > 9 {
					fraction = fraction[:9] // Limit to nanosecond precision
				}
				nanos, err := strconv.ParseInt(fraction, 10, 64)
				if err == nil {
					// Adjust for the length of the fraction to get proper nanosecond value
					for len(fraction) < 9 {
						nanos *= 10
						fraction += "0"
					}
					totalDuration += time.Nanosecond * time.Duration(nanos)
				}
			}

			di.Duration = totalDuration
			return nil
		}
		// If not in HH:MM:SS format, try parsing as a duration string
		duration, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("cannot parse duration from string %q: %v", v, err)
		}
		di.Duration = duration
		return nil
	case []byte:
		return di.Scan(string(v))
	default:
		return fmt.Errorf("cannot scan %T to DurationInterval", value)
	}
}

// Value implements the driver.Valuer interface
func (di DurationInterval) Value() (driver.Value, error) {
	return di.Duration, nil
}
