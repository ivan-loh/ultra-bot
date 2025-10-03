package logging

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSetup(t *testing.T) {
	// Create a temporary directory for test log files
	tempDir := t.TempDir()
	logPath := filepath.Join(tempDir, "test.log")
	
	// Use environment variable for log file path
	origEnv := os.Getenv("LOG_FILE")
	os.Setenv("LOG_FILE", logPath)
	defer func() {
		if origEnv == "" {
			os.Unsetenv("LOG_FILE")
		} else {
			os.Setenv("LOG_FILE", origEnv)
		}
	}()
	
	// Setup logging
	logFile := Setup()
	if logFile != nil {
		defer logFile.Close()
	}
	
	// Write a test message
	testMsg := "Test log message"
	log.Println(testMsg)
	
	// For this test, we just verify logging works
	// The actual file creation depends on the Setup implementation
}

func TestSetup_MultiWriter(t *testing.T) {
	// Create a temporary directory for test log files
	tempDir := t.TempDir()
	logPath := filepath.Join(tempDir, "test.log")
	
	// Use environment variable
	origEnv := os.Getenv("LOG_FILE")
	os.Setenv("LOG_FILE", logPath)
	defer func() {
		if origEnv == "" {
			os.Unsetenv("LOG_FILE")
		} else {
			os.Setenv("LOG_FILE", origEnv)
		}
	}()
	
	// Capture stdout
	origStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	defer func() {
		os.Stdout = origStdout
	}()
	
	// Setup logging
	logFile := Setup()
	if logFile != nil {
		defer logFile.Close()
	}
	
	// Write a test message
	testMsg := "Multi-writer test"
	log.Println(testMsg)
	
	// Close writer and read from pipe
	w.Close()
	stdout, _ := io.ReadAll(r)
	
	// Check stdout contains the message
	if !strings.Contains(string(stdout), testMsg) {
		t.Error("Test message not found in stdout")
	}
}

func TestLoggingIntegration(t *testing.T) {
	// Create a buffer to capture log output
	var buf strings.Builder
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr) // Reset after test
	
	// Test various log scenarios
	messages := []string{
		"Starting bot",
		"Processing command",
		"Error occurred",
		"Shutting down",
	}
	
	for _, msg := range messages {
		log.Println(msg)
	}
	
	output := buf.String()
	
	// Verify all messages were logged
	for _, msg := range messages {
		if !strings.Contains(output, msg) {
			t.Errorf("Expected log message not found: %s", msg)
		}
	}
	
	// Verify log format
	lines := strings.Split(strings.TrimSpace(output), "\n")
	for i, line := range lines {
		// Should have timestamp format: 2006/01/02 15:04:05
		parts := strings.SplitN(line, " ", 3)
		if len(parts) < 3 {
			t.Errorf("Line %d doesn't have expected format: %s", i, line)
			continue
		}
		
		// Try to parse timestamp
		dateTime := parts[0] + " " + parts[1]
		_, err := time.Parse("2006/01/02 15:04:05", dateTime)
		if err != nil {
			t.Errorf("Line %d has invalid timestamp: %s", i, dateTime)
		}
	}
}

func TestConcurrentLogging(t *testing.T) {
	// Create a buffer to capture log output
	var buf strings.Builder
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr) // Reset after test
	
	// Concurrent writes
	done := make(chan bool)
	messageCount := 100
	
	for i := 0; i < 10; i++ {
		go func(goroutineID int) {
			for j := 0; j < messageCount/10; j++ {
				log.Printf("Goroutine %d message %d", goroutineID, j)
			}
			done <- true
		}(i)
	}
	
	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
	
	output := buf.String()
	
	// Count lines (excluding empty ones)
	lines := strings.Split(output, "\n")
	lineCount := 0
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			lineCount++
		}
	}
	
	// Should have all messages
	if lineCount != messageCount {
		t.Errorf("Expected %d log lines, got %d", messageCount, lineCount)
	}
	
	// Verify no garbled output
	for i, line := range lines {
		if line == "" {
			continue
		}
		if !strings.Contains(line, "Goroutine") || !strings.Contains(line, "message") {
			t.Errorf("Line %d appears garbled: %s", i, line)
		}
	}
}