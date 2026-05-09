---
phase: 02-auth-service
verified: 2026-05-09T12:00:00Z
status: human_needed
score: 4/5 must-haves verified
overrides_applied: 0
deferred:
  - truth: "After a browser refresh, the user remains logged in — the Next.js Route Handler reads the HttpOnly cookie and returns a valid session"
    addressed_in: "Phase 9"
    evidence: "Phase 9 success criteria #5: 'Session persists across browser refreshes via HttpOnly cookie managed by Next.js Route Handler BFF proxy; voting UI is optimistic'"
human_verification:
  - test: "Docker E2E: all 5 HTTP endpoints respond correctly after docker compose up"
    expected: "POST /api/auth/register returns 200 with access_token + user_id; POST /api/auth/login returns access_token + refresh_token; POST /api/auth/refresh returns new access_token; POST /api/auth/logout returns {}; POST /api/auth/refresh after logout returns 401"
    why_human: "Auth service requires running postgres-auth + redis containers; no headless test harness exists for this phase"
---

# Phase 2: Auth Service Verification Report

**Phase Goal:** Users can register, log in, log out, and maintain sessions via JWT — all other services are unblocked for integration
**Verified:** 2026-05-09T12:00:00Z
**Status:** human_needed
**Re-verification:** No — initial verification

---

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | A new user can register with email and password and receive a JWT access token | VERIFIED | `Register` RPC in `auth_service.go` validates input, bcrypt cost 12, calls `token.SignAccessToken`, returns `RegisterResponse{AccessToken, UserId}`; `TestRegister_Success` passes |
| 2 | A registered user can log in and receive a JWT access token (15 min TTL) and a refresh token stored in Redis (7-day TTL) | VERIFIED | `Login` RPC: `SignAccessToken` delegates to `SignAccessTokenWithExpiry(... 15*time.Minute)`; `StoreRefreshToken` uses `7*24*time.Hour`; `refreshTokenTTL = 7 * 24 * time.Hour` constant confirmed; `TestLogin_Success` passes |
| 3 | A logged-in user can log out and their refresh token is invalidated in Redis (subsequent refresh attempts rejected) | VERIFIED | `Logout` calls `tokens.DeleteRefreshToken`; `RefreshToken` calls `tokens.GetRefreshToken` which returns error after DEL; `TestRefreshAfterLogout` passes |
| 4 | After a browser refresh, the user remains logged in via HttpOnly cookie / Next.js Route Handler | DEFERRED | No Next.js frontend exists; no BFF proxy exists; Phase 9 SC#5 explicitly delivers this capability — see Deferred Items section |
| 5 | The `ValidateToken` gRPC endpoint exists and returns `UserClaims` — other services can call it | VERIFIED | `ValidateToken` RPC implemented; calls `token.ParseAccessToken` (verifies sig + exp + alg=none rejection); returns `ValidateTokenResponse{Claims: {UserId, Email, Username}}`; 4 unit tests pass |

**Score:** 4/5 roadmap truths verified (1 deferred to Phase 9)

---

### Deferred Items

Items not yet met but explicitly addressed in later milestone phases.

| # | Item | Addressed In | Evidence |
|---|------|-------------|----------|
| 1 | Browser refresh session persistence via HttpOnly cookie / Next.js Route Handler | Phase 9 | Phase 9 success criteria #5: "Session persists across browser refreshes via HttpOnly cookie managed by Next.js Route Handler BFF proxy" — BFF proxy cannot be implemented until Next.js frontend exists |

