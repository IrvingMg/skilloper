# =============================================================================
# Stage 1: Build Flutter Web Application
# =============================================================================
FROM debian:bookworm-slim AS flutter-builder

RUN apt-get update && apt-get install -y --no-install-recommends \
    git curl unzip xz-utils ca-certificates \
    && rm -rf /var/lib/apt/lists/*

RUN useradd -m flutter
USER flutter

ENV FLUTTER_VERSION=3.50.2
ENV FLUTTER_HOME=/home/flutter/sdk
ENV PATH="${FLUTTER_HOME}/bin:${PATH}"

RUN git clone --depth 1 --branch ${FLUTTER_VERSION} https://github.com/flutter/flutter.git ${FLUTTER_HOME}

WORKDIR /home/flutter/app

COPY --chown=flutter:flutter skilloper_app/pubspec.* ./
RUN flutter pub get

COPY --chown=flutter:flutter skilloper_app/ ./

RUN flutter build web --release --dart-define=API_URL=/api/v1

# Gzipped copies the server sends to browsers that accept them (keep in sync with the Makefile)
RUN find build/web -type f \( -name '*.js' -o -name '*.wasm' -o -name '*.json' -o -name '*.html' \
    -o -name '*.css' -o -name '*.svg' -o -name '*.ttf' -o -name '*.otf' -o -name 'NOTICES' \) \
    -exec gzip -9 -k -n -f {} +

# =============================================================================
# Stage 2: Build Go API Binary
# =============================================================================
FROM golang:1.26-alpine AS go-builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY skilloper-api/go.mod skilloper-api/go.sum ./
RUN go mod download

COPY skilloper-api/ ./
COPY --from=flutter-builder /home/flutter/app/build/web ./static

RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-w -s" -o skilloper .

# =============================================================================
# Stage 3: Runtime Image
# =============================================================================
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

RUN addgroup -g 1000 skilloper && \
    adduser -D -u 1000 -G skilloper skilloper

WORKDIR /app

COPY --from=go-builder /app/skilloper .

RUN mkdir -p /app/data && chown -R skilloper:skilloper /app

USER skilloper

ENV PORT=8080 \
    APP_ENV=production \
    LOG_LEVEL=info \
    DB_DRIVER=sqlite \
    DATABASE_PATH=/app/data/skilloper.db

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://localhost:${PORT}/api/v1/health || exit 1

ENTRYPOINT ["./skilloper"]
