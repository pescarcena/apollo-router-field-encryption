# syntax=docker/dockerfile:1.7

# 1. Build stage
FROM golang:1.24-alpine AS builder

# Install build-time certificates and metadata
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Cache Go modules layer
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download -x

# Copy application source code
COPY . .

# Build static binary with stripped debug symbols and no host path leaking (-trimpath)
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-w -s -extldflags '-static'" \
    -o /app/coprocessor-bin ./cmd/coprocessor

# Create unprivileged non-root user (UID 10001) matching Kubernetes SecurityContext
RUN adduser -D -u 10001 -g "" appuser

# 2. Final stage (Minimal & Hardened Alpine)
FROM alpine:3.21

# Install CA certificates and timezone data for secure outbound TLS (Vault, JWKS)
RUN apk --no-cache add ca-certificates tzdata && \
    rm -rf /var/cache/apk/*

WORKDIR /app

# Copy non-root user metadata from builder
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

# Copy compiled static binary
COPY --from=builder --chown=10001:10001 /app/coprocessor-bin /app/coprocessor-bin

# Run as non-root user (UID 10001)
USER 10001:10001

EXPOSE 8081 9091

ENTRYPOINT ["/app/coprocessor-bin"]
