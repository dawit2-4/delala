# Build stage (go.mod requires Go 1.26)
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o server ./cmd/server

# Final stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata wget

RUN addgroup -g 1000 -S appgroup && \
    adduser -u 1000 -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/.env.example .env.example

# Local media uploads (mount a volume here in compose)
RUN mkdir -p /app/uploads && chown -R appuser:appgroup /app

USER appuser

ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8080 \
    UPLOAD_DIR=/app/uploads

EXPOSE 8080

# PORT is injected by managed hosts (Render); SERVER_PORT/8080 locally.
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${PORT:-8080}/health" || exit 1

CMD ["./server"]
