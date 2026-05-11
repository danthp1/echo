# ─── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.26.3-bookworm AS builder
WORKDIR /app

# Copy workspace files for module resolution
COPY go.work go.work
COPY go.mod go.sum ./

# Copy all service module files referenced in go.work (workspace resolver requires them all)
COPY services/auth/go.mod services/auth/go.sum ./services/auth/
COPY services/posts/go.mod services/posts/go.sum ./services/posts/
COPY services/messaging/go.mod services/messaging/go.sum ./services/messaging/
COPY services/search/go.mod services/search/go.sum ./services/search/

# Copy generated proto stubs (required by services/auth imports)
COPY gen/ ./gen/

# Download module dependencies
RUN cd services/auth && go mod download

# Copy service source (after deps to maximise Docker layer cache)
COPY services/auth/ ./services/auth/

# Build the static binary — CGO_ENABLED=0 produces a fully static binary
RUN cd services/auth && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -o /auth-server ./cmd/server

# ─── Runtime stage ────────────────────────────────────────────────────────────
# debian:bookworm-slim provides curl for healthcheck without the distroless
# "no shell tools" limitation. Image size ~80MB — acceptable for portfolio use.
FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends curl ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /auth-server /auth-server

EXPOSE 50051 8080

ENTRYPOINT ["/auth-server"]
