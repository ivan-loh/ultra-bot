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
	default:
		log.Printf("Unknown command: /%s", cmd)
	}
}