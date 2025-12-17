# QuizMaster - Real-Time Multiplayer Trivia App

A modern real-time multiplayer trivia web application built with Go and Vue.js.

## Features

- 🎯 Real-time multiplayer trivia matches
- 🔐 JWT-based authentication
- 🎨 Beautiful glassmorphism UI
- 🏆 XP, levels, and achievements system
- 👥 Friends and clubs functionality
- 🤖 LLM-powered quiz generation
- 📊 Global and seasonal leaderboards

## Tech Stack

### Backend
- **Go** - Main language
- **Gin** - HTTP web framework
- **Gorilla WebSocket** - WebSocket support
- **PostgreSQL** - Database
- **Redis** - Real-time state and caching
- **JWT** - Authentication

### Frontend
- **Vue 3** - Progressive JavaScript framework
- **Vite** - Build tool
- **Pinia** - State management
- **Vue Router** - Routing
- **TailwindCSS** - Styling
- **Axios** - HTTP client

## Getting Started

### Prerequisites

- Go 1.24+
- Node.js 18+
- PostgreSQL
- Redis

### Backend Setup

1. Install dependencies:
```bash
go mod download
```

2. Setup database:
```bash
# Create database
createdb quizapp

# Run migrations
psql -d quizapp -f migrations/001_init.sql
```

3. Configure environment:
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. Run the server:
```bash
go run cmd/server/main.go
```

The backend will start on `http://localhost:8080`

### Frontend Setup

1. Navigate to frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Run development server:
```bash
npm run dev
```

The frontend will start on `http://localhost:5173`

## Project Structure

```
QuizApp/
├── cmd/
│   └── server/          # Main application entry
├── internal/
│   ├── api/             # API handlers
│   ├── auth/            # Authentication logic
│   ├── game/            # Game engine
│   ├── quiz/            # Quiz management
│   ├── users/           # User management
│   ├── clubs/           # Clubs/groups
│   ├── llm/             # LLM integration
│   ├── utils/           # Utilities
│   └── config/          # Configuration
├── migrations/          # Database migrations
├── frontend/
│   └── src/
│       ├── components/  # Vue components
│       ├── views/       # Page views
│       ├── store/       # Pinia stores
│       ├── services/    # API services
│       └── router/      # Vue Router config
└── pkg/                 # Public packages
```

## Development Status

### ✅ Phase 0: Project Setup (COMPLETED)
- Git repository initialized
- Go backend structure created
- Vue 3 frontend initialized
- Authentication system implemented
- Database schema designed

### 🚧 Next Steps
- Phase 1: Core Backend Services
- Phase 2: Real-Time Game Engine
- Phase 3: Enhanced Frontend UI
- Phase 4: LLM Integration

## License

MIT
