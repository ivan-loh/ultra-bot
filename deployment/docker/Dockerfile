# Stage 1: Build
FROM golang:1.23-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary with static linking
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o ultra-telegram-bot \
    cmd/ultra-telegram/main.go

# Stage 2: Runtime (ultra-minimal with scratch)
FROM scratch

# Copy CA certificates for HTTPS to Telegram API
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the binary from builder
COPY --from=builder /build/ultra-telegram-bot /ultra-telegram-bot

# Copy assets directory
COPY --from=builder /build/assets /assets

# Command to run
ENTRYPOINT ["/ultra-telegram-bot"]