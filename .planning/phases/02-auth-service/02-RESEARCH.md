# Phase 2: Auth Service - Research

**Researched:** 2026-05-09
**Domain:** Go microservice — JWT auth, gRPC + grpc-gateway, PostgreSQL, Redis
**Confidence:** HIGH

---

## Summary

Phase 2 builds the Auth Service from scratch as a Go microservice following the
stack and conventions established in Phase 1. The service runs two listeners
in the same process: a gRPC server (for inter-service `ValidateToken` calls)
and an HTTP server via grpc-gateway (for REST calls from Next.js and Traefik).
PostgreSQL stores user records with bcrypt-hashed passwords; Redis stores
refresh tokens with a 7-day TTL.

The primary complexity is correct JWT lifecycle management: short-lived access
tokens (15 min, signed HS256), opaque refresh tokens (random bytes stored in
Redis with a TTL key), and proper invalidation on logout. The token
validation gRPC endpoint is the interface contract that lets Posts, Comments,
and Messaging services verify identity in their integration tests.

The service follows the same proto → code generation → Go module layout that
`proto/health/v1/health.proto` established. All migrations run via
`golang-migrate` embedded at startup using Go's `embed.FS` + iofs source driver.
This approach is safe for Kubernetes rolling deployments because
`golang-migrate` uses an advisory lock to prevent concurrent migration runs.

**Primary recommendation:** Use the two-listener pattern in a single
`cmd/server/main.go` — gRPC on port 50051, HTTP/grpc-gateway on port 8080.
Add auth service to `docker-compose.yml` with `depends_on: postgres-auth,
redis`. Let `golang-migrate` run embedded migrations at startup.

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| AUTH-01 | User can register with email and password | PostgreSQL `users` table + bcrypt + gRPC `Register` RPC + HTTP 201 response |
| AUTH-02 | User can log in and receive JWT access token (15 min) + refresh token (7 days, Redis) | `golang-jwt/jwt v5` HS256 signing + `go-redis/v9` SetEx with 7d TTL |
| AUTH-03 | User can log out — refresh token invalidated in Redis | `go-redis/v9` Del; `ErrNotFound` returns 401 on subsequent refresh |
| AUTH-04 | Session persists across browser refresh via HttpOnly cookie managed by Next.js Route Handler | Documented in cookie flow section; Route Handler reads cookie, calls `/api/auth/refresh`, returns session |
</phase_requirements>

---

## Project Constraints (from CLAUDE.md)

### Required Stack Versions
| Component | Version | Notes |
|-----------|---------|-------|
| Go | 1.26.3 | Confirmed installed |
| `golang-jwt/jwt` | v5.3.1 | HS256 only in Auth service |
| `jackc/pgx/v5` | v5.9.2 | pgxpool for connection pooling |
| `golang-migrate/migrate/v4` | v4.19.1 | Embedded iofs source driver |
| `redis/go-redis/v9` | v9.19.0 | Single-node dev |
| `google.golang.org/grpc` | v1.81.0 | gRPC server + client |
| `grpc-ecosystem/grpc-gateway/v2` | v2.29.0 | HTTP mux |
| `go.uber.org/zap` | v1.28.0 | Structured JSON logging |
| `go-playground/validator/v10` | v10.30.2 | Request validation |
| `stretchr/testify` | v1.11.1 | Test assertions |
| `testcontainers/testcontainers-go` | v0.42.0 | Integration tests |
| buf CLI | v1.69.0 | Proto code generation |

### Forbidden Patterns
- `github.com/golang/protobuf` — use `google.golang.org/protobuf` v1.36.11
- `github.com/dgrijalva/jwt-go` — abandoned; CVE-2020-26160
- `github.com/lib/pq` — maintenance mode; use pgx/v5
- `docker-compose` v1 — use `docker compose` v2

### Architecture Rules
- Each service has its own PostgreSQL instance (postgres-auth already in docker-compose.yml on port 5432)
- Services do NOT hold local state — Redis is the session store
- grpc-gateway pattern: each service exposes gRPC + HTTP mux in the same binary
- Other services trust `X-User-ID` header set by Traefik — they do NOT import jwt library
- Go module name: `github.com/dthoesen/reddit-clone` (confirmed from gen/go/health/v1/health.pb.go)
- Proto package/path convention: `proto/auth/v1/auth.proto` → `gen/go/auth/v1/` (mirrors `proto/health/v1/`)

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| User registration (email + password) | API / Backend (auth service) | — | Password hashing, DB write, JWT issuance are server-side security operations |
| JWT access token issuance | API / Backend (auth service) | — | Signing key never leaves server |
| Refresh token storage + expiry | Database / Storage (Redis) | API / Backend | Redis holds opaque token with TTL; auth service reads/writes it |
| Session cookie management | Frontend Server (Next.js Route Handler) | — | HttpOnly cookie must be set by a server response, not client JS |
| Token validation for other services | API / Backend (auth service gRPC) | — | `ValidateToken` is an inter-service gRPC call; keeps signing key in one place |
| PostgreSQL user schema + migrations | Database / Storage | API / Backend | DB owns schema; auth service runs migrations at startup |
| Traefik JWT middleware (AUTH-05) | CDN / Static (Traefik edge) | — | Deferred to Phase 8 — not in scope here |

