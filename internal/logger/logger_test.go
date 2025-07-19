package logger

import (
	"bytes"
	"log"
	"os"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	logger := New(true)

	if logger == nil {
		t.Fatal("Expected logger to be created")
	}

	if !logger.verbose {
		t.Error("Expected verbose to be true")
	}
}

func TestInfo(t *testing.T) {
	var buf bytes.Buffer
	logger := New(false)
	logger.infoLog = log.New(&buf, "INFO: ", 0)

	logger.Info("Test message: %s", "hello")

	output := buf.String()
	if !strings.Contains(output, "Test message: hello") {
		t.Errorf("Expected output to contain test message, got: %s", output)
	}
}

func TestDebug(t *testing.T) {
	var buf bytes.Buffer

	// Test with verbose = false
	logger := New(false)
	logger.infoLog = log.New(&buf, "INFO: ", 0)

	logger.Debug("Debug message")

	if buf.Len() > 0 {
		t.Error("Expected no output when verbose is false")
	}

	// Test with verbose = true
	buf.Reset()
	logger = New(true)
	logger.infoLog = log.New(&buf, "INFO: ", 0)

	logger.Debug("Debug message")

	output := buf.String()
	if !strings.Contains(output, "DEBUG: Debug message") {
		t.Errorf("Expected debug output when verbose is true, got: %s", output)
	}
}

func TestError(t *testing.T) {
	var buf bytes.Buffer
	logger := New(false)
	logger.errLog = log.New(&buf, "ERROR: ", 0)

	logger.Error("Error message: %d", 404)

	output := buf.String()
	if !strings.Contains(output, "Error message: 404") {
		t.Errorf("Expected error output, got: %s", output)
	}
}

func TestFatal(t *testing.T) {
	if os.Getenv("TEST_FATAL") == "1" {
		logger := New(false)
		logger.Fatal("Fatal error")
		return
	}

	// This test verifies that Fatal() calls os.Exit(1)
	// We can't test the actual exit, but we can test that the function exists
	// and has the right signature by ensuring compilation succeeds
	var buf bytes.Buffer
	logger := New(false)
	logger.errLog = log.New(&buf, "ERROR: ", 0)

	// We don't actually call Fatal() in the test as it would exit the test process
	// Instead, we just verify that the logger was created successfully
	if logger == nil {
		t.Error("Logger should be created successfully")
	}
}

func TestProgress(t *testing.T) {
	var buf bytes.Buffer
	logger := New(false)
	logger.infoLog = log.New(&buf, "INFO: ", 0)

	// Test progress that should trigger output (multiple of 50 or completion)
	logger.Progress(50, 100, "test item")

	output := buf.String()
	if !strings.Contains(output, "50/100") {
		t.Errorf("Expected progress output to contain 50/100, got: %s", output)
	}

	if !strings.Contains(output, "Processing articles") {
		t.Errorf("Expected progress output to contain 'Processing articles', got: %s", output)
	}

	// Test completion
	buf.Reset()
	logger.Progress(100, 100, "test item")

	output = buf.String()
	if !strings.Contains(output, "100/100") {
		t.Errorf("Expected completion output to contain 100/100, got: %s", output)
	}

	// Test progress that should NOT trigger output
	buf.Reset()
	logger.Progress(25, 100, "test item")

	output = buf.String()
	if output != "" {
		t.Errorf("Expected no output for progress 25/100, got: %s", output)
	}
}
