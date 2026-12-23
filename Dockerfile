# Stage 1: Build Vue 3 + Vite SPA (relative /api/v1 & /api/v1/ws for same-origin deploys)
FROM node:22-alpine AS frontend-builder
WORKDIR /frontend

COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
ENV VITE_API_URL=/api/v1
ENV VITE_WS_URL=/api/v1/ws
RUN npm run build

# Stage 2: Build Go backend & optional seeder binaries
FROM golang:1.24-alpine AS backend-builder
WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/quizmaster ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/seed ./cmd/seed

# Stage 3: Minimal production runtime (includes poppler-utils for PDF quiz generation)
FROM alpine:3.21
WORKDIR /app

RUN apk add --no-cache ca-certificates wget poppler-utils

COPY --from=backend-builder /app/quizmaster /app/quizmaster
COPY --from=backend-builder /app/seed /app/seed
COPY migrations ./migrations
COPY --from=frontend-builder /frontend/dist ./static

ENV APP_ENV=production
ENV PORT=7000
ENV STATIC_DIR=/app/static

EXPOSE 7000

HEALTHCHECK --interval=15s --timeout=3s --start-period=15s --retries=3 \
  CMD wget -qO- "http://localhost:${PORT:-7000}/health" || exit 1

ENTRYPOINT ["/app/quizmaster"]
