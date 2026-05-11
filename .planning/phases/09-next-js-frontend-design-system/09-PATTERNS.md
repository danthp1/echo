# Phase 9: Next.js Frontend + Design System - Pattern Map

**Mapped:** 2026-05-11
**Files analyzed:** 26 new/modified files
**Analogs found:** 10 / 26 (16 have no codebase analog — brand-new frontend stack)

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `services/frontend/Dockerfile` | config | build | `services/auth/Dockerfile` | role-match (different runtime: node vs go) |
| `docker-compose.yml` (modified) | config | request-response | existing service entries in `docker-compose.yml` | exact |
| `k8s/ingress/ingressroute-frontend.yaml` | config | request-response | `k8s/ingress/ingressroute-posts.yaml` | exact |
| `k8s/services/frontend-deployment.yaml` (modified) | config | request-response | `k8s/services/auth-deployment.yaml` | exact |
| `services/frontend/app/globals.css` | config | transform | none — Tailwind v4 CSS-first; no analog in Go codebase | no analog |
| `services/frontend/app/layout.tsx` | component | request-response | none — root RSC layout; no analog | no analog |
| `services/frontend/app/page.tsx` | component | request-response | none | no analog |
| `services/frontend/app/middleware.ts` | middleware | request-response | none — Next.js Edge middleware; pattern from RESEARCH.md | no analog |
| `services/frontend/app/api/[...proxy]/route.ts` | middleware | request-response | none — Next.js Route Handler BFF; pattern from RESEARCH.md | no analog |
| `services/frontend/app/api/auth/login/route.ts` | middleware | request-response | none — special login handler setting HttpOnly cookie | no analog |
| `services/frontend/app/api/auth/register/route.ts` | middleware | request-response | none | no analog |
| `services/frontend/app/(auth)/login/page.tsx` | component | request-response | none | no analog |
| `services/frontend/app/(auth)/register/page.tsx` | component | request-response | none | no analog |
| `services/frontend/app/r/[community]/page.tsx` | component | request-response | none | no analog |
| `services/frontend/app/r/[community]/submit/page.tsx` | component | CRUD | none | no analog |
| `services/frontend/app/r/[community]/[postId]/page.tsx` | component | request-response | none | no analog |
| `services/frontend/app/u/[username]/page.tsx` | component | request-response | none | no analog |
| `services/frontend/app/search/page.tsx` | component | request-response | none | no analog |
| `services/frontend/app/inbox/page.tsx` | component | request-response | none | no analog |
| `services/frontend/components/editorial/HeroCard.tsx` | component | request-response | none | no analog |
| `services/frontend/components/editorial/FeedCard.tsx` | component | request-response | none | no analog |
| `services/frontend/components/editorial/CommentThread.tsx` | component | request-response | none | no analog |
| `services/frontend/components/editorial/MarkdownBody.tsx` | component | transform | none | no analog |
| `services/frontend/components/editorial/VoteButton.tsx` | component | event-driven | none — optimistic mutation; pattern from RESEARCH.md | no analog |
| `services/frontend/components/editorial/NavBar.tsx` | component | request-response | none | no analog |
| `services/frontend/components/providers.tsx` | provider | event-driven | none — QueryClientProvider wrapper; pattern from RESEARCH.md | no analog |
| `services/frontend/lib/api.ts` | utility | request-response | none | no analog |
| `services/frontend/lib/auth.ts` | utility | request-response | `services/auth/internal/token/` (server-side session concept) | partial-match |
| `services/frontend/lib/utils.ts` | utility | transform | none | no analog |
| `services/frontend/lib/springs.ts` | utility | transform | none | no analog |
| `services/frontend/next.config.ts` | config | transform | none — Next.js-specific; pattern from RESEARCH.md | no analog |
| `services/frontend/postcss.config.mjs` | config | transform | none | no analog |
| `services/frontend/package.json` | config | — | none | no analog |
| `services/frontend/tsconfig.json` | config | — | none | no analog |
| `services/frontend/vitest.config.ts` | config | — | none — test config; Wave 0 gap | no analog |

---

## Pattern Assignments

### `services/frontend/Dockerfile` (config, build)

**Analog:** `services/auth/Dockerfile` (lines 1–42)
**Match quality:** role-match — same two-stage pattern, different runtime (node:22-alpine vs golang)

