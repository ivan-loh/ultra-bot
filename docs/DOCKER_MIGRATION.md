# Docker Migration Guide

## Overview
This guide explains how to transition from the script-based deployment to Docker container deployment for the Ultra Telegram Bot.

## Benefits of Docker Deployment
- **Ultra-minimal container** (~10MB using distroless base)
- **Automatic restart** on system boot or failures
- **Better resource isolation**
- **Consistent environment** across different systems
- **Easy deployment** with single command

## Migration Steps

### 1. Set Up Environment Variables
Create a `.env` file from the example:
```bash
cp .env.example .env
```

Edit `.env` and add your bot token:
```
TELEGRAM_BOT_TOKEN=your_actual_bot_token_here
```

### 2. Build the Docker Image
```bash
make docker-build
```

### 3. Run the Container
```bash
make docker-run
```

The bot will now run in the background with automatic restart enabled.

## Docker Commands

| Command | Description |
|---------|-------------|
| `make docker-build` | Build the Docker image |
| `make docker-run` | Start the bot container (detached) |
| `make docker-down` | Stop and remove the container |
| `make docker-logs` | View container logs (follow mode) |
| `make docker-restart` | Restart the container |
| `make docker-status` | Check container status |

## Auto-Start on Boot
The docker-compose configuration includes `restart: unless-stopped`, which means:
- The container will automatically restart if it crashes
- The container will automatically start when Docker daemon starts (system boot)
- The container will stay stopped if manually stopped

## Comparison: Scripts vs Docker

| Aspect | Script-based | Docker |
|--------|--------------|--------|
| Setup | Multiple scripts needed | Single docker-compose file |
| Dependencies | System Go installation | None (bundled in container) |
| Restart policy | Custom scripts/systemd | Built-in Docker restart |
| Resource usage | Full Go runtime | ~10MB container |
| Logs | Manual management | Docker logging driver |
| Environment | System-dependent | Consistent everywhere |

## Removing Old Scripts
Once you've confirmed the Docker setup works, you can remove the old scripts:
```bash
rm -rf scripts/
rm dev.sh run.sh test.sh watch-logs.sh
```

## Troubleshooting

### Check if container is running
```bash
make docker-status
```

### View logs
```bash
make docker-logs
```

### Rebuild after code changes
```bash
make docker-build
make docker-restart
```

### Stop the container
```bash
make docker-down
```

## Security Notes
- The container runs as non-root user (UID 1000)
- Uses distroless base image (minimal attack surface)
- No shell or package manager in the final image
- Environment variables are used for secrets (never hardcoded)