---

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `proto/auth/v1/auth.proto` | AuthService gRPC definition with 5 RPCs and HTTP annotations | VERIFIED | Contains `service AuthService` with Register, Login, Logout, RefreshToken, ValidateToken; HTTP annotations on 4 RPCs; ValidateToken gRPC-only (correct) |
| `gen/go/auth/v1/auth.pb.gw.go` | grpc-gateway HTTP mux registration | VERIFIED | File exists; contains `RegisterAuthServiceHandler` |
| `gen/go/auth/v1/auth_grpc.pb.go` | Generated gRPC service interface | VERIFIED | File exists; contains `AuthServiceServer` interface with all 5 methods |
| `services/auth/internal/token/jwt.go` | SignAccessToken and ParseAccessToken functions | VERIFIED | Both functions present; alg=none protection via `token.Method.(*jwt.SigningMethodHMAC)` check; 15-min TTL; `AuthClaims` struct with UserID, Email, Username |
| `services/auth/internal/token/jwt_test.go` | 5 JWT unit tests | VERIFIED | TestSignAccessToken_Success, TestParseAccessToken_ValidToken, TestParseAccessToken_ExpiredToken, TestParseAccessToken_AlgNone, TestParseAccessToken_WrongSecret — all pass |
| `services/auth/go.mod` | Auth service Go module with all dependencies | VERIFIED | `module github.com/dthoesen/reddit-clone/services/auth`; grpc v1.81.0, pgx/v5 v5.9.2, jwt/v5 v5.3.1, redis/v9 v9.19.0, migrate v4.19.1, validator v10.30.2 all present |
| `go.work` | Go workspace linking root module and services/auth | VERIFIED | `use (. ./services/auth)` |
| `services/auth/internal/repository/user_repository.go` | UserRepository interface + PostgreSQL implementation | VERIFIED | Interface with CreateUser, GetUserByEmail, GetUserByID; `ErrUserNotFound` sentinel; parameterized queries (`$1, $2, $3`); `RETURNING id` |
| `services/auth/internal/service/auth_service.go` | gRPC AuthServer — all 5 RPCs implemented | VERIFIED | Register, Login, Logout, RefreshToken, ValidateToken all implemented; no `codes.Unimplemented` stubs remain; bcrypt cost 12; crypto/rand refresh token; `refreshTokenKeyPfx = "refresh:token:"` |
| `services/auth/internal/service/redis_token_store.go` | Redis TokenStore implementation | VERIFIED | Implements TokenStore interface; key format `"refresh:token:" + tokenHex`; StoreRefreshToken (7d TTL), GetRefreshToken, DeleteRefreshToken |
| `services/auth/internal/service/auth_service_test.go` | 16 unit tests covering all 5 RPCs | VERIFIED | TestRegister x3, TestLogin x3, TestLogout x2, TestRefreshToken x4, TestValidateToken x4 — all 16 pass |
| `services/auth/migrations/000001_create_users.up.sql` | Users table with UUID PK, UNIQUE constraints, timestamps | VERIFIED | `CREATE TABLE IF NOT EXISTS users (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), email TEXT NOT NULL UNIQUE, username TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL, created_at TIMESTAMPTZ, updated_at TIMESTAMPTZ)`; uses pgcrypto `gen_random_uuid()` |
| `services/auth/internal/config/config.go` | Config loader for 5 env vars | VERIFIED (via build + module use) | Used in main.go; loads DB_URL, REDIS_ADDR, JWT_SECRET, GRPC_PORT, HTTP_PORT |
| `services/auth/internal/migrate/migrate.go` | golang-migrate iofs runner | VERIFIED | Uses `iofs.New(migrationsFS, ".")` with pgx/v5 driver; `RunMigrations` signature correct; imports `migrations.FS` (workaround for Go embed `..` restriction) |
| `services/auth/migrations/fs.go` | `//go:embed *.sql` for compile-time migration embedding | VERIFIED | Exists; provides `migrations.FS` to `internal/migrate` package |
| `services/auth/cmd/server/main.go` | Two-listener entrypoint (gRPC :50051 + HTTP :8080) | VERIFIED | Contains `grpc.NewServer()`, `runtime.NewServeMux()`, `RegisterAuthServiceServer`, `RegisterAuthServiceHandler`, `/healthz` handler, `migrate.RunMigrations`, pgxpool, redis client wiring |
| `services/auth/Dockerfile` | Multi-stage Docker build | VERIFIED | golang:1.26.3-bookworm builder; `CGO_ENABLED=0 GOOS=linux go build`; debian:bookworm-slim runtime with curl; EXPOSE 50051 8080 |
| `docker-compose.yml` (auth-service block) | auth-service container with deps and healthcheck | VERIFIED | `auth-service:` block exists; `depends_on: postgres-auth + redis` with `condition: service_healthy`; healthcheck via `curl -sf http://localhost:8080/healthz`; Traefik labels for `/api/auth` routing |
| `Makefile` | build-auth, test-auth, test-auth-integration targets | VERIFIED | All 3 targets present |