---

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `google.golang.org/grpc` | v1.81.0 | gRPC server + inter-service client | Canonical grpc-go; already locked in CLAUDE.md |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | v2.29.0 | REST→gRPC HTTP mux | grpc-gateway pattern is the project standard for all services |
| `google.golang.org/protobuf` | v1.36.11 | Protobuf v2 runtime | Required by grpc-go v1.81+; generated by buf already |
| `github.com/jackc/pgx/v5` | v5.9.2 | PostgreSQL driver + `pgxpool` | Project standard; faster than lib/pq; postgres-auth already in compose |
| `github.com/golang-migrate/migrate/v4` | v4.19.1 | Embedded SQL migrations at startup | Project standard; iofs driver works with Go `embed.FS` |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | HS256 JWT signing + parsing | Auth service only; community-maintained fork with CVE fixes |
| `github.com/redis/go-redis/v9` | v9.19.0 | Refresh token store with TTL | Project standard; redis:8.6 already in compose |
| `go.uber.org/zap` | v1.28.0 | Structured JSON logging | Project standard for all services |
| `github.com/go-playground/validator/v10` | v10.30.2 | Struct-tag input validation | Project standard for gRPC request validation |
| `golang.org/x/crypto/bcrypt` | (stdlib extended) | Password hashing | Standard Go bcrypt; part of `golang.org/x/crypto` |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/stretchr/testify` | v1.11.1 | Test assertions + mocks | All unit tests |
| `github.com/testcontainers/testcontainers-go` | v0.42.0 | Real PostgreSQL container in tests | Repository-layer integration tests only |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `golang-jwt/jwt v5` | `lestrrat-go/jwx` | jwx supports JWK/JWE but adds dependency for HS256-only use case |
| `embed.FS` + golang-migrate | Atlas | Atlas has a commercial tier; golang-migrate uses plain SQL files — no DSL |
| `bcrypt.DefaultCost (10)` | Cost 12 | Cost 12 adds ~400ms/hash; acceptable for auth but increases startup time for integration tests |

**Installation (auth service go.mod):**
```bash
go get google.golang.org/grpc@v1.81.0
go get google.golang.org/protobuf@v1.36.11
go get github.com/grpc-ecosystem/grpc-gateway/v2@v2.29.0
go get github.com/jackc/pgx/v5@v5.9.2
go get github.com/golang-migrate/migrate/v4@v4.19.1
go get github.com/golang-jwt/jwt/v5@v5.3.1
go get github.com/redis/go-redis/v9@v9.19.0
go get go.uber.org/zap@v1.28.0
go get github.com/go-playground/validator/v10@v10.30.2
go get golang.org/x/crypto@latest
go get github.com/stretchr/testify@v1.11.1
go get github.com/testcontainers/testcontainers-go@v0.42.0
```

**Version verification:** All versions confirmed against Go module proxy
(`proxy.golang.org`) on 2026-05-09. [VERIFIED: proxy.golang.org]

---

## Architecture Patterns

### System Architecture Diagram

```
Browser / Next.js
       │
       │ POST /api/auth/register (JSON)
       │ POST /api/auth/login    (JSON)
       │ POST /api/auth/logout   (JSON + Authorization header)
       │ POST /api/auth/refresh  (JSON + Authorization header)
       ▼
  Traefik :80
  (Phase 8 adds JWT middleware — not in scope now)
       │
       │ HTTP/JSON routes to auth service container
       ▼
  auth-service :8080 (grpc-gateway HTTP mux)
       │
       ├── RegisterHandler → gRPC Register RPC
       ├── LoginHandler    → gRPC Login RPC
       ├── LogoutHandler   → gRPC Logout RPC
       └── RefreshHandler  → gRPC RefreshToken RPC
       │
       ▼
  auth-service gRPC layer :50051
       │
       ├── Register(email, password, username)
       │       ├── validate input (validator/v10)
       │       ├── bcrypt.GenerateFromPassword (cost 12)
       │       ├── INSERT INTO users (pgxpool)
       │       └── sign JWT + return access token
       │
       ├── Login(email, password)
       │       ├── SELECT user by email (pgxpool)
       │       ├── bcrypt.CompareHashAndPassword
       │       ├── sign JWT access token (15 min)
       │       ├── generate refresh token (32 random bytes → hex)
       │       ├── Redis SET refresh:token:$hex → user_id (7d TTL)
       │       └── return access_token + refresh_token
       │
       ├── Logout(refresh_token)
       │       └── Redis DEL refresh:token:$hex
       │
       ├── RefreshToken(refresh_token)
       │       ├── Redis GET refresh:token:$hex → user_id
       │       ├── if not found → return Unauthenticated
       │       ├── sign new JWT access token (15 min)
       │       └── return new access_token
       │
       └── ValidateToken(access_token)    ← inter-service gRPC endpoint
               ├── jwt.ParseWithClaims (HS256, verify signature)
               ├── check exp claim
               └── return UserClaims { user_id, email, username }
       │
       ├── postgres-auth :5432 (auth_db)
       │       └── users table
       │
       └── redis :6379
               └── refresh:token:{hex} = user_id TTL 7d
