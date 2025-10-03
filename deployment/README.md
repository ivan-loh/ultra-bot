# Deployment

## Docker

Build from project root:

```bash
docker build -f deployment/Dockerfile -t ghcr.io/ivan-loh/ultra-bot:latest .
```

Push to registry:

```bash
docker push ghcr.io/ivan-loh/ultra-bot:latest
```

Or use compose:

```bash
cd deployment
docker compose up -d
```

Note: Binary is built for linux/amd64 architecture via GOARCH=amd64 flag in Dockerfile. Final image is 8.42MB using scratch base.

## Kubernetes

Create secret from template:

```bash
cp secret.yaml.template secret.yaml
# Edit secret.yaml with credentials
```

Deploy:

```bash
kubectl apply -f namespace.yaml
kubectl apply -f secret.yaml
kubectl apply -f deployment.yaml
```

View logs:

```bash
kubectl logs -f deployment/ultra-bot -n bots
```

## Environment Variables

- `TELEGRAM_BOT_TOKEN` - Bot token (required)
- `EASTER_EGG_CHANCE` - Probability (default: 100)
- `IMAGE_TEXT_SPLIT` - Image percentage (default: 50)
- `TZ` - Timezone (default: UTC)

## Security

Never commit `secret.yaml`. Use `secret.yaml.template` for version control.
