package testutil

import (
	"fmt"
	"sync"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// MockBotAPI implements a mock Telegram Bot API for testing
type MockBotAPI struct {
	Self            tgbotapi.User
	Messages        []tgbotapi.Chattable
	Errors          map[string]error
	UpdatesChan     chan tgbotapi.Update
	RequestFunc        func(c tgbotapi.Chattable) (*tgbotapi.APIResponse, error)
	SendFunc           func(c tgbotapi.Chattable) (tgbotapi.Message, error)
	GetUpdatesChanFunc func(config tgbotapi.UpdateConfig) tgbotapi.UpdatesChannel
	mu              sync.Mutex
}

// NewMockBotAPI creates a new mock bot API
func NewMockBotAPI(username string) *MockBotAPI {
	mock := &MockBotAPI{
		Self: tgbotapi.User{
			ID:        12345,
			UserName:  username,
			FirstName: "Test",
			IsBot:     true,
		},
		Messages:    make([]tgbotapi.Chattable, 0),
		Errors:      make(map[string]error),
		UpdatesChan: make(chan tgbotapi.Update, 10),
	}

	// Default implementations
	mock.SendFunc = mock.defaultSend
	mock.RequestFunc = mock.defaultRequest
	mock.GetUpdatesChanFunc = mock.defaultGetUpdatesChan

	return mock
}

// Send implements BotAPI.Send
func (m *MockBotAPI) Send(c tgbotapi.Chattable) (tgbotapi.Message, error) {
	return m.SendFunc(c)
}

// Request implements BotAPI.Request
func (m *MockBotAPI) Request(c tgbotapi.Chattable) (*tgbotapi.APIResponse, error) {
	return m.RequestFunc(c)
}

// GetUpdatesChan implements BotAPI.GetUpdatesChan
func (m *MockBotAPI) GetUpdatesChan(config tgbotapi.UpdateConfig) tgbotapi.UpdatesChannel {
	return m.GetUpdatesChanFunc(config)
}

// StopReceivingUpdates implements BotAPI.StopReceivingUpdates
func (m *MockBotAPI) StopReceivingUpdates() {
	// Mock implementation - just close the updates channel
	close(m.UpdatesChan)
}

// Default implementations
func (m *MockBotAPI) defaultSend(c tgbotapi.Chattable) (tgbotapi.Message, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.Messages = append(m.Messages, c)

	// Check for configured errors
	if err, exists := m.Errors["Send"]; exists {
		return tgbotapi.Message{}, err
	}

	// Return a mock message
	return tgbotapi.Message{
		MessageID: len(m.Messages),
		From:      &m.Self,
		Chat: &tgbotapi.Chat{
			ID:   1,
			Type: "private",
		},
		Text: "mock response",
	}, nil
}

func (m *MockBotAPI) defaultRequest(c tgbotapi.Chattable) (*tgbotapi.APIResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check for configured errors
	if err, exists := m.Errors["Request"]; exists {
		return nil, err
	}

	return &tgbotapi.APIResponse{
		Ok:     true,
		Result: []byte("{}"),
	}, nil
}

func (m *MockBotAPI) defaultGetUpdatesChan(config tgbotapi.UpdateConfig) tgbotapi.UpdatesChannel {
	ch := make(chan tgbotapi.Update)
	go func() {
		for update := range m.UpdatesChan {
			ch <- update
		}
		close(ch)
	}()
	return ch
}

// Helper methods for testing

// GetSentMessages returns all messages sent through the mock
func (m *MockBotAPI) GetSentMessages() []tgbotapi.Chattable {
	m.mu.Lock()
	defer m.mu.Unlock()
	messages := make([]tgbotapi.Chattable, len(m.Messages))
	copy(messages, m.Messages)
	return messages
}

// GetLastMessage returns the last sent message
func (m *MockBotAPI) GetLastMessage() (tgbotapi.Chattable, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.Messages) == 0 {
		return nil, fmt.Errorf("no messages sent")
	}
	return m.Messages[len(m.Messages)-1], nil
}

// ClearMessages clears all recorded messages
func (m *MockBotAPI) ClearMessages() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Messages = make([]tgbotapi.Chattable, 0)
}

// SetError configures an error to be returned for a specific operation
func (m *MockBotAPI) SetError(operation string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Errors[operation] = err
}

// ClearErrors clears all configured errors
func (m *MockBotAPI) ClearErrors() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Errors = make(map[string]error)
}

// SendUpdate sends a mock update to the updates channel
func (m *MockBotAPI) SendUpdate(update tgbotapi.Update) {
	m.UpdatesChan <- update
}

// CreateCommandUpdate creates a mock command update
func CreateCommandUpdate(command, username string, userID int64) tgbotapi.Update {
	return tgbotapi.Update{
		UpdateID: 1,
		Message: &tgbotapi.Message{
			MessageID: 1,
			From: &tgbotapi.User{
				ID:        userID,
				UserName:  username,
				FirstName: "Test",
			},
			Chat: &tgbotapi.Chat{
				ID:   userID,
				Type: "private",
			},
			Text: "/" + command,
			Entities: []tgbotapi.MessageEntity{
				{
					Type:   "bot_command",
					Offset: 0,
					Length: len(command) + 1,
				},
			},
		},
	}
}