**Build stage pattern** (`services/auth/Dockerfile` lines 1–28):
```dockerfile
# ─── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.26.3-bookworm AS builder
WORKDIR /app
# ... deps copied first to maximise Docker layer cache ...
# ... then source copied after ...
# ... then binary built ...
```

**Apply to frontend as:**
```dockerfile
FROM node:22-alpine AS builder
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build
```

**Runtime stage pattern** (`services/auth/Dockerfile` lines 29–42):
```dockerfile
FROM debian:bookworm-slim
COPY --from=builder /auth-server /auth-server
EXPOSE 50051 8080
ENTRYPOINT ["/auth-server"]
```

**Apply to frontend as** (note: standalone output requires manual static copy — Pitfall 1 from RESEARCH.md):
```dockerfile
FROM node:22-alpine AS runner
WORKDIR /app
ENV NODE_ENV=production
ENV PORT=3000
ENV HOSTNAME="0.0.0.0"
COPY --from=builder /app/.next/standalone ./
COPY --from=builder /app/.next/static ./.next/static
COPY --from=builder /app/public ./public
EXPOSE 3000
CMD ["node", "server.js"]
```

**Critical difference from Go Dockerfile:** The `.next/standalone` bundle does NOT include static assets automatically. Both `COPY --from=builder /app/.next/static` and `COPY --from=builder /app/public` are mandatory — omitting them produces a running container that returns 404 for all JS/CSS (Pitfall 1 in RESEARCH.md).

---

### `docker-compose.yml` — frontend service addition (config, request-response)

**Analog:** existing service entries in `docker-compose.yml` (lines 202–349)
**Match quality:** exact — same Traefik label pattern, same healthcheck pattern, same `depends_on` pattern

**Service definition pattern** (`docker-compose.yml` lines 202–237, auth-service):
```yaml
auth-service:
  build:
    context: .
    dockerfile: services/auth/Dockerfile
  container_name: auth-service
  environment:
    ...
  depends_on:
    postgres-auth:
      condition: service_healthy
    redis:
      condition: service_healthy
  healthcheck:
    test: ["CMD-SHELL", "curl -sf http://localhost:8080/healthz || exit 1"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 15s
  labels:
    - "traefik.enable=true"
    - "traefik.http.routers.auth-public.rule=PathPrefix(`/api/auth/login`) || ..."
    - "traefik.http.routers.auth-public.entrypoints=web"
    - "traefik.http.routers.auth-public.service=auth"
    - "traefik.http.services.auth.loadbalancer.server.port=8080"
```

**Apply to frontend as:**
```yaml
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
    - "traefik.http.routers.frontend.rule=PathPrefix(`/`)"
    - "traefik.http.routers.frontend.entrypoints=web"
    - "traefik.http.routers.frontend.priority=1"
    - "traefik.http.services.frontend.loadbalancer.server.port=3000"
```

**Key difference:** Priority 1 (lowest) so all `/api/*` routes match their specific routers first. Healthcheck uses port 3000 and path `/` (not `/healthz`).

---

### `k8s/ingress/ingressroute-frontend.yaml` (config, request-response)

**Analog:** `k8s/ingress/ingressroute-posts.yaml` (lines 1–22)
**Match quality:** exact — same Traefik IngressRoute CRD structure

**IngressRoute pattern** (`k8s/ingress/ingressroute-posts.yaml` lines 1–22):
```yaml
apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: posts-protected
  namespace: reddit-clone
spec:
  entryPoints:
    - web
  routes:
  - match: PathPrefix(`/api/posts`) || PathPrefix(`/api/communities`) || ...
    kind: Rule
    priority: 10
    middlewares:
    - name: jwt-auth
      namespace: traefik
    services:
    - name: posts-service
      port: 8080
```

