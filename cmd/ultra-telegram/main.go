package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ultra-telegram-bot/internal/bot"
	"ultra-telegram-bot/internal/config"
	"ultra-telegram-bot/internal/logging"
)

func main() {
	logFile := logging.SetupLogging()
	if logFile != nil {
		defer logFile.Close()
	}
	logging.RotateLogIfNeeded()

	configuration := config.Load()
	bot.CacheImages()

	telegramBot, creationError := bot.New(configuration)
	if creationError != nil {
		log.Fatal("Failed to create bot:", creationError)
	}

	executionContext, cancelContext := context.WithCancel(context.Background())
	defer cancelContext()

	shutdownSignalChannel := make(chan os.Signal, 1)
	signal.Notify(shutdownSignalChannel, os.Interrupt, syscall.SIGTERM)

	go telegramBot.Start(executionContext)

	<-shutdownSignalChannel
	log.Println("Interrupt received, initiating shutdown...")

	cancelContext()
	time.Sleep(2 * time.Second)

	log.Println("Bot stopped gracefully")
}