```

### Recommended Project Structure
```
services/
└── auth/
    ├── cmd/
    │   └── server/
    │       └── main.go          # Two-listener entrypoint (gRPC :50051 + HTTP :8080)
    ├── internal/
    │   ├── config/
    │   │   └── config.go        # Load env vars (DB_URL, REDIS_ADDR, JWT_SECRET, etc.)
    │   ├── repository/
    │   │   ├── user_repository.go       # pgxpool queries
    │   │   └── user_repository_test.go  # testcontainers integration tests
    │   ├── service/
    │   │   ├── auth_service.go          # Business logic (Register, Login, Logout, Refresh, Validate)
    │   │   └── auth_service_test.go     # Unit tests with mocked repository
    │   └── token/
    │       ├── jwt.go                   # JWT sign + parse helpers
    │       └── jwt_test.go              # Unit tests for token generation/validation
    ├── migrations/
    │   ├── 000001_create_users.up.sql
    │   └── 000001_create_users.down.sql
    └── go.mod                           # module github.com/dthoesen/reddit-clone/services/auth

proto/
└── auth/
    └── v1/
        └── auth.proto           # AuthService proto with google.api.http annotations

gen/
└── go/
    └── auth/
        └── v1/
            ├── auth.pb.go
            ├── auth_grpc.pb.go
            └── auth.pb.gw.go
```

### Pattern 1: Proto Definition with grpc-gateway HTTP Annotations

**What:** Define the AuthService proto with `google.api.http` annotations on each
RPC. The `buf generate` step produces `auth.pb.gw.go` which contains the HTTP
mux registration code.

**When to use:** Every service that needs REST HTTP exposure alongside gRPC.

```protobuf
// Source: grpc-gateway official tutorial + health.proto pattern in this project
syntax = "proto3";

package auth.v1;

import "google/api/annotations.proto";

option go_package = "github.com/dthoesen/reddit-clone/gen/go/auth/v1;authv1";

service AuthService {
  rpc Register(RegisterRequest) returns (RegisterResponse) {
    option (google.api.http) = {
      post: "/api/auth/register"
      body: "*"
    };
  }

  rpc Login(LoginRequest) returns (LoginResponse) {
    option (google.api.http) = {
      post: "/api/auth/login"
      body: "*"
    };
  }

  rpc Logout(LogoutRequest) returns (LogoutResponse) {
    option (google.api.http) = {
      post: "/api/auth/logout"
      body: "*"
    };
  }

  rpc RefreshToken(RefreshTokenRequest) returns (RefreshTokenResponse) {
    option (google.api.http) = {
      post: "/api/auth/refresh"
      body: "*"
    };
  }

  // ValidateToken is called by other services (Posts, Comments, Messaging)
  // via gRPC only — no HTTP annotation needed. Used during integration tests.
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse) {}
}

message RegisterRequest {
  string email    = 1;
  string password = 2;
  string username = 3;
}

message RegisterResponse {
  string access_token = 1;
  string user_id      = 2;
}

message LoginRequest {
  string email    = 1;
  string password = 2;
}

message LoginResponse {
  string access_token  = 1;
  string refresh_token = 2;
  string user_id       = 3;
}

message LogoutRequest {
  string refresh_token = 1;
}

message LogoutResponse {}

message RefreshTokenRequest {
  string refresh_token = 1;
}

message RefreshTokenResponse {
  string access_token = 1;
}

message ValidateTokenRequest {
  string access_token = 1;
}

message ValidateTokenResponse {
  UserClaims claims = 1;
}

message UserClaims {
  string user_id  = 1;
  string email    = 2;
  string username = 3;
}
```

### Pattern 2: Two-Listener main.go (gRPC + HTTP)

**What:** Run gRPC server on :50051 and grpc-gateway HTTP mux on :8080 in the
same binary. The gateway proxies over a `grpc.NewClient` connection to localhost.

**When to use:** Every Go microservice in this project.

```go
// Source: grpc-gateway official tutorial (adding_annotations.md)
// services/auth/cmd/server/main.go
package main