**Apply to frontend as** (no JWT middleware — frontend is public catch-all):
```yaml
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

**Key difference:** No `middlewares` block (frontend is public). Priority 1 (lowest) so all `/api/*` routes win. Service port is 3000, not 8080.

---

### `k8s/services/frontend-deployment.yaml` (config, request-response)

**Analog:** `k8s/services/auth-deployment.yaml` (lines 1–62)
**Match quality:** exact — already created as placeholder in Phase 8; needs `BACKEND_URL` env var addition and `NEXT_PUBLIC_API_URL` kept for browser-visible use

**Deployment env pattern** (`k8s/services/auth-deployment.yaml` lines 28–42):
```yaml
env:
- name: JWT_SECRET
  valueFrom:
    secretKeyRef:
      name: jwt-secret
      key: JWT_SECRET
- name: REDIS_ADDR
  value: "redis.reddit-infra.svc.cluster.local:6379"
- name: GRPC_PORT
  value: "50051"
```

**Apply to frontend** (existing placeholder has `NEXT_PUBLIC_API_URL`; add private `BACKEND_URL`):
```yaml
env:
- name: BACKEND_URL
  value: "http://traefik.traefik.svc.cluster.local"
- name: NEXT_PUBLIC_API_URL
  value: "http://traefik.traefik.svc.cluster.local"
- name: NODE_ENV
  value: "production"
```

**Note from RESEARCH.md open question 2:** `NEXT_PUBLIC_API_URL` (browser-exposed) is already in the placeholder manifest. Add `BACKEND_URL` (server-only, no `NEXT_PUBLIC_` prefix) as the actual proxy target — this prevents leaking internal Traefik cluster URL to the browser bundle.

---

### `services/frontend/app/api/[...proxy]/route.ts` (middleware, request-response)

**Analog:** None in codebase. Use RESEARCH.md Pattern 1 verbatim.
**Source:** Next.js docs — backend-for-frontend + auth patterns (verified via Context7)

**Full pattern** (RESEARCH.md lines 230–302):
```typescript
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
// ... POST, PUT, DELETE follow same pattern ...
```

**Security note:** The `segments` array comes from the Next.js router — it is always relative paths under `/api/*`. The proxy target is a hardcoded `BACKEND_URL` env var, not user-supplied, preventing SSRF (RESEARCH.md security domain).

---

### `services/frontend/app/api/auth/login/route.ts` (middleware, request-response)

**Analog:** None in codebase. Use RESEARCH.md "BFF Login Route Handler" code example.
**Source:** Next.js docs — authentication.mdx (RESEARCH.md lines 729–763)

**Full pattern:**
```typescript
// app/api/auth/login/route.ts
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
    maxAge: 60 * 60 * 24 * 7, // 7 days — matches refresh token TTL
    path: '/',
  })

  return NextResponse.json({ user })
}
```

**Why separate from catch-all proxy:** The `[...proxy]/route.ts` catch-all cannot intercept the response and set a cookie — it pipes the response through. Login must be a dedicated Route Handler that calls the backend, extracts the JWT, and sets the HttpOnly cookie before returning (RESEARCH.md open question 1).

---

### `services/frontend/app/middleware.ts` (middleware, request-response)

**Analog:** None in codebase. Use RESEARCH.md "Middleware Auth Guard" code example.
**Source:** Next.js docs — authentication.mdx (RESEARCH.md lines 765–794)

**Full pattern:**
```typescript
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

**Alignment with Traefik:** The `PUBLIC_PATHS` list must match the public routes already exempted from JWT in `docker-compose.yml` Traefik labels (lines 228–231: `/api/auth/login`, `/api/auth/register`, `/api/users`, `/api/search`).

---

### `services/frontend/app/globals.css` (config, transform)

**Analog:** None in codebase — no existing CSS files. Use RESEARCH.md Pattern 2 verbatim.
**Source:** shadcn/ui theming docs + Tailwind v4 CSS-first config (RESEARCH.md lines 304–375)

**Entry point pattern** (Tailwind v4 — NOT v3 directives):
```css
@import "tailwindcss";
/* NOT: @tailwind base; @tailwind components; @tailwind utilities; */
```

**OKLCH palette tokens** (RESEARCH.md lines 318–353):
```css
:root {
  --background: oklch(0.98 0.01 85);     /* warm ivory / cream paper */
  --foreground: oklch(0.12 0.01 50);     /* near-black ink */
  --primary: oklch(0.42 0.18 18);        /* cardinal/burgundy editorial accent */
  --primary-foreground: oklch(0.99 0 0);
  --muted: oklch(0.94 0.01 85);
  --muted-foreground: oklch(0.48 0.02 50);
  --border: oklch(0.80 0.01 50);
  --ring: oklch(0.42 0.18 18);
  --card: oklch(1.0 0 0);
  --card-foreground: oklch(0.12 0.01 50);
  --radius: 0.125rem;  /* near-square for editorial feel */
}

