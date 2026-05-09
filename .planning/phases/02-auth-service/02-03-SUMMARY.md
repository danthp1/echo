---
plan: 02-03
phase: 02-auth-service
status: complete
self_check: PASSED
completed: "2026-05-09"

subsystem: auth-service
tags: [go, grpc, redis, jwt, logout, refresh-token, tdd]

dependency_graph:
  requires: [02-01, 02-02]
  provides: [AuthServer.Logout, AuthServer.RefreshToken, UserRepository.GetUserByID]
  affects: [02-04]

tech_stack:
  added: []
  patterns:
    - Redis DEL on Logout makes refresh token non-replayable (T-02-05)
    - GetRefreshToken ErrNotFound maps to Unauthenticated (T-02-03)
    - Re-verify user exists before re-signing access token (defense-in-depth)
    - New access token always 15-min TTL regardless of refresh (T-02-04)
    - TDD RED/GREEN cycle for both Logout and RefreshToken RPCs

key_files:
  created: []
  modified:
    - services/auth/internal/service/auth_service.go
    - services/auth/internal/service/auth_service_test.go
    - services/auth/internal/repository/user_repository.go

decisions:
  - "GetUserByID added to UserRepository interface to enable user re-verification during token refresh"
  - "RefreshToken re-verifies user existence before re-signing — prevents stale tokens for deleted accounts"
  - "Refresh token remains valid after refresh (no rotation) — rotation can be added in Plan 04 if needed"
  - "tokens field name used in AuthServer struct (not tokenStore) — consistent with existing Plan 02 impl"

metrics:
  duration: "3m"
  completed: "2026-05-09"
  tasks: 2
  files: 3
---

# Phase 02 Plan 03: Logout + RefreshToken Session Lifecycle Summary

## What Was Built

Logout and RefreshToken RPCs completing the JWT session lifecycle. Logout performs a Redis DEL making the token non-replayable. RefreshToken validates the opaque token in Redis, re-verifies the user still exists, and issues a new 15-minute JWT access token. Additionally, `GetUserByID` was added to the `UserRepository` interface with a full PostgreSQL implementation. Six unit tests covering the complete logout-then-refresh rejection flow.

## Key Files Modified

### key-files.modified
- `services/auth/internal/service/auth_service.go` — Added `Logout` and `RefreshToken` RPC implementations; Logout calls `tokens.DeleteRefreshToken` (Redis DEL); RefreshToken calls `tokens.GetRefreshToken` + `repo.GetUserByID` + `token.SignAccessToken`
- `services/auth/internal/service/auth_service_test.go` — Added `GetUserByID` mock method to `mockUserRepository`; added 6 new tests: TestLogout_Success, TestLogout_EmptyToken, TestRefreshToken_Success, TestRefreshToken_InvalidToken, TestRefreshToken_EmptyToken, TestRefreshAfterLogout
- `services/auth/internal/repository/user_repository.go` — Added `GetUserByID` to `UserRepository` interface; added `postgresUserRepository.GetUserByID` with parameterized query (T-02-08)

## Decisions Made

- **GetUserByID interface addition**: The `RefreshToken` implementation needs to fetch user data (email, username) to re-sign the JWT. Added `GetUserByID` to the interface and PostgreSQL implementation. This also satisfies the `UserRepository` completeness for future services.
- **No refresh token rotation**: The refresh token is not rotated on each refresh call — it stays valid until Logout or 7-day Redis TTL expiry. Rotation could be added in Plan 04 (ValidateToken) if the threat model requires it.
- **Re-verify user existence**: Before re-signing, `GetUserByID` is called to confirm the account still exists. This prevents ghost tokens for deleted accounts — a defense-in-depth measure beyond the plan spec.

## Must-Haves Verified

- [x] Logout with valid refresh_token calls `TokenStore.DeleteRefreshToken` and returns empty `LogoutResponse`
- [x] Logout with empty refresh_token returns `codes.InvalidArgument`
- [x] RefreshToken with valid token returns new non-empty `access_token`
- [x] RefreshToken with invalid/expired token returns `codes.Unauthenticated`
- [x] RefreshToken with empty token returns `codes.InvalidArgument`
- [x] RefreshToken after Logout returns `codes.Unauthenticated` (TestRefreshAfterLogout)
- [x] `GetUserByID` in UserRepository interface with PostgreSQL implementation
- [x] 6 unit tests pass (2 Logout + 4 RefreshToken)
- [x] `go build ./internal/...` exits 0
- [x] `go test ./internal/service/... -run "TestRefresh|TestLogout" -count=1` exits 0

## TDD Gate Compliance

Both tasks followed the RED/GREEN cycle:

| Phase | Task 1 (Logout) | Task 2 (RefreshToken) |
|-------|-----------------|----------------------|
| RED   | `7469dd6` — failing tests for Logout | `e2dbb3e` — failing tests for RefreshToken + GetUserByID interface |
| GREEN | `ef49d3b` — Logout implementation | `e5b5e02` — RefreshToken implementation |

## Threat Model Verification

All T-02-xx mitigations from the plan's threat model are implemented:

| ID | Mitigation | Location | Status |
|----|-----------|----------|--------|
| T-02-03 | Opaque token non-replayable after logout; Redis DEL | `auth_service.go:Logout` + `redis_token_store.go:DeleteRefreshToken` | Done |
| T-02-04 | New access token has same 15-min TTL | `auth_service.go:RefreshToken` calls `token.SignAccessToken` (15-min) | Done |
| T-02-05 | `TokenStore.DeleteRefreshToken` performs Redis DEL | `auth_service.go:Logout` + `redis_token_store.go:DeleteRefreshToken` | Done |

## Deviations from Plan

### Auto-added Features

**1. [Rule 2 - Missing Critical Functionality] Re-verify user existence in RefreshToken**
- **Found during:** Task 2 implementation
- **Issue:** Plan specified only `GetRefreshToken` + `SignAccessToken`. Without re-verifying the user, a deleted account's refresh token would still issue new JWT access tokens.
- **Fix:** Added `repo.GetUserByID(ctx, userID)` call between token validation and token signing. Returns `Unauthenticated` if user not found.
- **Files modified:** `auth_service.go`

**2. [Rule 3 - Blocking Issue] Build failed during TDD RED — postgresUserRepository missing GetUserByID**
- **Found during:** Task 2 RED phase — adding `GetUserByID` to interface without implementation caused compilation failure
- **Issue:** `UserRepository` interface gained `GetUserByID` but `postgresUserRepository` didn't implement it, causing `cannot use &postgresUserRepository{} as UserRepository` compile error
- **Fix:** Implemented `GetUserByID` in the same RED commit alongside the interface and mock additions so the test binary compiled (the failing behavior was then confirmed at runtime, not compile time)
- **Files modified:** `user_repository.go`

## Known Stubs

`ValidateToken` is still delegated to `UnimplementedAuthServiceServer.ValidateToken` — implemented in Plan 04.

## Threat Flags

No new security surface introduced beyond the plan's threat model.

## Commits

- `7469dd6` — test(02-03): add failing tests for Logout RPC (TDD RED)
- `ef49d3b` — feat(02-03): implement Logout RPC — delete refresh token from Redis (TDD GREEN)
- `e2dbb3e` — test(02-03): add failing tests for RefreshToken RPC (TDD RED)
- `e5b5e02` — feat(02-03): implement RefreshToken RPC — exchange refresh token for new JWT (TDD GREEN)

## Self-Check: PASSED

All files verified below.
