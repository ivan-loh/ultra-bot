package bot

import (
	"log"
	"math/rand"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func (b *Bot) sendGundamImage(message *tgbotapi.Message) {
	if CachedGundamImage == nil {
		log.Printf("Gundam image not cached, using text fallback")
		b.sendGundamTextMessage(message)
		return
	}

	photo := tgbotapi.NewPhoto(message.Chat.ID, tgbotapi.FileBytes{Name: "gundam.jpg", Bytes: CachedGundamImage})
	photo.Caption = gundamCaption
	photo.ReplyToMessageID = message.MessageID

	err := RetryOperation(func() error {
		_, err := b.API.Send(photo)
		return err
	}, "Send Gundam image")

	if err != nil {
		log.Printf("Falling back to text message")
		b.sendGundamTextMessage(message)
	} else {
		log.Printf("Successfully sent Gundam image")
	}
}

func (b *Bot) sendGundamTextMessage(message *tgbotapi.Message) {
	msg := tgbotapi.NewMessage(message.Chat.ID, gundamCaption)
	msg.ReplyToMessageID = message.MessageID

	RetryOperation(func() error {
		_, err := b.API.Send(msg)
		return err
	}, "Send Gundam text")
}

func (b *Bot) sendLoadingMessage(message *tgbotapi.Message) {
	text := loadingMessages[rand.Intn(len(loadingMessages))]
	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	msg.ReplyToMessageID = message.MessageID

	err := RetryOperation(func() error {
		_, err := b.API.Send(msg)
		return err
	}, "Send loading message")

	if err == nil {
		log.Printf("Sent loading message: %.50s...", text)
	}
}

func (b *Bot) sendGundamLoadingMessage(message *tgbotapi.Message) {
	text := gundamMessages[rand.Intn(len(gundamMessages))]
	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	msg.ReplyToMessageID = message.MessageID

	err := RetryOperation(func() error {
		_, err := b.API.Send(msg)
		return err
	}, "Send Gundam loading message")

	if err == nil {
		log.Printf("Sent Gundam message: %.50s...", text)
	}
}

func (b *Bot) sendZakuImage(message *tgbotapi.Message) {
	if CachedZakuImage == nil {
		log.Printf("Zaku image not cached, using text fallback")
		b.sendZakuTextMessage(message)
		return
	}

	photo := tgbotapi.NewPhoto(message.Chat.ID, tgbotapi.FileBytes{Name: "zaku.jpg", Bytes: CachedZakuImage})
	photo.Caption = zakuCaption
	photo.ReplyToMessageID = message.MessageID

	err := RetryOperation(func() error {
		_, err := b.API.Send(photo)
		return err
	}, "Send Zaku image")

	if err != nil {
		log.Printf("Falling back to text message")
		b.sendZakuTextMessage(message)
	} else {
		log.Printf("Successfully sent Zaku image")
	}
}

func (b *Bot) sendZakuTextMessage(message *tgbotapi.Message) {
	msg := tgbotapi.NewMessage(message.Chat.ID, zakuCaption)
	msg.ReplyToMessageID = message.MessageID

	RetryOperation(func() error {
		_, err := b.API.Send(msg)
		return err
	}, "Send Zaku text")
}

func (b *Bot) sendZakuLoadingMessage(message *tgbotapi.Message) {
	text := zakuMessages[rand.Intn(len(zakuMessages))]
	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	msg.ReplyToMessageID = message.MessageID

	err := RetryOperation(func() error {
		_, err := b.API.Send(msg)
		return err
	}, "Send Zaku loading message")

	if err == nil {
		log.Printf("Sent Zaku message: %.50s...", text)
	}
}