.dark {
  --background: oklch(0.14 0.01 50);
  --foreground: oklch(0.95 0.01 85);
  --primary: oklch(0.72 0.14 18);
  --primary-foreground: oklch(0.10 0 0);
  --muted: oklch(0.22 0.01 50);
  --muted-foreground: oklch(0.65 0.02 50);
  --border: oklch(0.32 0.01 50);
  --card: oklch(0.18 0.01 50);
  --card-foreground: oklch(0.95 0.01 85);
}
```

**`@theme inline` block** (exposes tokens to Tailwind utility classes):
```css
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
  --font-display: var(--font-playfair);
  --font-sans: var(--font-inter);
  --spacing-column-gap: 2rem;
}
```

**Dark mode variant declaration** (required for class-based toggle; shadcn CLI adds this):
```css
@custom-variant dark (&:is(.dark *));
```

---

### `services/frontend/app/layout.tsx` (component, request-response)

**Analog:** None in codebase. Use RESEARCH.md Pattern 3.
**Source:** Next.js docs — fonts.mdx (RESEARCH.md lines 377–412)

**Font loading + HTML shell pattern:**
```typescript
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
    <html lang="en" className={`${playfairDisplay.variable} ${inter.variable}`}>
      <body className="bg-background text-foreground font-sans antialiased">
        <Providers>{children}</Providers>
      </body>
    </html>
  )
}
```

**Note:** `Playfair_Display` is the locked font (D-02, CONTEXT.md). `Inter` is the body sans (RESEARCH.md assumption A1 — can be swapped via one CSS variable change).

---

### `services/frontend/components/providers.tsx` (provider, event-driven)

**Analog:** None in codebase. Use RESEARCH.md Pattern 6 verbatim.
**Source:** TanStack Query docs — advanced-ssr.md (RESEARCH.md lines 513–543)

**QueryClient singleton pattern** (prevents SSR hydration mismatch — Pitfall 5):
```typescript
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

---

### `services/frontend/components/editorial/VoteButton.tsx` (component, event-driven)

**Analog:** None in codebase. Use RESEARCH.md Pattern 4.
**Source:** TanStack Query docs — optimistic-updates.md (RESEARCH.md lines 419–467)

**Optimistic mutation pattern:**
```typescript
'use client'

import { useMutation, useQueryClient } from '@tanstack/react-query'
import { motion } from 'framer-motion'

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
```

**Motion wrapper pattern** (vote tap spring — from RESEARCH.md Pattern 5):
```typescript
<motion.button
  whileTap={{ scale: 0.92 }}
  transition={{ type: 'spring', stiffness: 400, damping: 25 }}
  onClick={() => mutation.mutate('up')}
>
```

---

### `services/frontend/lib/springs.ts` (utility, transform)

**Analog:** None in codebase. Use RESEARCH.md Pattern 5.
**Source:** Framer Motion docs — spring animation (RESEARCH.md lines 473–510)

**Spring config registry** (centralized, import everywhere instead of inline configs):
```typescript
export const springs = {
  page:  { type: 'spring', stiffness: 60,  damping: 20, mass: 1   },
  card:  { type: 'spring', stiffness: 180, damping: 28, mass: 0.8 },
  vote:  { type: 'spring', stiffness: 400, damping: 25            },
  modal: { type: 'spring', stiffness: 220, damping: 30, mass: 1   },
  hover: { type: 'spring', stiffness: 300, damping: 30            },
} as const

export const feedListVariants = {
  hidden: {},
  visible: { transition: { staggerChildren: 0.06, delayChildren: 0.1 } },
}

export const feedItemVariants = {
  hidden:  { opacity: 0, y: 12 },
  visible: { opacity: 1, y: 0, transition: springs.card },
}
```

---

### `services/frontend/components/editorial/MarkdownBody.tsx` (component, transform)

**Analog:** None in codebase. Use RESEARCH.md Pattern 9.
**Source:** `@tailwindcss/typography` docs + react-markdown README (RESEARCH.md lines 614–648)

**Prose + drop cap pattern:**
```typescript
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
```

**Pull quote override** (add to `globals.css` after design token block):
```css
.prose blockquote {
  border-left: 4px solid var(--primary);
  font-style: italic;
  font-size: 1.25rem;
  font-family: var(--font-playfair);
}
```

---

### `services/frontend/next.config.ts` (config, transform)

