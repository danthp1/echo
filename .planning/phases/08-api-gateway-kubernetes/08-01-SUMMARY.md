---
phase: 08-api-gateway-kubernetes
plan: "01"
subsystem: api-gateway
tags: [traefik, jwt, middleware, docker-compose, routing]
dependency_graph:
  requires: []
  provides: [jwt-auth@file middleware, traefik-static-config, traefik-dynamic-config]
  affects: [docker-compose.yml, traefik routing, all protected routes]
tech_stack:
  added:
    - traefik-jwt-plugin v0.10.0 (Apache 2.0)
  patterns:
    - file-provider JWT middleware definition (avoids Docker label escaping for map fields)
    - dual-router pattern (public + protected) per service
    - priority-based router conflict resolution for /api/users
key_files:
  created:
    - traefik/traefik.yml
    - traefik/dynamic.yml
    - .env.example
  modified:
    - docker-compose.yml
decisions:
  - "Use file provider (dynamic.yml) for JWT middleware definition instead of Docker labels — avoids label escaping issues with JwtHeaders map fields (RESEARCH.md open question 3)"
  - "jwt-auth@file for all protected middleware references (file provider, not @docker)"
  - "users-public router at priority=20 wins over posts protected router at priority=10 for /api/users paths — implements D-01 public profile reads"
metrics:
  duration_minutes: 2
  tasks_completed: 2
  files_created: 3
  files_modified: 1
  completed_date: "2026-05-11"
---

# Phase 8 Plan 01: Traefik JWT Gateway Middleware Summary

Traefik JWT plugin (traefik-jwt-plugin v0.10.0) wired into Docker Compose via file provider static config, with dual-router auth splitting and per-service JWT middleware enforcing AUTH-05 gateway validation with X-User-ID forwarding from user_id claim.

## Tasks Completed

| # | Task | Commit | Files |
|---|------|--------|-------|
| 1 | Create Traefik static config and JWT middleware dynamic config | cb5cf8b | traefik/traefik.yml, traefik/dynamic.yml, .env.example |
| 2 | Update docker-compose.yml — Traefik config file mount + service label JWT middleware | 96aa6ee | docker-compose.yml |

## What Was Built

### Task 1: Traefik Static Config + JWT Middleware Dynamic Config

**`traefik/traefik.yml`** — Static configuration replacing CLI command flags:
- Declares `traefik-jwt-plugin` v0.10.0 under `experimental.plugins.jwt`
- Configures `providers.file.filename: /etc/traefik/dynamic.yml` (file provider for JWT middleware)
- Maintains Docker provider with `exposedByDefault: false`
- Preserves all existing entrypoints (web :80, websecure :443)

**`traefik/dynamic.yml`** — JWT middleware via file provider:
- Defines `jwt-auth` middleware referencing `plugin.jwt`
- `JwtHeaders: {X-User-ID: user_id}` — maps the auth service's custom `user_id` claim (not standard `sub`) to the `X-User-ID` header forwarded to backend services
- `Required: true` — returns 401 for missing or invalid JWT on protected routes
- Key read from `${JWT_SECRET}` env var

**`.env.example`** — Documents the `JWT_SECRET` environment variable required for the JWT plugin. `.env` is already in `.gitignore`.

### Task 2: Docker Compose Service Label Updates

**Traefik service block** — migrated from 5 CLI `--` flags to single `--configFile` flag:
- Adds volume mounts: `./traefik/traefik.yml:/etc/traefik/traefik.yml:ro` and `./traefik/dynamic.yml:/etc/traefik/dynamic.yml:ro`
- Injects `JWT_SECRET=${JWT_SECRET:-dev-secret-change-in-production}` as environment variable (used by dynamic.yml plugin config)

**Auth service** — dual-router split:
- `auth-public` router: `PathPrefix(/api/auth/login) || PathPrefix(/api/auth/register)` — no middleware
- `auth-protected` router: `PathPrefix(/api/auth)` — `jwt-auth@file` middleware (logout, refresh, etc.)
- Traefik's rule-length priority automatically prefers the more specific public router for login/register

**Posts service** — dual-router split with priority values:
- `users-public` router: `PathPrefix(/api/users)` at priority=20 — no middleware (D-01: public profile reads)
- `posts` protected router: covers `/api/posts`, `/api/communities`, `/api/votes`, `/api/comments`, `/api/moderation`, `/api/images` at priority=10 with `jwt-auth@file` middleware
- Phase 7 routes (`/api/moderation`, `/api/images`) and Phase 4 comments (`/api/comments`) added to protected router (D-03)

**Search service** — unchanged (already public, no middleware needed)

**Messaging service** — added `jwt-auth@file` middleware to existing router

## Verification Results

| Check | Result |
|-------|--------|
| `docker compose config --quiet` | PASS (exit 0) |
| `jwt-auth@file` count in docker-compose.yml | 3 (auth-protected, posts, messaging) |
| auth-public router (no middleware) | PASS |
| auth-protected router (jwt-auth@file) | PASS |
| Traefik uses --configFile | PASS |
| traefik/traefik.yml has experimental plugins block | PASS |
| traefik/dynamic.yml maps user_id to X-User-ID | PASS |

## Deviations from Plan

### Auto-resolved: File Provider vs. Docker Labels for JWT Middleware

**Found during:** Task 1 planning review (RESEARCH.md open question 3)

**Issue:** The plan's CONTEXT.md D-05 initially specified defining JWT middleware via Docker labels on the Traefik container. However, RESEARCH.md open question 3 identified that Docker label format for the `JwtHeaders` map is based on a low-confidence assumption (A1) about Traefik's dotpath label convention for plugin map fields. Incorrect label format would cause the middleware to fail silently.

**Fix:** Used the file provider approach for the JWT middleware definition in `traefik/dynamic.yml`, which the PLAN.md explicitly calls out as the recommended alternative ("per D-05 override, RESEARCH.md open question 3"). The plan's Task 1 action already prescribes this approach — aligned with plan intent.

**Files modified:** traefik/traefik.yml (added `providers.file`), traefik/dynamic.yml (new file), docker-compose.yml (volume mounts for both files)

**Commit:** cb5cf8b

**Middleware reference:** All service label references use `jwt-auth@file` (file provider) instead of `jwt-auth@docker`.

## Threat Model Coverage

| Threat ID | Mitigation | Status |
|-----------|-----------|--------|
| T-8-01: X-User-ID header spoofing | `JwtHeaders` plugin config overwrites any client-supplied X-User-ID | Implemented in traefik/dynamic.yml |
| T-8-02: JWT_SECRET exposure | `${JWT_SECRET}` env var from .env file; .env is gitignored; .env.example has placeholder | Implemented |
| T-8-03: JWT alg:none confusion | Pre-existing auth service mitigation (HMAC type assertion); plugin validates against configured key | Pre-existing |
| T-8-04: Direct port bypass (dev-only) | Documented as dev-only concern; K8s NetworkPolicy in Phase 8 plan 04 | Deferred to plan 04 |

## Known Stubs

None — all configurations are complete and production-ready for the Docker Compose environment.

## Self-Check: PASSED

Files exist:
- traefik/traefik.yml: FOUND
- traefik/dynamic.yml: FOUND
- .env.example: FOUND
- docker-compose.yml: modified (confirmed)

Commits exist:
- cb5cf8b (feat(08-01): add Traefik static config and JWT middleware dynamic config): FOUND
- 96aa6ee (feat(08-01): update docker-compose.yml with Traefik JWT middleware routing): FOUND
