# Phase 9: Next.js Frontend + Design System - Context

**Gathered:** 2026-05-11
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 9 builds the complete browser-facing application from scratch — every page, the Midcentury Editorial design system, auth session management via HttpOnly cookie BFF proxy, and optimistic voting UI. The frontend lives at `services/frontend/` and is a Next.js 16 App Router application.

Specifically:
- Next.js App Router with TypeScript 6, Tailwind CSS v4, shadcn/ui component base
- Midcentury Editorial design system: Playfair Display serif + body sans via `next/font`, all design tokens in `globals.css` via `@theme`, dark mode support via CSS custom property swap
- Framer Motion for all animated transitions (spring-based, Emil Kowalski aesthetic)
- Pages: home/landing, community feed (with hero layout), post detail + comments, user profile, search results, inbox, login/register
- Auth session: HttpOnly cookie, Next.js Route Handler as BFF proxy
- Optimistic voting: immediate UI update, reverts on error
- Docker: multi-stage Dockerfile (standalone output), added to docker-compose.yml as `frontend` service

**Not in this phase:** new backend features, service-level code changes, analytics/observability, email notifications, global "Popular" feed, social features.

</domain>

<decisions>
## Implementation Decisions

### Design System Foundation
- **D-01:** Use **shadcn/ui** as the structural component base (Radix UI primitives + Tailwind). Accessible focus management, dialogs, dropdowns come from shadcn. The Midcentury Editorial skin is applied on top via typography overrides and design tokens.
- **D-02:** Web fonts loaded via **`next/font`** (self-hosted, no external CDN requests). Primary display/heading font: **Playfair Display** (serif, per CLAUDE.md recommendation). Body/UI sans: Claude's discretion (e.g., Inter or similar neutral sans).
- **D-03:** All Tailwind v4 design tokens (color palette, type scale, editorial spacing, grid) defined in **`app/globals.css`** via `@theme` directive. Single source of truth for the design system. shadcn component overrides live here too.
- **D-04:** **Dark mode** is supported via CSS custom property swap. Tailwind v4 supports `@media (prefers-color-scheme: dark)` or class-based toggle — Claude decides the mechanism. Both light and dark variants of the Midcentury Editorial palette must be defined.

### Animation System
- **D-05:** Use **Framer Motion** (`motion` package) for all animated transitions. Spring-based, physics-driven animations following Emil Kowalski's patterns:
  - Page transitions (layout animations)
  - Feed card enter/exit (staggered list animations)
  - Vote button interactions (spring scale + color)
  - Modal/drawer open and close
  - Hover states on cards and interactive elements