---

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `proto/auth/v1/auth.proto` | `gen/go/auth/v1/` | buf generate | VERIFIED | All 3 generated files present: auth.pb.go, auth_grpc.pb.go, auth.pb.gw.go |
| `services/auth/go.mod` | `gen/go/auth/v1` | go.work workspace | VERIFIED | go.work links `.` and `./services/auth`; auth_service.go imports `authv1 "github.com/dthoesen/reddit-clone/gen/go/auth/v1"` |
| `auth_service.go` | `user_repository.go` | UserRepository interface | VERIFIED | `s.repo.CreateUser` and `s.repo.GetUserByEmail` and `s.repo.GetUserByID` calls present |
| `auth_service.go` | `token/jwt.go` | token.SignAccessToken | VERIFIED | `token.SignAccessToken(s.jwtSecret, ...)` called in Register, Login, RefreshToken |
| `auth_service.go` | Redis | TokenStore interface (StoreRefreshToken/GetRefreshToken/DeleteRefreshToken) | VERIFIED | `s.tokens.StoreRefreshToken`, `s.tokens.GetRefreshToken`, `s.tokens.DeleteRefreshToken` — all present |
| `main.go` | `service.AuthServer` | service.NewAuthServer constructor | VERIFIED | `authServer := service.NewAuthServer(repo, tokenStore, logger, []byte(cfg.JWTSecret))` |
| `main.go` | `auth_service.go ValidateToken` | gRPC + gateway registration | VERIFIED | `authv1.RegisterAuthServiceServer(grpcServer, authServer)` and `authv1.RegisterAuthServiceHandler(ctx, gwmux, conn)` |
| `docker-compose.yml auth-service` | `services/auth/Dockerfile` | build context | VERIFIED | `build: {context: ., dockerfile: services/auth/Dockerfile}` |
| `docker-compose.yml auth-service` | postgres-auth + redis | depends_on service_healthy | VERIFIED | Both `condition: service_healthy` entries present |

---

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `auth_service.go Register` | `userID` | `s.repo.CreateUser` → PostgreSQL `INSERT INTO users ... RETURNING id` | Yes — parameterized INSERT with pgxpool | FLOWING |
| `auth_service.go Login` | `user` | `s.repo.GetUserByEmail` → PostgreSQL `SELECT ... FROM users WHERE email = $1` | Yes — parameterized SELECT | FLOWING |
| `auth_service.go Login` | `refreshHex` | `generateRefreshToken()` → `crypto/rand.Read` | Yes — cryptographically random bytes | FLOWING |
| `auth_service.go RefreshToken` | `userID` | `s.tokens.GetRefreshToken` → Redis GET `"refresh:token:" + hex` | Yes — live Redis lookup | FLOWING |
| `auth_service.go ValidateToken` | `claims` | `token.ParseAccessToken` → JWT library parse + sig verify | Yes — crypto verification of signed JWT | FLOWING |

---

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| JWT sign + parse roundtrip | `go test ./internal/token/... -count=1 -v` | 5/5 PASS | PASS |
| All 5 RPC unit tests | `go test ./internal/service/... -count=1 -v` | 16/16 PASS | PASS |
| Full build | `go build ./...` | Exit 0, no output | PASS |
| go vet | `go vet ./...` | Exit 0, no output | PASS |
| Docker E2E (all 5 HTTP endpoints) | Requires `docker compose up auth-service` | Not run — requires Docker + live infra | SKIP (human_needed) |