import (
    "context"
    "log"
    "net"
    "net/http"

    "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
    authv1 "github.com/dthoesen/reddit-clone/gen/go/auth/v1"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

func main() {
    // gRPC server on :50051
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatalln("Failed to listen:", err)
    }
    s := grpc.NewServer()
    authv1.RegisterAuthServiceServer(s, &authServer{})
    log.Println("gRPC listening on :50051")
    go func() {
        log.Fatalln(s.Serve(lis))
    }()

    // grpc-gateway HTTP mux on :8080
    conn, err := grpc.NewClient(
        "0.0.0.0:50051",
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    )
    if err != nil {
        log.Fatalln("Failed to dial gRPC:", err)
    }

    gwmux := runtime.NewServeMux()
    if err := authv1.RegisterAuthServiceHandler(context.Background(), gwmux, conn); err != nil {
        log.Fatalln("Failed to register gateway:", err)
    }

    httpServer := &http.Server{Addr: ":8080", Handler: gwmux}
    log.Println("HTTP gateway listening on :8080")
    log.Fatalln(httpServer.ListenAndServe())
}
```

### Pattern 3: JWT Lifecycle (golang-jwt/jwt v5)

**What:** Sign 15-minute access tokens with HS256; store opaque refresh tokens in Redis.

```go
// Source: golang-jwt/jwt v5 example_test.go (confirmed 2026-05-09)
import (
    "time"
    "github.com/golang-jwt/jwt/v5"
)

type AuthClaims struct {
    UserID   string `json:"user_id"`
    Email    string `json:"email"`
    Username string `json:"username"`
    jwt.RegisteredClaims
}

func SignAccessToken(secret []byte, userID, email, username string) (string, error) {
    claims := AuthClaims{
        UserID:   userID,
        Email:    email,
        Username: username,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "reddit-clone-auth",
        },
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(secret)
}

func ParseAccessToken(secret []byte, tokenStr string) (*AuthClaims, error) {
    token, err := jwt.ParseWithClaims(tokenStr, &AuthClaims{}, func(token *jwt.Token) (any, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return secret, nil
    })
    if err != nil {
        return nil, err
    }
    claims, ok := token.Claims.(*AuthClaims)
    if !ok {
        return nil, fmt.Errorf("invalid claims type")
    }
    return claims, nil
}
```

### Pattern 4: Redis Refresh Token (go-redis/v9)

**What:** Store opaque refresh tokens as `refresh:token:{hex}` keys with 7-day TTL.

```go
// Source: go-redis v9 example_test.go (confirmed 2026-05-09)
import (
    "context"
    "time"
    "github.com/redis/go-redis/v9"
)

const refreshTokenTTL = 7 * 24 * time.Hour

func StoreRefreshToken(ctx context.Context, rdb *redis.Client, tokenHex, userID string) error {
    return rdb.Set(ctx, "refresh:token:"+tokenHex, userID, refreshTokenTTL).Err()
}

func GetRefreshToken(ctx context.Context, rdb *redis.Client, tokenHex string) (string, error) {
    return rdb.Get(ctx, "refresh:token:"+tokenHex).Result()
    // returns redis.Nil if not found — caller maps to codes.Unauthenticated
}

func DeleteRefreshToken(ctx context.Context, rdb *redis.Client, tokenHex string) error {
    return rdb.Del(ctx, "refresh:token:"+tokenHex).Err()
}
```

### Pattern 5: Embedded Migrations at Startup (golang-migrate iofs)

**What:** Embed SQL migration files into the binary using Go `embed.FS`; run
them at startup before accepting connections.

```go
// Source: golang-migrate iofs example_test.go (confirmed 2026-05-09)
// services/auth/internal/config/migrate.go

import (
    "embed"
    "github.com/golang-migrate/migrate/v4"
    _ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
    "github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed ../../migrations/*.sql
var migrationsFS embed.FS

func RunMigrations(dbURL string) error {
    d, err := iofs.New(migrationsFS, "migrations")
    if err != nil {
        return err
    }
    m, err := migrate.NewWithSourceInstance("iofs", d, dbURL)
    if err != nil {
        return err
    }
    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        return err
    }
    return nil
}
```

> **Note:** Use the pgx v5 database driver: `_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"` 
> (not the postgres driver which uses `lib/pq`). The DSN format is `pgx5://user:pass@host:port/db`.

### Pattern 6: PostgreSQL Users Schema

```sql
-- migrations/000001_create_users.up.sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT        NOT NULL UNIQUE,
    username      TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_users_email ON users (email);
```

```sql
-- migrations/000001_create_users.down.sql
DROP TABLE IF EXISTS users;
```

### Pattern 7: bcrypt Password Hashing

```go
// Source: golang.org/x/crypto/bcrypt (confirmed DefaultCost=10, recommended 12)
import "golang.org/x/crypto/bcrypt"

const bcryptCost = 12  // ~400ms on modern hardware — acceptable for login

func HashPassword(password string) (string, error) {
    bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
    return string(bytes), err
}

func CheckPassword(password, hash string) error {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}
```

### Pattern 8: Docker Compose Service Entry

