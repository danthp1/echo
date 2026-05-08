---
phase: 2
slug: auth-service
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-05-09
---

# Phase 2 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go standard testing + testify v1.11.1 + testcontainers-go v0.42.0 |
| **Config file** | none — `go test ./...` from service root |
| **Quick run command** | `cd services/auth && go test ./internal/token/... -count=1` |
| **Full suite command** | `cd services/auth && go test ./... -count=1` |
| **Estimated runtime** | ~30 seconds (unit) / ~60 seconds (with testcontainers) |

---

## Sampling Rate

- **After every task commit:** Run `cd services/auth && go test ./internal/token/... -count=1`
- **After every plan wave:** Run `cd services/auth && go test ./... -count=1`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 60 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 02-01-01 | 01 | 1 | AUTH-01 | T-02-01 | bcrypt cost>=10; email uniqueness enforced | unit | `cd services/auth && go test ./internal/service/... -run TestRegister -count=1` | ❌ W0 | ⬜ pending |
| 02-01-02 | 01 | 1 | AUTH-01 | T-02-01 | duplicate email → AlreadyExists | unit | `cd services/auth && go test ./internal/service/... -run TestRegisterDuplicate -count=1` | ❌ W0 | ⬜ pending |
| 02-01-03 | 01 | 1 | AUTH-01 | — | users table INSERT persists | integration | `cd services/auth && go test ./internal/repository/... -run TestCreateUser -count=1` | ❌ W0 | ⬜ pending |
| 02-02-01 | 02 | 1 | AUTH-02 | T-02-02 | login returns access+refresh token | unit | `cd services/auth && go test ./internal/service/... -run TestLogin -count=1` | ❌ W0 | ⬜ pending |
| 02-02-02 | 02 | 1 | AUTH-02 | T-02-02 | wrong password → Unauthenticated | unit | `cd services/auth && go test ./internal/service/... -run TestLoginWrongPassword -count=1` | ❌ W0 | ⬜ pending |
| 02-02-03 | 02 | 1 | AUTH-02 | T-02-03 | refresh token in Redis with 7d TTL | integration | `cd services/auth && go test ./internal/service/... -run TestLoginRedis -count=1` | ❌ W0 | ⬜ pending |
| 02-02-04 | 02 | 1 | AUTH-02 | T-02-04 | JWT exp claim = 15min | unit | `cd services/auth && go test ./internal/token/... -run TestAccessTokenExpiry -count=1` | ❌ W0 | ⬜ pending |
| 02-03-01 | 03 | 2 | AUTH-03 | T-02-05 | logout DEL refresh token from Redis | unit | `cd services/auth && go test ./internal/service/... -run TestLogout -count=1` | ❌ W0 | ⬜ pending |
| 02-03-02 | 03 | 2 | AUTH-03 | T-02-05 | refresh after logout → Unauthenticated | integration | `cd services/auth && go test ./internal/service/... -run TestRefreshAfterLogout -count=1` | ❌ W0 | ⬜ pending |
| 02-03-03 | 03 | 2 | AUTH-04 | — | HttpOnly cookie BFF proxy flow | manual | curl -v test (see manual verifications) | N/A | ⬜ pending |
| 02-03-04 | 03 | 2 | SUCCESS-5 | T-02-06 | ValidateToken returns correct UserClaims | unit | `cd services/auth && go test ./internal/service/... -run TestValidateToken -count=1` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `services/auth/go.mod` — module initialization (`module github.com/user/reddit-clone/services/auth`)
- [ ] `services/auth/internal/token/jwt_test.go` — covers AUTH-02 (expiry), SUCCESS-5 (UserClaims)
- [ ] `services/auth/internal/service/auth_service_test.go` — covers AUTH-01, AUTH-02, AUTH-03 (mocked repo)
- [ ] `services/auth/internal/repository/user_repository_test.go` — covers AUTH-01 DB, AUTH-02 Redis (testcontainers)
- [ ] `services/auth/migrations/` — SQL migration files needed before testcontainers integration tests run

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| HttpOnly cookie set by BFF proxy persists across browser refresh | AUTH-04 | Next.js frontend not built until Phase 9; BFF proxy pattern requires a running browser + Route Handler | `curl -c /tmp/cookies.txt -X POST http://localhost:8080/api/auth/login -d '{"email":"test@test.com","password":"pass"}'; curl -b /tmp/cookies.txt http://localhost:8080/api/auth/validate` |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 60s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
