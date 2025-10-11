package logger

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// EchoMiddleware returns a middleware that logs HTTP requests using Zap
func EchoMiddleware(logger *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			req := c.Request()
			res := c.Response()

			// Read and store request body
			var requestBody map[string]interface{}
			if req.Body != nil {
				bodyBytes, _ := io.ReadAll(req.Body)
				// Restore the body so it can be read again by the handler
				req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
				if len(bodyBytes) > 0 {
					json.Unmarshal(bodyBytes, &requestBody)
				}
			}
			if requestBody == nil {
				requestBody = make(map[string]interface{})
			}

			// Capture headers
			headers := make(map[string]interface{})
			for key, values := range req.Header {
				if len(values) == 1 {
					headers[key] = values[0]
				} else {
					headers[key] = values
				}
			}

			// Process request
			err := next(c)

			// Calculate duration
			duration := time.Since(start)

			// Determine log level based on status code
			statusCode := res.Status
			logLevel := zap.InfoLevel
			if statusCode >= 400 && statusCode < 500 {
				logLevel = zap.WarnLevel
			} else if statusCode >= 500 {
				logLevel = zap.ErrorLevel
			}

			// Format timestamp
			timestamp := start.Format("2006/01/02 15:04:05.000")
			endTime := time.Now().Format("2006/01/02 15:04:05.000")

			// Log the request with the specified format
			fields := []zap.Field{
				zap.String("duration", duration.String()),
				zap.String("host", req.Host),
				zap.String("ip_address", c.RealIP()),
				zap.String("method", req.Method),
				zap.String("msg", ""),
				zap.String("path", req.URL.Path),
				zap.Any("request", requestBody),
				zap.Any("header", headers),
				zap.Any("response", map[string]interface{}{}),
				zap.Int("status_code", statusCode),
				zap.String("time", endTime),
				zap.String("timestamp", timestamp),
			}

			// Log based on level
			switch logLevel {
			case zap.ErrorLevel:
				logger.Error("", fields...)
			case zap.WarnLevel:
				logger.Warn("", fields...)
			default:
				logger.Info("", fields...)
			}

			return err
		}
	}
}
