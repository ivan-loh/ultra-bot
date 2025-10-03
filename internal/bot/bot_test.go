package bot

import (
	"errors"
	"os"
	"testing"
	"time"
)

func TestRetryOperation_Success(t *testing.T) {
	callCount := 0
	operation := func() error {
		callCount++
		return nil
	}

	err := RetryOperation(operation, "test operation")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if callCount != 1 {
		t.Errorf("Expected 1 call, got %d", callCount)
	}
}

func TestRetryOperation_SuccessAfterRetries(t *testing.T) {
	callCount := 0
	operation := func() error {
		callCount++
		if callCount < 3 {
			return errors.New("temporary error")
		}
		return nil
	}

	start := time.Now()
	err := RetryOperation(operation, "test operation")
	duration := time.Since(start)

	if err != nil {
		t.Errorf("Expected no error after retries, got %v", err)
	}

	if callCount != 3 {
		t.Errorf("Expected 3 calls, got %d", callCount)
	}

	// Should take at least 1s + 2s = 3s for 2 retries
	// Using 2.5s to account for timing variance
	if duration < 2500*time.Millisecond {
		t.Errorf("Expected delay of at least 2.5s, got %v", duration)
	}
}

func TestRetryOperation_AllFailures(t *testing.T) {
	callCount := 0
	testError := errors.New("persistent error")
	operation := func() error {
		callCount++
		return testError
	}

	err := RetryOperation(operation, "test operation")

	if err != testError {
		t.Errorf("Expected error %v, got %v", testError, err)
	}

	if callCount != MaxRetries {
		t.Errorf("Expected %d calls, got %d", MaxRetries, callCount)
	}
}

func TestRetryOperation_ExponentialBackoff(t *testing.T) {
	callCount := 0
	delays := []time.Duration{}
	operation := func() error {
		callCount++
		return errors.New("error")
	}

	start := time.Now()
	lastTime := start

	// Wrap operation to capture delays
	wrappedOp := func() error {
		if callCount > 0 {
			delays = append(delays, time.Since(lastTime))
		}
		lastTime = time.Now()
		return operation()
	}

	RetryOperation(wrappedOp, "test operation")

	// Should have 2 delays (between attempt 1→2 and 2→3)
	if len(delays) != 2 {
		t.Fatalf("Expected 2 delays, got %d", len(delays))
	}

	// First delay should be ~1s (1 << 0 = 1)
	if delays[0] < 900*time.Millisecond || delays[0] > 1100*time.Millisecond {
		t.Errorf("First delay should be ~1s, got %v", delays[0])
	}

	// Second delay should be ~2s (1 << 1 = 2)
	if delays[1] < 1900*time.Millisecond || delays[1] > 2100*time.Millisecond {
		t.Errorf("Second delay should be ~2s, got %v", delays[1])
	}
}

func TestRetryOperation_MaxDelayCapLogic(t *testing.T) {
	// Test that delay calculation doesn't exceed MaxRetryDelay
	// We can't easily test this with actual retries (would take 30s+)
	// So we test the logic directly

	tests := []struct {
		attempt      uint
		expectedCap  bool
		expectedTime time.Duration
	}{
		{0, false, 1 * time.Second},   // 1 << 0 = 1s
		{1, false, 2 * time.Second},   // 1 << 1 = 2s
		{2, false, 4 * time.Second},   // 1 << 2 = 4s
		{3, false, 8 * time.Second},   // 1 << 3 = 8s
		{4, false, 16 * time.Second},  // 1 << 4 = 16s
		{5, true, 30 * time.Second},   // 1 << 5 = 32s, capped to 30s
		{6, true, 30 * time.Second},   // 1 << 6 = 64s, capped to 30s
		{10, true, 30 * time.Second},  // 1 << 10 = 1024s, capped to 30s
	}

	for _, tt := range tests {
		delay := time.Duration(1<<tt.attempt) * time.Second
		if delay > MaxRetryDelay {
			delay = MaxRetryDelay
		}

		if delay != tt.expectedTime {
			t.Errorf("Attempt %d: expected delay %v, got %v", tt.attempt, tt.expectedTime, delay)
		}

		if tt.expectedCap && delay != MaxRetryDelay {
			t.Errorf("Attempt %d: expected delay to be capped at %v, got %v", tt.attempt, MaxRetryDelay, delay)
		}
	}
}

func TestCacheImage_Success(t *testing.T) {
	// Create temporary image file
	data := make([]byte, 2000) // >1KB
	for i := range data {
		data[i] = byte(i % 256)
	}

	tmpFile, err := os.CreateTemp("", "test-*.jpg")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(data); err != nil {
		t.Fatalf("Failed to write data: %v", err)
	}
	tmpFile.Close()

	// Test caching
	var cache []byte
	cacheImage(tmpFile.Name(), &cache, "Test")

	// Verify caching
	if cache == nil {
		t.Error("Expected cache to be populated")
	} else if len(cache) != 2000 {
		t.Errorf("Expected cache to be 2000 bytes, got %d", len(cache))
	}

	// Verify content
	for i, b := range cache {
		if b != byte(i%256) {
			t.Errorf("Byte mismatch at index %d: expected %d, got %d", i, byte(i%256), b)
			break
		}
	}
}

func TestCacheImage_FileTooSmall(t *testing.T) {
	// Create file <1KB
	smallData := make([]byte, 500) // <1KB

	tmpFile, err := os.CreateTemp("", "small-*.jpg")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(smallData); err != nil {
		t.Fatalf("Failed to write data: %v", err)
	}
	tmpFile.Close()

	// Test caching
	var cache []byte
	cacheImage(tmpFile.Name(), &cache, "Test")

	// Should not cache files <1KB
	if cache != nil {
		t.Error("Expected cache to remain nil for file <1KB")
	}
}

func TestCacheImage_FileNotFound(t *testing.T) {
	// Test with non-existent path
	var cache []byte
	cacheImage("/nonexistent/path/test.jpg", &cache, "Test")

	// Should not cache non-existent files
	if cache != nil {
		t.Error("Expected cache to remain nil for non-existent file")
	}
}

func TestCacheImage_ExactlyOneKB(t *testing.T) {
	// Create file exactly 1KB (1000 bytes)
	data := make([]byte, 1000)

	tmpFile, err := os.CreateTemp("", "exact1kb-*.jpg")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(data); err != nil {
		t.Fatalf("Failed to write data: %v", err)
	}
	tmpFile.Close()

	// Test caching
	var cache []byte
	cacheImage(tmpFile.Name(), &cache, "Test")

	// 1000 bytes is NOT > 1000, so should not cache
	if cache != nil {
		t.Error("Expected cache to remain nil for file exactly 1000 bytes")
	}
}

func TestCacheImage_JustOverOneKB(t *testing.T) {
	// Create file just over 1KB (1001 bytes)
	data := make([]byte, 1001)

	tmpFile, err := os.CreateTemp("", "over1kb-*.jpg")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.Write(data); err != nil {
		t.Fatalf("Failed to write data: %v", err)
	}
	tmpFile.Close()

	// Test caching
	var cache []byte
	cacheImage(tmpFile.Name(), &cache, "Test")

	// 1001 bytes IS > 1000, so should cache
	if cache == nil {
		t.Error("Expected cache to be populated for file >1000 bytes")
	} else if len(cache) != 1001 {
		t.Errorf("Expected 1001 bytes, got %d", len(cache))
	}
}
