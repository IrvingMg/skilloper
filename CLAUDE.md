# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Skilloper is a self-training platform for developers featuring interactive quizzes with two modes:
- **Practice Mode**: Immediate feedback with explanations after each question
- **Exam Mode**: Simulates interview conditions with results shown at the end

The project consists of:
- `skilloper-api/` - Go REST API backend (Gin + GORM + SQLite/PostgreSQL)
- `skilloper_app/` - Flutter web application frontend

## Common Commands

### Quick Start
```bash
make install-deps    # Install all dependencies
make start           # Start both services in background (logs: api.log, app.log)
make stop            # Stop both services
```

### API Development (skilloper-api/)
```bash
make start-api                          # Start server on :8080 with auto env loading
go test ./internal/services/                    # Run specific package tests
go test -tags noembed -run TestQuizService ./... # Run single test by name
go test -tags noembed -cover ./...              # Run with coverage (noembed: no Flutter build needed)
```

### Flutter App Development (skilloper_app/)
```bash
make start-app                          # Development with hot reload on :3001
flutter test test/widget_test.dart      # Run single test file
```

### Code Quality
```bash
make verify          # Run all linting (golangci-lint, govulncheck, dart analyze)
make fix             # Auto-fix all code issues
make test            # Run all tests (Go + Flutter)
```

## Architecture

### Backend (Go)
Layered architecture with dependency injection:
```
handlers/ (HTTP) → services/ (Business Logic) → models/ + database/
```

Key patterns:
- Custom `AppError` type with error codes in `internal/errors/`
- Services injected into handlers via constructor
- Request/Response DTOs separate from domain models
- GORM auto-migration for database schema
- Zap structured logging

### Frontend (Flutter)
- Stateful widgets managing local state (no external state management)
- Bottom navigation with `IndexedStack` for tab state preservation
- Singleton `ApiService` and `AuthService` for HTTP and auth
- Material 3 theme system in `theme/`

### Data Flow

**Practice Mode**: User selects answer → `POST /answers` → Instant validation → Show explanation

**Exam Mode**: `POST /attempts` (start) → Collect answers locally → `PATCH /attempts/{id}` → Server validates and scores

### Security Model
- Correct answers never sent to client during quiz play
- Server validates all answers (prevents score tampering)
- Frontend shuffles option display order; backend selects alternative wordings and swaps in extra wrong answers (right answers keep their index)
- Rate limiting with dual-layer protection (IP-only + IP:username), always on (Redis or memory)
- Failed logins block only that IP for that username, never the account

## Code Style

- **Minimal comments**: Code should be self-documenting. Only add comments for non-obvious logic.
- **No over-engineering**: Keep solutions simple and focused on the task at hand.
- **Consistent patterns**: Follow existing patterns in the codebase.
- **No backward compatibility before 1.0**: While the version is 0.x, breaking changes are fine; don't add backfills, legacy fallbacks or compatibility code.
- **Conventional Commits**: Start commit messages with `feat:`, `fix:`, `docs:`, `ci:`, `build:`, `chore:`, `refactor:` or `test:` (optionally with a scope, e.g. `fix(app):`). `make release` groups them into Features, Fixes and Other in the release notes and leaves out the internal types (`docs`, `ci`, `build`, `chore`, `refactor`, `test`, `style`).

## Question Types

- **Single Choice**: Radio buttons, uses `correctAnswer: int` (0-indexed)
- **Multiple Choice**: Checkboxes, uses `correct_answers: []int` (0-indexed array)

## Environment Variables (API)

Copy `.env.example` to `.env` for local development. Required variables:
- `JWT_SECRET` - Secret key for signing JWT tokens
- `ADMIN_USERNAME` / `ADMIN_PASSWORD` - First Admin, required on first start only and ignored (with a warning) once an Admin exists; remove them afterwards in production

Key optional variables:
- `APP_ENV` - `development` (auto-loads .env) or `production` (ignores .env; reads only the process environment)
- `ADMIN_PASSWORD`, `JWT_SECRET`, `GENERATION_API_KEY`, `DATABASE_URL`, `REDIS_URL` - each can be a file instead via its `_FILE` variable
- `DB_DRIVER` - `sqlite` (default) or `postgres`
- `DATABASE_URL` - PostgreSQL connection URL (required when DB_DRIVER=postgres)
- `DB_MAX_OPEN_CONNS` / `DB_MAX_IDLE_CONNS` - PostgreSQL connection pool settings
- `REDIS_URL` - Keep rate limits in Redis (otherwise in memory; rate limiting is always on)
- `GENERATION_PROVIDER` - `anthropic` (default) or `openai`; generation is available whenever `GENERATION_API_KEY` is set

The model, Quota, Generation size limits, registration mode and Invite expiry are Server settings an Admin changes in the app (ADR 0006), not env vars.

## Documentation

- `skilloper-api/README.md` - All environment variables, building and production (single source for configuration)
- `docs/api-endpoints.md` - Complete API reference with curl examples
- `docs/quiz-schema.md` - Quiz import formats (Simple JSON, Internal JSON)
- `docs/quiz-generation-prompt.md` - Copy-paste prompt for chat tools; keep in sync with `skilloper-api/internal/generator/prompt.md` and the prompt in `skilloper_app/lib/screens/import_help_screen.dart`
- `docs/adr/`, `docs/specs/` - Architecture decisions and feature specs
