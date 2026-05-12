---
status: resolved
slug: pages-fail-to-load-after-res
trigger: "many pages fail to load after restyle -- need autonomous investigation and fix"
created: "2026-05-12"
updated: "2026-05-12"
---

# Debug Session: pages-fail-to-load-after-res

## Symptoms

- trigger: many pages fail to load after restyle -- need autonomous investigation and fix
- expected: all frontend pages load correctly after the 260511-rre restyle quick task
- actual: many pages are unable to access or don't load
- timeline: started after the 260511-rre restyle commit (feat: restyle all frontend pages)
- reproduction: navigate to affected pages in the running app

## Current Focus

hypothesis: "RESOLVED — root cause identified and fixed"
test: "npx next build passes; all pages return expected HTTP codes in local dev"
expecting: "n/a"
next_action: "n/a"
reasoning_checkpoint: "The restyle itself was clean — no broken imports, no client hooks in Server Components. The failures were caused by (1) missing .env.local so BACKEND_URL defaulted to http://traefik:80 which does not resolve outside Docker, and (2) missing .catch() on fetch() calls so network errors (ENOTFOUND) propagated as unhandled 500 errors."
tdd_checkpoint: ""

## Evidence

- timestamp: 2026-05-12T00:00:00Z
  type: build_output
  summary: "npx next build passes cleanly on all 12 routes before and after fix"

- timestamp: 2026-05-12T00:00:00Z
  type: runtime_error
  summary: "/r/[community] returned 500 with 'getaddrinfo ENOTFOUND traefik' — BACKEND_URL defaults to http://traefik:80, unreachable outside Docker"

- timestamp: 2026-05-12T00:00:00Z
  type: runtime_error
  summary: "/u/[username] returned 500 with 'fetch failed' — same ENOTFOUND traefik root cause, fetch() throws on network error and .catch(() => null) was missing on the first fetch"

- timestamp: 2026-05-12T00:00:00Z
  type: runtime_analysis
  summary: "/r/[community] also vulnerable to 401 throw — Traefik JWT middleware protects /api/communities, so unauthenticated requests get 401 and the page threw an unhandled error. Fixed with redirect to /login on 401."

- timestamp: 2026-05-12T00:00:00Z
  type: env_analysis
  summary: "No .env.local file existed. BACKEND_URL in lib/api.ts defaults to 'http://traefik:80' via process.env.BACKEND_URL ?? 'http://traefik:80'. Added .env.local with BACKEND_URL=http://localhost:80 for local dev."

## Eliminated

- Restyle introduced JSX/TypeScript errors — ELIMINATED: build passes cleanly, no TypeScript errors
- Missing EditorialRule component — ELIMINATED: services/frontend/components/ui/editorial-rule.tsx exists and is correct
- Client hooks (useRouter, useState) used in Server Components — ELIMINATED: inbox.tsx and submit/page.tsx correctly use 'use client', all other pages are proper Server Components
- Wrong imports (Button, Separator, etc.) — ELIMINATED: all imports resolve correctly

## Resolution

root_cause: "Missing .env.local for local development caused BACKEND_URL to default to http://traefik:80 (Docker-only hostname). fetch() calls in Server Components threw ENOTFOUND network errors that were not caught, resulting in 500 responses on /r/[community] and /u/[username]. Additionally, the community page lacked handling for 401 responses from the JWT-protected /api/communities endpoint."

fix: "Three fixes applied: (1) Created services/frontend/.env.local with BACKEND_URL=http://localhost:80 for local dev outside Docker. (2) Added try/catch in /r/[community]/page.tsx to convert network errors to notFound() and added redirect to /login?next=... on 401. (3) Added .catch(() => null) to the first fetch in /u/[username]/page.tsx to convert network errors to notFound() instead of crashing."

verification: "npx next build passes cleanly. Dev server with .env.local: / 200, /r 200, /search 200, /inbox 200, /r/testcommunity 307 (redirect to login — correct for unauthenticated access), /u/testuser 404 (correct for unknown user), /r/testcommunity/submit 200."

files_changed:
  - services/frontend/app/r/[community]/page.tsx
  - services/frontend/app/u/[username]/page.tsx
  - services/frontend/.env.local
