# Ultra Telegram Bot

A minimal Telegram bot implementation in Go, featuring interface-based design for testability and a containerized deployment footprint of 7.68MB.

## Architecture

The project follows standard Go project layout patterns with a focus on simplicity and testability:

- **Interface-based design**: Core bot functionality abstracted through `BotAPI` interface, enabling testing without Telegram API credentials
- **Single dependency**: Uses only `github.com/go-telegram-bot-api/telegram-bot-api/v5`
- **Graceful shutdown**: Signal-based context cancellation with configurable grace period
- **Retry logic**: Exponential backoff with configurable attempts for API calls
- **Image caching**: Assets loaded into memory on startup to minimize I/O

## Project Structure

```
.
├── cmd/
│   └── ultra-telegram/    # Application entry point
├── internal/
│   ├── bot/              # Core bot logic, handlers, interfaces
│   ├── config/           # Configuration management
│   ├── logging/          # Logging setup and rotation
│   └── testutil/         # Test utilities and mocks
├── assets/               # Static image resources
├── Dockerfile            # Multi-stage Docker build
└── docker-compose.yml    # Orchestration configuration
```

## Prerequisites

- Go 1.20 or later (for local development)
- Docker and Docker Compose (for containerized deployment)
- Telegram bot token from [@BotFather](https://t.me/botfather)

## Configuration

Environment variables:

```bash
TELEGRAM_BOT_TOKEN    # Required: Bot authentication token
EASTER_EGG_CHANCE     # Optional: Probability factor (default: 100)
IMAGE_TEXT_SPLIT      # Optional: Image response percentage (default: 50)
TZ                    # Optional: Timezone (default: UTC)
```

Create `.env` from template:

```bash
cp .env.example .env
# Edit .env with your configuration
```

## Development

### Local Development

Build and run:

```bash
go build -o ultra-telegram-bot cmd/ultra-telegram/main.go
./ultra-telegram-bot
```

### Testing

Run test suite:

```bash
go test ./...
```

Run with coverage:

```bash
go test ./... -cover
```

Current coverage: 67.4% (bot), 81.8% (config), 17.6% (logging)

### Project Guidelines

- All code must be testable without real Telegram API access
- Use interface-based design for external dependencies
- Maintain test coverage above 65% for core packages
- Run `go test ./...` before committing changes

## Deployment

### Docker

Build image:

```bash
docker compose build
```

Start service:

```bash
docker compose up -d
```

View logs:

```bash
docker compose logs -f
```

Stop service:

```bash
docker compose down
```

The multi-stage Docker build produces a 7.68MB image using distroless base.

### Graceful Shutdown

The bot handles SIGTERM and SIGINT signals with a 2-second grace period for in-flight operations. Docker stop commands will complete cleanly without force-kill.

## Implementation Details

### Retry Mechanism

API calls implement exponential backoff with:
- Maximum 3 retry attempts
- Backoff delay: 2^attempt seconds
- Maximum delay cap: 30 seconds

### Logging

Logs are written to both stdout and `bot.log` file. Log rotation triggers when file exceeds 200 lines, keeping the most recent 100 lines.

### Testing Architecture

Mock implementation (`MockBotAPI`) provides:
- Configurable error injection
- Message capture for assertion
- Update channel simulation
- No external API dependencies

## Commands

Available bot commands:

- `/ultra` or `/ultrathink` - Trigger response
- `/gundam` - Themed response variant
- `/zaku` - Alternative themed response

Note: `/stats` command documented but not yet implemented.
