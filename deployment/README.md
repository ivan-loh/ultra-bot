# Deployment

Production deployment configurations for ultra-bot.

## Directory Structure

```
deployment/
├── docker/              # Docker build and compose files
│   ├── Dockerfile       # Multi-stage build (8.42MB final image)
│   └── docker-compose.yml
└── kubernetes/          # K8s manifests for cluster deployment
    ├── namespace.yaml
    ├── deployment.yaml
    ├── secret.yaml.template
    └── README.md
```

## Quick Start

### Docker Compose

```bash
cd deployment/docker
cp ../../.env.example .env
# Edit .env with your bot token
docker compose up -d
```

### Kubernetes

```bash
cd deployment/kubernetes
cp secret.yaml.template secret.yaml
# Edit secret.yaml with your bot token
kubectl apply -f .
```

## Container Registry

Public image available at:

```
ghcr.io/ivan-loh/ultra-bot:latest
```

## Build

Build the Docker image:

```bash
cd deployment/docker
docker build -t ghcr.io/ivan-loh/ultra-bot:latest .
```

## Push to Registry

```bash
docker push ghcr.io/ivan-loh/ultra-bot:latest
```

## Environment Variables

- `TELEGRAM_BOT_TOKEN` - Bot authentication token (required)
- `EASTER_EGG_CHANCE` - Probability factor (default: 100 = 1%)
- `IMAGE_TEXT_SPLIT` - Image response percentage (default: 50)
- `TZ` - Timezone (default: UTC)

## Security Notes

**Never commit secrets:**
- `.env` files are gitignored
- `deployment/kubernetes/secret.yaml` is gitignored
- Use templates (`secret.yaml.template`) for version control
