# Ultra Telegram Bot

A simple Telegram bot that responds to `/ultra`, `/ultrathink`, and `/gundam` commands with creative loading messages and Gundam easter eggs.

## Setup

1. Create a new bot with [@BotFather](https://t.me/botfather) on Telegram
2. Copy the bot token
3. Set the environment variable:
   ```bash
   export TELEGRAM_BOT_TOKEN="your_bot_token_here"
   ```

## Adding Gundam Image (Optional)

To enable the Gundam image feature, you need to add a valid image file:

1. **Download any RX-78 Gundam image** and save it as `rx78_gundam.jpg`
2. **Or use this command** to get a placeholder:
   ```bash
   # Create a simple test image (requires ImageMagick)
   convert -size 400x300 xc:blue -fill white -pointsize 24 -gravity center \
     -annotate +0+0 "RX-78\nGUNDAM" rx78_gundam.jpg
   ```
3. **Or manually download** any Gundam image from the web and rename it to `rx78_gundam.jpg`

**Without an image:** The bot will automatically fall back to text messages.

## Running

**Development (auto-restart on code changes):**
```bash
./dev.sh
```

**Production:**
```bash
./run.sh
```

**Manual:**
```bash
source /etc/profile
export TELEGRAM_BOT_TOKEN="your_token"
go run main.go
```

## Commands

- `/ultra` - Random loading message (10% chance for Gundam)
- `/ultrathink` - Same as `/ultra`
- `/gundam` - Gundam-themed messages (50% chance for image/text)

## Testing

```bash
./test.sh
```

## Build

```bash
source /etc/profile
go build -o ultra-bot main.go
./ultra-bot
```

## Image Troubleshooting

If you see "image not found" errors in logs:

1. Check if `rx78_gundam.jpg` exists: `ls -la rx78_gundam.jpg`
2. Check if it's a valid image: `file rx78_gundam.jpg`
3. Ensure file size > 1KB: `du -h rx78_gundam.jpg`

The bot will work perfectly without images - they're just an optional easter egg!