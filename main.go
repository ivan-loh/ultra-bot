package main

import (
	"fmt"
	"io"
	"log"
	"math/rand"
	"os"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const (
	gundamChance  = 10
	gundamPath    = "rx78_gundam.jpg"
	zakuPath      = "zaku_char.jpg"
	logFile       = "bot.log"
	maxLogLines   = 200
	gundamCaption = "🤖 RX-78-2 GUNDAM DEPLOYMENT SEQUENCE 🚀\n⚔️ MOBILE SUIT OPERATIONAL ⚔️\n🎯 Mission: Neural Network Optimization\n🔋 Minovsky Reactor: 100% OUTPUT\n🛡️ Beam Saber: IGNITED"
	zakuCaption   = "🔴 MS-06S ZAKU II CHAR CUSTOM ACTIVATED 🔴\n⚡ RED COMET PROTOCOLS ENGAGED ⚡\n🎯 Target: Federation Forces\n🚀 Speed: 3x NORMAL OUTPUT\n⚔️ Heat Hawk: READY FOR COMBAT"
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

var zakuMessages = []string{
	"🔴 Red Comet protocols activating...",
	"⚡ Zeon mobile suit OS booting...",
	"🛡️ Reinforcing Zaku armor plating...",
	"🎯 Mono-eye targeting online...",
	"🔧 Heat hawk systems charging...",
	"⚔️ Zaku machine gun loaded...",
	"🚀 Boosting thruster output x3...",
	"📡 Linking to Zeon command...",
	"🔴 Char's custom modifications active...",
	"⚙️ Mobile suit performance at 300%...",
	"🌟 Red Comet reflexes engaged...",
	"🎭 Ace pilot neural sync complete...",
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

func setupLogging() {
	// Create or open log file
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Printf("Failed to open log file: %v", err)
		return
	}

	// Create multi-writer for both console and file
	multiWriter := io.MultiWriter(os.Stdout, file)
	log.SetOutput(multiWriter)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func rotateLogIfNeeded() {
	content, err := os.ReadFile(logFile)
	if err != nil {
		return // File doesn't exist or can't read, skip rotation
	}

	lines := 0
	for _, b := range content {
		if b == '\n' {
			lines++
		}
	}

	if lines > maxLogLines {
		// Keep only the last maxLogLines/2 lines to avoid constant rotation
		contentStr := string(content)
		allLines := []rune(contentStr)
		newlineCount := 0
		keepFromIndex := 0

		// Find where to start keeping (from line maxLogLines/2)
		for i, r := range allLines {
			if r == '\n' {
				newlineCount++
				if newlineCount == lines-maxLogLines/2 {
					keepFromIndex = i + 1
					break
				}
			}
		}

		truncatedContent := string(allLines[keepFromIndex:])
		err = os.WriteFile(logFile, []byte(fmt.Sprintf("=== Log rotated at %s ===\n%s", time.Now().Format("2006-01-02 15:04:05"), truncatedContent)), 0666)
		if err != nil {
			log.Printf("Failed to rotate log: %v", err)
		}
	}
}

func main() {
	setupLogging()
	rotateLogIfNeeded()
	
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN environment variable is required")
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal("Failed to create bot:", err)
	}

	log.Printf("🤖 Bot authorized as %s", bot.Self.UserName)

	updates := bot.GetUpdatesChan(tgbotapi.NewUpdate(0))
	for update := range updates {
		if update.Message != nil && update.Message.IsCommand() {
			handleCommand(bot, update.Message)
		}
	}
}

func handleCommand(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	cmd := message.Command()
	user := message.From.UserName
	if user == "" {
		user = message.From.FirstName
	}
	
	log.Printf("📨 Command /%s from @%s (ID: %d)", cmd, user, message.From.ID)
	
	switch cmd {
	case "ultra", "ultrathink":
		if rng.Intn(gundamChance) == 0 {
			// 50/50 chance between Gundam and Zaku for easter egg
			if rng.Intn(2) == 0 {
				log.Printf("🎯 Gundam easter egg triggered! (1/%d chance)", gundamChance)
				sendGundamImage(bot, message)
			} else {
				log.Printf("🎯 Zaku easter egg triggered! (1/%d chance)", gundamChance)
				sendZakuImage(bot, message)
			}
		} else {
			log.Printf("💭 Sending random loading message")
			sendLoadingMessage(bot, message)
		}
	case "gundam":
		if rng.Intn(2) == 0 {
			log.Printf("🤖 Gundam image mode (1/2 chance)")
			sendGundamImage(bot, message)
		} else {
			log.Printf("🤖 Gundam text mode (1/2 chance)")
			sendGundamLoadingMessage(bot, message)
		}
	case "zaku":
		if rng.Intn(2) == 0 {
			log.Printf("🔴 Zaku image mode (1/2 chance)")
			sendZakuImage(bot, message)
		} else {
			log.Printf("🔴 Zaku text mode (1/2 chance)")
			sendZakuLoadingMessage(bot, message)
		}
	default:
		log.Printf("❓ Unknown command: /%s", cmd)
	}
}

func sendGundamImage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	// Check if image file exists and is a valid image
	if info, err := os.Stat(gundamPath); err != nil || info.Size() < 1000 {
		log.Printf("Gundam image file not found or invalid (size: %v), using text fallback", 
			func() int64 { if info != nil { return info.Size() } else { return 0 } }())
		sendGundamTextMessage(bot, message)
		return
	}

	photo := tgbotapi.NewPhoto(message.Chat.ID, tgbotapi.FilePath(gundamPath))
	photo.Caption = gundamCaption
	photo.ReplyToMessageID = message.MessageID

	if _, err := bot.Send(photo); err != nil {
		log.Printf("❌ Failed to send Gundam image: %v", err)
		log.Printf("Falling back to text message")
		sendGundamTextMessage(bot, message)
	} else {
		log.Printf("✅ Successfully sent Gundam image")
	}
}

func sendGundamTextMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	msg := tgbotapi.NewMessage(message.Chat.ID, gundamCaption)
	msg.ReplyToMessageID = message.MessageID
	
	if _, err := bot.Send(msg); err != nil {
		log.Printf("Failed to send text message: %v", err)
	}
}

func sendLoadingMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	text := loadingMessages[rng.Intn(len(loadingMessages))]
	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	msg.ReplyToMessageID = message.MessageID

	if _, err := bot.Send(msg); err != nil {
		log.Printf("❌ Failed to send loading message: %v", err)
	} else {
		log.Printf("✅ Sent loading message: %.50s...", text)
	}
}

func sendGundamLoadingMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	text := gundamMessages[rng.Intn(len(gundamMessages))]
	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	msg.ReplyToMessageID = message.MessageID

	if _, err := bot.Send(msg); err != nil {
		log.Printf("❌ Failed to send Gundam message: %v", err)
	} else {
		log.Printf("✅ Sent Gundam message: %.50s...", text)
	}
}

func sendZakuImage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	// Check if image file exists and is a valid image
	if info, err := os.Stat(zakuPath); err != nil || info.Size() < 1000 {
		log.Printf("Zaku image file not found or invalid (size: %v), using text fallback", 
			func() int64 { if info != nil { return info.Size() } else { return 0 } }())
		sendZakuTextMessage(bot, message)
		return
	}

	photo := tgbotapi.NewPhoto(message.Chat.ID, tgbotapi.FilePath(zakuPath))
	photo.Caption = zakuCaption
	photo.ReplyToMessageID = message.MessageID

	if _, err := bot.Send(photo); err != nil {
		log.Printf("❌ Failed to send Zaku image: %v", err)
		log.Printf("Falling back to text message")
		sendZakuTextMessage(bot, message)
	} else {
		log.Printf("✅ Successfully sent Zaku image")
	}
}

func sendZakuTextMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	msg := tgbotapi.NewMessage(message.Chat.ID, zakuCaption)
	msg.ReplyToMessageID = message.MessageID
	
	if _, err := bot.Send(msg); err != nil {
		log.Printf("❌ Failed to send Zaku text message: %v", err)
	}
}

func sendZakuLoadingMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	text := zakuMessages[rng.Intn(len(zakuMessages))]
	msg := tgbotapi.NewMessage(message.Chat.ID, text)
	msg.ReplyToMessageID = message.MessageID

	if _, err := bot.Send(msg); err != nil {
		log.Printf("❌ Failed to send Zaku message: %v", err)
	} else {
		log.Printf("✅ Sent Zaku message: %.50s...", text)
	}
}