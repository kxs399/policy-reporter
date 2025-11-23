package logger

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

func TestLogger(t *testing.T) {
	// Capture log output for testing
	var buf bytes.Buffer

	// Create a logger that writes to our buffer
	testLogger := &Logger{
		infoLogger:  log.New(&buf, "[INFO] ", 0),
		errorLogger: log.New(&buf, "[ERROR] ", 0),
		debugLogger: log.New(&buf, "[DEBUG] ", 0),
	}

	tests := []struct {
		name     string
		logFunc  func(string)
		message  string
		expected string
	}{
		{
			name:     "Info logging",
			logFunc:  testLogger.Info,
			message:  "test info message",
			expected: "[INFO] test info message",
		},
		{
			name:     "Error logging",
			logFunc:  testLogger.Error,
			message:  "test error message",
			expected: "[ERROR] test error message",
		},
		{
			name:     "Debug logging",
			logFunc:  testLogger.Debug,
			message:  "test debug message",
			expected: "[DEBUG] test debug message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear the buffer
			buf.Reset()

			// Call the log function
			tt.logFunc(tt.message)

			// Check the output
			output := strings.TrimSpace(buf.String())
			if output != tt.expected {
				t.Errorf("Expected '%s', got '%s'", tt.expected, output)
			}
		})
	}
}

func TestNew(t *testing.T) {
	logger := New("info")

	// Check that logger is not nil
	if logger == nil {
		t.Error("New() should return a non-nil logger")
		return
	}

	// Test that we can call the logger methods without panicking
	// This indirectly tests that the internal loggers are properly initialized
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Logger methods should not panic, but got: %v", r)
		}
	}()

	// Test each logging method
	logger.Info("test info")
	logger.Error("test error")
	logger.Debug("test debug")

	// If we get here without panicking, the loggers are properly initialized
	t.Log("All logger methods work correctly")
}
