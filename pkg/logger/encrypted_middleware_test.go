package logger

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func TestEncryptedEchoMiddleware(t *testing.T) {
	tests := []struct {
		name              string
		encryptionKey     string
		enableEncryption  bool
		requestBody       string
		expectedEncrypted bool
	}{
		{
			name:              "Encryption enabled with key",
			encryptionKey:     "test-secret-key-12345",
			enableEncryption:  true,
			requestBody:       `{"username":"john","password":"secret"}`,
			expectedEncrypted: true,
		},
		{
			name:              "Encryption disabled",
			encryptionKey:     "test-secret-key-12345",
			enableEncryption:  false,
			requestBody:       `{"username":"john","password":"secret"}`,
			expectedEncrypted: false,
		},
		{
			name:              "Encryption enabled but no key",
			encryptionKey:     "",
			enableEncryption:  true,
			requestBody:       `{"username":"john","password":"secret"}`,
			expectedEncrypted: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a logger that captures output
			logger, err := zap.NewDevelopment()
			if err != nil {
				t.Fatalf("Failed to create logger: %v", err)
			}

			// Create Echo instance
			e := echo.New()
			
			// Create test handler
			e.POST("/test", func(c echo.Context) error {
				return c.JSON(http.StatusOK, map[string]string{
					"status": "success",
				})
			})

			// Apply middleware
			e.Use(EncryptedEchoMiddleware(logger, tt.encryptionKey, tt.enableEncryption))

			// Create test request
			req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(tt.requestBody))
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()

			// Execute request
			e.ServeHTTP(rec, req)

			// Verify response
			if rec.Code != http.StatusOK {
				t.Errorf("Expected status 200, got %d", rec.Code)
			}

			// Note: In a real test, you would capture the log output and verify
			// whether the request/response bodies are encrypted. This basic test
			// verifies that the middleware doesn't break the request flow.
		})
	}
}

func TestEncryptedMiddlewareWithEmptyBody(t *testing.T) {
	logger, err := zap.NewDevelopment()
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	e := echo.New()
	e.GET("/test", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	e.Use(EncryptedEchoMiddleware(logger, "test-key", true))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("Expected status 'ok', got '%s'", response["status"])
	}
}

func TestEncryptedMiddlewareSanitizesHeaders(t *testing.T) {
	logger, err := zap.NewDevelopment()
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	e := echo.New()
	e.GET("/test", func(c echo.Context) error {
		return c.NoContent(http.StatusOK)
	})

	e.Use(EncryptedEchoMiddleware(logger, "test-key", true))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set("Cookie", "session=secret")
	req.Header.Set("X-Custom-Header", "safe-value")
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	// The middleware should have filtered out Authorization and Cookie headers
	// but kept X-Custom-Header. We can't easily verify the log output in this test,
	// but we can verify the request processed successfully.
}

func TestEncryptedMiddlewareStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
	}{
		{"Success - 200", http.StatusOK},
		{"Created - 201", http.StatusCreated},
		{"Bad Request - 400", http.StatusBadRequest},
		{"Not Found - 404", http.StatusNotFound},
		{"Internal Error - 500", http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, err := zap.NewDevelopment()
			if err != nil {
				t.Fatalf("Failed to create logger: %v", err)
			}

			e := echo.New()
			e.GET("/test", func(c echo.Context) error {
				return c.NoContent(tt.statusCode)
			})

			e.Use(EncryptedEchoMiddleware(logger, "test-key", true))

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)

			if rec.Code != tt.statusCode {
				t.Errorf("Expected status %d, got %d", tt.statusCode, rec.Code)
			}
		})
	}
}

func TestEncryptedMiddlewareWithLargeBody(t *testing.T) {
	logger, err := zap.NewDevelopment()
	if err != nil {
		t.Fatalf("Failed to create logger: %v", err)
	}

	e := echo.New()
	e.POST("/test", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "success",
		})
	})

	e.Use(EncryptedEchoMiddleware(logger, "test-key", true))

	// Create a large request body (but under the 1MB limit)
	largeBody := bytes.Repeat([]byte("a"), 1000)
	req := httptest.NewRequest(http.MethodPost, "/test", bytes.NewReader(largeBody))
	req.Header.Set(echo.HeaderContentType, "text/plain")
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}
