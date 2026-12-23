# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/quizmaster ./cmd/server

# Runtime stage
FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache ca-certificates wget

COPY --from=builder /app/quizmaster /app/quizmaster
COPY migrations ./migrations

EXPOSE 7000

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://localhost:7000/health || exit 1

ENTRYPOINT ["/app/quizmaster"]
