---
phase: 02-auth-service
reviewed: 2026-05-09T00:00:00Z
depth: standard
files_reviewed: 15
files_reviewed_list:
  - services/auth/internal/token/jwt.go
  - services/auth/internal/token/jwt_test.go
  - services/auth/internal/config/config.go
  - services/auth/migrations/000001_create_users.up.sql
  - services/auth/internal/repository/user_repository.go
  - services/auth/internal/repository/user_repository_test.go
  - services/auth/internal/service/auth_service.go
  - services/auth/internal/service/redis_token_store.go
  - services/auth/internal/service/auth_service_test.go
  - services/auth/cmd/server/main.go
  - services/auth/internal/migrate/migrate.go
  - services/auth/migrations/fs.go
  - services/auth/Dockerfile
  - docker-compose.yml
  - Makefile
findings:
  critical: 6
  warning: 5
  info: 4
  total: 15
status: issues_found
---

# Phase 02: Code Review Report — Auth Service

**Reviewed:** 2026-05-09
**Depth:** standard
**Files Reviewed:** 15
**Status:** issues_found

## Summary

The auth service implements the five required RPCs (Register, Login, Logout, RefreshToken, ValidateToken) with generally sound patterns: bcrypt at cost 12, `crypto/rand` for refresh tokens, parameterised SQL, and an alg=none rejection guard in the JWT parser. The test suite has good coverage of the happy paths and key negative cases.

Six blockers were found: a hardcoded credential in `docker-compose.yml`, a wrong `grpc.NewClient` dial address that binds the gateway to `0.0.0.0` instead of loopback, a missing empty-secret guard that lets a zero-length JWT secret sign valid tokens, an all-errors-mapped-to-`AlreadyExists` response that hides infrastructure failures during registration, no graceful shutdown wiring so in-flight requests are dropped on SIGTERM, and an HTTP server started without read/write timeouts. Three of these five are correctness or security issues that will surface under normal operation.

---

## Critical Issues

### CR-01: Hardcoded JWT secret in docker-compose.yml

**File:** `docker-compose.yml:211`
**Issue:** `JWT_SECRET: "dev-secret-change-in-production"` is committed as a plain-text environment variable. Any developer who runs `docker compose up` without overriding it ships a known, public secret. Because this is the only signing key for access tokens, any attacker who knows the value can forge arbitrary access tokens for any `user_id`.

The string is also short (30 characters). HS256 signatures must use keys of at least 256 bits (32 bytes) per RFC 7518 §3.2. A 30-character ASCII string provides only ~198 bits of entropy even if it were random.

**Fix:** Use a Docker secret or `.env` file (gitignored) and reference it as a variable:
```yaml
# docker-compose.yml
auth-service:
  environment:
    JWT_SECRET: "${JWT_SECRET}"   # value comes from .env (gitignored)
```
```bash
# .env  (gitignored — never committed)
JWT_SECRET=<output of: openssl rand -hex 32>
```
Add `.env` to `.gitignore`. Document in README that operators must generate and supply `JWT_SECRET`.

---

### CR-02: grpc-gateway dials `0.0.0.0` instead of loopback

**File:** `services/auth/cmd/server/main.go:105`
**Issue:** The gateway dial address is constructed as:
```go
gwAddr := "0.0.0.0:" + cfg.GRPCPort
```
`0.0.0.0` is a *listen* wildcard, not a routable dial target. On Linux this resolves to loopback by convention, but it is not guaranteed across all Go versions, operating systems, or container network configurations. More critically, `0.0.0.0` as a dial target means the gateway could reach any interface address, including external ones, instead of the local loopback. The correct address for a client dialling a server on the same process/host is `127.0.0.1`.

**Fix:**
```go
// Line 105 — replace:
gwAddr := "0.0.0.0:" + cfg.GRPCPort
// with:
gwAddr := "127.0.0.1:" + cfg.GRPCPort
```

---

### CR-03: Zero-length JWT secret is accepted without error

**File:** `services/auth/internal/config/config.go:30` and `services/auth/cmd/server/main.go:34-36`
**Issue:** `main.go` correctly calls `log.Fatal` when `cfg.JWTSecret == ""`. However, `config.Load()` itself silently accepts an empty `JWT_SECRET` env var and sets `JWTSecret: ""`. If the guard in `main.go` is ever bypassed (e.g., in a future integration test harness that calls `NewAuthServer` directly without going through `main`), or if the service is wired differently, tokens will be signed with a nil/empty key. The golang-jwt library signs successfully with an empty HMAC key — any token signed this way is valid against any other service that also has an empty key (including a freshly spun-up service that simply missed the env var).

