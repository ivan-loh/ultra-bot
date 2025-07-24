package main

import (
	"log"
	"math/rand"
	"os"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	gundamChance  = 10
	imagePath     = "rx78_gundam.jpg"
	gundamCaption = "🤖 RX-78-2 GUNDAM DEPLOYMENT SEQUENCE 🚀\n⚔️ MOBILE SUIT OPERATIONAL ⚔️\n🎯 Mission: Neural Network Optimization\n🔋 Minovsky Reactor: 100% OUTPUT\n🛡️ Beam Saber: IGNITED"
)

var gundamMessages = []string{
	"🤖 Calibrating Minovsky reactors...",
	"⚡ Synchronizing mobile suit OS...",
	"🛡️ Activating Luna Titanium armor...",
	"🎯 Targeting system initializing...",
	"🔧 Adjusting joint servos...",
	"⚔️ Beam saber energy charging...",
	"🚀 Thrusters warming up...",
	"📡 Communicating with White Base...",
	"🔮 Psycommu system calibrating...",
	"⚙️ Mobile suit diagnostics running...",
	"🌟 Newtype reflexes enhancing...",
	"🎭 Pilot neural link established...",
}

var loadingMessages = []string{
	"🔄 Discombobulating the neural pathways...",
	"⚡ Recalibrating quantum processors...",
	"🧬 Synthesizing contextual matrices...",
	"🔧 Optimizing synaptic connections...",
	"🎯 Triangulating semantic vectors...",
	"🌊 Harmonizing data streams...",
	"🚀 Initializing cognitive engines...",
	"⚙️ Compiling thought patterns...",
	"🔮 Crystallizing understanding...",
	"🎭 Orchestrating response protocols...",
	"💫 Materializing insights...",
	"🌀 Turbulencing through possibilities...",
	"🧠 Engaging deep contemplation mode...",
	"🤔 Ruminating through complexity layers...",
	"💭 Percolating profound possibilities...",
	"🎓 Cogitating with academic rigor...",
	"🔍 Excavating nuanced understanding...",
	"🌌 Navigating conceptual constellations...",
	"🔬 Dissecting multidimensional variables...",
	"🎯 Penetrating analytical depths...",
	"⚡ Supercharging intellectual circuits...",
	"🌊 Diving into contemplative currents...",
	"🔥 Igniting synaptic firestorms...",
	"🎨 Sculpting elegant solutions...",
	"🔮 Defragmenting memory clusters...",
	"🎪 Juggling probabilistic outcomes...",
	"🌟 Constellation-mapping data points...",
	"🔬 Molecularizing abstract concepts...",
	"🎵 Harmonizing algorithmic frequencies...",
	"🌪️ Whirlwinding through logic trees...",
	"🔍 Magnifying microscopic details...",
	"🎭 Choreographing cognitive ballet...",
	"⚗️ Distilling pure understanding...",
	"🌈 Refracting prismatic insights...",
	"🎯 Calibrating precision instruments...",
	"🔧 Tinkering with quantum mechanics...",
	"💡 Illuminating dark matter thoughts...",
	"🎨 Painting digital masterpieces...",
	"🌸 Blossoming computational flowers...",
	"🔄 Cyclotroning particle accelerations...",
	"🎪 Balancing chaotic equilibriums...",
	"🌊 Surfing electromagnetic waves...",
	"⚡ Bootstrapping neural networks...",
	"🔮 Prophesying algorithmic futures...",
	"🎭 Improvising jazz algorithms...",
	"🌟 Supernova-ing brilliant ideas...",
	"🔬 Experimenting with reality matrices...",
	"🎵 Orchestrating symphonic solutions...",
	"🌪️ Tornadoing through data storms...",
	"🔍 Zooming into infinite recursions...",
}

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func main() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal("Failed to create bot:", err)
	}

	log.Printf("Bot authorized as %s", bot.Self.UserName)

	updates := bot.GetUpdatesChan(tgbotapi.NewUpdate(0))
	for update := range updates {
		if update.Message != nil && update.Message.IsCommand() {
			handleCommand(bot, update.Message)
		}
	}
}

func handleCommand(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	switch message.Command() {
	case "ultra", "ultrathink":
		if rng.Intn(gundamChance) == 0 {
			sendGundamImage(bot, message)
		} else {
			sendLoadingMessage(bot, message)
		}
	case "gundam":
		if rng.Intn(2) == 0 {
			sendGundamImage(bot, message)
		} else {
			sendGundamLoadingMessage(bot, message)
		}
	}
}

func sendGundamImage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	// Check if image file exists and is valid
	if info, err := os.Stat(imagePath); err != nil || info.Size() < 1000 {
		log.Printf("Image file not found or invalid, using text fallback")
		msg := tgbotapi.NewMessage(message.Chat.ID, gundamCaption)
		msg.ReplyToMessageID = message.MessageID
		bot.Send(msg)
		return
	}

	photo := tgbotapi.NewPhoto(message.Chat.ID, tgbotapi.FilePath(imagePath))
	photo.Caption = gundamCaption
	photo.ReplyToMessageID = message.MessageID

	if _, err := bot.Send(photo); err != nil {
		log.Printf("Failed to send image: %v", err)
		// Fallback to text message
		msg := tgbotapi.NewMessage(message.Chat.ID, gundamCaption)
		msg.ReplyToMessageID = message.MessageID
		bot.Send(msg)
	}
}

func sendLoadingMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	text := loadingMessages[rng.Intn(len(loadingMessages))]
	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	msg.ReplyToMessageID = message.MessageID

	if _, err := bot.Send(msg); err != nil {
		log.Printf("Failed to send message: %v", err)
	}
}

func sendGundamLoadingMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	text := gundamMessages[rng.Intn(len(gundamMessages))]
	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	msg.ReplyToMessageID = message.MessageID

	if _, err := bot.Send(msg); err != nil {
		log.Printf("Failed to send message: %v", err)
	}
}