- **D-06 (Claude's discretion):** Specific spring configs (stiffness, damping, mass), animation durations, and easing curves. Should feel editorial and deliberate — not bouncy or playful.

### Feed Hero Treatment
- **D-07:** The **#1 hot-ranked post** in a community feed always receives the "cover story" hero treatment. No moderator action needed — it's automatic and dynamic.
- **D-08:** Hero card layout: **full-width card** spanning all columns with a large display-size serif headline, deck/subheadline, author byline, and full-width image (if image post). Below the hero, remaining posts render in a **2-column editorial grid**.
- **D-09:** Hero layout applies to **community feed pages only** (`/r/[community]`). Home/landing page uses a different layout.

### Auth & BFF Proxy
- **D-10:** HttpOnly cookie session per REQUIREMENTS.md AUTH-04. Next.js Route Handlers act as BFF proxy: all API calls from the browser go through `app/api/[...proxy]/route.ts` (or equivalent), which reads the HttpOnly cookie and forwards the `Authorization: Bearer <token>` header to Traefik. The browser never directly calls backend services.
- **D-11:** Login wall behavior: unauthenticated users who click "Vote", "Comment", or "Post" are redirected to `/login` (or shown a modal prompt). Voting and commenting require auth.

### Docker Compose Integration
- **D-12:** Frontend is added to `docker-compose.yml` as a `frontend` service. `docker compose up` runs the full stack including the UI. The service uses `build: context: .` with a `services/frontend/Dockerfile`.
- **D-13:** Dockerfile uses **multi-stage build**: `node:22-alpine` builder stage runs `npm run build` and produces a `.next/standalone` output. Final stage copies the standalone bundle. This matches the K8s manifest which uses `reddit-clone/frontend:latest`.

### Claude's Discretion
- Specific color palette for light and dark modes (TIME/Life magazine aesthetic — likely warm ivory/cream + ink + one editorial accent color)
- Body/UI sans-serif font choice (must pair well with Playfair Display)
- Spring animation configs (stiffness, damping, feel)
- Exact shadcn component list to initialize (install only what's needed per page)
- Responsive breakpoints for the 2-column grid vs single-column on mobile
- Exact BFF proxy routing structure (wildcard catch-all vs per-route handlers)

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Stack & Version Constraints
- `CLAUDE.md` §Technology Stack — Pinned versions: Next.js 16.2.6, React 19.2.6, TypeScript 6.0.3, Tailwind CSS 4.3.0, `@tailwindcss/typography` 0.5.x
- `CLAUDE.md` §Frontend Libraries — TanStack Query v5, react-hook-form v7, zod v3 for forms and cache
- `CLAUDE.md` §What NOT to Use — Next.js Pages Router is banned; App Router only
- `CLAUDE.md` §Stack Patterns by Context — Tailwind v4 uses CSS `@import "tailwindcss"` entry point, not `@tailwind base/components/utilities` directives

### Phase Requirements (Design System)
- `.planning/REQUIREMENTS.md` §Design System — DESIGN-01 through DESIGN-05 (all 5 design requirements)
- `.planning/REQUIREMENTS.md` §Authentication — AUTH-04 (HttpOnly cookie BFF session)
- `.planning/ROADMAP.md` §Phase 9 — 5 success criteria that define done

### Existing Infrastructure to Connect
- `docker-compose.yml` — Traefik config with JWT middleware already set up; frontend service must be added here; public routes (login, register, search, /api/users) already exempted from JWT
- `k8s/services/frontend-deployment.yaml` — K8s placeholder: port 3000, image `reddit-clone/frontend:latest`, env `NEXT_PUBLIC_API_URL` pointing to Traefik cluster service
- `traefik/dynamic.yml` — JWT middleware definition; frontend Route Handler must forward the cookie as Bearer token to satisfy this middleware for protected routes

### Backend API Surface (BFF proxy must cover these)
- `proto/` — All proto definitions; the gRPC-gateway HTTP endpoints the BFF proxy calls
- Backend services expose HTTP/JSON on port 8080 via grpc-gateway; all traffic goes through Traefik at port 80
- Auth service: `/api/auth/login`, `/api/auth/register`, `/api/auth/logout`, `/api/auth/refresh`
- Posts service: `/api/posts/*`, `/api/communities/*`, `/api/votes/*`, `/api/users/*`, `/api/comments/*`, `/api/moderation/*`, `/api/images/*`
- Search service: `/api/search/*`
- Messaging service: `/api/messages/*`, `/api/notifications/*`

### Prior Phase Context
- `.planning/phases/08-api-gateway-kubernetes/08-CONTEXT.md` — D-01 public route list, D-02 JWT middleware behavior, D-10 namespace structure

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- No existing frontend code — `services/frontend/` does not exist yet. This phase creates it from scratch.
- `k8s/services/frontend-deployment.yaml` — K8s Deployment manifest already created in Phase 8 as a placeholder. Phase 9 must produce the Docker image it references (`reddit-clone/frontend:latest`).
- `k8s/services/frontend-service.yaml` — K8s Service manifest (port 3000) already exists.

### Established Patterns (from backend phases)
- All backend services expose gRPC + grpc-gateway HTTP on port 8080. The frontend never calls gRPC directly — it uses the REST/JSON HTTP surface via Traefik.
- Service URL structure follows `/api/{service}/{resource}` — consistent across all backend services.
- Traefik handles auth: the frontend only needs to pass the HttpOnly cookie as `Authorization: Bearer` — no token validation logic in the frontend.

### Integration Points
- `docker-compose.yml` — Add `frontend` service with Traefik labels routing `/*` (low priority) to port 3000. Must depend on `traefik`.
- `traefik/dynamic.yml` — No changes needed; JWT middleware is already configured. Frontend Route Handler attaches the token as Bearer header when proxying.
- `k8s/ingress/` — No frontend IngressRoute exists yet; Phase 9 must add `ingressroute-frontend.yaml` to route `/*` to the frontend service (lowest priority, fallback route).

</code_context>

<specifics>
## Specific Ideas

- **Emil Kowalski animation aesthetic** — User explicitly called this out. Animations should feel elegant, spring-based, and deliberate. Reference: Emil Kowalski's work on spring animations with Framer Motion. Not bouncy. Not instantaneous. Magazine-paced motion.
- **Playfair Display** is the named display serif (from CLAUDE.md). This is locked — not up for Claude's interpretation.
- The editorial feel should evoke TIME/Life magazine from the 1950s–60s: whitespace, column grids, typographic hierarchy, restrained color.
- shadcn/ui components should be installed sparingly — only the components actually used. Run `npx shadcn@latest add button card dialog` etc. per page, not the full library.

</specifics>

<deferred>
## Deferred Ideas

- Global "Popular" feed (hot posts across all communities) — v2 requirement SOCL-01, not in Phase 9 scope
- Email notifications — v2, requires SMTP infrastructure
- User mentions (`u/username`) in markdown — v2 feature SOCL-04
- TLS/HTTPS for the frontend — future hardening phase; Traefik runs HTTP for demo
- Progressive Web App (PWA) manifest — not in Phase 9 success criteria
- Frontend IngressRoute for K8s — noted as integration point; may be needed to complete K8s routing. Claude should add `k8s/ingress/ingressroute-frontend.yaml` as part of this phase to complete the full K8s routing setup.

</deferred>

---

*Phase: 9-Next-Js-Frontend-Design-System*
*Context gathered: 2026-05-11*