**Analog:** None in codebase. Use RESEARCH.md Pattern 7.
**Source:** Next.js docs — image component API reference (RESEARCH.md lines 549–577)

**Standalone output + MinIO remotePatterns:**
```typescript
import type { NextConfig } from 'next'

const nextConfig: NextConfig = {
  output: 'standalone',
  images: {
    remotePatterns: [
      {
        protocol: 'http',
        hostname: 'minio',
        port: '9000',
        pathname: '/reddit-clone/**',
      },
      {
        protocol: 'http',
        hostname: 'localhost',
        port: '9000',
        pathname: '/reddit-clone/**',
      },
    ],
  },
}

export default nextConfig
```

---

### `services/frontend/app/r/[community]/page.tsx` (component, request-response)

**Analog:** None in codebase. Compose from sub-patterns below.

**Hero + 2-column grid pattern** (RESEARCH.md "Staggered Feed List Animation" example, lines 852–885):
```typescript
'use client'
import { motion } from 'framer-motion'
import { feedListVariants, feedItemVariants } from '@/lib/springs'

export function FeedList({ posts }: { posts: Post[] }) {
  const [hero, ...rest] = posts

  return (
    <motion.div variants={feedListVariants} initial="hidden" animate="visible">
      {/* Hero — full width (D-07, D-08, D-09) */}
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

## Shared Patterns

### Multi-Stage Dockerfile Pattern
**Source:** `services/auth/Dockerfile` and `services/posts/Dockerfile`
**Apply to:** `services/frontend/Dockerfile`

The project-wide Dockerfile pattern is:
1. Build stage: named `AS builder`, deps copied first (layer cache), source second, artifact built
2. Runtime stage: minimal base image, copy only the artifact from builder

```dockerfile
# Build stage pattern from services/auth/Dockerfile lines 1-28
FROM <runtime>:<version>-<variant> AS builder
WORKDIR /app
# COPY dep manifests first (cache deps layer)
# RUN install deps
# COPY source
# RUN build
```

### Docker Compose Service Entry Pattern
**Source:** `docker-compose.yml` lines 202–349 (all service entries)
**Apply to:** frontend service addition

Every service follows: `build` → `container_name` → `environment` → `depends_on` with `condition: service_healthy` → `healthcheck` → `labels` (Traefik). The `healthcheck.test` uses `curl -sf http://localhost:<port>/<path> || exit 1`.

### K8s IngressRoute Pattern
**Source:** `k8s/ingress/ingressroute-posts.yaml`, `k8s/ingress/ingressroute-auth.yaml`
**Apply to:** `k8s/ingress/ingressroute-frontend.yaml`

All IngressRoutes use `apiVersion: traefik.io/v1alpha1`, `namespace: reddit-clone`, and `spec.entryPoints: [web]`. Priority ordering: auth/users (20), posts (10), search (no priority), **frontend (1 — lowest, catch-all)**.

### `'use client'` Directive for Framer Motion
**Source:** RESEARCH.md Pitfall 2 (lines 689–694) and Anti-Patterns section
**Apply to:** Every component file that imports `from 'framer-motion'` or uses `motion.*`

Rule: `'use client'` must be the first line. Any component in `components/editorial/` that uses `motion.*` requires this directive. Server Components (page.tsx files that only do `fetch()`) must NOT import from framer-motion.

### Tailwind v4 Entry Point (anti-pattern guard)
**Source:** RESEARCH.md Pitfall 3 (lines 695–700)
**Apply to:** `services/frontend/app/globals.css`

```css
/* CORRECT — Tailwind v4 */
@import "tailwindcss";

/* WRONG — Tailwind v3 only, causes build errors in v4 */
/* @tailwind base; @tailwind components; @tailwind utilities; */
```

### `cookies()` Server-Only Constraint
**Source:** RESEARCH.md Pitfall 4 (lines 701–706)
**Apply to:** `app/api/[...proxy]/route.ts`, `app/api/auth/login/route.ts`, `app/middleware.ts`, `lib/auth.ts`

`cookies()` from `next/headers` is server-only. Call it only in: Route Handlers, Server Components, Server Actions, or `middleware.ts`. Never import `next/headers` in a `'use client'` component.

### TanStack Query Singleton SSR Pattern
**Source:** RESEARCH.md Pattern 6 (lines 513–543) and Pitfall 5 (lines 707–712)
**Apply to:** `components/providers.tsx` and any Server Component that prefetches