The `config.Load` function should enforce required fields so the failure cannot be silently deferred.

**Fix:**
```go
// config/config.go — add validation in Load():
func Load() (*Config, error) {
    // ... (build cfg as before) ...
    if cfg.JWTSecret == "" {
        return nil, errors.New("JWT_SECRET is required and must not be empty")
    }
    if cfg.DBUrl == "" {
        return nil, errors.New("DB_URL is required and must not be empty")
    }
    if cfg.RedisAddr == "" {
        return nil, errors.New("REDIS_ADDR is required and must not be empty")
    }
    return cfg, nil
}
```
This pushes the enforcement into the config layer where it belongs, removing reliance on the `main` guard.

---

### CR-04: All `CreateUser` errors silently mapped to `AlreadyExists`

**File:** `services/auth/internal/service/auth_service.go:98-103`
**Issue:**
```go
userID, err := s.repo.CreateUser(ctx, inp.Email, inp.Username, string(hashBytes))
if err != nil {
    s.logger.Warn("create user failed", zap.Error(err))
    return nil, status.Error(codes.AlreadyExists, "email or username already registered")
}
```
Every error from `CreateUser` — including a lost database connection, a context cancellation, a serialisation failure, or a network timeout — is mapped to `codes.AlreadyExists`. A caller that receives `AlreadyExists` will correctly conclude "this email is taken" and will not retry. In reality the insert may never have reached PostgreSQL. This hides infrastructure failures behind a misleading application-level error, making outage diagnosis difficult and potentially causing data loss if the caller silently discards what was a transient error.

**Fix:** Inspect the error string to distinguish duplicate-key violations from other errors:
```go
import "strings"

userID, err := s.repo.CreateUser(ctx, inp.Email, inp.Username, string(hashBytes))
if err != nil {
    if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
        return nil, status.Error(codes.AlreadyExists, "email or username already registered")
    }
    s.logger.Error("create user failed", zap.Error(err))
    return nil, status.Error(codes.Internal, "failed to create account")
}
```
Alternatively, import `github.com/jackc/pgx/v5/pgconn` and check for PostgreSQL error code `23505` (unique_violation) directly for a more robust test.

---

### CR-05: No graceful shutdown — in-flight requests dropped on SIGTERM

**File:** `services/auth/cmd/server/main.go:82-139`
**Issue:** The service starts a gRPC server in a goroutine and runs the HTTP server in the main goroutine. Neither server is wired to an OS signal handler. On `SIGTERM` (Kubernetes `kubectl delete pod`, rolling deployment, `docker compose down`) the process exits immediately:

- Active gRPC RPCs are severed mid-execution with no chance to respond.
- Postgres transactions in progress are abandoned (uncommitted).
- The HTTP server's `ListenAndServe` call blocks forever — it is never stopped cleanly.

**Fix:** Add a signal context and graceful stop:
```go
// After creating grpcServer and httpServer, replace the blocking ListenAndServe:
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

logger.Info("shutdown signal received")
grpcServer.GracefulStop()

shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
if err := httpServer.Shutdown(shutdownCtx); err != nil {
    logger.Error("HTTP server shutdown error", zap.Error(err))
}
```

---

### CR-06: HTTP server has no read/write timeouts

**File:** `services/auth/cmd/server/main.go:127-130`
**Issue:**
```go
httpServer := &http.Server{
    Addr:    httpAddr,
    Handler: gwmux,
}
```
No `ReadTimeout`, `WriteTimeout`, or `IdleTimeout` are set. A slow or malicious HTTP client can hold a connection open indefinitely, eventually exhausting file descriptors or goroutine stack memory under modest concurrency. This is a well-known Go HTTP server hardening requirement.

**Fix:**
```go
httpServer := &http.Server{
    Addr:         httpAddr,
    Handler:      gwmux,
    ReadTimeout:  10 * time.Second,
    WriteTimeout: 15 * time.Second,
    IdleTimeout:  60 * time.Second,
}
```

---

## Warnings

### WR-01: `time.Sleep` used to synchronise gRPC server startup

