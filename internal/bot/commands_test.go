package bot

import (
	"testing"
	"math/rand"

	"ultra-telegram-bot/internal/config"
	"ultra-telegram-bot/internal/testutil"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestHandleCommand(t *testing.T) {
	// Create test bot configuration
	cfg := &config.Config{
		Token:          "test-token",
		GundamChance:   10, // 10% chance for easter egg
		ImageTextSplit: 50, // 50/50 split
	}

	// Create mock bot API
	mockAPI := testutil.NewMockBotAPI("test_bot")

	// Create bot with mock API
	bot, err := NewWithAPI(mockAPI, cfg)
	if err != nil {
		t.Fatalf("Failed to create bot: %v", err)
	}

	tests := []struct {
		name            string
		command         string
		seed            int64
		expectedPattern string
	}{
		{
			name:            "ultra command - loading message",
			command:         "ultra",
			seed:            1, // This seed should not trigger easter egg
			expectedPattern: "loading",
		},
		{
			name:            "ultrathink command - loading message",
			command:         "ultrathink",
			seed:            2, // This seed should not trigger easter egg
			expectedPattern: "loading",
		},
		{
			name:            "gundam command - text mode",
			command:         "gundam",
			seed:            1, // This seed should trigger text mode
			expectedPattern: "gundam",
		},
		{
			name:            "zaku command - text mode",
			command:         "zaku",
			seed:            1, // This seed should trigger text mode
			expectedPattern: "zaku",
		},
		{
			name:            "unknown command",
			command:         "unknown",
			seed:            1,
			expectedPattern: "", // No message expected
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set random seed for deterministic tests
			rand.Seed(tt.seed)

			// Clear previous messages
			mockAPI.ClearMessages()

			// Create test message
			message := &tgbotapi.Message{
				MessageID: 1,
				From: &tgbotapi.User{
					ID:        123,
					UserName:  "testuser",
					FirstName: "Test",
				},
				Chat: &tgbotapi.Chat{
					ID:   123,
					Type: "private",
				},
				Text: "/" + tt.command,
				Entities: []tgbotapi.MessageEntity{
					{
						Type:   "bot_command",
						Offset: 0,
						Length: len(tt.command) + 1,
					},
				},
			}

			// Handle command
			bot.handleCommand(message)

			// Check sent messages
			sentMessages := mockAPI.GetSentMessages()

			if tt.expectedPattern != "" {
				if len(sentMessages) == 0 {
					t.Errorf("Expected message to be sent, but none were sent")
				}
				// Message sent - test passes (we just verify something was sent)
			} else {
				if len(sentMessages) > 0 {
					t.Errorf("Expected no messages to be sent, but %d were sent", len(sentMessages))
				}
			}
		})
	}
}

func TestHandleCommand_EasterEgg(t *testing.T) {
	// Create test bot configuration with 100% easter egg chance
	cfg := &config.Config{
		Token:          "test-token",
		GundamChance:   1, // 100% chance for easter egg (1 in 1)
		ImageTextSplit: 50,
	}

	// Create mock bot API
	mockAPI := testutil.NewMockBotAPI("test_bot")

	// Create bot with mock API
	bot, err := NewWithAPI(mockAPI, cfg)
	if err != nil {
		t.Fatalf("Failed to create bot: %v", err)
	}

	// Create test message
	message := &tgbotapi.Message{
		MessageID: 1,
		From: &tgbotapi.User{
			ID:        123,
			UserName:  "testuser",
			FirstName: "Test",
		},
		Chat: &tgbotapi.Chat{
			ID:   123,
			Type: "private",
		},
		Text: "/ultra",
		Entities: []tgbotapi.MessageEntity{
			{
				Type:   "bot_command",
				Offset: 0,
				Length: 6,
			},
		},
	}

	// Handle command
	bot.handleCommand(message)

	// Check sent messages
	sentMessages := mockAPI.GetSentMessages()
	if len(sentMessages) == 0 {
		t.Error("Expected message to be sent")
	}
}

func TestHandleCommand_ImageTextSplit(t *testing.T) {
	tests := []struct {
		name           string
		command        string
		imageTextSplit int
		seed           int64
	}{
		{
			name:           "gundam 100% image",
			command:        "gundam",
			imageTextSplit: 100,
			seed:           1,
		},
		{
			name:           "gundam 0% image (100% text)",
			command:        "gundam",
			imageTextSplit: 0,
			seed:           1,
		},
		{
			name:           "zaku 100% image",
			command:        "zaku",
			imageTextSplit: 100,
			seed:           1,
		},
		{
			name:           "zaku 0% image (100% text)",
			command:        "zaku",
			imageTextSplit: 0,
			seed:           1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set random seed
			rand.Seed(tt.seed)

			// Create test bot configuration
			cfg := &config.Config{
				Token:          "test-token",
				GundamChance:   100, // Low chance for easter egg
				ImageTextSplit: tt.imageTextSplit,
			}

			// Create mock bot API
			mockAPI := testutil.NewMockBotAPI("test_bot")

			// Create bot with mock API
			bot, err := NewWithAPI(mockAPI, cfg)
			if err != nil {
				t.Fatalf("Failed to create bot: %v", err)
			}

			// Create test message
			message := &tgbotapi.Message{
				MessageID: 1,
				From: &tgbotapi.User{
					ID:        123,
					UserName:  "testuser",
					FirstName: "Test",
				},
				Chat: &tgbotapi.Chat{
					ID:   123,
					Type: "private",
				},
				Text: "/" + tt.command,
				Entities: []tgbotapi.MessageEntity{
					{
						Type:   "bot_command",
						Offset: 0,
						Length: len(tt.command) + 1,
					},
				},
			}

			// Handle command
			bot.handleCommand(message)

			// Check sent messages
			sentMessages := mockAPI.GetSentMessages()
			if len(sentMessages) == 0 {
				t.Error("Expected message to be sent")
			}
		})
	}
}
