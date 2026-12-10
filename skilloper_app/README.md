# Skilloper App

Flutter web application frontend for the Skilloper platform. For setup and the `make` commands, see the [root README](../README.md).

## Prerequisites

- Flutter SDK (Dart 3.9+)
- Chrome or Edge, for development
- The Skilloper API running on `http://localhost:8080`

## Running

```bash
# From the repo root (hot reload, on http://localhost:3001)
make start-app

# Or directly, from skilloper_app/
flutter run -d chrome --web-port 3001

# Against another API
flutter run -d chrome --web-port 3001 --dart-define=API_URL=https://your-api.com/api/v1
```

Without `API_URL`, the app calls port 8080 on the same host when it runs on port 3000 or 3001, and `/api/v1` on its own origin otherwise (as when the API serves it). The API only accepts requests from the origins in `ALLOWED_ORIGINS`, which by default include ports 3000 and 3001.

## Building

```bash
flutter build web --release   # Output in build/web/
```

In production the API serves this build itself: `make build` at the repo root embeds it in the binary.

## Tests and Code Quality

```bash
flutter test               # or `make test-app` from the repo root
dart analyze lib/ test/
dart format lib/ test/
```

## Quiz Format

To write quizzes by hand, see [Quiz Import Formats](../docs/quiz-schema.md).
