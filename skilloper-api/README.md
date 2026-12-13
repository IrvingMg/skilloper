# Skilloper API

Go REST API backend for the Skilloper platform (Gin, GORM, Zap). For setup and the `make` commands, see the [root README](../README.md).

## Prerequisites

- Go 1.26+
- SQLite (default, nothing to install) or PostgreSQL
- Redis (only when rate limiting is enabled)

## Configuration

Copy `.env.example` to `.env` for local development. The `.env` file is only loaded when `APP_ENV=development`, which `make start` and `make start-api` set for you.

### Configuring production

In production (`APP_ENV=production`, or `APP_ENV` unset) `.env` is ignored. The server reads only its process environment and, for secrets, the files named by the `_FILE` variables (see [Secrets in files](#secrets-in-files)). Set the environment with whatever runs the server, for example:

- Docker: `docker run --env-file /etc/skilloper/env ...`, or `environment:` / `env_file:` in Compose
- systemd: `EnvironmentFile=/etc/skilloper/env` in the unit
- Kubernetes or a hosting platform: its env settings, with secrets mounted as files where it supports that

Keep that file readable only by the account that runs the server. The `reset-password` command reads its settings the same way, so it needs the same environment (see [Reset a password](#reset-a-password)).

### Secrets in files

`ADMIN_PASSWORD`, `JWT_SECRET`, `GENERATION_API_KEY`, `DATABASE_URL` and `REDIS_URL` can each be given as a file instead, with `ADMIN_PASSWORD_FILE`, `JWT_SECRET_FILE`, `GENERATION_API_KEY_FILE`, `DATABASE_URL_FILE` and `REDIS_URL_FILE`, for example `JWT_SECRET_FILE=/run/secrets/jwt_secret` with Docker or Kubernetes secrets. That keeps them out of `docker inspect` and the process environment.

- One trailing newline (`\n` or `\r\n`) is removed; any other whitespace is kept.
- The server refuses to start when a variable and its `_FILE` version are both set, or when the file is missing, unreadable or empty.
- A value from a file is checked the same way as one from the variable.

Only these five variables work this way. `TLS_CERT_FILE` and `TLS_KEY_FILE` are paths to the certificate and key, as before.

### Server

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_ENV` | - | `development` loads `.env`; `production` for deployments |
| `PORT` | `8080` | Server port |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `ALLOWED_ORIGINS` | `localhost` and `127.0.0.1` on ports 3000 and 3001 | Comma-separated CORS origins |
| `TLS_CERT_FILE` | - | TLS certificate path; HTTPS when set together with `TLS_KEY_FILE` |
| `TLS_KEY_FILE` | - | TLS private key path; HTTPS when set together with `TLS_CERT_FILE` |
| `STATIC_MODE` | `embed` | `embed` (app in the binary), `dir` (from `STATIC_DIR`) or `none` (API only) |
| `STATIC_DIR` | - | Path to the Flutter web build (required when `STATIC_MODE=dir`) |

**TLS:** set both files for HTTPS, or neither for HTTP. Setting only one stops the server with an error.

### Database

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_DRIVER` | `sqlite` | `sqlite` or `postgres` |
| `DATABASE_PATH` | `skilloper.db` | SQLite file path |
| `DATABASE_URL` | - | PostgreSQL connection URL (required when `DB_DRIVER=postgres`). Or `DATABASE_URL_FILE` |
| `DB_MAX_OPEN_CONNS` | `25` | Max open connections (PostgreSQL only) |
| `DB_MAX_IDLE_CONNS` | `10` | Max idle connections (PostgreSQL only) |
| `DB_CONN_MAX_LIFETIME_MINS` | `30` | Max connection lifetime in minutes (PostgreSQL only) |
| `DB_CONN_MAX_IDLE_TIME_MINS` | `5` | Max idle time in minutes (PostgreSQL only) |

The schema is auto-migrated with GORM on startup. There are no migration scripts: renamed fields get new columns, and old columns are left in place.

### Authentication

| Variable | Default | Description |
|----------|---------|-------------|
| `JWT_SECRET` | **Required** | Secret for signing tokens, at least 32 characters. Or `JWT_SECRET_FILE` |
| `JWT_EXPIRY` | `1` | Access token lifetime: `1` or `1h` (hours), `30m` (minutes), `60s` (seconds) |
| `REFRESH_TOKEN_EXPIRY` | `168` | Refresh token lifetime: `168` or `168h` (hours), `30m` (minutes) |
| `ADMIN_USERNAME` | **First start only** | The first Admin: 6-30 characters, letters, digits and underscore. Must not belong to an existing user |
| `ADMIN_PASSWORD` | **First start only** | 15-72 bytes, not a common password and not the username or "skilloper"; no character types required. Or `ADMIN_PASSWORD_FILE` |

**The Admin vars only create the first Admin.** While no Admin exists, the server needs them and creates the Admin from them, storing only a hash of the password. It refuses to start if they are missing or invalid, or if `ADMIN_USERNAME` already belongs to a user. Once an Admin exists they are ignored: changing them changes nothing, and the server logs a warning naming the ones still set, without their values. Remove them from your config after the first start. To fix a forgotten password, see [Reset a password](#reset-a-password).

### Server settings

The model, the Quota, the Generation size limits, the registration mode and how long Invites last are not env vars: an Admin changes them in the app under Profile → Server settings, and they apply from the next request without a restart (see [ADR 0006](../docs/adr/0006-server-settings-live-in-the-database.md)). A new server starts with these defaults:

| Setting | Default | Allowed |
|---------|---------|---------|
| Model | `claude-opus-5-5` (Anthropic), `gpt-4.1-mini` (OpenAI) | Any model the provider accepts for the key. On save it is looked up, then sent a tiny request with Generation's settings, which costs a few tokens |
| Quota | 100 questions per user per 24 hours | 0 to 10,000; 0 lets only admins generate |
| Max questions per Generation | 30 | 1 to 100 |
| Max Study Notes size | 100 KB | 1 to 500 KB. Everything sent in one Generation is capped at this plus 50 KB; older existing questions are left out to stay under it |
| Registration mode | `invite` | `invite` (signup needs an Invite), `open` or `closed` |
| Invite expiry | 48 hours | 1 hour to 30 days; existing Invites keep theirs |

`GENERATION_ENABLED`, `GENERATION_MODEL`, `GENERATION_DAILY_QUESTION_QUOTA`, `GENERATION_MAX_QUESTIONS`, `GENERATION_MAX_NOTES_BYTES`, `GENERATION_MAX_INPUT_BYTES`, `REGISTRATION_MODE` and `INVITE_EXPIRY` were removed: the server ignores them, logging a warning for each one still set. Each change to a Server setting is logged with the Admin, the old value and the new one.

Before switching registration to open, add a human check (for example Cloudflare Turnstile) to signup: rate limiting alone allows thousands of accounts a day from rotating IPs.

### Rate Limiting

| Variable | Default | Description |
|----------|---------|-------------|
Rate limiting is always on. With `REDIS_URL` set, limits are kept in Redis and the server refuses to start if Redis can't be reached. Without it they are kept in memory, which is per instance: the server logs a warning, and hosts that run several instances need Redis.

| Variable | Default | Description |
|----------|---------|-------------|
| `RATE_LIMIT_LOGIN` | `5-M` | Login and token refresh limit per IP and username |
| `RATE_LIMIT_REGISTER` | `3-M` | Register limit per IP and username |
| `RATE_LIMIT_API` | `120-M` | Limit per authenticated user |
| `LOGIN_MAX_FAILURES` | `5` | Failed password checks an IP may make for one username in 15 minutes. After that, that IP's attempts for that username are refused (`TOO_MANY_FAILED_LOGINS`) until the window passes; a successful login clears the count. Changing password, clearing history and deleting the account count too. Accounts are never locked |
| `REDIS_URL` | - | Redis URL. Without it, limits are kept in memory. Or `REDIS_URL_FILE` |
| `REDIS_KEY_PREFIX` | `skilloper` | Prefix for rate limit keys |

**Format:** `count-period`, for example `5-M` = 5 per minute. Periods: `S` (second), `M` (minute), `H` (hour), `D` (day). Login and register also get IP-only limits of 3x these values.

`RATE_LIMIT_ENABLED` and `RATE_LIMIT_GRACEFUL_FALLBACK` were removed; the server ignores them with a warning.

### Client IP Behind a Proxy

Rate limits and failed logins are counted per client IP. By default that is the address of the direct connection and forwarded headers are ignored, so behind a proxy every visitor would share the proxy's IP.

| Variable | Default | Description |
|----------|---------|-------------|
| `TRUSTED_PROXIES` | - | Comma-separated IPs or CIDR ranges of the proxies whose client-IP headers are believed |
| `CLIENT_IP_HEADER` | - | Header to read the client IP from, for example `X-Real-IP`. By default `X-Forwarded-For`, then `X-Real-IP` |

Before relying on these on a real host, find out what its proxy sends. With `LOG_LEVEL=debug`, every API request logs a `Client IP` entry with the connection address, the client IP the server settled on, and the `X-Forwarded-For`, `X-Real-IP`, `CF-Connecting-IP` and `True-Client-IP` headers. Send a request with a forged `X-Forwarded-For` to see whether the host replaces it or appends to it, then set these variables and switch back to `info`.

### Quiz Generation

Available whenever `GENERATION_API_KEY` is set; without it the app offers no Generation. Study Notes are sent to the chosen provider. The server refuses to start when the key is set and the provider is unknown, and whenever the old `OPENAI_API_KEY` variable is still set. Generation is a Premium feature: admins set each user's Plan (see [Users (Admin)](../docs/api-endpoints.md#users-admin)) and are always Premium themselves. The model, Quota and size limits are [Server settings](#server-settings).

| Variable | Default | Description |
|----------|---------|-------------|
| `GENERATION_PROVIDER` | `anthropic` | `anthropic` or `openai` |
| `GENERATION_API_KEY` | - | API key for the chosen provider; setting it turns on generation. Or `GENERATION_API_KEY_FILE` |

**Set a spending limit:** set a monthly spending limit on the provider account that owns `GENERATION_API_KEY`. It is the only cap on admins' Generations, and the backstop against a leaked key or a counting bug.

**Choosing a model:** the model must support structured output (JSON schema), and Anthropic models must also support the `effort` setting. List the models your key can use, then enter an `id` from the list as the model in Server settings.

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

The prompt the server sends is in [internal/generator/prompt.md](internal/generator/prompt.md).

## Building and Running

The root package embeds the Flutter web build from `static/`, so a plain `go build` fails until it exists. Use the `make` targets from the repo root:

```bash
make build       # Flutter app + Go binary with the app embedded: build/skilloper
make build-api   # API-only binary, no app: build/skilloper-api
```

To run or test the API directly without the app, add the `noembed` tag:

```bash
APP_ENV=development STATIC_MODE=none go run -tags noembed .
go test -tags noembed ./...
go test -tags noembed -cover ./...
go test -run TestQuizService ./internal/services/
```

### Production example: PostgreSQL, Redis and TLS

```bash
APP_ENV=production \
DB_DRIVER=postgres \
DATABASE_URL="postgres://user:pass@host:5432/skilloper?sslmode=require" \
JWT_SECRET="your-production-secret-at-least-32-chars" \
ADMIN_USERNAME="admin_user" \
ADMIN_PASSWORD="a long admin passphrase" \
REDIS_URL="redis://localhost:6379" \
TLS_CERT_FILE="/etc/letsencrypt/live/example.com/fullchain.pem" \
TLS_KEY_FILE="/etc/letsencrypt/live/example.com/privkey.pem" \
PORT=443 \
./build/skilloper
```

## Deploying

The live instance runs on Render's free web service with a Neon free Postgres database, both in Frankfurt (see [ADR 0005](../docs/adr/0005-deploy-to-render-free-with-neon-on-github-releases.md)). Publishing a GitHub Release builds the image `ghcr.io/irvingmg/skilloper:<version>` and deploys it. Pushes to `main` only run CI.

### Ship a version

```bash
make release VERSION=v0.2.0
make release VERSION=v0.1.0 NOTES='First version: practice and exam modes, quiz import and generation'
```

It only releases from a clean `main` that matches `origin/main`. The notes group the commits since the last release under Features (`feat:`), Fixes (`fix:`) and Other, leave out internal ones (`docs:`, `ci:`, `build:`, `chore:`, `refactor:`, `test:`, `style:`), and end with the Docker image and a link to the full changelog. Pass `NOTES` to write the changes yourself, which the first release needs. It creates a **draft** Release and prints its link. Nothing is tagged or deployed yet: check the notes on GitHub, edit them if you like, then click **Publish release**. Publishing creates the tag and starts the Release workflow:
1. Runs the same checks as CI and stops if any fail.
2. Builds the image and pushes it as `vX.Y.Z` and `latest`.
3. Calls Render's deploy hook with that version.

**Rollback:** in Actions, run the Release workflow by hand with an earlier version, for example `v0.1.0`. It deploys that version's image without building anything.

**Render's image setting stays `:latest`.** The deploy hook picks the version for that one deploy only; every other deploy (Manual Deploy, saving environment variables) uses the image URL in the service's Settings. With a fixed version there, saving an environment variable would roll the site back to it. `latest` only moves when a Release is published, so it always means the newest release. To keep a rollback through such deploys, set the image URL to that version until a fix is released, then back to `latest`.

### One-time setup

1. **Neon:** create a project in AWS Europe Central 1 (Frankfurt). Copy the connection string with connection pooling **off** (the host without `-pooler`).
2. **First image:** run `make release VERSION=v0.1.0 NOTES='...'`. The deploy step only warns, because Render isn't set up yet. In GitHub, open the `skilloper` package's settings and change its visibility to **Public** so Render can pull it.
3. **Render:** New → Web Service → Existing Image → `ghcr.io/irvingmg/skilloper:latest`, region Frankfurt, instance type Free, health check path `/api/v1/health`, with these environment variables:

   | Variable | Value |
   |----------|-------|
   | `DB_DRIVER` | `postgres` |
   | `DATABASE_URL` | The Neon connection string |
   | `DB_MAX_OPEN_CONNS` / `DB_MAX_IDLE_CONNS` | `5` / `2` |
   | `JWT_SECRET` | `openssl rand -base64 48` |
   | `ADMIN_USERNAME` / `ADMIN_PASSWORD` | The first Admin |
   | `GENERATION_API_KEY` | The provider key, to turn on generation |

   The image already sets `APP_ENV=production`, and Render sets `PORT`. `ALLOWED_ORIGINS` isn't needed because the app and the API share one origin.
4. **Deploy hook:** in the Render service settings, copy the Deploy Hook URL. Store it in GitHub under Settings → Secrets and variables → Actions as `RENDER_DEPLOY_HOOK_URL`.
5. **After the first start:** sign in as the Admin and change the password if you like. Then remove `ADMIN_USERNAME` and `ADMIN_PASSWORD` from Render (see [ADR 0004](../docs/adr/0004-admin-env-vars-only-create-the-first-admin.md)).
6. **Client IP:** set `TRUSTED_PROXIES=::1,127.0.0.1` and `CLIENT_IP_HEADER=CF-Connecting-IP`. Without them, every visitor shares one rate-limit and failed-login IP. Checked in December 2026 with `LOG_LEVEL=debug` (see [Client IP Behind a Proxy](#client-ip-behind-a-proxy)):
   - Requests reach the app from a proxy on localhost (`::1`), after Cloudflare and Render's internal network.
   - Render keeps a client-sent `X-Forwarded-For` value at the left of the list, so that header can be forged.
   - Cloudflare sets `CF-Connecting-IP` to the visitor's address and refuses requests that send it themselves.
   - Render's health checks connect directly from a `10.x` address and are counted as that address.

### Limits of the free tier

- The app sleeps after 15 minutes without requests, and the first visit after that takes about a minute.
- Render can restart it at any time. A restart loses running Generations (they are marked failed) and in-memory rate limits.
- Outbound bandwidth is 5 GB a month. Going over suspends the service until the next month.

Render Starter ($7 a month) removes the sleep.

### Back up and restore

Use the Neon connection string and `pg_dump`/`pg_restore` 17 or newer (Debian/Ubuntu package `postgresql-client-17`):

```bash
DATABASE_URL='postgres://...' make backup-db     # writes backups/skilloper-<date>.dump
pg_restore --clean --if-exists --no-owner --no-privileges --dbname="$DATABASE_URL" backups/skilloper-<date>.dump
```

Neon's free plan can also restore the database to any point in the last 6 hours.

## Reset a password

To set a new password for any user, the Admin included, run this on the host with the same environment as the server:

```bash
./build/skilloper reset-password <username>
```

If the server gets its settings from an env file (systemd `EnvironmentFile=`, `--env-file`), load it first, or the command falls back to the default `skilloper.db` in the current directory and stops with "no database at DATABASE_PATH":

```bash
sudo -u skilloper sh -c 'set -a; . /etc/skilloper/env; set +a; ./build/skilloper reset-password <username>'
```

In Docker, where the container already has the database settings:

```bash
docker exec -it skilloper ./skilloper reset-password <username>
```

On Render's free plan there is no shell, so run the command from your own machine against the Neon database:

```bash
docker run --rm -it -e DB_DRIVER=postgres -e DATABASE_URL='postgres://...' \
  ghcr.io/irvingmg/skilloper:latest reset-password <username>
```

- It asks for the new password twice without showing it. There is no password argument or flag, so the password never lands in shell history or `ps`.
- Without a terminal it reads one line from stdin, so you can pipe it from a secrets tool: `pass show skilloper/admin | skilloper reset-password admin_user`.
- The username is matched as at login, ignoring case. The password follows the same rules as in the app.
- All the user's sessions end at once, even with the server running, and the new password works straight away.
- It needs only the database settings (`DB_DRIVER`, `DATABASE_PATH`, `DATABASE_URL` or `DATABASE_URL_FILE`), the same as the server's. It doesn't change the schema or create an Admin.
- It prints one line naming the user and exits with 0, or prints the error and exits with 1, leaving the password unchanged.

Failed-login blocks live in the running server's rate-limit store and aren't cleared by the command. They only cover one IP for that username and expire within 15 minutes.

## Reference

- [API Endpoints](../docs/api-endpoints.md)
- [Quiz Import Formats](../docs/quiz-schema.md)
