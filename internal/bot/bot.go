package bot

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"ultra-telegram-bot/internal/config"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	MaxRetries    = 3
	MaxRetryDelay = 30 * time.Second
)

var (
	CachedGundamImage []byte
	CachedZakuImage   []byte
)

type Bot struct {
	API    BotAPI
	Config *config.Config
	Random *rand.Rand
}

func New(cfg *config.Config) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(cfg.Token)
	if err != nil {
		return nil, fmt.Errorf("failed to create Telegram bot API: %w", err)
	}

	return NewWithAPI(api, cfg)
}

func NewWithAPI(api BotAPI, cfg *config.Config) (*Bot, error) {
	bot := &Bot{
		API:    api,
		Config: cfg,
		Random: rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	if realAPI, ok := api.(*tgbotapi.BotAPI); ok {
		log.Printf("Bot authorized as %s", realAPI.Self.UserName)
	}

	commands := []tgbotapi.BotCommand{
		{Command: "ultrathink", Description: "think ultra"},
	}

	setCommands := tgbotapi.NewSetMyCommands(commands...)
	if _, err := api.Request(setCommands); err != nil {
		log.Printf("Failed to set bot commands: %v", err)
	} else {
		log.Printf("Bot commands menu updated")
	}

	return bot, nil
}

func (bot *Bot) Start(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Panic recovered in bot.Start: %v", r)
		}
	}()

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60
	updatesChannel := bot.API.GetUpdatesChan(updateConfig)

	log.Println("Bot started, listening for updates...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Shutdown signal received, stopping bot...")
			bot.API.StopReceivingUpdates()
			return
		case incomingUpdate := <-updatesChannel:
			if incomingUpdate.Message != nil && incomingUpdate.Message.IsCommand() {
				bot.handleCommand(ctx, incomingUpdate.Message)
			}
		}
	}
}


func CacheImages() {
	cacheImage(config.GundamPath, &CachedGundamImage, "Gundam")
	cacheImage(config.ZakuPath, &CachedZakuImage, "Zaku")
}

func cacheImage(imagePath string, cacheDestination *[]byte, imageName string) {
	imageData, readError := os.ReadFile(imagePath)

	if readError == nil && len(imageData) > 1000 {
		*cacheDestination = imageData
		log.Printf("Cached %s image (%d bytes)", imageName, len(imageData))
	} else {
		log.Printf("%s image not cached (file issue or <1KB)", imageName)
	}
}


func RetryOperation(operation func() error, operationName string) error {
	var lastError error

	for attemptNumber := 0; attemptNumber < MaxRetries; attemptNumber++ {
		operationError := operation()

		if operationError != nil {
			lastError = operationError

			if attemptNumber < MaxRetries-1 {
				retryDelay := time.Duration(1<<uint(attemptNumber)) * time.Second
				if retryDelay > MaxRetryDelay {
					retryDelay = MaxRetryDelay
				}
				log.Printf("%s failed (attempt %d/%d): %v. Retrying in %v...", operationName, attemptNumber+1, MaxRetries, operationError, retryDelay)
				time.Sleep(retryDelay)
			}
		} else {
			if attemptNumber > 0 {
				log.Printf("%s succeeded after %d retries", operationName, attemptNumber+1)
			}
			return nil
		}
	}

	log.Printf("%s failed after %d attempts: %v", operationName, MaxRetries, lastError)
	return lastError
}