---

### Requirements Coverage

| Requirement | Source Plans | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| AUTH-01 | 02-01, 02-02, 02-04 | User can register with email and password | SATISFIED | Register RPC: validates email/password/username, bcrypt hash, DB insert, JWT returned; 3 unit tests pass |
| AUTH-02 | 02-01, 02-02, 02-03, 02-04 | User can log in and receive JWT (15 min) + refresh token (7 days, Redis) | SATISFIED | Login RPC: bcrypt compare, SignAccessToken (15 min TTL), generateRefreshToken (crypto/rand), StoreRefreshToken (7d TTL); 3 unit tests pass |
| AUTH-03 | 02-03, 02-04 | User can log out — refresh token invalidated in Redis | SATISFIED | Logout: DeleteRefreshToken (Redis DEL); RefreshToken after Logout returns Unauthenticated; TestRefreshAfterLogout passes |
| AUTH-04 | 02-03, 02-04 | User session persists across browser refresh via HttpOnly cookie / Next.js Route Handler | DEFERRED | No Next.js BFF proxy exists; Phase 9 SC#5 explicitly covers this; see Deferred Items |

---

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `02-01-SUMMARY.md` | key-files section | States `module github.com/reddit-clone/auth` — incorrect module path | Info | Documentation error only; actual `go.mod` uses correct path `github.com/dthoesen/reddit-clone/services/auth`; no code impact |
| `02-01-SUMMARY.md` | Decisions section | States UUID uses `uuid_generate_v4()` requiring `uuid-ossp` extension | Info | Documentation error only; actual SQL uses `gen_random_uuid()` from pgcrypto (per the plan spec); code is correct |

No blockers. No stubs. No `codes.Unimplemented` remains in any RPC handler.

---

### Human Verification Required

#### 1. Docker E2E Integration Test

**Test:** Start the full auth service stack and exercise all 5 HTTP endpoints:

```bash
# Step 1: start services
docker compose up -d postgres-auth redis auth-service
docker compose ps  # wait for auth-service status = healthy

# Step 2: register
curl -s -X POST http://localhost:8081/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123","username":"testuser"}' | jq .
# Expected: {"access_token":"eyJ...", "user_id":"<uuid>"}

# Step 3: login
curl -s -X POST http://localhost:8081/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}' | jq .
# Expected: {"access_token":"eyJ...", "refresh_token":"<64-char-hex>", "user_id":"<uuid>"}

# Step 4: refresh (use refresh_token from step 3)
curl -s -X POST http://localhost:8081/api/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<token>"}' | jq .
# Expected: {"access_token":"eyJ..."}

# Step 5: logout
curl -s -X POST http://localhost:8081/api/auth/logout \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<token>"}' | jq .
# Expected: {}

# Step 6: refresh after logout (should fail)
curl -s -X POST http://localhost:8081/api/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<token>"}' | jq .
# Expected: HTTP 401, code 16 (Unauthenticated)
```

**Expected:** All 6 steps produce the documented responses.
**Why human:** Requires running Docker daemon with postgres-auth + redis healthy; cannot verify without live containers.

---

### Gaps Summary

No gaps. All automated must-haves are verified.

The only open item is the Docker E2E integration test requiring a running Docker environment. Unit tests for all 5 RPCs (16 tests) pass. Build is clean. The phase goal — "Users can register, log in, log out, and maintain sessions via JWT — all other services are unblocked for integration" — is substantively achieved in code.

**AUTH-04 (browser session persistence)** is correctly deferred: the HttpOnly cookie BFF pattern requires the Next.js frontend which is Phase 9 work. The auth service itself provides all the JWT machinery needed (access token + refresh token + ValidateToken gRPC) that Phase 9 will consume.

---

_Verified: 2026-05-09T12:00:00Z_
_Verifier: Claude (gsd-verifier)_
