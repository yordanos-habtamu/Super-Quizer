# QuizMaster (Super-Quizer) — Real-Time Multiplayer Trivia Platform

A full-stack real-time multiplayer trivia web application built with **Go (Gin, Gorilla WebSocket, PostgreSQL, Redis)** and **Vue 3 (Vite, Pinia, Vue Router, TailwindCSS)**.

## Features

- 🎯 **Multiple Game Modes**: Ranked 1v1 ELO matchmaking, Solo Practice, AI `QuizBot` fallback, Direct Friend Challenges & Rematch, and Private Party/Club Rooms (2–20 players)
- 🔄 **Resilient Real-Time Engine**: Server-authoritative cancellable timers, mid-match reconnection grace window + state sync, keyboard shortcuts (`1`–`4`), Web Audio sound effects, quick emotes, and post-question explanations
- 🤖 **AI-Powered Quiz Generation**: Multi-provider LLM quiz generator (**Gemini**, **OpenAI**, **Anthropic**) supporting AES-256-GCM encrypted BYOK user API keys and optional server-managed keys
- ✍️ **Full Quiz Builder**: Create, edit, search, filter, and manage public or club-scoped quizzes without exposing answer keys to players
- 🏰 **Clubs & Friends**: Discover/join public clubs, private invite codes, owner/admin member roles, live online/in-match presence, friend requests, and user blocking
- 🏆 **Progression, ELO & Analytics**: Cumulative XP, levels, ranks, ELO/MMR tiers (`Bronze` → `Legend`), Global / Seasonal / Club / Friends leaderboards, event-driven achievement unlocking with live toasts, daily login streaks, match history, question-by-question review, and category mastery analytics
- 🚀 **Production-Ready**: Auto-running versioned SQL migrations, Redis Pub/Sub multi-instance WebSocket bridge, rate limiting, structured `slog` logging, graceful shutdown, Docker Compose, and GitHub Actions CI

---

## Quick Start (Docker Compose — Recommended)

Requires only Docker — automatically starts PostgreSQL, Redis, runs all migrations & default quiz seeds, and serves the app:

```bash
docker compose up --build
```

- **Frontend**: `http://localhost:5173`
- **Backend API**: `http://localhost:7000`
- **Health Check**: `http://localhost:7000/health`

---

## Local Development Setup (Without Docker)

### Prerequisites
- Go 1.24+
- Node.js 20+
- PostgreSQL 15+
- Redis 7+

### Backend
```bash
cp .env.example .env
# Edit .env with your PostgreSQL / Redis credentials and secrets
./setup_db.sh          # Creates DB, applies migrations 001..007, seeds default quizzes
go run ./cmd/server    # Runs on http://localhost:7000 (auto-migrates on boot)
```

### Frontend
```bash
cd frontend
cp .env.example .env
npm ci
npm run dev            # Runs on http://localhost:5173
```

---

## Running Tests

### Backend (with race detector)
```bash
go vet ./...
go test -race -v ./...
```

### Frontend (Vitest + Vite build)
```bash
cd frontend
npm test
npm run build
```

---

## Project Structure

```
Super-Quizer/
├── cmd/server/           # Main Go entry point, routes, graceful shutdown
├── internal/
│   ├── api/              # HTTP & WebSocket handlers + rate limiter middleware
│   ├── auth/             # JWT authentication & bcrypt hashing
│   ├── clubs/            # Clubs, invite codes & role management
│   ├── config/           # .env & environment configuration
│   ├── db/               # Idempotent SQL migration runner
│   ├── game/             # Hub (Redis Pub/Sub), Matchmaking, Rooms, ELO, Lobbies, Challenges, History, Gamification
│   ├── llm/              # Gemini / OpenAI / Anthropic quiz generation
│   ├── quiz/             # Quiz CRUD, validation & answer-stripped summaries
│   ├── users/            # Profiles, XP/levels, ELO, friends & blocking
│   └── utils/            # AES-256-GCM encryption for BYOK LLM keys
├── migrations/           # Ordered PostgreSQL SQL migrations & seed data
├── frontend/             # Vue 3 + Pinia + TailwindCSS SPA + Nginx Docker config
├── Dockerfile            # Multi-stage Go backend image
├── docker-compose.yml    # Full-stack Postgres + Redis + Backend + Frontend
└── .github/workflows/    # GitHub Actions CI pipeline
```

## License

MIT
