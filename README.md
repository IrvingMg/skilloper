# Skilloper

A self-training platform for practicing with your own custom quizzes.

## Features

- **Generate quizzes from your Study Notes** - Paste your notes and get a quiz back (optional, needs an Anthropic or OpenAI API key)
- **Import your own content** - Write quizzes by hand, or with ChatGPT or Claude using the [quiz generation prompt](docs/quiz-generation-prompt.md), and import them as JSON
- **Review before saving** - Every new or edited quiz goes through a Draft you can check and edit
- **Practice Mode** - Get immediate feedback after each question
- **Exam Mode** - Simulate real test conditions with results at the end
- **Variety on every attempt** - Alternative questions, option wordings and extra wrong answers are picked at random
- **Ratings** - Rate questions thumbs up or down; liked questions guide future generations

## Quick Start

### Prerequisites
- Go 1.26+
- Flutter SDK (Dart 3.9+)
- Make
- Docker (optional)

### Development

```bash
git clone https://github.com/irvingmg/skilloper.git
cd skilloper
make install-deps
cp skilloper-api/.env.example skilloper-api/.env
make start    # API on :8080, App on :3001 (logs: api.log, app.log)
make stop
```

### Testing and Code Quality

```bash
make test        # Run all tests (Go + Flutter)
make test-api    # Run Go tests only
make test-app    # Run Flutter tests only
make verify      # Lint and vulnerability checks
make fix         # Auto-fix lint and formatting
```

### Production

A single binary or container serves the API and the embedded Flutter app.

```bash
# Build the binary with the app embedded: build/skilloper
make build

# Build and run locally (SQLite)
make run

# Docker (SQLite)
make run-docker

# Docker with PostgreSQL
DATABASE_URL='postgres://user:pass@host:5432/db' DB_DRIVER=postgres make run-docker
```

`make run` and `make run-docker` fill in placeholder secrets so they start out of the box; they're for trying a production build locally, not for deploying. In production `.env` is ignored: set the configuration in the server's environment, with secrets as files if you can. See [Configuring production](skilloper-api/README.md#configuring-production).

The live instance is deployed by publishing a GitHub Release; see [Deploying](skilloper-api/README.md#deploying).

For all settings (database, auth, rate limiting, TLS, static files, quiz generation and choosing a model), see the [API configuration](skilloper-api/README.md#configuration).

Run `make help` for all commands.

## Documentation

- [API: configuration, production and database](skilloper-api/README.md)
- [App: running and building the Flutter app](skilloper_app/README.md)
- [API Reference](docs/api-endpoints.md)
- [Quiz Import Formats](docs/quiz-schema.md)
- [Quiz Generation Prompt](docs/quiz-generation-prompt.md) (for ChatGPT, Claude and other chat tools)
- [Architecture Decisions](docs/adr/)
- [Specs](docs/specs/)