Always use the `isServer` guard when creating `QueryClient`. Set `staleTime: 60 * 1000` to prevent immediate refetch after hydration.

---

## No Analog Found

The following files have no close codebase analog. The planner should use the concrete RESEARCH.md code examples as primary pattern source for these:

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `app/globals.css` | config | transform | No CSS files exist — Go backend has no frontend assets |
| `app/layout.tsx` | component | request-response | No Next.js RSC layouts exist — brand-new frontend |
| `app/page.tsx` | component | request-response | No page components exist |
| `app/middleware.ts` | middleware | request-response | No Next.js Edge middleware exists |
| `app/api/[...proxy]/route.ts` | middleware | request-response | No Route Handlers exist — use RESEARCH.md Pattern 1 |
| `app/api/auth/login/route.ts` | middleware | request-response | No Route Handlers exist — use RESEARCH.md BFF Login example |
| `app/api/auth/register/route.ts` | middleware | request-response | No Route Handlers exist — mirror login handler pattern |
| `app/(auth)/login/page.tsx` | component | request-response | No pages exist — use react-hook-form + zod pattern |
| `app/(auth)/register/page.tsx` | component | request-response | No pages exist |
| `app/r/[community]/page.tsx` | component | request-response | No pages exist — use RESEARCH.md FeedList pattern |
| `app/r/[community]/submit/page.tsx` | component | CRUD | No pages exist |
| `app/r/[community]/[postId]/page.tsx` | component | request-response | No pages exist |
| `app/u/[username]/page.tsx` | component | request-response | No pages exist |
| `app/search/page.tsx` | component | request-response | No pages exist |
| `app/inbox/page.tsx` | component | request-response | No pages exist |
| `components/editorial/HeroCard.tsx` | component | request-response | No editorial components exist — implement per DESIGN-04 |
| `components/editorial/FeedCard.tsx` | component | request-response | No components exist |
| `components/editorial/CommentThread.tsx` | component | request-response | No components exist — implement per DESIGN-03 |
| `components/editorial/MarkdownBody.tsx` | component | transform | No components exist — use RESEARCH.md Pattern 9 |
| `components/editorial/VoteButton.tsx` | component | event-driven | No components exist — use RESEARCH.md Pattern 4 |
| `components/editorial/NavBar.tsx` | component | request-response | No components exist |
| `components/providers.tsx` | provider | event-driven | No providers exist — use RESEARCH.md Pattern 6 |
| `lib/api.ts` | utility | request-response | No frontend lib exists — fetch wrappers calling `/api/[...proxy]` |
| `lib/auth.ts` | utility | request-response | Backend has `services/auth/internal/token/` but different paradigm |
| `lib/utils.ts` | utility | transform | No frontend utils — shadcn CLI generates `cn()` helper |
| `lib/springs.ts` | utility | transform | No animation utils — use RESEARCH.md Pattern 5 |
| `next.config.ts` | config | transform | No Next.js config — use RESEARCH.md Pattern 7 |
| `postcss.config.mjs` | config | transform | No PostCSS config — use `@tailwindcss/postcss` plugin |
| `vitest.config.ts` | config | — | No test config — Wave 0 gap per RESEARCH.md validation arch |

---

## Metadata

**Analog search scope:** `/Users/I570118/Downloads/Reddit Clone/` — all services, k8s/, traefik/, docker-compose.yml
**Files scanned:** 18 files read directly; ~40 files listed via ls
**Pattern extraction date:** 2026-05-11

**Key finding:** Because `services/frontend/` does not exist yet (confirmed by CONTEXT.md code context section), there are zero existing TypeScript/Next.js files in the codebase. All frontend pattern sources are:

1. **RESEARCH.md code examples** (Patterns 1–9) — PRIMARY source for all frontend files
2. **`services/auth/Dockerfile`** — analog for multi-stage Dockerfile structure
3. **`docker-compose.yml`** existing service entries — analog for frontend service definition
4. **`k8s/ingress/ingressroute-posts.yaml`** — analog for IngressRoute structure
5. **`k8s/services/auth-deployment.yaml`** — analog for K8s Deployment env vars pattern

The Go backend services are architecturally analogous (two-stage Dockerfile, Docker Compose service with Traefik labels, K8s Deployment + IngressRoute) but use a completely different runtime. The structural patterns transfer; the code patterns do not.
