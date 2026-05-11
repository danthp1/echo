# Phase 9: Next.js Frontend + Design System - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-05-11
**Phase:** 09-next-js-frontend-design-system
**Areas discussed:** Design system setup (incl. shadcn + animations), Feed hero treatment, Docker Compose integration

---

## Design System Setup

### shadcn/ui decision

| Option | Description | Selected |
|--------|-------------|----------|
| shadcn/ui as base layer | Radix UI accessibility primitives + Tailwind overrides for editorial skin | ✓ |
| Tailwind-only | Build every interactive element from scratch, full control but no a11y primitives | |

**User's choice:** shadcn/ui as base layer
**Notes:** User added "use of shadcn" as a note in the area selection, confirming intent to use it.

---

### Web font loading

| Option | Description | Selected |
|--------|-------------|----------|
| Self-hosted via next/font | No external CDN, works offline, no GDPR concerns | ✓ |
| Google Fonts CDN | Simpler setup, external dependency | |

**User's choice:** Self-hosted via next/font

---

### Design token location

| Option | Description | Selected |
|--------|-------------|----------|
| CSS-first in globals.css via @theme | Single source of truth, Tailwind v4 native approach | ✓ |
| Separate design-tokens.css + globals.css | Split primitives/semantic tokens | |

**User's choice:** CSS-first in globals.css via @theme

---

### Dark mode

| Option | Description | Selected |
|--------|-------------|----------|
| Light mode only | Midcentury print is naturally light-mode | |
| Dark mode support | CSS custom property swap, both palettes defined | ✓ |

**User's choice:** Dark mode support

---

### Color palette

| Option | Description | Selected |
|--------|-------------|----------|
| Warm newsprint (ink + cream) | #F5F0E8 background, #1A1A1A text, sepia accent | |
| Clean editorial (white + single accent) | White BG, near-black, deep red or forest green | |
| Claude's discretion | Capture TIME/Life magazine aesthetic | ✓ |

**User's choice:** Claude's discretion

---

### Animation library

**Context:** User added note "use of emilkowalskis animation skill" — Emil Kowalski's work on spring animations with Framer Motion.

| Option | Description | Selected |
|--------|-------------|----------|
| Framer Motion (motion) | Spring-based physics, Emil's library | ✓ |
| CSS transitions + View Transitions API | Native, zero JS dependency | |
| Motion One | Lighter Framer Motion alternative | |

**User's choice:** Framer Motion
**Notes:** User specifically referenced Emil Kowalski and smooth transitions. Animations should feel deliberate and editorial — not bouncy.

---

## Feed Hero Treatment

### Hero trigger

| Option | Description | Selected |
|--------|-------------|----------|
| Always the #1 hot-ranked post | Dynamic, automatic, no mod action needed | ✓ |
| Only moderator-pinned posts | Requires explicit mod action | |
| Hot #1, overridden by sticky if present | Hybrid approach | |

**User's choice:** Always the #1 hot-ranked post

---

### Hero card layout

| Option | Description | Selected |
|--------|-------------|----------|
| Full-width hero + 2-column grid below | Display headline + full image + grid for remaining posts | ✓ |
| 2/3 hero + sidebar stacked | Classic magazine front page | |
| Full viewport masthead + single-column | Banner/masthead above single-column feed | |

**User's choice:** Full-width hero + 2-column grid below

---

### Hero scope

| Option | Description | Selected |
|--------|-------------|----------|
| Community feed only | Hero only on /r/[community] pages | ✓ |
| All post feeds | Home feed also gets hero treatment | |

**User's choice:** Community feed only

---

## Docker Compose Integration

### Frontend in docker-compose.yml

| Option | Description | Selected |
|--------|-------------|----------|
| Add frontend to docker-compose.yml | Full stack via `docker compose up` | ✓ |
| Run Next.js separately with npm run dev | Backend-only compose, frontend standalone | |

**User's choice:** Add frontend to docker-compose.yml

---

### Dockerfile type

| Option | Description | Selected |
|--------|-------------|----------|
| Multi-stage Dockerfile with standalone output | Production-ready, matches K8s manifest | ✓ |
| Dev server Dockerfile | Simpler, runs `npm run dev` | |

**User's choice:** Multi-stage Dockerfile with standalone output

---

## Claude's Discretion

- Color palette (both light and dark variants) — capture TIME/Life magazine aesthetic
- Body/UI sans-serif font (must pair with Playfair Display)
- Spring animation configs (stiffness, damping — should feel editorial, not bouncy)
- Exact shadcn component list to initialize
- Responsive grid breakpoints
- BFF proxy routing structure (wildcard vs per-route handlers)

## Deferred Ideas

- Global "Popular" feed — v2 SOCL-01
- Email notifications — v2, needs SMTP
- User mentions (`u/username`) — v2 SOCL-04
- TLS/HTTPS for frontend — future hardening
- PWA manifest — out of Phase 9 scope