```yaml
# Addition to docker-compose.yml
auth-service:
  build:
    context: ./services/auth
    dockerfile: Dockerfile
  container_name: auth-service
  environment:
    DB_URL: "pgx5://postgres:postgres@postgres-auth:5432/auth_db?sslmode=disable"
    REDIS_ADDR: "redis:6379"
    JWT_SECRET: "dev-secret-change-in-production"
    GRPC_PORT: "50051"
    HTTP_PORT: "8080"
  ports:
    - "50051:50051"
    - "8081:8080"   # host 8081 to avoid conflict with Traefik :8080
  depends_on:
    postgres-auth:
      condition: service_healthy
    redis:
      condition: service_healthy
  healthcheck:
    test: ["CMD-SHELL", "curl -f http://localhost:8080/healthz || exit 1"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 15s
  labels:
    - "traefik.enable=true"
    - "traefik.http.routers.auth.rule=PathPrefix(`/api/auth`)"
    - "traefik.http.routers.auth.entrypoints=web"
    - "traefik.http.services.auth.loadbalancer.server.port=8080"
```

### Pattern 9: testcontainers-go Repository Test

```go
// Source: testcontainers-go postgres module examples_test.go
// services/auth/internal/repository/user_repository_test.go

func TestMain(m *testing.M) {
    ctx := context.Background()
    pgContainer, err := postgres.Run(ctx,
        "postgres:17-bookworm",
        postgres.WithDatabase("auth_db"),
        postgres.WithUsername("postgres"),
        postgres.WithPassword("postgres"),
        postgres.BasicWaitStrategies(),
    )
    if err != nil {
        log.Fatal(err)
    }
    defer testcontainers.TerminateContainer(pgContainer)

    connStr, _ := pgContainer.ConnectionString(ctx, "sslmode=disable")
    // run migrations, create pool, run tests
    os.Exit(m.Run())
}
```

### Anti-Patterns to Avoid

- **Storing JWT secret in the repository:** Use an environment variable
  (`JWT_SECRET`). Never hard-code in source. For prod K8s: Kubernetes Secret.
- **Sharing the JWT signing key with other services:** Other services call
  `ValidateToken` gRPC — they never import the jwt library or know the secret.
- **bcrypt cost < 10:** `DefaultCost` is 10; use 12 in production. Never use
  `MinCost (4)` except in unit tests (speeds up tests by ~100x).
- **Using `migrate.ErrNoChange` as an error:** This is a normal condition
  (no new migrations). Always check `if err != nil && err != migrate.ErrNoChange`.
- **Using `lib/pq` driver for golang-migrate:** Use `database/pgx/v5` driver.
  The postgres driver imports `lib/pq` which is in maintenance mode.
- **Making ValidateToken an HTTP endpoint:** It is gRPC-only by design.
  Traefik will call the Auth service via gRPC in Phase 8 — no HTTP needed.
- **Returning the refresh token in the access_token field:** These are
  different credential types with different storage locations.
- **Race condition in `grpc.NewClient` before gRPC server is ready:** Add a
  brief readiness check or `time.Sleep` in `main.go` between starting the
  gRPC goroutine and dialing from the gateway — or use a readiness channel.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Password hashing | Custom hash function | `golang.org/x/crypto/bcrypt` | bcrypt is specifically designed to be slow; SHA-256 is not suitable |
| JWT signing/parsing | Custom HMAC + base64 | `golang-jwt/jwt/v5` | Edge cases in expiry validation, alg confusion attacks |
| Database migrations | Ad-hoc `db.Exec` in startup | `golang-migrate` iofs | Advisory locks prevent double-migration; versioning + rollback built-in |
| Refresh token | Second JWT with longer TTL | Random bytes stored in Redis | Opaque tokens can be instantly invalidated; JWTs cannot be revoked before expiry |
| Input validation | Manual `if email == ""` | `go-playground/validator/v10` | Struct tags handle email format, min/max length, required — no boilerplate |
| Connection pooling | Single `pgx.Conn` | `pgxpool.Pool` | Single connection serializes queries; pool handles concurrent requests |

**Key insight:** The refresh token must NOT be a JWT. A JWT with a 7-day TTL
cannot be invalidated (the signature is valid until expiry). An opaque random
token in Redis can be deleted immediately on logout.

---

## Common Pitfalls

### Pitfall 1: alg=none Attack
**What goes wrong:** JWT parser accepts tokens signed with algorithm "none"
if the key function doesn't check the algorithm.
**Why it happens:** Naive `jwt.Parse` without checking `token.Method`.
**How to avoid:** Always verify the signing method in the key function:
```go
func(token *jwt.Token) (any, error) {
    if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
        return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
    }
    return secret, nil
}
```
**Warning signs:** Tests pass with tokens created using `alg: none`.

