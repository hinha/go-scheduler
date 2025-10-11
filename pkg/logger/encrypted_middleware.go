package logger

import (
	"bytes"
	"encoding/json"
	"io"
	"time"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// EncryptedEchoMiddleware returns a middleware that logs HTTP requests with optional encryption using Zap
func EncryptedEchoMiddleware(logger *zap.Logger, encryptionKey string, enableEncryption bool) echo.MiddlewareFunc {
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
			var requestField, responseField interface{}
			if enableEncryption && encryptionKey != "" {
				// Convert request body to JSON string and encrypt
				if len(requestBody) > 0 {
					reqJSON, _ := json.Marshal(requestBody)
					encryptedReq, err := Encrypt(string(reqJSON), encryptionKey)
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
					encryptedResp, err := Encrypt(string(respJSON), encryptionKey)
					if err == nil {
						responseField = encryptedResp
					} else {
						responseField = responseBody
					}
				} else {
					responseField = responseBody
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
				zap.String("msg", ""),
				zap.String("path", req.URL.Path),
				zap.Any("request", requestField),
				zap.Any("header", headers),
				zap.Any("response", responseField),
				zap.Int("status_code", statusCode),
				zap.String("time", endTime),
				zap.String("timestamp", timestamp),
			}

			// Add encryption status field if enabled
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
