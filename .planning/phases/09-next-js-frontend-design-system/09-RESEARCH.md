# Phase 9: Next.js Frontend + Design System - Research

**Researched:** 2026-05-11
**Domain:** Next.js 16 App Router, Tailwind CSS v4, shadcn/ui, Framer Motion, Midcentury Editorial design system
**Confidence:** HIGH

---

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions
- **D-01:** Use **shadcn/ui** as the structural component base (Radix UI primitives + Tailwind). Accessible focus management, dialogs, dropdowns come from shadcn. The Midcentury Editorial skin is applied on top via typography overrides and design tokens.
- **D-02:** Web fonts loaded via **`next/font`** (self-hosted, no external CDN requests). Primary display/heading font: **Playfair Display** (serif, per CLAUDE.md recommendation). Body/UI sans: Claude's discretion (e.g., Inter or similar neutral sans).
- **D-03:** All Tailwind v4 design tokens (color palette, type scale, editorial spacing, grid) defined in **`app/globals.css`** via `@theme` directive. Single source of truth for the design system. shadcn component overrides live here too.
- **D-04:** **Dark mode** is supported via CSS custom property swap. Tailwind v4 supports `@media (prefers-color-scheme: dark)` or class-based toggle — Claude decides the mechanism. Both light and dark variants of the Midcentury Editorial palette must be defined.
- **D-05:** Use **Framer Motion** (`motion` package) for all animated transitions. Spring-based, physics-driven animations following Emil Kowalski's patterns.
- **D-06 (Claude's discretion):** Specific spring configs (stiffness, damping, mass), animation durations, and easing curves. Should feel editorial and deliberate — not bouncy or playful.
- **D-07:** The **#1 hot-ranked post** in a community feed always receives the "cover story" hero treatment. Automatic and dynamic — no moderator action needed.
- **D-08:** Hero card layout: **full-width card** spanning all columns with large display-size serif headline, deck/subheadline, author byline, and full-width image (if image post). Below the hero, remaining posts render in a **2-column editorial grid**.
- **D-09:** Hero layout applies to **community feed pages only** (`/r/[community]`). Home/landing page uses a different layout.
- **D-10:** HttpOnly cookie session per AUTH-04. Next.js Route Handlers act as BFF proxy — all API calls from browser go through `app/api/[...proxy]/route.ts`, which reads the HttpOnly cookie and forwards `Authorization: Bearer <token>` to Traefik. The browser never directly calls backend services.
- **D-11:** Login wall behavior: unauthenticated users who click "Vote", "Comment", or "Post" are redirected to `/login` (or shown a modal prompt).
- **D-12:** Frontend added to `docker-compose.yml` as a `frontend` service. Uses `build: context: .` with `services/frontend/Dockerfile`.
- **D-13:** Dockerfile uses **multi-stage build**: `node:22-alpine` builder stage runs `npm run build`, produces `.next/standalone` output. Final stage copies the standalone bundle.

### Claude's Discretion
- Specific color palette for light and dark modes (TIME/Life magazine aesthetic — likely warm ivory/cream + ink + one editorial accent color)
- Body/UI sans-serif font choice (must pair well with Playfair Display)
- Spring animation configs (stiffness, damping, feel)
- Exact shadcn component list to initialize (install only what's needed per page)
- Responsive breakpoints for the 2-column grid vs single-column on mobile
- Exact BFF proxy routing structure (wildcard catch-all vs per-route handlers)

### Deferred Ideas (OUT OF SCOPE)
- Global "Popular" feed (hot posts across all communities) — v2 requirement SOCL-01
- Email notifications — v2, requires SMTP infrastructure
- User mentions (`u/username`) in markdown — v2 feature SOCL-04
- TLS/HTTPS for the frontend — future hardening phase
- Progressive Web App (PWA) manifest — not in Phase 9 success criteria
- Frontend IngressRoute for K8s — noted as integration point; may be needed (Claude should add `k8s/ingress/ingressroute-frontend.yaml`)
</user_constraints>

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| DESIGN-01 | All pages use the Midcentury Editorial design system: serif fonts (Playfair Display), column grid, magazine whitespace | Tailwind v4 `@theme` tokens in `globals.css` + next/font; editorial grid via CSS Grid classes |
| DESIGN-02 | Post feed renders cards in an editorial magazine layout (headline + deck + byline) | Server Components fetch feed; Client Components for voting; hero vs grid card variants |
| DESIGN-03 | Comment threading uses typographic hierarchy (indentation, rule lines, type scale) — not colored borders | Recursive comment tree rendered with indentation multiplier + `border-l` rule lines; no color per design |
| DESIGN-04 | Top-ranked post on a community feed gets "cover story" hero treatment (larger card, prominent display) | First item in sorted feed gets `<HeroCard>` component; remaining items get `<FeedCard>` in 2-col grid |
| DESIGN-05 | Markdown in post bodies rendered with editorial paragraph spacing; pull quote and drop cap support | `react-markdown` + `remark-gfm` + `@tailwindcss/typography` + custom CSS for pull quote / drop cap |
</phase_requirements>

---

## Summary

Phase 9 builds the complete Next.js 16 App Router frontend from scratch in `services/frontend/`. All eight backend services are already built and accessible via Traefik at port 80 — the frontend simply consumes their REST/JSON HTTP surface through a BFF proxy layer in Next.js Route Handlers.

The design challenge is the dominant concern: applying a consistent Midcentury Editorial aesthetic (Playfair Display headings, editorial column grid, warm ivory/cream palette, deliberate whitespace) across every page using Tailwind CSS v4's CSS-first `@theme` system and shadcn/ui component primitives. The "cover story" hero treatment for the top-ranked community post is the most visually distinctive feature — a full-width serif headline card that mirrors how TIME or Life magazine elevated their lead story.

Auth session management is handled entirely by the Next.js BFF: a wildcard Route Handler reads the HttpOnly cookie set at login, forwards it as `Authorization: Bearer` to Traefik, and returns the response to the browser — the browser never touches the backend directly. Optimistic voting uses TanStack Query's `useMutation` with `onMutate`/`onError` rollback.

**Primary recommendation:** Scaffold the Next.js app with `create-next-app`, immediately run `npx shadcn@latest init -t next`, define the Midcentury Editorial design tokens in `globals.css` before writing a single component, then build pages in dependency order: layout shell → auth pages → community feed → post detail → comments → inbox → profile → search.

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Page rendering (SSR) | Frontend Server (Next.js) | — | Server Components fetch backend data on each request; SSR gives correct initial HTML for SEO |
| Auth session management | Frontend Server (Route Handler) | Browser (cookie read) | HttpOnly cookie can only be read server-side; Route Handler is the correct BFF tier |
| API proxying | Frontend Server (Route Handler) | — | Bearer token must be attached server-side; browser must never see the raw JWT |
| Optimistic voting UI | Browser / Client | Frontend Server (invalidation) | Vote interactions are client-initiated; cache invalidation via TanStack Query |
| Editorial design tokens | Frontend Server (CSS) | Browser (CSS custom props) | Tailwind v4 `@theme` compiles to CSS at build time; dark mode swaps via CSS custom properties at runtime |
| Markdown rendering | Frontend Server (SSR) | Browser (Client Component if lazy) | Post bodies are best rendered server-side for SEO; interactive elements (copy, expand) can hydrate client-side |
| Animated transitions | Browser / Client | — | Framer Motion requires `'use client'` — all motion components are Client Components |
| Image display | CDN / Static → Browser | Frontend Server (remotePatterns) | MinIO images served via `next/image` with `remotePatterns` config; optimization happens at image request time |
| Navigation + menus | Browser / Client | — | shadcn DropdownMenu, Dialog are Radix primitives requiring browser interaction |

---

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Next.js | 16.2.6 | App Router framework | Locked in CLAUDE.md; latest stable [VERIFIED: npm registry] |
| React | 19.2.6 | UI runtime | Required by Next.js 16 [VERIFIED: npm registry] |
| TypeScript | 6.0.3 | Type safety | Default for new Next.js projects [VERIFIED: npm registry] |
| Tailwind CSS | 4.3.0 | Utility styling + design tokens | Locked in CLAUDE.md; CSS-first `@theme` system [VERIFIED: npm registry] |
| shadcn/ui (CLI) | 4.7.0 | Component primitives (Radix + Tailwind) | Locked (D-01); CLI installs component source into `components/ui/` [VERIFIED: npm registry] |
| framer-motion | 12.38.0 | Spring-based animations | Locked (D-05); `motion` is the current package name, aliased from `framer-motion` [VERIFIED: npm registry] |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `@tanstack/react-query` | 5.100.9 | Client-side data fetching + optimistic updates | All Client Components that need reactive data (voting, unread counts) [VERIFIED: npm registry] |
| `react-hook-form` | 7.75.0 | Form state management | Login, register, post creation, message forms [VERIFIED: npm registry] |
| `zod` | 3.25.3 | Schema validation | Form validation + API response shape verification in Route Handlers [VERIFIED: npm registry] |
| `@tailwindcss/typography` | 0.5.19 | Prose styling for markdown bodies | Required for DESIGN-05; editorial paragraph spacing [VERIFIED: npm registry] |
| `@tailwindcss/postcss` | 4.3.0 | Tailwind v4 PostCSS plugin | Replaces legacy `tailwindcss` PostCSS plugin from v3 [VERIFIED: npm registry] |
| `react-markdown` | 10.1.0 | Render markdown in post bodies | Most-maintained React markdown renderer; compatible with remark/rehype plugins [VERIFIED: npm registry] |
| `remark-gfm` | 4.0.1 | GitHub Flavored Markdown (tables, strikethrough) | Post body markdown may include tables and GFM features [VERIFIED: npm registry] |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| framer-motion | CSS transitions + Tailwind | CSS transitions are simpler but cannot do spring physics or staggered list animations — Emil Kowalski patterns require spring config |
| react-markdown | `@next/mdx`, `marked` | mdx requires compile step (not suitable for user-generated content); `marked` lacks plugin ecosystem for GFM + rehype |
| TanStack Query | SWR | TanStack Query has better optimistic update API (`onMutate`/rollback); CLAUDE.md mandates TanStack Query |
| CSS class-based dark mode | `prefers-color-scheme` media query | Class-based (`className="dark"`) allows user toggle in addition to OS preference; both must be defined (D-04) |

**Installation:**
```bash
# From services/frontend/
npm install next@16.2.6 react@19.2.6 react-dom@19.2.6 typescript@6.0.3
npm install tailwindcss@4.3.0 @tailwindcss/postcss@4.3.0 @tailwindcss/typography@0.5.19
npm install framer-motion@12.38.0
npm install @tanstack/react-query@5.100.9 react-hook-form@7.75.0 zod@3.25.3
npm install react-markdown@10.1.0 remark-gfm@4.0.1
# shadcn/ui initialized via CLI (not npm install):
npx shadcn@latest init -t next
# Per-component installation (example):
npx shadcn@latest add button card dialog dropdown-menu input label avatar badge separator
```

**Version verification:** All versions above confirmed against npm registry on 2026-05-11.

---

## Architecture Patterns

### System Architecture Diagram

```
Browser
  │
  │  HTTP requests (no direct backend calls)
  ▼
Next.js App Router (services/frontend/ : port 3000)
  │
  ├── Server Components (SSR)
  │     └── fetch() → /api/* → Traefik :80
  │
  ├── Route Handlers (BFF proxy layer)
  │     app/api/[...proxy]/route.ts
  │     reads HttpOnly cookie → adds Authorization: Bearer → forwards to Traefik
  │
  ├── Client Components ('use client')
  │     TanStack Query for reactive state
  │     Framer Motion for animations
  │     shadcn/ui for interactive primitives
  │
  └── Middleware (middleware.ts)
        checks HttpOnly cookie existence
        redirects unauthenticated users on protected routes
  │
  ▼
Traefik :80 (JWT validation + routing)
  │
  ├── /api/auth/*         → auth-service:8080
  ├── /api/posts/*        → posts-service:8080
  ├── /api/communities/*  → posts-service:8080
  ├── /api/votes/*        → posts-service:8080
  ├── /api/comments/*     → posts-service:8080
  ├── /api/moderation/*   → posts-service:8080
  ├── /api/images/*       → posts-service:8080
  ├── /api/search/*       → search-service:8080
  ├── /api/messages/*     → messaging-service:8080
  └── /api/notifications/* → messaging-service:8080
```

### Recommended Project Structure
```
services/frontend/
├── app/
│   ├── globals.css              # @theme tokens — single source of truth for design system
│   ├── layout.tsx               # Root layout: fonts, Providers (QueryClient, ThemeProvider)
│   ├── page.tsx                 # Home / landing page
│   ├── middleware.ts             # Auth guard — redirects unauthenticated users
│   ├── api/
│   │   └── [...proxy]/
│   │       └── route.ts          # Wildcard BFF proxy — reads cookie, forwards to Traefik
│   ├── (auth)/
│   │   ├── login/page.tsx
│   │   └── register/page.tsx
│   ├── r/
│   │   └── [community]/
│   │       ├── page.tsx          # Community feed — hero + 2-col grid
│   │       ├── submit/page.tsx   # Post creation form
│   │       └── [postId]/
│   │           └── page.tsx      # Post detail + comments
│   ├── u/
│   │   └── [username]/page.tsx   # User profile (posts/comments tabs)
│   ├── search/page.tsx
│   └── inbox/page.tsx
├── components/
│   ├── ui/                       # shadcn/ui generated components (never hand-edit)
│   ├── editorial/                # Phase 9 custom components
│   │   ├── HeroCard.tsx          # Cover story hero treatment
│   │   ├── FeedCard.tsx          # Standard editorial post card
│   │   ├── CommentThread.tsx     # Recursive comment rendering
│   │   ├── MarkdownBody.tsx      # react-markdown + drop cap + pull quote
│   │   ├── VoteButton.tsx        # Optimistic vote button (Client Component)
│   │   └── NavBar.tsx            # Top navigation with unread badges
│   └── providers.tsx             # QueryClientProvider wrapper ('use client')
├── lib/
│   ├── api.ts                    # fetch helpers calling /api/[...proxy]
│   ├── auth.ts                   # Session utilities (read cookie in Server Components)
│   └── utils.ts                  # shadcn/ui cn() utility + misc
├── public/
│   └── fonts/                    # Self-hosted fonts (if needed as fallback)
├── next.config.ts                # output: 'standalone', remotePatterns for MinIO
├── postcss.config.mjs            # @tailwindcss/postcss plugin
├── tsconfig.json
├── package.json
└── Dockerfile                    # Multi-stage: node:22-alpine builder + minimal runner
```

### Pattern 1: Wildcard BFF Proxy Route Handler
**What:** A single catch-all Route Handler reads the HttpOnly session cookie and proxies all API calls to Traefik, adding the Authorization header.
**When to use:** Every browser-to-backend API call — the browser calls `/api/*` relative to the Next.js origin, never the backend directly.

```typescript
// Source: Next.js docs — backend-for-frontend.mdx + auth.mdx
// app/api/[...proxy]/route.ts

import { cookies } from 'next/headers'
import { NextRequest, NextResponse } from 'next/server'

const BACKEND_URL = process.env.BACKEND_URL ?? 'http://traefik'

async function proxyRequest(request: NextRequest, segments: string[]) {
  const cookieStore = await cookies()
  const token = cookieStore.get('session')?.value

  const backendPath = '/' + segments.join('/')
  const search = request.nextUrl.search
  const url = `${BACKEND_URL}${backendPath}${search}`

  const headers: HeadersInit = {
    'Content-Type': request.headers.get('Content-Type') ?? 'application/json',
  }
  if (token) {
    headers['Authorization'] = `Bearer ${token}`
  }

  const body =
    request.method !== 'GET' && request.method !== 'HEAD'
      ? await request.arrayBuffer()
      : undefined

  const response = await fetch(url, {
    method: request.method,
    headers,
    body,
  })

  return new NextResponse(response.body, {
    status: response.status,
    headers: { 'Content-Type': response.headers.get('Content-Type') ?? 'application/json' },
  })
}

export async function GET(
  request: NextRequest,
  { params }: { params: Promise<{ proxy: string[] }> }
) {
  const { proxy } = await params
  return proxyRequest(request, proxy)
}

export async function POST(
  request: NextRequest,
  { params }: { params: Promise<{ proxy: string[] }> }
) {
  const { proxy } = await params
  return proxyRequest(request, proxy)
}

export async function PUT(
  request: NextRequest,
  { params }: { params: Promise<{ proxy: string[] }> }
) {
  const { proxy } = await params
  return proxyRequest(request, proxy)
}

export async function DELETE(
  request: NextRequest,
  { params }: { params: Promise<{ proxy: string[] }> }
) {
  const { proxy } = await params
  return proxyRequest(request, proxy)
}
```

### Pattern 2: Tailwind v4 Design Token Setup (globals.css)
**What:** All Midcentury Editorial design tokens defined in `app/globals.css` using Tailwind v4 `@theme` — the single source of truth.
**When to use:** Every color, type scale, spacing, and grid value — never hardcoded in components.

```css
/* Source: shadcn/ui docs — theming.mdx + Context7 /shadcn-ui/ui */
/* app/globals.css */

@import "tailwindcss";
@import "shadcn/tailwind.css";          /* shadcn/ui base (installed by CLI) */

@custom-variant dark (&:is(.dark *));   /* class-based dark mode toggle */

/* ── Midcentury Editorial Palette ─────────────────────────────────────── */
:root {
  /* Warm ivory / cream paper */
  --background: oklch(0.98 0.01 85);
  --foreground: oklch(0.12 0.01 50);    /* near-black ink */

  /* Editorial accent — deep burgundy/cardinal red (Life/TIME cover accent) */
  --primary: oklch(0.42 0.18 18);
  --primary-foreground: oklch(0.99 0 0);

  /* Muted warm gray for secondary text */
  --muted: oklch(0.94 0.01 85);
  --muted-foreground: oklch(0.48 0.02 50);

  /* Rule lines and borders */
  --border: oklch(0.80 0.01 50);
  --ring: oklch(0.42 0.18 18);

  /* Card surfaces — slightly lighter than background */
  --card: oklch(1.0 0 0);
  --card-foreground: oklch(0.12 0.01 50);

  /* Editorial typography scale */
  --radius: 0.125rem;                   /* near-square for editorial feel */
}

.dark {
  --background: oklch(0.14 0.01 50);   /* dark ink */
  --foreground: oklch(0.95 0.01 85);   /* warm cream on dark */
  --primary: oklch(0.72 0.14 18);      /* lighter cardinal on dark */
  --primary-foreground: oklch(0.10 0 0);
  --muted: oklch(0.22 0.01 50);
  --muted-foreground: oklch(0.65 0.02 50);
  --border: oklch(0.32 0.01 50);
  --card: oklch(0.18 0.01 50);
  --card-foreground: oklch(0.95 0.01 85);
}

/* ── Expose tokens to Tailwind utility classes ─────────────────────────── */
@theme inline {
  --color-background: var(--background);
  --color-foreground: var(--foreground);
  --color-primary: var(--primary);
  --color-primary-foreground: var(--primary-foreground);
  --color-muted: var(--muted);
  --color-muted-foreground: var(--muted-foreground);
  --color-border: var(--border);
  --color-ring: var(--ring);
  --color-card: var(--card);
  --color-card-foreground: var(--card-foreground);

  /* Editorial fonts */
  --font-display: var(--font-playfair);     /* from next/font */
  --font-sans: var(--font-inter);

  /* Editorial spacing */
  --spacing-column-gap: 2rem;
}
```

### Pattern 3: next/font with Playfair Display
**What:** Self-hosted Google Fonts via `next/font/google` — no external CDN requests, no FOUT.
**When to use:** Root layout — apply font CSS variables to `<html>` element so they are available via `@theme`.

```typescript
// Source: Next.js docs — fonts.mdx
// app/layout.tsx

import { Playfair_Display, Inter } from 'next/font/google'

const playfairDisplay = Playfair_Display({
  subsets: ['latin'],
  variable: '--font-playfair',
  display: 'swap',
  weight: ['400', '500', '600', '700', '900'],
  style: ['normal', 'italic'],
})

const inter = Inter({
  subsets: ['latin'],
  variable: '--font-inter',
  display: 'swap',
})

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html
      lang="en"
      className={`${playfairDisplay.variable} ${inter.variable}`}
    >
      <body className="bg-background text-foreground font-sans antialiased">
        <Providers>{children}</Providers>
      </body>
    </html>
  )
}
```

### Pattern 4: Optimistic Voting with TanStack Query
**What:** Vote button updates UI immediately, reverts on backend error.
**When to use:** All vote buttons (post votes, comment votes) — the primary interactive action in the app.

```typescript
// Source: TanStack Query docs — optimistic-updates.md
// components/editorial/VoteButton.tsx
'use client'

import { useMutation, useQueryClient } from '@tanstack/react-query'
import { motion } from 'framer-motion'

export function VoteButton({ postId, currentScore, currentVote }: VoteButtonProps) {
  const queryClient = useQueryClient()

  const mutation = useMutation({
    mutationFn: async (direction: 'up' | 'down') => {
      const res = await fetch(`/api/votes`, {
        method: 'POST',
        body: JSON.stringify({ post_id: postId, direction }),
      })
      if (!res.ok) throw new Error('Vote failed')
      return res.json()
    },
    onMutate: async (direction) => {
      await queryClient.cancelQueries({ queryKey: ['post', postId] })
      const previous = queryClient.getQueryData(['post', postId])
      queryClient.setQueryData(['post', postId], (old: any) => ({
        ...old,
        score: direction === 'up' ? old.score + 1 : old.score - 1,
        userVote: direction,
      }))
      return { previous }
    },
    onError: (_err, _direction, context) => {
      queryClient.setQueryData(['post', postId], context?.previous)
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ['post', postId] })
    },
  })

  return (
    <motion.button
      whileTap={{ scale: 0.92 }}
      transition={{ type: 'spring', stiffness: 400, damping: 25 }}
      onClick={() => mutation.mutate('up')}
    >
      ▲ {currentScore}
    </motion.button>
  )
}
```

### Pattern 5: Framer Motion Spring Config (Emil Kowalski Editorial Aesthetic)
**What:** Spring configs that feel deliberate and editorial — slow enough to be noticed, fast enough not to lag.
**When to use:** All animated transitions in the application.

```typescript
// Source: Framer Motion docs — spring animation + Context7 /grx7/framer-motion
// lib/springs.ts — centralized spring token registry

export const springs = {
  // Page transitions — slow, deliberate, magazine-paced
  page: { type: 'spring', stiffness: 60, damping: 20, mass: 1 },

  // Card enter/exit — snappy but not bouncy
  card: { type: 'spring', stiffness: 180, damping: 28, mass: 0.8 },

  // Vote button tap — tight, immediate feedback
  vote: { type: 'spring', stiffness: 400, damping: 25 },

  // Modal/drawer open — slightly springy without overshooting
  modal: { type: 'spring', stiffness: 220, damping: 30, mass: 1 },

  // Hover state — barely perceptible, scale 1.02
  hover: { type: 'spring', stiffness: 300, damping: 30 },
} as const

// Stagger list animation variant
export const feedListVariants = {
  hidden: {},
  visible: {
    transition: { staggerChildren: 0.06, delayChildren: 0.1 },
  },
}

export const feedItemVariants = {
  hidden: { opacity: 0, y: 12 },
  visible: {
    opacity: 1,
    y: 0,
    transition: springs.card,
  },
}
```

### Pattern 6: TanStack Query Provider in App Router
**What:** `QueryClientProvider` must be a Client Component wrapping the Server Component tree.
**When to use:** Root layout — wrap children with `<Providers>`.

```typescript
// Source: TanStack Query docs — advanced-ssr.md
// components/providers.tsx
'use client'

import { QueryClient, QueryClientProvider, isServer } from '@tanstack/react-query'

function makeQueryClient() {
  return new QueryClient({
    defaultOptions: { queries: { staleTime: 60 * 1000 } },
  })
}

let browserQueryClient: QueryClient | undefined

function getQueryClient() {
  if (isServer) return makeQueryClient()
  if (!browserQueryClient) browserQueryClient = makeQueryClient()
  return browserQueryClient
}

export function Providers({ children }: { children: React.ReactNode }) {
  const queryClient = getQueryClient()
  return (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  )
}
```

### Pattern 7: next/image with MinIO Remote Patterns
**What:** Next.js Image component requires `remotePatterns` to allow external image URLs from MinIO.
**When to use:** Any image from MinIO (post image uploads, OG preview images).

```typescript
// Source: Next.js docs — image component API reference
// next.config.ts

import type { NextConfig } from 'next'

const nextConfig: NextConfig = {
  output: 'standalone',
  images: {
    remotePatterns: [
      {
        protocol: 'http',
        hostname: 'minio',         // Docker Compose service name
        port: '9000',
        pathname: '/reddit-clone/**',
      },
      {
        protocol: 'http',
        hostname: 'localhost',     // Dev access via host machine
        port: '9000',
        pathname: '/reddit-clone/**',
      },
    ],
  },
}

export default nextConfig
```

### Pattern 8: Multi-Stage Dockerfile (Standalone Output)
**What:** Two-stage Docker build: builder runs `npm run build`, runner copies `.next/standalone`.
**When to use:** Required by D-13; matches K8s manifest which uses port 3000.

```dockerfile
# Source: Next.js docs — output.mdx (standalone mode)
# services/frontend/Dockerfile

FROM node:22-alpine AS builder
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM node:22-alpine AS runner
WORKDIR /app
ENV NODE_ENV=production
ENV PORT=3000
ENV HOSTNAME="0.0.0.0"

# next/standalone includes server.js + a stripped node_modules
COPY --from=builder /app/.next/standalone ./
# Static assets must be manually copied to standalone directory
COPY --from=builder /app/.next/static ./.next/static
COPY --from=builder /app/public ./public

EXPOSE 3000
CMD ["node", "server.js"]
```

> **Critical:** `cp -r .next/static .next/standalone/.next/` and `cp -r public .next/standalone/` must happen — the standalone server does NOT bundle these automatically.

### Pattern 9: Markdown Rendering with Drop Cap + Pull Quote
**What:** `react-markdown` with `@tailwindcss/typography` for DESIGN-05 editorial body text.
**When to use:** Post body rendering on post detail pages.

```typescript
// Source: @tailwindcss/typography docs + react-markdown README
// components/editorial/MarkdownBody.tsx

import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'

export function MarkdownBody({ content }: { content: string }) {
  return (
    <div className="prose prose-editorial max-w-none
                    prose-headings:font-display prose-headings:font-bold
                    prose-p:leading-relaxed prose-p:tracking-wide
                    first-of-type:[&_p]:first-letter:text-5xl
                    first-of-type:[&_p]:first-letter:font-display
                    first-of-type:[&_p]:first-letter:float-left
                    first-of-type:[&_p]:first-letter:mr-2
                    first-of-type:[&_p]:first-letter:leading-none">
      <ReactMarkdown remarkPlugins={[remarkGfm]}>
        {content}
      </ReactMarkdown>
    </div>
  )
}

/*
Pull quote: use > blockquote in markdown — typography plugin styles it.
Additional override in globals.css:
  .prose blockquote {
    border-left: 4px solid var(--primary);
    font-style: italic;
    font-size: 1.25rem;
    font-family: var(--font-playfair);
  }
*/
```

### Anti-Patterns to Avoid
- **Using Pages Router:** Banned in CLAUDE.md. All routing in `app/` directory only.
- **Browser fetching backend directly:** Browser must never call `http://traefik:80` — all calls go through Next.js Route Handler BFF.
- **Importing framer-motion in Server Components:** Framer Motion requires `'use client'`. Any component using `motion.*` needs the directive at the top.
- **Calling `cookies()` outside Route Handlers or Server Components:** The `cookies()` function from `next/headers` is server-only. Client Components cannot read HttpOnly cookies.
- **Using `@tailwind base/components/utilities` directives:** Tailwind v4 uses `@import "tailwindcss"` instead. The old three-directive pattern is v3 only.
- **Using `tailwind.config.js`:** Tailwind v4 dropped the config file. All configuration is CSS-first via `@theme` in `globals.css`.
- **Installing shadcn components not used:** Run `npx shadcn@latest add <component>` only for components actually needed per page.
- **Using `next start` with `output: 'standalone'`:** Standalone output requires `node .next/standalone/server.js`, not `next start` — next start will warn and fail in standalone mode.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Accessible dialog/modal | Custom `<div role="dialog">` | `shadcn Dialog` (Radix UI) | Focus trap, aria-labelledby, keyboard escape, scroll lock — 20+ edge cases |
| Dropdown menus | Custom `<ul>` with JS | `shadcn DropdownMenu` (Radix) | Sub-menu keyboard nav, screen reader labels, portal rendering |
| Form validation | Hand-written if/else | `react-hook-form` + `zod` | Validation on change/blur/submit, error state, async validation |
| Markdown rendering | String replace with regex | `react-markdown` + `remark-gfm` | XSS sanitization, table support, nested list edge cases |
| Image optimization | `<img>` with manual resize | `next/image` | Lazy loading, WebP conversion, LCP optimization, blur placeholder |
| Spring animations | CSS `transition` + `animation` | Framer Motion `motion.*` | Spring physics, staggered lists, layout animations, exit animations — impossible with CSS alone |
| QueryClient singleton | Global variable | TanStack Query `isServer` pattern | React suspense during SSR creates re-render; singleton pattern prevents cache corruption |
| Dark mode toggle | Manual `classList.toggle` | CSS `@custom-variant dark` + class on `<html>` | Works with shadcn's dark mode design; consistent with Tailwind v4 `@custom-variant` |
| Font loading | `<link rel="preload">` | `next/font` | Automatic self-hosting, eliminates FOUT, zero external CDN requests per D-02 |

**Key insight:** 80% of what makes the app accessible, performant, and non-buggy is already solved by the standard stack. The editorial design is the value-add — not re-implementing primitives.

---

## Common Pitfalls

### Pitfall 1: Standalone Static Asset Copy in Dockerfile
**What goes wrong:** The `.next/standalone/server.js` starts but returns 404 for all static assets (CSS, JS chunks, images in `public/`).
**Why it happens:** The Next.js standalone build only includes `server.js` and a minimal `node_modules`. Static files must be manually copied from `.next/static/` and `public/` into `.next/standalone/`.
**How to avoid:** Always add these two `COPY` steps in the runner stage of the Dockerfile after copying the standalone directory.
**Warning signs:** Docker container starts (port 3000 responds) but browser shows blank white page with console errors for 404 JS/CSS files.

### Pitfall 2: Framer Motion in Server Components
**What goes wrong:** `TypeError: createContext is not a function` or `window is not defined` at build time.
**Why it happens:** Framer Motion uses React Context and browser APIs — it cannot run in Server Component scope.
**How to avoid:** Every component file that imports `from 'framer-motion'` or uses `motion.*` must have `'use client'` as the first line.
**Warning signs:** Build error mentioning `createContext` or server component boundary violations.

### Pitfall 3: Tailwind v4 Wrong Entry Point
**What goes wrong:** Tailwind classes do not apply; build succeeds but styles are missing.
**Why it happens:** Developers copy-paste v3 `globals.css` with `@tailwind base; @tailwind components; @tailwind utilities;` — these directives do not exist in v4.
**How to avoid:** `globals.css` must start with `@import "tailwindcss";` and define tokens via `@theme`. The `postcss.config.mjs` must use `@tailwindcss/postcss` plugin.
**Warning signs:** All utility classes render as plain unstyled HTML despite Tailwind being installed.

### Pitfall 4: cookies() in Client Components
**What goes wrong:** Runtime error: `cookies was called outside a request scope`.
**Why it happens:** `cookies()` from `next/headers` is a server-only API. Client Components (`'use client'`) cannot call it.
**How to avoid:** Only read the session cookie in Server Components, Route Handlers, or Server Actions. Pass data as props to Client Components.
**Warning signs:** Error message explicitly mentioning `cookies()` being called on the client.

### Pitfall 5: TanStack Query and SSR Hydration Mismatch
**What goes wrong:** Hydration error: server HTML differs from client HTML; React throws and full page re-renders.
**Why it happens:** Server Component fetches data and renders HTML. If the browser-side `QueryClient` has stale or different data, React detects a mismatch.
**How to avoid:** Use the `isServer` pattern from TanStack Query for creating the `QueryClient` — always create a fresh client per server request. Set `staleTime: 60 * 1000` to avoid immediate refetch after hydration.
**Warning signs:** React warning in console about hydration mismatch; interactive elements briefly show wrong state after load.

### Pitfall 6: `next/image` with External MinIO URLs
**What goes wrong:** Images from MinIO (http://minio:9000) fail to load with error: `Error: Invalid src prop (http://minio:9000/...) on next/image, hostname "minio" is not configured under images in your next.config.js`.
**Why it happens:** `next/image` requires explicit `remotePatterns` allowlist for security.
**How to avoid:** Add both the Docker Compose service hostname (`minio:9000`) and `localhost:9000` to `remotePatterns` in `next.config.ts`.
**Warning signs:** Image components render broken image icons; console shows `Error: Invalid src prop`.

### Pitfall 7: Dark Mode and shadcn/ui Conflict
**What goes wrong:** shadcn components display correctly in light mode but lose styles in dark mode, or use `.dark` class but Tailwind doesn't compile dark variants.
**Why it happens:** Tailwind v4 requires `@custom-variant dark (&:is(.dark *));` to enable class-based dark mode. Without this declaration, `.dark:` utility classes are generated but the CSS selector is wrong.
**How to avoid:** The shadcn/ui `globals.css` template already includes this variant declaration when initialized with the CLI. Never overwrite `globals.css` wholesale after running `shadcn init`.
**Warning signs:** Dark mode colors defined in `.dark {}` block have no effect when toggling the `.dark` class on `<html>`.

---

## Code Examples

### BFF Login Route Handler (set HttpOnly cookie)
```typescript
// Source: Next.js docs — authentication.mdx
// app/api/auth/login/route.ts (special-cased, not caught by proxy)

import { cookies } from 'next/headers'
import { NextResponse } from 'next/server'

export async function POST(request: Request) {
  const body = await request.json()

  const backendRes = await fetch(`${process.env.BACKEND_URL}/api/auth/login`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })

  if (!backendRes.ok) {
    return NextResponse.json({ error: 'Login failed' }, { status: backendRes.status })
  }

  const { access_token, user } = await backendRes.json()

  const cookieStore = await cookies()
  cookieStore.set('session', access_token, {
    httpOnly: true,
    secure: process.env.NODE_ENV === 'production',
    sameSite: 'lax',
    maxAge: 60 * 60 * 24 * 7, // 7 days (matches refresh token TTL)
    path: '/',
  })

  return NextResponse.json({ user })
}
```

### Middleware Auth Guard
```typescript
// Source: Next.js docs — authentication.mdx
// app/middleware.ts

import { NextRequest, NextResponse } from 'next/server'

const PUBLIC_PATHS = [
  '/login', '/register', '/api/auth/login', '/api/auth/register',
  '/api/users',        // Public user profiles
  '/api/search',       // Public search
]

export function middleware(request: NextRequest) {
  const token = request.cookies.get('session')?.value
  const path = request.nextUrl.pathname

  const isPublic = PUBLIC_PATHS.some(p => path.startsWith(p))

  if (!isPublic && !token) {
    return NextResponse.redirect(new URL('/login', request.url))
  }

  return NextResponse.next()
}

export const config = {
  matcher: ['/((?!_next/static|_next/image|favicon.ico).*)'],
}
```

### Docker Compose Frontend Service
```yaml
# Appended to docker-compose.yml
# Source: existing service patterns in docker-compose.yml

  frontend:
    build:
      context: .
      dockerfile: services/frontend/Dockerfile
    container_name: frontend
    environment:
      BACKEND_URL: "http://traefik"
      NODE_ENV: "production"
    ports:
      - "3000:3000"
    depends_on:
      traefik:
        condition: service_healthy
    healthcheck:
      test: ["CMD-SHELL", "curl -sf http://localhost:3000/ || exit 1"]
      interval: 10s
      timeout: 5s
      retries: 5
      start_period: 20s
    labels:
      - "traefik.enable=true"
      # Lowest priority — catch-all for all non-API routes
      - "traefik.http.routers.frontend.rule=PathPrefix(`/`)"
      - "traefik.http.routers.frontend.entrypoints=web"
      - "traefik.http.routers.frontend.priority=1"
      - "traefik.http.services.frontend.loadbalancer.server.port=3000"
```

### K8s IngressRoute for Frontend
```yaml
# Source: existing ingressroute patterns in k8s/ingress/
# k8s/ingress/ingressroute-frontend.yaml

apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: frontend
  namespace: reddit-clone
spec:
  entryPoints:
    - web
  routes:
  - match: PathPrefix(`/`)
    kind: Rule
    priority: 1
    services:
    - name: frontend
      port: 3000
```

### Staggered Feed List Animation
```typescript
// Source: Framer Motion docs — orchestration + stagger examples
// components/editorial/FeedList.tsx
'use client'

import { motion } from 'framer-motion'
import { feedListVariants, feedItemVariants } from '@/lib/springs'

export function FeedList({ posts }: { posts: Post[] }) {
  const [hero, ...rest] = posts

  return (
    <motion.div
      variants={feedListVariants}
      initial="hidden"
      animate="visible"
    >
      {/* Hero — full width */}
      <motion.div variants={feedItemVariants}>
        <HeroCard post={hero} />
      </motion.div>

      {/* Remaining — 2-column editorial grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-column-gap mt-8">
        {rest.map((post) => (
          <motion.div key={post.id} variants={feedItemVariants}>
            <FeedCard post={post} />
          </motion.div>
        ))}
      </div>
    </motion.div>
  )
}
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `tailwind.config.js` for design tokens | `@theme` in `globals.css` (CSS-first) | Tailwind v4 (2024) | Eliminates config file; all tokens in one CSS file |
| `@tailwind base/components/utilities` | `@import "tailwindcss"` | Tailwind v4 | Old directives cause build errors in v4 |
| `getServerSideProps` / `getStaticProps` | `async` Server Components with `fetch()` | Next.js 13+ App Router | Simpler data fetching directly in component |
| Pages Router (`pages/`) | App Router (`app/`) | Next.js 13.4 stable | Server Components, layouts, streaming, better SSR |
| `framer-motion` npm package name | `motion` package (same content, aliased) | Framer Motion 11+ | Both package names work; `framer-motion` is the canonical import in code |
| Separate `_document.js` for font `<link>` | `next/font` | Next.js 13 | Self-hosted, zero layout shift, no external requests |
| `next start` for standalone | `node .next/standalone/server.js` | Next.js standalone output feature | `next start` does not work with `output: 'standalone'` |

**Deprecated/outdated:**
- `next/head` (Pages Router): Use `export const metadata` or `<head>` in App Router layouts instead
- `github.com/golang/protobuf`: Not frontend-relevant but CLAUDE.md bans it for backend
- Zookeeper: Not frontend-relevant but CLAUDE.md notes Kafka 4.0 dropped it

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Inter is the correct body/UI sans-serif (pairs well with Playfair Display) | Standard Stack, Design Token Pattern | User may prefer a different neutral sans; low risk — can be swapped via single CSS variable |
| A2 | Class-based dark mode (`.dark` on `<html>`) is the correct mechanism for D-04 | Pattern 2 | If user prefers `prefers-color-scheme` only, the `@custom-variant` declaration and toggle button need adjustment |
| A3 | Cardinal/burgundy red is the correct editorial accent color for the TIME/Life palette | Pattern 2 | User may prefer a different accent; design tokens make this a one-line change |
| A4 | Drop cap via CSS `::first-letter` pseudo-element via Tailwind utility classes works with `react-markdown` rendered HTML | Pattern 9 | If `react-markdown` wraps in `<div>` not `<p>`, first-letter targeting may need a custom rehype plugin |

---

## Open Questions (RESOLVED)

1. **Login route handler vs. catch-all proxy routing**
   - What we know: The BFF catch-all at `app/api/[...proxy]/route.ts` would catch `/api/auth/login` and forward to Traefik. The backend sets the JWT but the cookie must be set by Next.js.
   - What's unclear: Should login be a special Route Handler that intercepts the backend response and sets the HttpOnly cookie, or should the catch-all proxy handle it?
   - Recommendation: Login and register should be **separate Route Handlers** (`app/api/auth/login/route.ts`, `app/api/auth/register/route.ts`) that call the backend and then set the cookie. The wildcard proxy should NOT handle auth routes — it has no way to intercept the response and set the cookie, it just pipes the response through.
   - **RESOLVED:** Separate auth Route Handlers (`app/api/auth/login/route.ts`, `app/api/auth/register/route.ts`, `app/api/auth/logout/route.ts`) handle login/register/logout with cookie setting. The wildcard proxy handles all other `/api/*` routes. Implemented in Plan 09-02.

2. **`NEXT_PUBLIC_API_URL` vs. `BACKEND_URL`**
   - What we know: The K8s manifest sets `NEXT_PUBLIC_API_URL=http://traefik.traefik.svc.cluster.local`. `NEXT_PUBLIC_` prefix exposes the value to the browser bundle.
   - What's unclear: Since the BFF proxy should be the only thing calling the backend, the `BACKEND_URL` should be a **private** server-side env var (no `NEXT_PUBLIC_` prefix) to avoid leaking internal URLs to the browser.
   - Recommendation: Rename `NEXT_PUBLIC_API_URL` to `BACKEND_URL` (or keep both — `NEXT_PUBLIC_API_URL` for any legitimate browser-side use like error messages, `BACKEND_URL` as the actual proxy target). The K8s manifest will need updating.
   - **RESOLVED:** Use `BACKEND_URL` as the private server-side env var for the BFF proxy target. Keep `NEXT_PUBLIC_API_URL` in K8s manifest for potential browser-side use but the proxy exclusively uses `BACKEND_URL`. Docker Compose uses `BACKEND_URL: "http://traefik"`. Implemented in Plan 09-02.

3. **Framer Motion version: `framer-motion` vs. `motion` package name**
   - What we know: As of Framer Motion 11+, Framer rebranded to just "motion" — the npm package `motion` is the same as `framer-motion` v12. Both are published; `framer-motion` v12.38.0 is still available.
   - What's unclear: Whether to use `import { motion } from 'framer-motion'` or `import { motion } from 'motion/react'`.
   - Recommendation: Use `framer-motion` as the package name (matches CONTEXT.md D-05 language "Framer Motion (`motion` package)") and `import { motion } from 'framer-motion'` — this is the canonical documented API per Context7 source.
   - **RESOLVED:** Use `framer-motion@12.38.0` as the npm package name and `import { motion } from "framer-motion"` as the import path. This is the canonical documented API. Implemented in all plans.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Node.js | Next.js build + dev server | ✓ | v24.10.0 | — |
| npm | Package management | ✓ | 11.6.0 | — |
| Docker | Multi-stage Dockerfile build | ✓ | 28.3.2 | — |
| Docker Compose v2 | `docker compose up` with frontend service | ✓ | bundled with Docker 28.3.2 | — |
| `services/frontend/` directory | Phase 9 creates it from scratch | ✗ (expected) | — | Create via `npx create-next-app@latest` |

**Missing dependencies with no fallback:** None — all tools present.

**Notes:**
- Node.js v24.10.0 is ahead of the required Node.js 22 LTS (Dockerfile uses `node:22-alpine`); local dev will run on v24, container runs on 22 — no compatibility issues expected for this stack.

---

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Vitest 4.1.5 + @testing-library/react 16.3.2 |
| Config file | `services/frontend/vitest.config.ts` — Wave 0 |
| Quick run command | `cd services/frontend && npm run test -- --run` |
| Full suite command | `cd services/frontend && npm run test -- --run --reporter=verbose` |

> Note: Playwright 1.59.1 is available on the machine for E2E tests but the phase complexity does not require E2E for every requirement. Unit + component tests cover the critical paths.

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| DESIGN-01 | Design tokens render correct fonts + colors | unit | `vitest run components/editorial/` | ❌ Wave 0 |
| DESIGN-02 | HeroCard renders for post[0]; FeedCard renders for rest | unit | `vitest run components/editorial/HeroCard.test.tsx` | ❌ Wave 0 |
| DESIGN-03 | Comment indentation applied proportional to depth | unit | `vitest run components/editorial/CommentThread.test.tsx` | ❌ Wave 0 |
| DESIGN-04 | First post in feed gets hero class; second does not | unit | `vitest run components/editorial/FeedList.test.tsx` | ❌ Wave 0 |
| DESIGN-05 | Markdown renders `<p>` with prose class; first letter gets drop-cap class | unit | `vitest run components/editorial/MarkdownBody.test.tsx` | ❌ Wave 0 |
| AUTH-04 | Login sets HttpOnly cookie; proxy attaches Bearer token | integration | `vitest run app/api/` (MSW mock for Traefik) | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `cd services/frontend && npm run test -- --run`
- **Per wave merge:** `cd services/frontend && npm run test -- --run --reporter=verbose`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps
- [ ] `services/frontend/vitest.config.ts` — configure jsdom environment + `@testing-library/jest-dom` matchers
- [ ] `services/frontend/vitest.setup.ts` — import `@testing-library/jest-dom/extend-expect`
- [ ] `services/frontend/package.json` — add `"test": "vitest"` script, add vitest + @testing-library/react + jsdom devDependencies
- [ ] `services/frontend/components/editorial/__tests__/` — test files for all 5 DESIGN requirements
- [ ] `services/frontend/app/api/__tests__/` — proxy + auth route handler tests using MSW

---

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes | HttpOnly cookie + Route Handler BFF; `secure: true` in production |
| V3 Session Management | yes | `sameSite: 'lax'`, `httpOnly: true`, `maxAge` matching refresh token TTL; `cookies()` from `next/headers` only |
| V4 Access Control | yes | Next.js middleware guards protected routes; unauthenticated redirect to `/login` |
| V5 Input Validation | yes | `zod` schemas on all form inputs (login, register, post creation, messages) |
| V6 Cryptography | no | Frontend does not handle JWT signing; that is Auth service responsibility |

### Known Threat Patterns for Next.js + BFF

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| XSS via user-generated markdown | Tampering | `react-markdown` sanitizes by default (no `rehype-raw` unless needed); never use `dangerouslySetInnerHTML` |
| CSRF on state-changing actions | Tampering | `sameSite: 'lax'` cookie prevents cross-origin form posts; Route Handlers are same-origin only |
| Leaking JWT to browser | Info Disclosure | HttpOnly cookie prevents JavaScript access; BFF proxy never returns the token in response body |
| Path traversal via catch-all proxy | Elevation | Proxy must validate that forwarded path starts with `/api/` only — never proxy arbitrary URLs |
| SSRF via user-supplied URLs in proxy | Spoofing | The BFF proxy target is a hardcoded env var (`BACKEND_URL`), not user-supplied; MinIO `remotePatterns` restricts image origins |
| Open redirect on login wall | Tampering | Redirect URL after login must be validated against same-origin paths only; reject absolute URLs |

---

## Sources

### Primary (HIGH confidence)
- `/vercel/next.js` (Context7) — Route Handlers, `next/font`, standalone output, `cookies()`, App Router structure, `next/image`
- `/shadcn-ui/ui` (Context7) — Installation CLI, Tailwind v4 CSS variables, OKLCH theming, dark mode `@custom-variant`
- `/grx7/framer-motion` (Context7) — Spring animation config, `AnimatePresence`, stagger, layout animations
- `/tanstack/query` (Context7) — `useMutation`, optimistic updates, `onMutate`/`onError` rollback, `QueryClient` SSR singleton
- npm registry — All package versions verified: next@16.2.6, react@19.2.6, framer-motion@12.38.0, tailwindcss@4.3.0, shadcn@4.7.0, @tanstack/react-query@5.100.9, react-markdown@10.1.0, remark-gfm@4.0.1, @tailwindcss/typography@0.5.19

### Secondary (MEDIUM confidence)
- Existing `docker-compose.yml` Traefik label patterns — verified by reading the file directly
- Existing `k8s/ingress/ingressroute-*.yaml` patterns — verified by reading two IngressRoute files
- `traefik/traefik.yml` + `traefik/dynamic.yml` — verified JWT middleware uses file provider at `@file`

### Tertiary (LOW confidence)
- Emil Kowalski spring aesthetic reference — training knowledge of his published work; specific configs (stiffness 60–400 range) are `[ASSUMED]` reasonable starting values, not verified against a specific published config

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — all versions verified against npm registry on 2026-05-11
- Architecture: HIGH — BFF proxy pattern from official Next.js docs; Traefik config verified from codebase
- Design token patterns: HIGH — verified against shadcn/ui + Tailwind v4 official docs via Context7
- Framer Motion spring configs: MEDIUM — API verified via Context7; specific stiffness/damping values are reasonable starting points tagged `[ASSUMED]`
- Pitfalls: HIGH — each pitfall verified against official documentation or direct codebase inspection
- Docker/K8s integration: HIGH — derived from existing patterns in the codebase (docker-compose.yml, ingressroute-*.yaml)

**Research date:** 2026-05-11
**Valid until:** 2026-06-10 (30 days — stable stack, no fast-moving components in this phase)
