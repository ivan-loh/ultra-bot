package bot

import (
	"context"
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (bot *Bot) handleCommand(ctx context.Context, incomingMessage *tgbotapi.Message) {
	commandName := incomingMessage.Command()
	username := incomingMessage.From.UserName
	if username == "" {
		username = incomingMessage.From.FirstName
	}

	log.Printf("Command /%s from @%s (ID: %d)", commandName, username, incomingMessage.From.ID)

	switch commandName {
	case "ultra", "ultrathink":
		easterEggRoll := bot.Random.Intn(bot.Config.GundamChance)
		if easterEggRoll == 0 {
			mobileSuitChoice := bot.Random.Intn(2)
			if mobileSuitChoice == 0 {
				log.Printf("Gundam easter egg triggered! (1/%d chance)", bot.Config.GundamChance)
				bot.sendGundamImage(incomingMessage)
			} else {
				log.Printf("Zaku easter egg triggered! (1/%d chance)", bot.Config.GundamChance)
				bot.sendZakuImage(incomingMessage)
			}
		} else {
			log.Printf("Sending random loading message")
			bot.sendLoadingMessage(incomingMessage)
		}
	default:
		log.Printf("Unknown command: /%s", commandName)
	}
}