**File:** `services/auth/cmd/server/main.go:102`
**Issue:**
```go
time.Sleep(100 * time.Millisecond)
```
A fixed sleep is an unreliable synchronisation primitive. On a slow or heavily loaded host (or under Kubernetes with resource limits), the gRPC server may not have completed its `net.Listen` + `Accept` setup within 100ms. The gateway will then dial successfully (TCP connect is non-blocking in `grpc.NewClient`) but the first RPC will fail. On a fast host, 100ms is pure waste.

**Fix:** Use a retry loop with a short poll interval to wait until the gRPC port is actually accepting connections:
```go
// Poll until the gRPC port accepts connections (max 2s)
for i := 0; i < 20; i++ {
    c, err := net.DialTimeout("tcp", "127.0.0.1:"+cfg.GRPCPort, 100*time.Millisecond)
    if err == nil {
        c.Close()
        break
    }
    time.Sleep(100 * time.Millisecond)
}
```
Or structure the two listeners in a single `grpc.Server` with a health-probe aware startup.

---

### WR-02: `GetRefreshToken` swallows the Redis `nil` (key-not-found) case without distinguishing it from other errors

**File:** `services/auth/internal/service/redis_token_store.go:27-30` and `services/auth/internal/service/auth_service.go:211-213`
**Issue:** `GetRefreshToken` returns the raw error from `redis.Client.Get`. When a key does not exist, `go-redis` returns `redis.Nil`. `RefreshToken` in the service layer treats *any* error from `GetRefreshToken` as an `Unauthenticated` response:
```go
userID, err := s.tokens.GetRefreshToken(ctx, req.GetRefreshToken())
if err != nil {
    return nil, status.Error(codes.Unauthenticated, "invalid or expired refresh token")
}
```
This is acceptable for the key-not-found case, but a genuine Redis connectivity failure (network timeout, ECONNREFUSED) is indistinguishable from an expired token at the service layer. A Redis outage silently degrades to `Unauthenticated` for *every* refresh request, with no `Internal` error surfaced and no log entry emitted. Operators will see user-facing 401s with no server-side error log to diagnose.

**Fix:** Distinguish `redis.Nil` from other errors in `redis_token_store.go`:
```go
import (
    "errors"
    "github.com/redis/go-redis/v9"
)

func (r *redisTokenStore) GetRefreshToken(ctx context.Context, tokenHex string) (string, error) {
    key := refreshTokenKeyPfx + tokenHex
    val, err := r.client.Get(ctx, key).Result()
    if err != nil {
        if errors.Is(err, redis.Nil) {
            return "", ErrTokenNotFound // sentinel for "key not found"
        }
        return "", err // infrastructure error — callers should log and return Internal
    }
    return val, nil
}
```
Then in `auth_service.go`, check for the sentinel and map accordingly.

---

### WR-03: `Register` issues an access token but no refresh token

**File:** `services/auth/internal/service/auth_service.go:105-115`
**Issue:** `Register` signs an access token and returns it, but never creates or stores a refresh token. A client that registers will receive a 15-minute access token with no way to renew it without logging in again. This is a logical gap: `Login` correctly creates both tokens; `Register` should do the same so that a newly registered user has a full session.

Additionally, the `RegisterResponse` proto message carries only `access_token` and `user_id` — there is no `refresh_token` field. If the intent is that clients must call `Login` after `Register`, that design decision is not documented and creates unnecessary round-trips.

**Fix (option A — issue refresh token on Register):**
```go
// After signing the access token in Register:
refreshHex, err := generateRefreshToken()
if err != nil { ... }
if err := s.tokens.StoreRefreshToken(ctx, refreshHex, userID); err != nil { ... }
return &authv1.RegisterResponse{
    AccessToken:  accessToken,
    RefreshToken: refreshHex,
    UserId:       userID,
}, nil
```
This requires adding `refresh_token` to the `RegisterResponse` proto.

**Fix (option B — document the two-step flow):** Add a comment and return an explicit `codes.OK` response instructing clients to call `Login`. Either way the current behaviour is undocumented and asymmetric with `Login`.

---

### WR-04: Dockerfile copies root `go.mod`/`go.sum` without the workspace `go.work.sum`

**File:** `services/auth/Dockerfile:8-9`
**Issue:**
```dockerfile
COPY go.work go.work
COPY go.mod go.sum ./
```
The first `COPY` copies `go.work` into `/app/go.work` correctly. However the second `COPY` copies a root-level `go.mod` and `go.sum` (if they exist) to `/app/go.mod` and `/app/go.sum`. For a Go workspace the relevant checksum file is `go.work.sum`, not a root `go.sum`. If `go.work.sum` is missing from the image, `go mod download` in the next step may use the network to resolve transitive dependencies, breaking reproducibility and potentially introducing a different dependency version than what is pinned locally.