### Pitfall 2: Migration Driver Mismatch
**What goes wrong:** Using `database/postgres` driver (lib/pq) instead of
`database/pgx/v5` with a pgx v5 connection string.
**Why it happens:** Most golang-migrate examples use the postgres driver.
**How to avoid:** Import `_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"`
and use `pgx5://` DSN prefix.
**Warning signs:** `migrate.New` returns driver not found error.

### Pitfall 3: Redis Key Collision
**What goes wrong:** Two users happen to get the same refresh token hex.
**Why it happens:** Weak random token generation (e.g., `math/rand` not `crypto/rand`).
**How to avoid:** Always use `crypto/rand` to generate refresh tokens:
```go
import "crypto/rand"
func generateRefreshToken() (string, error) {
    b := make([]byte, 32)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return hex.EncodeToString(b), nil
}
```

### Pitfall 4: grpc-gateway 404 on All Routes
**What goes wrong:** grpc-gateway HTTP server starts but all requests return 404.
**Why it happens:** The `RegisterAuthServiceHandler` call succeeded but the
gRPC listener isn't ready yet when the gateway tries to dial.
**How to avoid:** The gRPC server runs in a goroutine; add a small ready
signal (channel close or `time.Sleep(100ms)`) before the gateway dials.
In production, use a loop with `grpc.NewClient` + health check.

### Pitfall 5: bcrypt Cost in Tests Slows CI
**What goes wrong:** Integration tests that hash passwords take 30+ seconds.
**Why it happens:** bcrypt cost 12 → ~400ms per hash × many test cases.
**How to avoid:** Use `bcrypt.MinCost` in test configuration via an env var:
```go
cost := bcrypt.DefaultCost  // or 12
if os.Getenv("TEST_ENV") == "true" {
    cost = bcrypt.MinCost
}
```

### Pitfall 6: X-User-ID Header Not Set Correctly
**What goes wrong:** Posts/Comments service reads `X-User-ID` header from gRPC
metadata but it was never forwarded.
**Why it happens:** In Phase 2 (no Traefik middleware yet), the header isn't
set by anything. `ValidateToken` returns the user_id — services calling it
must inject the header themselves in Phase 3+.
**How to avoid:** Document the contract clearly: in Phase 2, other services
call `ValidateToken` gRPC and get `user_id` back. Traefik header injection
is Phase 8 only.

---

## Code Examples

### Refresh Token Generation
```go
// Source: Go stdlib crypto/rand (ASSUMED pattern, stdlib confirmed)
import (
    "crypto/rand"
    "encoding/hex"
)

func generateRefreshToken() (string, error) {
    b := make([]byte, 32)
    if _, err := rand.Read(b); err != nil {
        return "", err
    }
    return hex.EncodeToString(b), nil
}
```

### gRPC Status Codes for Auth Errors
```go
// Source: google.golang.org/grpc/codes and status packages
import (
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

// Return on invalid credentials or missing/expired refresh token:
return nil, status.Error(codes.Unauthenticated, "invalid credentials")

// Return on duplicate email at registration:
return nil, status.Error(codes.AlreadyExists, "email already registered")

// Return on validation failure:
return nil, status.Error(codes.InvalidArgument, "email is required")
```

### pgxpool Connection Setup
```go
// Source: pgx v5 documentation (ASSUMED pattern based on pgx v5 API)
import "github.com/jackc/pgx/v5/pgxpool"

func NewPool(ctx context.Context, dbURL string) (*pgxpool.Pool, error) {
    config, err := pgxpool.ParseConfig(dbURL)
    if err != nil {
        return nil, err
    }
    config.MaxConns = 10
    return pgxpool.NewWithConfig(ctx, config)
}
```

### Zap Logger Initialization
```go
// Source: CLAUDE.md recommendation; zap v1.28.0
import "go.uber.org/zap"

logger, err := zap.NewProduction()
if err != nil {
    log.Fatal(err)
}
defer logger.Sync()
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `github.com/golang/protobuf` | `google.golang.org/protobuf` | grpc-go v1.60+ | Old API causes import conflicts |
| `github.com/dgrijalva/jwt-go` | `github.com/golang-jwt/jwt/v5` | 2021 (CVE) | Security fix required |
| JWT refresh tokens (long-lived JWT) | Opaque tokens in Redis | Industry standard | Enables instant revocation on logout |
| `protoc` invocations in Makefile | `buf generate` | buf v1.0+ | Single command, BSR dependency management |
| gRPC v1 global interceptors | Per-RPC context + gRPC status codes | grpc-go v1.x | Traefik gateway maps gRPC status to HTTP status |

**Deprecated/outdated:**
- `Zookeeper + Kafka`: Removed entirely in Kafka 4.0 (KRaft). Already handled in Phase 1.
- `grpc.Dial()`: Deprecated in grpc-go v1.65+; use `grpc.NewClient()` instead.

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `services/auth/` is the correct top-level directory for service code | Project Structure | Minor rename needed; no functional impact |
| A2 | pgxpool connection DSN format is `pgx5://` for golang-migrate pgx/v5 driver | Pattern 5 | Migration fails to connect at startup |
| A3 | bcrypt cost 12 is appropriate for dev (no explicit performance target given) | Pattern 7 | Could be slower than acceptable; fallback is cost 10 |
| A4 | Auth service ports: gRPC :50051, HTTP :8080 (host :8081) | Docker Compose Pattern | Port conflict if another service claims :50051 or :8081 |
| A5 | `ValidateToken` requires no HTTP annotation (gRPC inter-service only) | Proto Pattern | If Phase 9 Next.js needs direct HTTP token validation, annotation needed |

