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
	configuration := &Config{}

	easterEggValue, easterEggExists := os.LookupEnv("EASTER_EGG_CHANCE")
	if easterEggExists {
		parsedEasterEgg, parseError := strconv.Atoi(easterEggValue)
		if parseError == nil && parsedEasterEgg > 0 {
			configuration.GundamChance = parsedEasterEgg
		} else {
			log.Printf("Invalid EASTER_EGG_CHANCE value, using default: %d", DefaultGundamChance)
			configuration.GundamChance = DefaultGundamChance
		}
	} else {
		configuration.GundamChance = DefaultGundamChance
	}

	imageSplitValue, imageSplitExists := os.LookupEnv("IMAGE_TEXT_SPLIT")
	if imageSplitExists {
		parsedImageSplit, parseError := strconv.Atoi(imageSplitValue)
		if parseError == nil && parsedImageSplit >= 0 && parsedImageSplit <= 100 {
			configuration.ImageTextSplit = parsedImageSplit
		} else {
			log.Printf("Invalid IMAGE_TEXT_SPLIT value, using default: %d", DefaultImageTextSplit)
			configuration.ImageTextSplit = DefaultImageTextSplit
		}
	} else {
		configuration.ImageTextSplit = DefaultImageTextSplit
	}

	configuration.Token = os.Getenv("TELEGRAM_BOT_TOKEN")
	if configuration.Token == "" {
		return nil, fmt.Errorf("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	log.Printf("Configuration loaded - Easter egg chance: 1/%d, Image/Text split: %d%%", configuration.GundamChance, configuration.ImageTextSplit)
	return configuration, nil
}
