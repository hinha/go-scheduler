package logger

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/hinha/go-scheduler/pkg/crypto"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// sanitizeHeaders filters out sensitive headers before logging
// This prevents credentials and tokens from being logged in plain text
// Note: CodeQL may flag this as potentially logging sensitive data, but we explicitly
// filter sensitive headers (Authorization, Cookie, API keys, etc.) to prevent credential leakage.
// The remaining headers are safe to log for debugging purposes.
func sanitizeHeaders(headers map[string][]string) map[string]interface{} {
	sanitized := make(map[string]interface{})
	sensitiveHeaders := map[string]bool{
		"authorization":       true,
		"cookie":              true,
		"set-cookie":          true,
		"x-api-key":           true,
		"x-auth-token":        true,
		"proxy-authorization": true,
	}

	for key, values := range headers {
		// Skip sensitive headers to prevent credential leakage
		if sensitiveHeaders[strings.ToLower(key)] {
			continue
		}
		if len(values) == 1 {
			sanitized[key] = values[0]
		} else {
			sanitized[key] = values
		}
	}

	return sanitized
}

// EchoMiddleware returns a middleware that logs HTTP requests using Zap
func EchoMiddleware(logger *zap.Logger, encryptionKey string, enableEncryption bool) echo.MiddlewareFunc {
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

			// Capture headers (excluding sensitive ones to prevent credential leakage)
			// Note: headers are already sanitized by sanitizeHeaders() which filters out
			// Authorization, Cookie, and other sensitive headers to prevent credential leakage
			headers := sanitizeHeaders(req.Header)

			var responseBody map[string]interface{}
			bodyWriter := &responseBodyWriter{
				body:           bytes.NewBufferString(""),
				ResponseWriter: res.Writer,
			}
			res.Writer = bodyWriter

			// Process request
			err := next(c)

			// Parse response body after handler executed
			if bodyWriter.body.Len() > 0 {
				_ = json.Unmarshal(bodyWriter.body.Bytes(), &responseBody)
			}
			if responseBody == nil {
				responseBody = make(map[string]interface{})
			}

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

			// Encrypt request and response bodies if encryption is enabled
			var requestField, responseField, headerField interface{}
			if enableEncryption && encryptionKey != "" {
				// Convert request body to JSON string and encrypt
				if len(requestBody) > 0 {
					reqJSON, _ := json.Marshal(requestBody)
					encryptedReq, err := crypto.Encrypt(string(reqJSON), encryptionKey)
					if err == nil {
						requestField = encryptedReq
					} else {
						requestField = requestBody
					}
				} else {
					requestField = requestBody
				}

				// Convert response body to JSON string and encrypt
				if len(responseBody) > 0 {
					respJSON, _ := json.Marshal(responseBody)
					encryptedResp, err := crypto.Encrypt(string(respJSON), encryptionKey)
					if err == nil {
						responseField = encryptedResp
					} else {
						responseField = responseBody
					}
				} else {
					responseField = responseBody
				}

				if len(headers) > 0 {
					headerJSON, _ := json.Marshal(headers)
					encryptedResp, err := crypto.Encrypt(string(headerJSON), encryptionKey)
					if err == nil {
						headerField = encryptedResp
					} else {
						headerField = headers
					}
				} else {
					headerField = headers
				}
			} else {
				requestField = requestBody
				responseField = responseBody
			}

			// Log the request with the specified format
			fields := []zap.Field{
				zap.String("duration", duration.String()),
				zap.String("host", req.Host),
				zap.String("ip_address", c.RealIP()),
				zap.String("method", req.Method),
				zap.String("path", req.URL.Path),
				zap.Any("request", requestField),
				zap.Any("header", headerField),
				zap.Any("response", responseField),
				zap.Int("status_code", statusCode),
				zap.String("time", endTime),
				zap.String("timestamp", timestamp),
			}

			// Add an encryption status field if enabled
			if enableEncryption && encryptionKey != "" {
				fields = append(fields, zap.Bool("encrypted", true))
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

// responseBodyWriter wraps http.ResponseWriter to capture response body and status code.
// Side effects: intercepts Write and WriteHeader to log response data.
// Errors: none; panics if underlying ResponseWriter is nil.
type responseBodyWriter struct {
	ResponseWriter http.ResponseWriter
	body           *bytes.Buffer
	statusCode     int
}

func (w *responseBodyWriter) Header() http.Header {
	return w.ResponseWriter.Header()
}

func (w *responseBodyWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *responseBodyWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}