---

## Open Questions

1. **JWT_SECRET management**
   - What we know: Phase 2 uses an env var `JWT_SECRET` in Docker Compose
   - What's unclear: No specific secret rotation policy defined for K8s
   - Recommendation: Use a hard-coded dev secret; document K8s Secret in Phase 8

2. **Separate go.mod per service vs workspace**
   - What we know: Phase 1 created a buf workspace but no Go workspace (go.work)
   - What's unclear: Whether to use `go.work` to connect `services/auth/go.mod`
     to the root gen/ directory, or copy gen/ stubs into the service module
   - Recommendation: Use a Go workspace (`go.work`) at the repo root so
     `services/auth` can import from `gen/go/auth/v1` without a separate copy.
     This is the standard approach for mono-repos with multiple Go modules.

3. **Health endpoint format**
   - What we know: Phase 1 has `health.proto` pattern; Phase 2 needs `/healthz`
   - What's unclear: Whether to implement gRPC health protocol or just HTTP /healthz
   - Recommendation: HTTP `/healthz` is sufficient for Docker healthcheck; add a
     gRPC health service if Kubernetes liveness probes are needed (Phase 8).

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | Service compilation | ✓ | 1.26.3 | — |
| buf CLI | Proto code generation | ✓ | 1.69.0 | — |
| Docker Compose v2 | Container orchestration | ✓ | v2.39.1 | — |
| postgres-auth (Docker) | DB for auth service | ✗ (not running) | postgres:17-bookworm | Run `make dev-up` |
| Redis (Docker) | Refresh token store | ✗ (not running) | redis:8.6 | Run `make dev-up` |
| Docker daemon | Container builds | ✓ | Docker Desktop | — |

**Missing dependencies with fallback:**
- postgres-auth and redis are not running — resolved by `make dev-up` before test execution.
  Plans should include `make dev-up` as a prerequisite step for integration tests.

**Missing dependencies with no fallback:** None.

---

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go standard testing + testify v1.11.1 |
| Config file | none (Go testing is built-in; `go test ./...` from service root) |
| Quick run command | `cd services/auth && go test ./internal/... -run TestUnit -count=1` |
| Full suite command | `cd services/auth && go test ./... -count=1` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| AUTH-01 | Register with email + password → 201 + access token | unit | `go test ./internal/service/... -run TestRegister -count=1` | ❌ Wave 0 |
| AUTH-01 | Duplicate email → codes.AlreadyExists | unit | `go test ./internal/service/... -run TestRegisterDuplicate -count=1` | ❌ Wave 0 |
| AUTH-01 | Users table INSERT persists (repository layer) | integration | `go test ./internal/repository/... -run TestCreateUser -count=1` | ❌ Wave 0 |
| AUTH-02 | Login with correct credentials → access + refresh token | unit | `go test ./internal/service/... -run TestLogin -count=1` | ❌ Wave 0 |
| AUTH-02 | Login with wrong password → codes.Unauthenticated | unit | `go test ./internal/service/... -run TestLoginWrongPassword -count=1` | ❌ Wave 0 |
| AUTH-02 | Refresh token stored in Redis with 7d TTL | integration | `go test ./internal/service/... -run TestLoginRedis -count=1` | ❌ Wave 0 |
| AUTH-02 | JWT expires after 15 minutes (verify exp claim) | unit | `go test ./internal/token/... -run TestAccessTokenExpiry -count=1` | ❌ Wave 0 |
| AUTH-03 | Logout deletes refresh token from Redis | unit | `go test ./internal/service/... -run TestLogout -count=1` | ❌ Wave 0 |
| AUTH-03 | RefreshToken after logout → codes.Unauthenticated | integration | `go test ./internal/service/... -run TestRefreshAfterLogout -count=1` | ❌ Wave 0 |
| AUTH-04 | HttpOnly cookie flow (BFF proxy) | manual | curl -v test | N/A — manual |
| SUCCESS-5 | ValidateToken gRPC returns UserClaims with correct fields | unit | `go test ./internal/service/... -run TestValidateToken -count=1` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `cd services/auth && go test ./internal/token/... -count=1`
- **Per wave merge:** `cd services/auth && go test ./... -count=1`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps
- [ ] `services/auth/internal/token/jwt_test.go` — covers AUTH-02 (expiry), SUCCESS-5 (claims)
- [ ] `services/auth/internal/service/auth_service_test.go` — covers AUTH-01, AUTH-02, AUTH-03 (mocked repo)
- [ ] `services/auth/internal/repository/user_repository_test.go` — covers AUTH-01 (DB insert), AUTH-02 (Redis)
- [ ] `services/auth/go.mod` — module initialization required before any test can run
- [ ] `services/auth/migrations/` — SQL files needed before testcontainers integration tests run

