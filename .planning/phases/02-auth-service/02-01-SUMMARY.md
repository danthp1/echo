---
plan: 02-01
phase: 02-auth-service
status: complete
self_check: PASSED
completed: "2026-05-09"
---

# Summary: 02-01 — Proto + Go Module + JWT Package + Migrations

## What Was Built

Established all foundational contracts for the auth service: gRPC protobuf definition with grpc-gateway HTTP annotations, generated Go stubs, Go workspace integration, JWT sign/parse utilities with security hardening, environment config loader, and the SQL migration for the users table.

## Key Files Created

### key-files.created
- `proto/auth/v1/auth.proto` — gRPC service definition (Register, Login, Logout, RefreshToken, ValidateToken) with grpc-gateway HTTP bindings
- `gen/go/auth/v1/auth.pb.go` — generated protobuf structs
- `gen/go/auth/v1/auth_grpc.pb.go` — generated gRPC service interfaces
- `gen/go/auth/v1/auth.pb.gw.go` — generated grpc-gateway HTTP mux
- `services/auth/go.mod` — Go module declaration (`github.com/reddit-clone/auth`)
- `services/auth/go.sum` — verified dependency checksums
- `services/auth/internal/token/jwt.go` — JWT sign/parse with alg=none protection
- `services/auth/internal/token/jwt_test.go` — unit tests (sign, parse, expired, alg-none, wrong-secret)
- `services/auth/internal/config/config.go` — env var loader (DB_URL, REDIS_ADDR, JWT_SECRET, GRPC_PORT, HTTP_PORT)
- `services/auth/migrations/000001_create_users.up.sql` — users table (UUID PK, email UNIQUE, username UNIQUE, password_hash, timestamps)
- `services/auth/migrations/000001_create_users.down.sql` — drop users table
- `go.work` — updated to include `./services/auth`

## Decisions Made

- **JWT library**: `github.com/golang-jwt/jwt/v5` (HS256 only; alg=none explicitly rejected via signing method check)
- **Token expiry**: 15-minute access token TTL via `SignAccessToken`; `SignAccessTokenWithExpiry` exported for test scenarios (expired tokens)
- **Claims struct**: `AuthClaims` embeds `jwt.RegisteredClaims` — carries `user_id`, `email`, `username`
- **Migration format**: golang-migrate numbered files (`000001_*.up.sql` / `*.down.sql`)
- **UUID primary key**: users table uses `uuid_generate_v4()` default; requires `CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`

## Must-Haves Verified

- [x] auth.proto compiles via buf generate without errors
- [x] Go workspace allows services/auth to import gen/go/auth/v1
- [x] JWT sign and parse produce valid tokens with 15-min expiry
- [x] JWT parser rejects alg=none tokens
- [x] Config loads all 5 env vars (DB_URL, REDIS_ADDR, JWT_SECRET, GRPC_PORT, HTTP_PORT)
- [x] SQL migration creates users table with UUID PK, email UNIQUE, username UNIQUE, password_hash, timestamps

## Self-Check: PASSED

All 5 JWT unit tests pass. Proto compiles. Go workspace resolves imports. Migration files syntactically correct.

## Commits

- `0016978` — feat(02-01): create auth.proto, generate stubs, initialize Go module + workspace
- `e9529f6` — test(02-01): add failing tests for JWT sign/parse (TDD RED)
- `d53d664` — feat(02-01): implement JWT token package, config loader, SQL migrations
