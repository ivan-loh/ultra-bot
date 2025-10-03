package bot

import (
	"context"
	"log"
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
}

func New(cfg *config.Config) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(cfg.Token)
	if err != nil {
		return nil, err
	}

	return NewWithAPI(api, cfg)
}

func NewWithAPI(api BotAPI, cfg *config.Config) (*Bot, error) {
	bot := &Bot{
		API:    api,
		Config: cfg,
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

func (b *Bot) Start(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := b.API.GetUpdatesChan(u)

	log.Println("Bot started, listening for updates...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Shutdown signal received, stopping bot...")
			b.API.StopReceivingUpdates()
			return
		case update := <-updates:
			if update.Message != nil && update.Message.IsCommand() {
				b.handleCommand(update.Message)
			}
		}
	}
}

func CacheImages() {
	cacheImage(config.GundamPath, &CachedGundamImage, "Gundam")
	cacheImage(config.ZakuPath, &CachedZakuImage, "Zaku")
}

func cacheImage(path string, cache *[]byte, name string) {
	if data, err := os.ReadFile(path); err == nil && len(data) > 1000 {
		*cache = data
		log.Printf("Cached %s image (%d bytes)", name, len(data))
	} else {
		log.Printf("%s image not cached (file issue or <1KB)", name)
	}
}

func RetryOperation(operation func() error, operationName string) error {
	var lastErr error
	for attempt := 0; attempt < MaxRetries; attempt++ {
		if err := operation(); err != nil {
			lastErr = err
			if attempt < MaxRetries-1 {
				delay := time.Duration(1<<uint(attempt)) * time.Second
				if delay > MaxRetryDelay {
					delay = MaxRetryDelay
				}
				log.Printf("%s failed (attempt %d/%d): %v. Retrying in %v...", operationName, attempt+1, MaxRetries, err, delay)
				time.Sleep(delay)
			}
		} else {
			if attempt > 0 {
				log.Printf("%s succeeded after %d retries", operationName, attempt+1)
			}
			return nil
		}
	}
	log.Printf("%s failed after %d attempts: %v", operationName, MaxRetries, lastErr)
	return lastErr
}