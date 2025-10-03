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

func TestSetupLogging(t *testing.T) {
	tempDir := t.TempDir()
	logPath := filepath.Join(tempDir, "test.log")

	originalEnv := os.Getenv("LOG_FILE")
	os.Setenv("LOG_FILE", logPath)
	defer func() {
		if originalEnv == "" {
			os.Unsetenv("LOG_FILE")
		} else {
			os.Setenv("LOG_FILE", originalEnv)
		}
	}()

	logFile := SetupLogging()
	if logFile != nil {
		defer logFile.Close()
	}

	testMessage := "Test log message"
	log.Println(testMessage)
}

func TestSetupLogging_MultiWriter(t *testing.T) {
	tempDir := t.TempDir()
	logPath := filepath.Join(tempDir, "test.log")

	originalEnv := os.Getenv("LOG_FILE")
	os.Setenv("LOG_FILE", logPath)
	defer func() {
		if originalEnv == "" {
			os.Unsetenv("LOG_FILE")
		} else {
			os.Setenv("LOG_FILE", originalEnv)
		}
	}()

	originalStdout := os.Stdout
	pipeReader, pipeWriter, _ := os.Pipe()
	os.Stdout = pipeWriter
	defer func() {
		os.Stdout = originalStdout
	}()

	logFile := SetupLogging()
	if logFile != nil {
		defer logFile.Close()
	}

	testMessage := "Multi-writer test"
	log.Println(testMessage)

	pipeWriter.Close()
	capturedOutput, _ := io.ReadAll(pipeReader)

	if !strings.Contains(string(capturedOutput), testMessage) {
		t.Error("Test message not found in stdout")
	}
}

func TestLoggingIntegration(t *testing.T) {
	var buffer strings.Builder
	log.SetOutput(&buffer)
	defer log.SetOutput(os.Stderr)

	testMessages := []string{
		"Starting bot",
		"Processing command",
		"Error occurred",
		"Shutting down",
	}

	for _, message := range testMessages {
		log.Println(message)
	}

	logOutput := buffer.String()

	for _, message := range testMessages {
		if !strings.Contains(logOutput, message) {
			t.Errorf("Expected log message not found: %s", message)
		}
	}

	logLines := strings.Split(strings.TrimSpace(logOutput), "\n")
	for lineIndex, logLine := range logLines {
		lineParts := strings.SplitN(logLine, " ", 3)
		if len(lineParts) < 3 {
			t.Errorf("Line %d doesn't have expected format: %s", lineIndex, logLine)
			continue
		}

		timestampString := lineParts[0] + " " + lineParts[1]
		_, parseError := time.Parse("2006/01/02 15:04:05", timestampString)
		if parseError != nil {
			t.Errorf("Line %d has invalid timestamp: %s", lineIndex, timestampString)
		}
	}
}

func TestConcurrentLogging(t *testing.T) {
	var buffer strings.Builder
	log.SetOutput(&buffer)
	defer log.SetOutput(os.Stderr)

	completionChannel := make(chan bool)
	totalMessageCount := 100
	goroutineCount := 10
	messagesPerGoroutine := totalMessageCount / goroutineCount

	for goroutineIndex := 0; goroutineIndex < goroutineCount; goroutineIndex++ {
		go func(goroutineID int) {
			for messageIndex := 0; messageIndex < messagesPerGoroutine; messageIndex++ {
				log.Printf("Goroutine %d message %d", goroutineID, messageIndex)
			}
			completionChannel <- true
		}(goroutineIndex)
	}

	for goroutineIndex := 0; goroutineIndex < goroutineCount; goroutineIndex++ {
		<-completionChannel
	}

	logOutput := buffer.String()

	logLines := strings.Split(logOutput, "\n")
	actualLineCount := 0
	for _, logLine := range logLines {
		if strings.TrimSpace(logLine) != "" {
			actualLineCount++
		}
	}

	if actualLineCount != totalMessageCount {
		t.Errorf("Expected %d log lines, got %d", totalMessageCount, actualLineCount)
	}

	for lineIndex, logLine := range logLines {
		if logLine == "" {
			continue
		}
		if !strings.Contains(logLine, "Goroutine") || !strings.Contains(logLine, "message") {
			t.Errorf("Line %d appears garbled: %s", lineIndex, logLine)
		}
	}
}
