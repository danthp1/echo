# ─── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.26.3-bookworm AS builder
WORKDIR /app

# Copy workspace files for module resolution
COPY go.work go.work

# Copy root module files
COPY go.mod go.sum ./

# Copy all service module files referenced in go.work (workspace resolver requires them all)
COPY services/search/go.mod services/search/go.sum ./services/search/
COPY services/auth/go.mod services/auth/go.sum ./services/auth/
COPY services/posts/go.mod services/posts/go.sum ./services/posts/
COPY services/messaging/go.mod services/messaging/go.sum ./services/messaging/

# Copy generated proto stubs (required by services/search imports)
COPY gen/ ./gen/

# Download module dependencies
RUN cd services/search && go mod download

# Copy service source (after deps to maximise Docker layer cache)
COPY services/search/ ./services/search/

# Build the static binary
RUN cd services/search && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -o /search-server ./cmd/server

# ─── Runtime stage ────────────────────────────────────────────────────────────
FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends curl ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /search-server /search-server

EXPOSE 50053 8080

ENTRYPOINT ["/search-server"]