**Fix:**
```dockerfile
COPY go.work go.work.sum ./
COPY services/auth/go.mod services/auth/go.sum ./services/auth/
```
Remove the stray `COPY go.mod go.sum ./` line (line 9) or replace it with the workspace checksum file.

---

### WR-05: `username` index missing from migration — only `email` is indexed

**File:** `services/auth/migrations/000001_create_users.up.sql:11`
**Issue:**
```sql
CREATE INDEX idx_users_email ON users (email);
```
Both `email` and `username` have `UNIQUE` constraints, which PostgreSQL backs with an implicit unique index. However, the explicit `idx_users_email` index is redundant with the unique constraint's implicit index. Meanwhile, the migration creates no explicit index on `username` to support lookups by username (e.g., public profile pages, future `GetUserByUsername` queries).

More importantly, the `username` column is a candidate for prefix or case-insensitive lookups in a social application. Without an index, full-table scans are required.

**Fix:** Remove the redundant explicit email index (the `UNIQUE` constraint already creates one) and add a case-insensitive username index if needed:
```sql
-- The UNIQUE constraints already create implicit indexes on email and username.
-- Add an explicit case-insensitive index only if case-folded username lookups are needed:
CREATE INDEX idx_users_username_lower ON users (lower(username));
```
At minimum, remove the redundant `CREATE INDEX idx_users_email` which duplicates what the `UNIQUE` constraint already provides.

---

## Info

### IN-01: `updated_at` column is never updated — no trigger or application logic

**File:** `services/auth/migrations/000001_create_users.up.sql:9`
**Issue:** The `updated_at` column is declared with `DEFAULT now()` but there is no `ON UPDATE` trigger, no migration to install one, and no application-level `UPDATE ... SET updated_at = now()` query in the repository. The column will always hold the creation time, making it misleading for any consumer that reads it.

**Fix:** Either install a trigger in the migration:
```sql
CREATE OR REPLACE FUNCTION update_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER set_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION update_updated_at();
```
Or remove the `updated_at` column if it serves no current purpose.

---

### IN-02: `go_work.sum` issue aside, the Dockerfile copies root `go.mod` unconditionally

**File:** `services/auth/Dockerfile:9`
**Issue:** `COPY go.mod go.sum ./` copies a root-level `go.mod` if it exists. In a Go workspace (`go.work`) there is typically no root `go.mod` — individual modules live in subdirectories. If a root `go.mod` does not exist, this `COPY` instruction silently fails (Docker `COPY` does not fail on missing source in some versions) or the build fails with an obscure error. The line appears to be a leftover from a non-workspace template.

**Fix:** Remove line 9 (`COPY go.mod go.sum ./`) unless a root module actually exists.

---

### IN-03: `migrationsFS` variable has `//nolint:unused` comment suggesting it is not used

**File:** `services/auth/internal/migrate/migrate.go:21`
**Issue:**
```go
var migrationsFS = migrations.FS //nolint:unused // satisfy acceptance criterion reference
```
The `//nolint:unused` annotation is misleading. `migrationsFS` is in fact used on line 29 (`iofs.New(migrationsFS, ".")`), so the linter suppression is incorrect and unnecessary. It signals that the code was written to silence a linter warning that should not exist, which suggests a misunderstanding at the time of writing.

**Fix:** Remove the `//nolint:unused` annotation.

---

### IN-04: `Traefik` `depends_on` includes Kafka and Elasticsearch but not auth-service

**File:** `docker-compose.yml:194-200`
**Issue:** The `traefik` service depends on `kafka`, `elasticsearch`, and `redis` reaching healthy status before starting. It does not depend on `auth-service`. As a result, Traefik starts routing traffic to the `/api/auth` path (via the `auth-service` labels) before `auth-service` is healthy. Any request arriving between Traefik's start and auth-service's start_period will receive a 502 from Traefik with no retry. For a development environment this is a minor nuisance; for a demo it produces confusing errors on first request.

**Fix:** Add `auth-service` to Traefik's `depends_on` once it exists and exposes a health endpoint:
```yaml
traefik:
  depends_on:
    auth-service:
      condition: service_healthy
    kafka:
      condition: service_healthy
    # ...
```

---

_Reviewed: 2026-05-09_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
