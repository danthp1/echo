---
status: partial
phase: 02-auth-service
source: [02-VERIFICATION.md]
started: 2026-05-09T09:59:46Z
updated: 2026-05-09T09:59:46Z
---

## Current Test

[awaiting human testing]

## Tests

### 1. Docker E2E — all 5 HTTP auth endpoints respond correctly

expected: After `docker compose up -d postgres-auth redis auth-service --wait`, all 5 endpoints return expected HTTP status codes and JSON bodies:
- POST /api/auth/register → 200 with access_token
- POST /api/auth/login → 200 with access_token + refresh_token
- POST /api/auth/logout → 200
- POST /api/auth/refresh → 200 with new access_token
- POST /api/auth/validate → 200 with user_id, email, username claims

result: [pending]

**Commands to run:**
```bash
docker compose up -d postgres-auth redis auth-service --wait
docker compose ps

# Register
curl -s -X POST http://localhost:8081/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123","username":"testuser"}' | jq .

# Login
curl -s -X POST http://localhost:8081/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}' | jq .

# Logout (use refresh_token from login response)
curl -s -X POST http://localhost:8081/api/auth/logout \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<token>"}' | jq .

# Refresh (use refresh_token from login response before logout)
curl -s -X POST http://localhost:8081/api/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"<token>"}' | jq .
```

## Summary

total: 1
passed: 0
issues: 0
pending: 1
skipped: 0
blocked: 0

## Gaps
