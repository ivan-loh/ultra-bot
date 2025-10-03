package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

const (
	DefaultGundamChance    = 100
	DefaultImageTextSplit  = 50
	GundamPath            = "assets/rx78_gundam.jpg"
	ZakuPath              = "assets/zaku_char.jpg"
	LogFile               = "bot.log"
	MaxLogLines           = 200
)

type Config struct {
	GundamChance   int
	ImageTextSplit int
	Token          string
}

func Load() *Config {
	cfg, err := LoadWithError()
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}

func LoadWithError() (*Config, error) {
	cfg := &Config{}

	if val, exists := os.LookupEnv("EASTER_EGG_CHANCE"); exists {
		if parsed, err := strconv.Atoi(val); err == nil && parsed > 0 {
			cfg.GundamChance = parsed
		} else {
			log.Printf("Invalid EASTER_EGG_CHANCE value, using default: %d", DefaultGundamChance)
			cfg.GundamChance = DefaultGundamChance
		}
	} else {
		cfg.GundamChance = DefaultGundamChance
	}

	if val, exists := os.LookupEnv("IMAGE_TEXT_SPLIT"); exists {
		if parsed, err := strconv.Atoi(val); err == nil && parsed >= 0 && parsed <= 100 {
			cfg.ImageTextSplit = parsed
		} else {
			log.Printf("Invalid IMAGE_TEXT_SPLIT value, using default: %d", DefaultImageTextSplit)
			cfg.ImageTextSplit = DefaultImageTextSplit
		}
	} else {
		cfg.ImageTextSplit = DefaultImageTextSplit
	}

	cfg.Token = os.Getenv("TELEGRAM_BOT_TOKEN")
	if cfg.Token == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	log.Printf("Configuration loaded - Easter egg chance: 1/%d, Image/Text split: %d%%", cfg.GundamChance, cfg.ImageTextSplit)
	return cfg, nil
}