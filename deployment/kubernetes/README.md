# Kubernetes Deployment

Deploy ultra-bot to K3s cluster.

## Prerequisites

- kubectl configured with cluster access
- Telegram bot token from [@BotFather](https://t.me/botfather)

## Deployment Steps

### 1. Create Secret

Copy the template and fill in your bot token:

```bash
cp secret.yaml.template secret.yaml
# Edit secret.yaml and replace YOUR_BOT_TOKEN_HERE with actual token
```

**Important:** `secret.yaml` is gitignored and should never be committed.

### 2. Apply Manifests

```bash
kubectl apply -f namespace.yaml
kubectl apply -f secret.yaml
kubectl apply -f deployment.yaml
```

Or apply all at once:

```bash
kubectl apply -f .
```

### 3. Verify Deployment

```bash
# Check pod status
kubectl get pods -n bots

# View logs
kubectl logs -f deployment/ultra-bot -n bots

# Check deployment
kubectl get deployment ultra-bot -n bots
```

## Management

### View Logs

```bash
kubectl logs -f deployment/ultra-bot -n bots
```

### Restart Bot

```bash
kubectl rollout restart deployment/ultra-bot -n bots
```

### Update Image

```bash
kubectl set image deployment/ultra-bot -n bots ultra-bot=ghcr.io/ivan-loh/ultra-bot:latest
```

### Scale Replicas

```bash
kubectl scale deployment/ultra-bot -n bots --replicas=1
```

## Cleanup

```bash
kubectl delete -f deployment.yaml
kubectl delete -f secret.yaml
kubectl delete -f namespace.yaml
```

Or:

```bash
kubectl delete namespace bots
```

## Configuration

Edit values in `secret.yaml`:

- `TELEGRAM_BOT_TOKEN` - Your bot token (required)
- `EASTER_EGG_CHANCE` - Probability (default: 100 = 1%)
- `IMAGE_TEXT_SPLIT` - Image vs text percentage (default: 50)
- `TZ` - Timezone (default: UTC)

## Resource Usage

- **Requests:** 50m CPU, 64Mi memory
- **Limits:** 200m CPU, 128Mi memory
- **Image Size:** 8.42MB

## Security

- Read-only root filesystem
- All capabilities dropped
- No privilege escalation
- Runs from minimal scratch-based image
