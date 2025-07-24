# Ultra Telegram Bot

A simple Telegram bot that responds to `/ultra` and `/ultrathink` commands with Claude Code loading messages.

## Setup

1. Create a new bot with [@BotFather](https://t.me/botfather) on Telegram
2. Copy the bot token
3. Set the environment variable:
   ```bash
   export TELEGRAM_BOT_TOKEN="your_bot_token_here"
   ```

## Running

```bash
source /etc/profile  # Load Go environment
go run main.go
```

## Commands

- `/ultra` - Returns a loading message
- `/ultrathink` - Returns a thinking/processing message

## Build

```bash
source /etc/profile
go build -o ultra-bot main.go
./ultra-bot
```