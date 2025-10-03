# Ultra Telegram Bot

Minimal Telegram bot with Gundam easter eggs (7.68MB Docker image).

## Quick Start

1. **Get a bot token from [@BotFather](https://t.me/botfather)**

2. **Setup environment**
   ```bash
   cp .env.example .env
   # Edit .env and add your bot token
   ```

3. **Run the bot**
   ```bash
   docker compose up -d
   ```

## Docker Commands

```bash
# Start bot (auto-restarts on failure/boot)
docker compose up -d

# View logs
docker compose logs -f

# Check status
docker compose ps

# Restart
docker compose restart

# Stop
docker compose down

# Rebuild after code changes
docker compose build
docker compose up -d
```

## Bot Commands

- `/ultra` or `/ultrathink` - Random loading message
- `/gundam` - Gundam-themed messages  
- `/zaku` - Zaku-themed messages
- `/stats` - Bot statistics

## Clean Up

```bash
# Stop and remove everything
docker compose down -v

# Remove build cache (if needed)
docker system prune -a
```

## Configuration

Edit `.env` file:
- `TELEGRAM_BOT_TOKEN` - Your bot token (required)
- `EASTER_EGG_CHANCE` - 1 in N chance (default: 100)
- `IMAGE_TEXT_SPLIT` - Image vs text % (default: 50)