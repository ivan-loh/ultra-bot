package bot

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (bot *Bot) sendGundamImage(incomingMessage *tgbotapi.Message) {
	if CachedGundamImage == nil {
		log.Printf("Gundam image not cached, using text fallback")
		bot.sendGundamTextMessage(incomingMessage)
		return
	}

	photoMessage := tgbotapi.NewPhoto(incomingMessage.Chat.ID, tgbotapi.FileBytes{Name: "gundam.jpg", Bytes: CachedGundamImage})
	photoMessage.Caption = gundamCaption
	photoMessage.ReplyToMessageID = incomingMessage.MessageID

	sendError := RetryOperation(func() error {
		_, apiError := bot.API.Send(photoMessage)
		return apiError
	}, "Send Gundam image")

	if sendError != nil {
		log.Printf("Falling back to text message")
		bot.sendGundamTextMessage(incomingMessage)
	} else {
		log.Printf("Successfully sent Gundam image")
	}
}

func (bot *Bot) sendGundamTextMessage(incomingMessage *tgbotapi.Message) {
	textMessage := tgbotapi.NewMessage(incomingMessage.Chat.ID, gundamCaption)
	textMessage.ReplyToMessageID = incomingMessage.MessageID

	RetryOperation(func() error {
		_, apiError := bot.API.Send(textMessage)
		return apiError
	}, "Send Gundam text")
}


func (bot *Bot) sendLoadingMessage(incomingMessage *tgbotapi.Message) {
	randomMessageText := loadingMessages[bot.Random.Intn(len(loadingMessages))]
	textMessage := tgbotapi.NewMessage(incomingMessage.Chat.ID, randomMessageText)
	textMessage.ReplyToMessageID = incomingMessage.MessageID

	sendError := RetryOperation(func() error {
		_, apiError := bot.API.Send(textMessage)
		return apiError
	}, "Send loading message")

	if sendError == nil {
		log.Printf("Sent loading message: %.50s...", randomMessageText)
	}
}

func (bot *Bot) sendGundamLoadingMessage(incomingMessage *tgbotapi.Message) {
	randomMessageText := gundamMessages[bot.Random.Intn(len(gundamMessages))]
	textMessage := tgbotapi.NewMessage(incomingMessage.Chat.ID, randomMessageText)
	textMessage.ReplyToMessageID = incomingMessage.MessageID

	sendError := RetryOperation(func() error {
		_, apiError := bot.API.Send(textMessage)
		return apiError
	}, "Send Gundam loading message")

	if sendError == nil {
		log.Printf("Sent Gundam message: %.50s...", randomMessageText)
	}
}


func (bot *Bot) sendZakuImage(incomingMessage *tgbotapi.Message) {
	if CachedZakuImage == nil {
		log.Printf("Zaku image not cached, using text fallback")
		bot.sendZakuTextMessage(incomingMessage)
		return
	}

	photoMessage := tgbotapi.NewPhoto(incomingMessage.Chat.ID, tgbotapi.FileBytes{Name: "zaku.jpg", Bytes: CachedZakuImage})
	photoMessage.Caption = zakuCaption
	photoMessage.ReplyToMessageID = incomingMessage.MessageID

	sendError := RetryOperation(func() error {
		_, apiError := bot.API.Send(photoMessage)
		return apiError
	}, "Send Zaku image")

	if sendError != nil {
		log.Printf("Falling back to text message")
		bot.sendZakuTextMessage(incomingMessage)
	} else {
		log.Printf("Successfully sent Zaku image")
	}
}

func (bot *Bot) sendZakuTextMessage(incomingMessage *tgbotapi.Message) {
	textMessage := tgbotapi.NewMessage(incomingMessage.Chat.ID, zakuCaption)
	textMessage.ReplyToMessageID = incomingMessage.MessageID

	RetryOperation(func() error {
		_, apiError := bot.API.Send(textMessage)
		return apiError
	}, "Send Zaku text")
}

func (bot *Bot) sendZakuLoadingMessage(incomingMessage *tgbotapi.Message) {
	randomMessageText := zakuMessages[bot.Random.Intn(len(zakuMessages))]
	textMessage := tgbotapi.NewMessage(incomingMessage.Chat.ID, randomMessageText)
	textMessage.ReplyToMessageID = incomingMessage.MessageID

	sendError := RetryOperation(func() error {
		_, apiError := bot.API.Send(textMessage)
		return apiError
	}, "Send Zaku loading message")

	if sendError == nil {
		log.Printf("Sent Zaku message: %.50s...", randomMessageText)
	}
}
