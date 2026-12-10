# Skilloper

A self-training platform for practicing with your own custom quizzes.

## Features

- **Import your own content** - Create quizzes from your study notes using AI tools like ChatGPT or Claude, then import them
- **Practice Mode** - Get immediate feedback after each question
- **Exam Mode** - Simulate real test conditions with results at the end
- **Flexible formats** - Support for JSON imports

## Quick Start

### Prerequisites
- Go 1.24+
- Flutter SDK
- Make
- Docker (optional)

### Development

```bash
git clone https://github.com/irvingmg/skilloper.git
cd skilloper
make install-deps
cp skilloper-api/.env.example skilloper-api/.env
make start    # API on :8080, App on :3001
```

### Testing

```bash
make test        # Run all tests (Go + Flutter)
make test-api    # Run Go tests only
make test-app    # Run Flutter tests only
```

### Production

```bash
# Local binary (SQLite)
make run

# Docker (SQLite)
make run-docker

# Docker with PostgreSQL
DATABASE_URL='postgres://user:pass@host:5432/db' DB_DRIVER=postgres make run-docker
```

Run `make help` for all commands.

## Deployment

Single container/binary serving API + embedded Flutter frontend.

**Environment variables:**
- `DB_DRIVER` - `sqlite` (default) or `postgres`
- `DATABASE_URL` - PostgreSQL connection URL
- `JWT_SECRET` - JWT signing secret
- `ADMIN_USERNAME` / `ADMIN_PASSWORD` - Initial admin credentials
- `STATIC_MODE` - `embed` (default), `dir`, or `none`
- `STATIC_DIR` - Path to static files (required when `STATIC_MODE=dir`)
- `GENERATION_ENABLED` - Turn on quiz generation from Study Notes (off by default)
- `GENERATION_PROVIDER` - `anthropic` (default) or `openai`
- `GENERATION_API_KEY` - API key for the chosen provider
- `GENERATION_MODEL` - Optional; defaults to `claude-opus-5-5` (Anthropic) or `gpt-4.1-mini` (OpenAI)

**Choosing a generation model:**

The model must support structured output (JSON schema). Anthropic models must also support the `effort` setting. List the models your key can use, then set `GENERATION_MODEL` to an `id` from the list.

Anthropic, with only the models that qualify:
```bash
curl -s https://api.anthropic.com/v1/models?limit=100 \
  -H "x-api-key: $GENERATION_API_KEY" \
  -H "anthropic-version: 2026-10-21" \
  | jq -r '.data[] | select(.capabilities.structured_outputs.supported and .capabilities.effort.supported) | "\(.id)\t\(.display_name)"'
```

OpenAI (the list does not show capabilities; check structured output support in OpenAI's model docs):
```bash
curl -s https://api.openai.com/v1/models \
  -H "Authorization: Bearer $GENERATION_API_KEY" \
  | jq -r '.data[].id' | sort
```

**Build:**
```bash
make build    # Builds Flutter + Go with embedded static
```

Static files are embedded in the binary by default. Use `STATIC_MODE=none` for API-only mode.

## Documentation

- [API Reference](docs/api-endpoints.md)
- [Quiz Import Formats](docs/quiz-schema.md)
