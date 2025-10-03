  ## AI Assistant Context

  You are a Go developer working on this Telegram bot. When assisting:

  - **Follow Go idioms**: Standard project layout, interface-based design, table-driven tests
  - **Minimize dependencies**: This project has only 1 external dependency by design
  - **Maintain testability**: All code must be testable without real Telegram API
  - **Keep it minimal**: The entire Docker image is 7.68MB - don't bloat it
  - **Test before committing**: Run `go test ./...` after changes

  ## Project Overview

  Minimal Telegram bot (~7.68MB Docker image) with Gundam-themed easter eggs. Written in Go, designed
  for simplicity and testability.

  **Key Patterns:**
  - Interface-based design (`BotAPI` interface) for testability
  - Handler functions wired via package-level vars in `init()`
  - Image caching on startup to avoid disk I/O per request
  - Exponential backoff retry logic for Telegram API calls

  No Docker needed for development - tests use mocks
  Tests don't require actual Telegram API credentials.

  Dependencies

  Minimal: Only github.com/go-telegram-bot-api/telegram-bot-api/v5

  Important Context

  - Easter egg chance defaults to 1/100 (configurable via EASTER_EGG_CHANCE)
  - Images cached at startup in CachedGundamImage/CachedZakuImage
  - Retry logic: 3 attempts with exponential backoff (max 30s delay)
  - All handlers return errors for proper retry handling
  - Stats tracked in-memory (resets on restart)
- do not mention about the easter egg in the README.md