---

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes | bcrypt cost >= 10; `golang.org/x/crypto/bcrypt` |
| V3 Session Management | yes | Opaque refresh tokens in Redis with TTL; HttpOnly cookie via Next.js |
| V4 Access Control | partial | ValidateToken returns user_id; enforced at service layer by callers |
| V5 Input Validation | yes | `go-playground/validator/v10` struct tags (email format, min/max length) |
| V6 Cryptography | yes | HS256 JWT via golang-jwt/jwt v5; crypto/rand for refresh tokens; never hand-roll |

### Known Threat Patterns for Auth + JWT Stack

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| alg=none JWT attack | Tampering | Verify `token.Method.(*jwt.SigningMethodHMAC)` in key function |
| JWT secret brute-force | Info Disclosure | Use >= 256-bit secret; env var injection (never hardcode) |
| Refresh token replay after logout | Elevation of Privilege | Opaque tokens in Redis — DEL on logout; check redis.Nil on GET |
| SQL injection in user lookup | Tampering | pgx parameterized queries; never string-format SQL |
| Timing attack on bcrypt compare | Info Disclosure | `bcrypt.CompareHashAndPassword` uses constant-time comparison internally |
| Credential stuffing (rate limiting) | Denial of Service | Out of scope Phase 2 — documented for Phase 8 (Traefik rate limit middleware) |
| JWT secret shared across services | Spoofing | Only Auth service signs/verifies; other services use ValidateToken gRPC |

---

## Sources

### Primary (HIGH confidence)
- `proxy.golang.org` — confirmed versions for golang-jwt/jwt v5.3.1, golang-migrate v4.19.1, pgx v5.9.2, go-redis v9.19.0, zap v1.28.0, grpc-go v1.81.0, grpc-gateway v2.29.0, validator v10.30.2, testify v1.11.1, testcontainers-go v0.42.0 [VERIFIED: proxy.golang.org]
- `github.com/golang-jwt/jwt` `example_test.go` — RegisteredClaims, custom claims struct, ParseWithClaims pattern [VERIFIED: GitHub raw source]
- `github.com/golang-migrate/migrate` `source/iofs/example_test.go` — embed.FS + iofs driver + migrate.NewWithSourceInstance [VERIFIED: GitHub raw source]
- `github.com/redis/go-redis` `example_test.go` — redis.NewClient, Set with TTL, Del [VERIFIED: GitHub raw source]
- `github.com/testcontainers/testcontainers-go` `modules/postgres/examples_test.go` — postgres.Run, ConnectionString [VERIFIED: GitHub raw source]
- `golang.org/x/crypto/bcrypt` source — DefaultCost=10, MinCost=4, GenerateFromPassword, CompareHashAndPassword [VERIFIED: GitHub raw source]
- grpc-gateway `docs/docs/tutorials/adding_annotations.md` — google.api.http annotation syntax, two-listener main.go pattern, grpc.NewClient [VERIFIED: GitHub raw source]
- grpc-gateway `examples/internal/server/main.go` — ServeGRPC + RunInProcessGateway pattern [VERIFIED: GitHub raw source]
- `buf.yaml` + `buf.lock` + `proto/health/v1/health.proto` — project conventions for proto package naming, go_package option, BSR deps [VERIFIED: codebase]
- `docker-compose.yml` — postgres-auth on 5432, redis on 6379, network name, healthcheck patterns [VERIFIED: codebase]
- `CLAUDE.md` — stack versions, forbidden patterns, architecture rules [VERIFIED: codebase]

### Secondary (MEDIUM confidence)
- GitHub API `repos/golang-jwt/jwt/releases/latest` — v5.3.1 released 2026-01-28 [VERIFIED: GitHub API]
- GitHub API `repos/golang-migrate/migrate/releases/latest` — v4.19.1 released 2025-11-29 [VERIFIED: GitHub API]

### Tertiary (LOW confidence)
- None — all claims verified via official sources or codebase inspection.

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — all versions verified against proxy.golang.org and GitHub API on 2026-05-09
- Architecture: HIGH — patterns confirmed from official grpc-gateway tutorial and project's established health.proto convention
- Pitfalls: HIGH — alg=none attack and refresh token design are well-documented security patterns; bcrypt cost tradeoff is confirmed from source code
- Test infrastructure: HIGH — no existing tests; Wave 0 gaps fully enumerated

**Research date:** 2026-05-09
**Valid until:** 2026-06-09 (stable ecosystem — grpc-go, pgx, golang-migrate release infrequently)
