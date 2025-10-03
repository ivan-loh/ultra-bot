package testutil

import (
	"fmt"
	"sync"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// MockBotAPI implements a mock Telegram Bot API for testing
type MockBotAPI struct {
	Self               tgbotapi.User
	Messages           []tgbotapi.Chattable
	Errors             map[string]error
	UpdatesChannel     chan tgbotapi.Update
	RequestHandler     func(c tgbotapi.Chattable) (*tgbotapi.APIResponse, error)
	SendHandler        func(c tgbotapi.Chattable) (tgbotapi.Message, error)
	GetUpdatesHandler  func(config tgbotapi.UpdateConfig) tgbotapi.UpdatesChannel
	mutex              sync.Mutex
}

// NewMockBotAPI creates a new mock bot API
func NewMockBotAPI(username string) *MockBotAPI {
	mockAPI := &MockBotAPI{
		Self: tgbotapi.User{
			ID:        12345,
			UserName:  username,
			FirstName: "Test",
			IsBot:     true,
		},
		Messages:       make([]tgbotapi.Chattable, 0),
		Errors:         make(map[string]error),
		UpdatesChannel: make(chan tgbotapi.Update, 10),
	}

	mockAPI.SendHandler = mockAPI.defaultSend
	mockAPI.RequestHandler = mockAPI.defaultRequest
	mockAPI.GetUpdatesHandler = mockAPI.defaultGetUpdatesChan

	return mockAPI
}

func (mockAPI *MockBotAPI) Send(chattable tgbotapi.Chattable) (tgbotapi.Message, error) {
	return mockAPI.SendHandler(chattable)
}

func (mockAPI *MockBotAPI) Request(chattable tgbotapi.Chattable) (*tgbotapi.APIResponse, error) {
	return mockAPI.RequestHandler(chattable)
}

func (mockAPI *MockBotAPI) GetUpdatesChan(updateConfig tgbotapi.UpdateConfig) tgbotapi.UpdatesChannel {
	return mockAPI.GetUpdatesHandler(updateConfig)
}

func (mockAPI *MockBotAPI) StopReceivingUpdates() {
	close(mockAPI.UpdatesChannel)
}


func (mockAPI *MockBotAPI) defaultSend(chattable tgbotapi.Chattable) (tgbotapi.Message, error) {
	mockAPI.mutex.Lock()
	defer mockAPI.mutex.Unlock()

	mockAPI.Messages = append(mockAPI.Messages, chattable)

	if configuredError, errorExists := mockAPI.Errors["Send"]; errorExists {
		return tgbotapi.Message{}, configuredError
	}

	return tgbotapi.Message{
		MessageID: len(mockAPI.Messages),
		From:      &mockAPI.Self,
		Chat: &tgbotapi.Chat{
			ID:   1,
			Type: "private",
		},
		Text: "mock response",
	}, nil
}

func (mockAPI *MockBotAPI) defaultRequest(chattable tgbotapi.Chattable) (*tgbotapi.APIResponse, error) {
	mockAPI.mutex.Lock()
	defer mockAPI.mutex.Unlock()

	if configuredError, errorExists := mockAPI.Errors["Request"]; errorExists {
		return nil, configuredError
	}

	return &tgbotapi.APIResponse{
		Ok:     true,
		Result: []byte("{}"),
	}, nil
}

func (mockAPI *MockBotAPI) defaultGetUpdatesChan(updateConfig tgbotapi.UpdateConfig) tgbotapi.UpdatesChannel {
	updatesChannel := make(chan tgbotapi.Update)
	go func() {
		for update := range mockAPI.UpdatesChannel {
			updatesChannel <- update
		}
		close(updatesChannel)
	}()
	return updatesChannel
}

func (mockAPI *MockBotAPI) GetSentMessages() []tgbotapi.Chattable {
	mockAPI.mutex.Lock()
	defer mockAPI.mutex.Unlock()

	messagesCopy := make([]tgbotapi.Chattable, len(mockAPI.Messages))
	copy(messagesCopy, mockAPI.Messages)
	return messagesCopy
}

func (mockAPI *MockBotAPI) GetLastMessage() (tgbotapi.Chattable, error) {
	mockAPI.mutex.Lock()
	defer mockAPI.mutex.Unlock()

	if len(mockAPI.Messages) == 0 {
		return nil, fmt.Errorf("no messages sent")
	}
	return mockAPI.Messages[len(mockAPI.Messages)-1], nil
}

func (mockAPI *MockBotAPI) ClearMessages() {
	mockAPI.mutex.Lock()
	defer mockAPI.mutex.Unlock()
	mockAPI.Messages = make([]tgbotapi.Chattable, 0)
}

func (mockAPI *MockBotAPI) SetError(operationName string, operationError error) {
	mockAPI.mutex.Lock()
	defer mockAPI.mutex.Unlock()
	mockAPI.Errors[operationName] = operationError
}

func (mockAPI *MockBotAPI) ClearErrors() {
	mockAPI.mutex.Lock()
	defer mockAPI.mutex.Unlock()
	mockAPI.Errors = make(map[string]error)
}

func (mockAPI *MockBotAPI) SendUpdate(update tgbotapi.Update) {
	mockAPI.UpdatesChannel <- update
}


func CreateCommandUpdate(commandName, username string, userID int64) tgbotapi.Update {
	commandText := "/" + commandName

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
			Text: commandText,
			Entities: []tgbotapi.MessageEntity{
				{
					Type:   "bot_command",
					Offset: 0,
					Length: len(commandText),
				},
			},
		},
	}
}
