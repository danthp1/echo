---
phase: 09-next-js-frontend-design-system
plan: "02"
subsystem: frontend
tags: [nextjs, bff-proxy, auth, httponly-cookie, middleware, docker, kubernetes, framer-motion, react-hook-form, zod]
dependency_graph:
  requires:
    - services/frontend Next.js 16 project (from Plan 01)
    - services/frontend/lib/springs.ts (spring configs)
    - services/frontend/components/ui/* (shadcn primitives)
  provides:
    - BFF wildcard proxy (app/api/[...proxy]/route.ts) — reads HttpOnly cookie, forwards Bearer
    - Auth Route Handlers (login/register/logout) — set/clear HttpOnly session cookie
    - Middleware auth guard — redirects unauthenticated users to /login
    - Login and Register pages with Framer Motion + react-hook-form + zod
    - useLoginWall() hook — Dialog-based inline login form for protected actions
    - lib/api.ts fetch helpers — apiGet/apiPost/apiPut/apiDelete/apiPatch + ApiError
    - lib/auth.ts server-only session utilities — getSession/isAuthenticated
    - services/frontend/Dockerfile — multi-stage node:22-alpine standalone build
    - docker-compose.yml frontend service entry — BACKEND_URL, Traefik priority=1
    - k8s/ingress/ingressroute-frontend.yaml — PathPrefix('/') priority=1 catch-all
    - k8s/services/frontend-deployment.yaml — BACKEND_URL + NODE_ENV env vars added
  affects:
    - docker-compose.yml (frontend service appended before volumes)
    - k8s/services/frontend-deployment.yaml (env vars updated)
    - services/frontend/app/globals.css (typography plugin syntax fix)
    - services/frontend/tsconfig.json (Next.js auto-update during build)
tech_stack:
  added: []
  patterns:
    - BFF proxy pattern: catch-all Route Handler reads HttpOnly cookie → attaches Bearer header → forwards to Traefik
    - Dedicated auth Route Handlers: login/register/logout intercept backend responses to set/clear HttpOnly cookies
    - Suspense boundary around useSearchParams() — required for Next.js static prerendering
    - useLoginWall() hook pattern — encapsulates Dialog + form + callback state
    - Tailwind v4 @plugin directive for v3-style plugin packages (@tailwindcss/typography)
key_files:
  created:
    - services/frontend/app/api/[...proxy]/route.ts
    - services/frontend/app/api/auth/login/route.ts
    - services/frontend/app/api/auth/register/route.ts
    - services/frontend/app/api/auth/logout/route.ts
    - services/frontend/app/middleware.ts
    - services/frontend/app/(auth)/login/page.tsx
    - services/frontend/app/(auth)/register/page.tsx
    - services/frontend/components/auth/login-wall.tsx
    - services/frontend/lib/api.ts
    - services/frontend/lib/auth.ts
    - services/frontend/Dockerfile
    - k8s/ingress/ingressroute-frontend.yaml
  modified:
    - docker-compose.yml (frontend service + Traefik labels added)
    - k8s/services/frontend-deployment.yaml (BACKEND_URL + NODE_ENV added)
    - services/frontend/app/globals.css (@import -> @plugin fix)
    - services/frontend/tsconfig.json (Next.js auto-update: jsx, types include)
    - services/frontend/app/(auth)/login/page.tsx (Suspense boundary added)
decisions:
  - BFF wildcard proxy uses path traversal guard (segments[0]==='api') per T-09-03; returns 400 for non-/api/ paths
  - Login/register/logout are separate Route Handlers (not caught by proxy) so they can set/clear HttpOnly cookies
  - Middleware stores only relative paths as 'from' redirect param (T-09-05 open redirect mitigation)
  - useLoginWall() hook returns LoginWallDialog component as value (not JSX) — avoids hooks-in-conditional issues
  - Docker healthcheck uses wget (not curl) — node:22-alpine ships wget but not curl
  - @tailwindcss/typography must use @plugin directive in Tailwind v4 CSS-first mode (not @import)
metrics:
  duration: "7m 40s"
  completed: "2026-05-11"
  tasks: 2
  files: 14
---

# Phase 9 Plan 02: Auth BFF Proxy + Docker/K8s Integration Summary

HttpOnly cookie session management via Next.js BFF proxy layer: wildcard catch-all proxy forwards requests with Bearer token from server-side cookie, dedicated auth Route Handlers set/clear the cookie, middleware guards protected routes, login/register pages with Framer Motion + zod validation, and Docker/K8s deployment config with Traefik priority=1 catch-all routing.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | BFF proxy + auth Route Handlers + middleware + login/register pages | 5d26a37 | 10 files (proxy, auth handlers, middleware, login/register pages, login-wall, lib/api, lib/auth) |
| 2 | Docker Compose + Kubernetes integration for frontend service | 85dcb2e | 7 files (Dockerfile, docker-compose.yml, ingressroute-frontend.yaml, frontend-deployment.yaml, globals.css fix, tsconfig.json, login page Suspense fix) |

## What Was Built

### BFF Wildcard Proxy (`app/api/[...proxy]/route.ts`)
Single catch-all Route Handler that:
- Reads `session` HttpOnly cookie via `cookies()` from `next/headers` (server-only)
- Validates `segments[0] === 'api'` before forwarding — rejects path traversal to non-/api/ paths with 400 (T-09-03)
- Attaches `Authorization: Bearer ${token}` header if session cookie present (T-09-02)
- Target is `BACKEND_URL` env var (server-side only — not user-supplied, prevents SSRF T-09-04)
- Exports GET, POST, PUT, DELETE, PATCH handlers

### Auth Route Handlers
- **`app/api/auth/login/route.ts`**: Calls backend, sets `session` cookie (`httpOnly: true`, `secure: production`, `sameSite: 'lax'`, `maxAge: 7 days`), returns `{ user }` only — never returns `access_token` (T-09-02)
- **`app/api/auth/register/route.ts`**: Same pattern; 409 conflict returns specific "email already exists" message
- **`app/api/auth/logout/route.ts`**: Calls backend to invalidate token (best-effort), always clears `session` cookie

### Middleware (`app/middleware.ts`)
- PUBLIC_PATHS: `'/'`, `/login`, `/register`, `/r/`, `/u/`, `/search`, auth API routes, public API routes
- Unauthenticated users redirected to `/login?from=<relative-path>` on protected routes
- `from` param validated: must start with `/`, must not contain `://` (T-09-05 open redirect mitigation)
- Matcher excludes `_next/static`, `_next/image`, `favicon.ico`

### Login/Register Pages
- **Login** (`app/(auth)/login/page.tsx`): Framer Motion `motion.div` entrance (springs.modal), react-hook-form + zod validation, editorial masthead, `<Suspense>` boundary around `useSearchParams` (required for Next.js static prerendering)
- **Register** (`app/(auth)/register/page.tsx`): Same pattern + `username` field (3-20 chars, alphanumeric + underscores)

### Login Wall (`components/auth/login-wall.tsx`)
`useLoginWall()` hook returns `{ requireAuth, LoginWallDialog }`:
- `requireAuth(callback)` checks auth state, calls callback or opens Dialog
- `LoginWallDialog` component renders shadcn Dialog with inline login form + Framer Motion AnimatePresence
- On successful login: dialog closes, original callback fires

### API Helpers (`lib/api.ts`)
`apiGet<T>`, `apiPost<T>`, `apiPut<T>`, `apiDelete<T>`, `apiPatch<T>` — all relative, route through BFF proxy. `ApiError` class with `status` and `body` properties.

### Session Utilities (`lib/auth.ts`)
`getSession()` and `isAuthenticated()` — server-only (uses `cookies()` from `next/headers`).

### Dockerfile
Multi-stage `node:22-alpine`:
1. Builder: `npm ci` → `npm run build` (produces `.next/standalone`)
2. Runner: copies standalone bundle + `.next/static` + `public/` (critical — standalone does NOT bundle static assets automatically)
3. `CMD ["node", "server.js"]` — not `next start` (standalone incompatible)

### Docker Compose Integration
Frontend service with `BACKEND_URL: http://traefik`, `wget` healthcheck (alpine has wget not curl), Traefik `PathPrefix('/')` at `priority=1` (lowest — all `/api/*` routers win).

### Kubernetes Integration
- `k8s/ingress/ingressroute-frontend.yaml`: `PathPrefix('/')` at `priority: 1`, port 3000, no JWT middleware (frontend is public catch-all)
- `k8s/services/frontend-deployment.yaml`: Added `BACKEND_URL`, `NODE_ENV=production` alongside existing `NEXT_PUBLIC_API_URL`

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed @tailwindcss/typography import syntax for Tailwind v4**
- **Found during:** Task 2 — `npm run build` failed with `Can't resolve '@tailwindcss/typography'`
- **Issue:** `globals.css` used `@import "@tailwindcss/typography"` which is not valid in Tailwind v4 for plugin packages. The `@tailwindcss/typography` v0.5.x package exports a JavaScript plugin (not a CSS file), so `@import` fails. Tailwind v4 uses `@plugin` directive for plugin packages.
- **Fix:** Changed `@import "@tailwindcss/typography"` to `@plugin "@tailwindcss/typography"` in `globals.css`
- **Files modified:** `services/frontend/app/globals.css`
- **Commit:** 85dcb2e

**2. [Rule 1 - Bug] Fixed useSearchParams() Suspense boundary on login page**
- **Found during:** Task 2 — `npm run build` failed with `Error occurred prerendering page "/login"`
- **Issue:** Next.js App Router requires that any component using `useSearchParams()` be wrapped in a `<Suspense>` boundary for static prerendering. The login page used `useSearchParams()` at the page level.
- **Fix:** Extracted the form-and-routing logic into a `LoginForm` inner component and wrapped it with `<Suspense fallback={<div className="h-48" />}>`
- **Files modified:** `services/frontend/app/(auth)/login/page.tsx`
- **Commit:** 85dcb2e

**3. [Rule 1 - Auto] Next.js tsconfig.json auto-update during build**
- **Found during:** Task 2 — Next.js modified `tsconfig.json` automatically during `npm run build`
- **Issue:** Next.js auto-adjusts `tsconfig.json` to ensure build compatibility (changed `jsx` from `preserve` to `react-jsx`, added `.next/dev/types/**/*.ts` to includes, reformatted arrays)
- **Fix:** Accepted and committed Next.js's auto-changes
- **Files modified:** `services/frontend/tsconfig.json`
- **Commit:** 85dcb2e

## Known Stubs

The `app/api/__tests__/proxy.test.ts` stub from Plan 01 still contains Wave 0 stub tests (`expect(true).toBe(true)`). These are intentional Wave 0 stubs per the test infrastructure spec. The real tests will be added in a subsequent plan.

## Threat Flags

No new security surface beyond what is documented in the plan's threat model. All T-09-01 through T-09-05 mitigations are implemented:
- T-09-01 (CSRF): `sameSite: 'lax'` on HttpOnly cookie
- T-09-02 (JWT leak): login/register handlers return `{ user }` only, never `access_token`
- T-09-03 (path traversal): proxy validates `segments[0] === 'api'`
- T-09-04 (SSRF): `BACKEND_URL` is server-side env var, not user-supplied
- T-09-05 (open redirect): middleware only stores relative paths as `from` param

## Self-Check: PASSED

**Files verified:**
- services/frontend/app/api/[...proxy]/route.ts: EXISTS
- services/frontend/app/api/auth/login/route.ts: EXISTS
- services/frontend/app/api/auth/register/route.ts: EXISTS
- services/frontend/app/api/auth/logout/route.ts: EXISTS
- services/frontend/app/middleware.ts: EXISTS
- services/frontend/app/(auth)/login/page.tsx: EXISTS
- services/frontend/app/(auth)/register/page.tsx: EXISTS
- services/frontend/components/auth/login-wall.tsx: EXISTS
- services/frontend/lib/api.ts: EXISTS
- services/frontend/lib/auth.ts: EXISTS
- services/frontend/Dockerfile: EXISTS
- k8s/ingress/ingressroute-frontend.yaml: EXISTS

**Commits verified:**
- 5d26a37: feat(09-02): auth BFF proxy layer + login/register pages — CONFIRMED
- 85dcb2e: feat(09-02): Docker Compose + K8s frontend integration — CONFIRMED

**Verifications passed:**
- `npx tsc --noEmit`: exit 0 (TYPES OK)
- `npm run build`: exit 0 (BUILD OK — all routes compiled)
- Acceptance criteria: all PASS (grep checks)
- Security threat mitigations T-09-01 through T-09-05: all implemented
