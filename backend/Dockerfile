# Multi-stage build for Go Backend (SQLite + embedded migrations)
FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -o /app/bin/api ./cmd/api/main.go

# Minimal Production Runtime
FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata curl sqlite && \
    addgroup -S appgroup && adduser -S appuser -G appgroup && \
    mkdir -p /app/data && chown -R appuser:appgroup /app/data

COPY --from=builder /app/bin/api /app/bin/api

ENV DATABASE_PATH=/app/data/dunia_snack.db
USER appuser

EXPOSE 8081

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -sf http://localhost:8081/api/health || exit 1

ENTRYPOINT ["/app/bin/api"]
