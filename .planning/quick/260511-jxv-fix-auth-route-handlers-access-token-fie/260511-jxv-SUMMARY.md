---
phase: quick
plan: 260511-jxv
subsystem: frontend-auth
tags: [bugfix, auth, route-handlers, grpc-gateway, camelcase]
dependency_graph:
  requires: []
  provides: [working-auth-cookie-session]
  affects: [services/frontend/app/api/auth/login/route.ts, services/frontend/app/api/auth/register/route.ts]
tech_stack:
  added: []
  patterns: [grpc-gateway-camelcase-json-marshaling]
key_files:
  created: []
  modified:
    - services/frontend/app/api/auth/login/route.ts
    - services/frontend/app/api/auth/register/route.ts
decisions:
  - grpc-gateway JSON marshaler converts protobuf snake_case to camelCase; Route Handlers must destructure accessToken and userId not access_token and user
metrics:
  duration: ~5 min
  completed: 2026-05-11
---

# Quick Task 260511-jxv: Fix Auth Route Handlers Access Token Field Names

**One-liner:** Fixed grpc-gateway camelCase field mismatch in login/register Route Handlers so session cookie receives actual JWT instead of `undefined`.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Fix camelCase field destructuring in login and register Route Handlers | 6d9bf79 | services/frontend/app/api/auth/login/route.ts, services/frontend/app/api/auth/register/route.ts |

## What Was Done

Both `login/route.ts` and `register/route.ts` were destructuring `access_token` and `user` from the grpc-gateway JSON response. However, the grpc-gateway JSON marshaler automatically converts protobuf snake_case field names to camelCase — so the actual response fields are `accessToken` and `userId`.

This caused:
- `access_token` destructured as `undefined` -> cookie set to `undefined` string -> broken session
- `user` destructured as `undefined` -> response body `{ user: undefined }` -> no user info returned

**Fix applied in both files:**
- `const { access_token, user } = data` -> `const { accessToken, userId } = data`
- `cookieStore.set('session', access_token, ...)` -> `cookieStore.set('session', accessToken, ...)`
- `return NextResponse.json({ user })` -> `return NextResponse.json({ user: { id: userId } })`
- Updated inline comment from `Never return access_token` to `Never return accessToken`

All security constraints preserved:
- CR-02: Request field allowlist (email/password for login; email/password/username for register) — untouched
- T-09-01: `sameSite: 'lax'` cookie setting — untouched
- T-09-02: Token never returned to browser — maintained (returns only `{ user: { id: userId } }`)
- Cookie options (httpOnly, secure, maxAge, path) — untouched

## Deviations from Plan

None - plan executed exactly as written.

## Known Stubs

None.

## Threat Flags

None. No new network endpoints, auth paths, file access patterns, or schema changes introduced.

## Self-Check: PASSED

- [x] services/frontend/app/api/auth/login/route.ts modified correctly
- [x] services/frontend/app/api/auth/register/route.ts modified correctly
- [x] Commit 6d9bf79 exists on worktree-agent-abf4c632
- [x] `accessToken` and `userId` used in code; `access_token` only in JSDoc comments
