package bot

import (
	"log"
	"math/rand"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *Bot) handleCommand(message *tgbotapi.Message) {
	cmd := message.Command()
	user := message.From.UserName
	if user == "" {
		user = message.From.FirstName
	}

	log.Printf("Command /%s from @%s (ID: %d)", cmd, user, message.From.ID)

	switch cmd {
	case "ultra", "ultrathink":
		if rand.Intn(b.Config.GundamChance) == 0 {
			if rand.Intn(2) == 0 {
				log.Printf("Gundam easter egg triggered! (1/%d chance)", b.Config.GundamChance)
				b.sendGundamImage(message)
			} else {
				log.Printf("Zaku easter egg triggered! (1/%d chance)", b.Config.GundamChance)
				b.sendZakuImage(message)
			}
		} else {
			log.Printf("Sending random loading message")
			b.sendLoadingMessage(message)
		}
	case "gundam":
		if rand.Intn(100) < b.Config.ImageTextSplit {
			log.Printf("Gundam image mode (%d%% chance)", b.Config.ImageTextSplit)
			b.sendGundamImage(message)
		} else {
			log.Printf("Gundam text mode (%d%% chance)", 100-b.Config.ImageTextSplit)
			b.sendGundamLoadingMessage(message)
		}
	case "zaku":
		if rand.Intn(100) < b.Config.ImageTextSplit {
			log.Printf("Zaku image mode (%d%% chance)", b.Config.ImageTextSplit)
			b.sendZakuImage(message)
		} else {
			log.Printf("Zaku text mode (%d%% chance)", 100-b.Config.ImageTextSplit)
			b.sendZakuLoadingMessage(message)
		}
	default:
		log.Printf("Unknown command: /%s", cmd)
	}
}