package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name           string
		envVars        map[string]string
		expectedChance int
		expectedSplit  int
		expectFatal    bool
	}{
		{
			name: "default values",
			envVars: map[string]string{
				"TELEGRAM_BOT_TOKEN": "test-token",
			},
			expectedChance: DefaultGundamChance,
			expectedSplit:  DefaultImageTextSplit,
			expectFatal:    false,
		},
		{
			name: "custom valid values",
			envVars: map[string]string{
				"TELEGRAM_BOT_TOKEN": "test-token",
				"EASTER_EGG_CHANCE":  "50",
				"IMAGE_TEXT_SPLIT":   "75",
			},
			expectedChance: 50,
			expectedSplit:  75,
			expectFatal:    false,
		},
		{
			name: "invalid easter egg chance",
			envVars: map[string]string{
				"TELEGRAM_BOT_TOKEN": "test-token",
				"EASTER_EGG_CHANCE":  "invalid",
			},
			expectedChance: DefaultGundamChance,
			expectedSplit:  DefaultImageTextSplit,
			expectFatal:    false,
		},
		{
			name: "negative easter egg chance",
			envVars: map[string]string{
				"TELEGRAM_BOT_TOKEN": "test-token",
				"EASTER_EGG_CHANCE":  "-10",
			},
			expectedChance: DefaultGundamChance,
			expectedSplit:  DefaultImageTextSplit,
			expectFatal:    false,
		},
		{
			name: "invalid image text split",
			envVars: map[string]string{
				"TELEGRAM_BOT_TOKEN": "test-token",
				"IMAGE_TEXT_SPLIT":   "invalid",
			},
			expectedChance: DefaultGundamChance,
			expectedSplit:  DefaultImageTextSplit,
			expectFatal:    false,
		},
		{
			name: "image text split out of range (negative)",
			envVars: map[string]string{
				"TELEGRAM_BOT_TOKEN": "test-token",
				"IMAGE_TEXT_SPLIT":   "-10",
			},
			expectedChance: DefaultGundamChance,
			expectedSplit:  DefaultImageTextSplit,
			expectFatal:    false,
		},
		{
			name: "image text split out of range (>100)",
			envVars: map[string]string{
				"TELEGRAM_BOT_TOKEN": "test-token",
				"IMAGE_TEXT_SPLIT":   "150",
			},
			expectedChance: DefaultGundamChance,
			expectedSplit:  DefaultImageTextSplit,
			expectFatal:    false,
		},
		{
			name: "boundary values",
			envVars: map[string]string{
				"TELEGRAM_BOT_TOKEN": "test-token",
				"EASTER_EGG_CHANCE":  "1",
				"IMAGE_TEXT_SPLIT":   "0",
			},
			expectedChance: 1,
			expectedSplit:  0,
			expectFatal:    false,
		},
		{
			name: "boundary values max",
			envVars: map[string]string{
				"TELEGRAM_BOT_TOKEN": "test-token",
				"IMAGE_TEXT_SPLIT":   "100",
			},
			expectedChance: DefaultGundamChance,
			expectedSplit:  100,
			expectFatal:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear environment
			os.Clearenv()

			// Set test environment variables
			for k, v := range tt.envVars {
				os.Setenv(k, v)
			}

			// Load config
			cfg, err := LoadWithError()
			if err != nil {
				t.Fatalf("LoadWithError() unexpected error: %v", err)
			}

			// Check values
			if cfg.GundamChance != tt.expectedChance {
				t.Errorf("GundamChance = %d, want %d", cfg.GundamChance, tt.expectedChance)
			}

			if cfg.ImageTextSplit != tt.expectedSplit {
				t.Errorf("ImageTextSplit = %d, want %d", cfg.ImageTextSplit, tt.expectedSplit)
			}

			if cfg.Token != tt.envVars["TELEGRAM_BOT_TOKEN"] {
				t.Errorf("Token = %s, want %s", cfg.Token, tt.envVars["TELEGRAM_BOT_TOKEN"])
			}
		})
	}
}

func TestLoadMissingToken(t *testing.T) {
	// Clear environment
	os.Clearenv()

	// This should return an error
	cfg, err := LoadWithError()
	
	if err == nil {
		t.Error("LoadWithError() should return an error when TELEGRAM_BOT_TOKEN is missing")
	}
	
	if cfg != nil {
		t.Error("LoadWithError() should return nil config when token is missing")
	}
	
	expectedErr := "TELEGRAM_BOT_TOKEN environment variable is required"
	if err != nil && err.Error() != expectedErr {
		t.Errorf("LoadWithError() error = %v, want %v", err, expectedErr)
	}
}

func TestConstants(t *testing.T) {
	// Test that constants have expected values
	if DefaultGundamChance != 100 {
		t.Errorf("DefaultGundamChance = %d, want 100", DefaultGundamChance)
	}

	if DefaultImageTextSplit != 50 {
		t.Errorf("DefaultImageTextSplit = %d, want 50", DefaultImageTextSplit)
	}

	if GundamPath != "assets/rx78_gundam.jpg" {
		t.Errorf("GundamPath = %s, want assets/rx78_gundam.jpg", GundamPath)
	}

	if ZakuPath != "assets/zaku_char.jpg" {
		t.Errorf("ZakuPath = %s, want assets/zaku_char.jpg", ZakuPath)
	}

	if LogFile != "bot.log" {
		t.Errorf("LogFile = %s, want bot.log", LogFile)
	}

	if MaxLogLines != 200 {
		t.Errorf("MaxLogLines = %d, want 200", MaxLogLines)
	}
}
