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

	cfg := config.Load()
	bot.CacheImages()

	b, err := bot.New(cfg)
	if err != nil {
		log.Fatal("Failed to create bot:", err)
	}

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start bot in goroutine
	go b.Start(ctx)

	// Wait for shutdown signal
	<-sigChan
	log.Println("Interrupt received, initiating shutdown...")

	cancel()
	time.Sleep(2 * time.Second) // Allow in-flight operations to complete

	log.Println("Bot stopped gracefully")
}