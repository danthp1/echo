---
phase: 09-next-js-frontend-design-system
reviewed: 2026-05-11T00:00:00Z
depth: standard
files_reviewed: 77
files_reviewed_list:
  - k8s/ingress/ingressroute-frontend.yaml
  - k8s/services/frontend-deployment.yaml
  - services/frontend/app/(auth)/login/page.tsx
  - services/frontend/app/(auth)/register/page.tsx
  - services/frontend/app/api/[...proxy]/route.ts
  - services/frontend/app/api/__tests__/proxy.test.ts
  - services/frontend/app/api/auth/login/route.ts
  - services/frontend/app/api/auth/logout/route.ts
  - services/frontend/app/api/auth/register/route.ts
  - services/frontend/app/globals.css
  - services/frontend/app/inbox/page.tsx
  - services/frontend/app/layout.tsx
  - services/frontend/app/middleware.ts
  - services/frontend/app/page.tsx
  - services/frontend/app/r/[community]/comments/[postId]/page.tsx
  - services/frontend/app/r/[community]/page.tsx
  - services/frontend/app/r/[community]/submit/page.tsx
  - services/frontend/app/search/page.tsx
  - services/frontend/app/u/[username]/page.tsx
  - services/frontend/components.json
  - services/frontend/components/auth/login-wall.tsx
  - services/frontend/components/comments/comment-form.tsx
  - services/frontend/components/comments/comment-node.tsx
  - services/frontend/components/comments/comment-thread.tsx
  - services/frontend/components/community/community-sidebar.tsx
  - services/frontend/components/editorial/__tests__/CommentThread.test.tsx
  - services/frontend/components/editorial/__tests__/FeedList.test.tsx
  - services/frontend/components/editorial/__tests__/HeroCard.test.tsx
  - services/frontend/components/editorial/__tests__/MarkdownBody.test.tsx
  - services/frontend/components/editorial/__tests__/design-tokens.test.tsx
  - services/frontend/components/feed/feed-list.tsx
  - services/frontend/components/feed/post-card-hero.tsx
  - services/frontend/components/feed/post-card.tsx
  - services/frontend/components/feed/sort-bar.tsx
  - services/frontend/components/inbox/inbox-conversation.tsx
  - services/frontend/components/layout/dark-mode-toggle.tsx
  - services/frontend/components/layout/navbar.tsx
  - services/frontend/components/media/image-uploader.tsx
  - services/frontend/components/media/link-preview-card.tsx
  - services/frontend/components/moderation/removed-placeholder.tsx
  - services/frontend/components/notifications/notification-bell.tsx
  - services/frontend/components/notifications/notification-list.tsx
  - services/frontend/components/post/post-body.tsx
  - services/frontend/components/profile/profile-header.tsx
  - services/frontend/components/providers.tsx
  - services/frontend/components/search/search-bar.tsx
  - services/frontend/components/search/search-results.tsx
  - services/frontend/components/ui/alert.tsx
  - services/frontend/components/ui/avatar.tsx
  - services/frontend/components/ui/badge.tsx
  - services/frontend/components/ui/button.tsx
  - services/frontend/components/ui/card.tsx
  - services/frontend/components/ui/dialog.tsx
  - services/frontend/components/ui/dropdown-menu.tsx
  - services/frontend/components/ui/editorial-rule.tsx
  - services/frontend/components/ui/input.tsx
  - services/frontend/components/ui/label.tsx
  - services/frontend/components/ui/progress.tsx
  - services/frontend/components/ui/scroll-area.tsx
  - services/frontend/components/ui/select.tsx
  - services/frontend/components/ui/separator.tsx
  - services/frontend/components/ui/skeleton.tsx
  - services/frontend/components/ui/tabs.tsx
  - services/frontend/components/ui/textarea.tsx
  - services/frontend/components/ui/toast.tsx
  - services/frontend/components/vote/vote-strip.tsx
  - services/frontend/lib/api.ts
  - services/frontend/lib/auth.ts
  - services/frontend/lib/query-keys.ts
  - services/frontend/lib/springs.ts
  - services/frontend/lib/types.ts
  - services/frontend/lib/utils.ts
  - services/frontend/next.config.ts
  - services/frontend/package.json
  - services/frontend/postcss.config.mjs
  - services/frontend/tsconfig.json
  - services/frontend/vitest.config.ts
  - services/frontend/vitest.setup.ts
findings:
  critical: 7
  warning: 9
  info: 4
  total: 20
status: issues_found
---

# Phase 09: Code Review Report

**Reviewed:** 2026-05-11T00:00:00Z
**Depth:** standard
**Files Reviewed:** 77
**Status:** issues_found

## Summary

This phase delivers the Next.js frontend: App Router pages, BFF proxy pattern, auth cookie management, component library, and design system. The architecture is sound — the HttpOnly cookie BFF pattern is correctly implemented and the proxy path-traversal guard works as designed. However, several correctness bugs and security gaps undermine the implementation:

- The submit page `params` extraction pattern is broken under SSR and race-conditions
- Middleware auth bypass via path-prefix collision allows unauthenticated access to protected routes
- The inbox page hardcodes `currentUserId = ''`, making all messages appear as "received" regardless of who sent them
- The login handler forwards the entire unvalidated request body to the backend, enabling request-body injection
- The `useLoginWall` hook defines `LoginWallDialog` as an inner function component, causing remounts on every render and breaking React hook rules
- The community page uses a local `BACKEND_URL` fallback (`localhost:8080`) that diverges from the module-level default (`http://traefik`)
- The K8s IngressRoute exposes the frontend only on the `web` (HTTP) entrypoint with no TLS/HTTPS route

---

## Critical Issues

### CR-01: Middleware Auth Bypass via Path-Prefix Collision

**File:** `services/frontend/app/middleware.ts:31`
**Issue:** The public path list includes `/api/users` and `/api/communities`. The check is `path.startsWith(p)`, so `/api/users/me/settings` (a protected endpoint) is treated as public because it starts with `/api/users`. Any path under a prefix listed as public bypasses the auth guard. For example, `/api/users/<id>/admin` would be treated as public. The intent is only to allow exact public API routes, but prefix matching overapproximates.

The same issue applies to `/r/` and `/u/` — those are intentionally public. But `/api/search`, `/api/users`, `/api/communities` as prefix matches mean that backend routes added under those namespaces in the future will silently be public.

**Fix:**
```typescript
// Use exact matches for API paths; use prefix only where truly intended
const PUBLIC_PATH_PREFIXES = ['/', '/login', '/register', '/r/', '/u/', '/search']
const PUBLIC_API_EXACT = new Set([
  '/api/auth/login',
  '/api/auth/register',
  '/api/auth/logout',
  '/api/search',
  '/api/users',
  '/api/communities',
])

const isPublic =
  PUBLIC_PATH_PREFIXES.some((p) => path.startsWith(p)) ||
  PUBLIC_API_EXACT.has(path)
```
Or, more robustly, scope each entry to a precise depth rather than a blanket prefix.

---

### CR-02: Request Body Injection in Login and Register Route Handlers

**File:** `services/frontend/app/api/auth/login/route.ts:14-19`
**File:** `services/frontend/app/api/auth/register/route.ts:16-19`
**Issue:** The route handlers call `request.json()` and then `JSON.stringify(body)` the result verbatim when forwarding to the backend. There is no validation or allowlist of which fields are forwarded. A client can inject arbitrary JSON fields (e.g., `is_admin: true`, `role: "moderator"`, or fields that trigger backend parsing quirks). For login, the backend likely only reads `email`/`password`, but for registration the additional `username` field is also present — and any attacker-supplied extra fields pass through unfiltered. This is a prototype-pollution-adjacent forwarding risk.

**Fix:**
```typescript
// login/route.ts — extract only known fields before forwarding
const { email, password } = await request.json()
if (typeof email !== 'string' || typeof password !== 'string') {
  return NextResponse.json({ error: 'Invalid request.' }, { status: 400 })
}
const backendRes = await fetch(`${BACKEND_URL}/api/auth/login`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ email, password }),
})
```

---

### CR-03: Broken Community Extraction in Submit Page (Race Condition + SSR Failure)

**File:** `services/frontend/app/r/[community]/submit/page.tsx:53-65`
**Issue:** The page is a `'use client'` component that receives `params: Promise<{ community: string }>` but never awaits or reads from it. Instead, it reads `community` from `window.location.pathname` at render time with an `if (!community && typeof window !== 'undefined')` guard. This pattern is broken in two ways:

1. **SSR**: `window` is undefined during SSR, so `community` remains `''` on the server render. The breadcrumb renders as `r/[community]` which links to `/r/[community]` — a broken route.
2. **Race condition / React rules violation**: Calling `setCommunity(...)` during the render body (not in an effect) violates React's rules. It will trigger an immediate re-render that can cause infinite re-render loops in strict mode, and it reads mutable `window.location` rather than the stable `params` prop.

For client components in Next.js App Router, use `React.use(params)` to unwrap the Promise synchronously:

**Fix:**
```typescript
import { use } from 'react'

export default function SubmitPage({ params }: PageProps) {
  const { community } = use(params)  // React.use() unwraps Promise synchronously in client components
  // ... rest of component, no window.location.pathname hack needed
}
```

---

### CR-04: `currentUserId` Hardcoded to Empty String in Inbox

**File:** `services/frontend/app/inbox/page.tsx:131`
**Issue:** `const currentUserId = ''` is hardcoded. `InboxConversation` uses `message.senderId === currentUserId` to determine alignment (sent vs received). With an empty string, every message renders as "received" (left-aligned), even messages the current user sent. Users cannot distinguish their own messages from others' messages. The comment says "in production, get from session" — but this is the production code.

**Fix:** Fetch the current user's ID from the session. The `/api/auth/me` endpoint exists for this purpose. Add a `useQuery` for the current user at the top of `InboxPage`:
```typescript
const { data: meData } = useQuery({
  queryKey: userKeys.me(),
  queryFn: () => apiFetch<{ id: string; username: string }>('/auth/me'),
})
const currentUserId = meData?.id ?? ''
```

---

### CR-05: Link Post URLs Rendered Without Protocol Validation (Open Redirect / XSS via href)

**File:** `services/frontend/app/r/[community]/comments/[postId]/page.tsx:200-214`
**File:** `services/frontend/components/media/link-preview-card.tsx:29`
**Issue:** The `url` field from the backend is placed directly in `href={postData.url}` (post detail) and `href={url}` (LinkPreviewCard) without validating the protocol. A malicious actor who submits a post with `url: "javascript:alert(1)"` or `url: "data:text/html,..."` will have that URL rendered as a clickable link. Even though the link validates as a URL via Zod in the submit form (`z.string().url()`), the stored backend value is displayed without re-validation, and a compromised or directly-called backend could deliver arbitrary values.

**Fix:** Validate the URL protocol before rendering:
```typescript
function isSafeUrl(url: string): boolean {
  try {
    const parsed = new URL(url)
    return parsed.protocol === 'https:' || parsed.protocol === 'http:'
  } catch {
    return false
  }
}
// Then: href={isSafeUrl(postData.url) ? postData.url : '#'}
```

---

### CR-06: `NEXT_PUBLIC_API_URL` Set to Internal Cluster URL in K8s Deployment

**File:** `k8s/services/frontend-deployment.yaml:28`
**Issue:** `NEXT_PUBLIC_API_URL` is set to `http://traefik.traefik.svc.cluster.local`. Any environment variable prefixed with `NEXT_PUBLIC_` is inlined into client-side JavaScript bundles at build time and is visible to end users in the browser. Exposing the internal Kubernetes cluster service URL in client-side code leaks infrastructure topology. The client-side code should use a relative URL (e.g., `/api`) — it should never need the internal cluster address. `BACKEND_URL` (no NEXT_PUBLIC prefix) is the correct pattern for server-side proxy use, and it is already set correctly on line 26.

**Fix:** Remove the `NEXT_PUBLIC_API_URL` env var from the deployment manifest. Clients should use relative paths through the Next.js BFF proxy; no client-visible backend URL is needed. If a public-facing base URL is genuinely required, use the externally-reachable Traefik hostname, not the cluster-internal one.

---

### CR-07: `useLoginWall` Defines `LoginWallDialog` as Inner Function Component

**File:** `services/frontend/components/auth/login-wall.tsx:59`
**Issue:** `LoginWallDialog` is defined as a function component _inside_ `useLoginWall` on every invocation of the hook. React will treat a new function reference as a new component type on every render of the parent, causing the dialog to unmount and remount on every state change. More critically, hooks called inside `LoginWallDialog` (useState for `serverError`/`isPending`, useForm) will have their state destroyed on every parent re-render. This means the form state will reset whenever the parent component re-renders (e.g., when `isOpen` changes). This violates React's rules of hooks (hooks must not be called inside components defined inside other components at runtime).

**Fix:** Move `LoginWallDialog` out of the hook body to module scope, and pass `isOpen`/`setIsOpen`/`pendingCallback`/`setPendingCallback`/`setIsAuthenticated` as props:
```typescript
// Module-level component
function LoginWallDialog({ isOpen, setIsOpen, onSuccess }: LoginWallDialogProps) { ... }

// Hook returns just the control surface
export function useLoginWall() {
  const [isOpen, setIsOpen] = useState(false)
  // ...
  return { requireAuth, isOpen, setIsOpen, LoginWallDialog }
}
```

---

## Warnings

### WR-01: Community Page Uses a Different `BACKEND_URL` Default Than the Rest of the App

**File:** `services/frontend/app/r/[community]/page.tsx:9`
**Issue:** This file declares a local `const BACKEND_URL = process.env.BACKEND_URL ?? 'http://localhost:8080'`. The rest of the app (`lib/api.ts:12`) uses `process.env.BACKEND_URL ?? 'http://traefik:80'`. The two fallbacks differ: `localhost:8080` vs `http://traefik`. If `BACKEND_URL` is unset (e.g., in a local dev environment without Docker), the community page will try `localhost:8080` while all other server fetches go to `http://traefik`, causing a confusing split-brain failure.

**Fix:** Remove the local declaration and import `BACKEND_URL` from `@/lib/api`:
```typescript
import { BACKEND_URL } from '@/lib/api'
```

---

### WR-02: K8s IngressRoute Only Exposes `web` (HTTP) — No TLS Route

**File:** `k8s/ingress/ingressroute-frontend.yaml:7-8`
**Issue:** The IngressRoute only listens on the `web` entrypoint (HTTP port 80). There is no `websecure` entrypoint route and no HTTP→HTTPS redirect. A production Kubernetes deployment serving user auth cookies over plain HTTP is a security concern: the session cookie has `secure: process.env.NODE_ENV === 'production'` set in the auth handlers (which is correct), but if Traefik serves the app on HTTP, the `secure` flag means the cookie is _never set_ in the browser. This means auth is silently broken in production K8s even though it works in dev.

**Fix:** Add a `websecure` entrypoint route with a TLS section, and add an HTTP→HTTPS redirect middleware on the `web` entrypoint:
```yaml
spec:
  entryPoints:
    - websecure
  routes:
  - match: PathPrefix(`/`)
    kind: Rule
    priority: 1
    services:
    - name: frontend
      port: 3000
  tls:
    certResolver: letsencrypt
```

---

### WR-03: Proxy Strips All Response Headers — Breaks Content-Type for Non-JSON Responses

**File:** `services/frontend/app/api/[...proxy]/route.ts:51-57`
**Issue:** The proxy response only forwards `Content-Type` — all other backend response headers are discarded. This silently breaks:
- Pagination cursors or rate-limit info delivered via custom headers
- Cache-control directives from the backend
- `Location` headers for 3xx redirects (the proxy returns the 3xx status but without `Location`, the browser won't redirect)
- `X-Request-Id` or tracing headers needed for debugging

**Fix:** Forward all safe response headers rather than reconstructing only `Content-Type`:
```typescript
const forwardHeaders = new Headers()
response.headers.forEach((value, key) => {
  // Exclude hop-by-hop headers
  const skip = ['transfer-encoding', 'connection', 'keep-alive', 'set-cookie']
  if (!skip.includes(key.toLowerCase())) {
    forwardHeaders.set(key, value)
  }
})
return new NextResponse(response.body, {
  status: response.status,
  headers: forwardHeaders,
})
```

---

### WR-04: K8s Deployment Missing `imagePullPolicy` and Uses `:latest` Tag

**File:** `k8s/services/frontend-deployment.yaml:20`
**Issue:** The image is `reddit-clone/frontend:latest`. In Kubernetes, the default `imagePullPolicy` for `:latest` is `Always`, which means every pod restart triggers a pull — but there is no guarantee the "latest" tag points to the expected version. If the image registry is unavailable, the pod cannot start. Using a mutable tag in production also makes rollback impossible.

**Fix:** Pin to a versioned tag (e.g., a git SHA) and set `imagePullPolicy: IfNotPresent` for local development, or `Always` with a pinned digest for production:
```yaml
image: reddit-clone/frontend:sha-abc1234
imagePullPolicy: IfNotPresent
```

---

### WR-05: K8s Deployment Missing Liveness/Readiness Probe for API Endpoint, Not Just `/`

**File:** `k8s/services/frontend-deployment.yaml:38-49`
**Issue:** Both liveness and readiness probes hit `/` (the homepage). For a Next.js App Router app with server-side rendering, the homepage may render 200 even when the BFF proxy is broken (e.g., `BACKEND_URL` unreachable) because the homepage (`app/page.tsx`) is a fully static component that makes no backend calls. A pod could appear "ready" while all backend-dependent pages return 500.

**Fix:** Create a dedicated health endpoint (e.g., `/api/health`) that checks backend reachability, or at minimum probe a page that makes a backend call. A simple approach is a Next.js Route Handler at `/api/health` that returns `{ status: 'ok' }`.

---

### WR-06: `formatRelativeTime` Duplicated in Three Files

**File:** `services/frontend/app/r/[community]/comments/[postId]/page.tsx:310-326`
**File:** `services/frontend/components/comments/comment-node.tsx:133-149`
**File:** `services/frontend/lib/utils.ts:12-30`
**Issue:** `formatRelativeTime` is implemented three times. The version in `lib/utils.ts` uses `Intl.RelativeTimeFormat` (correct, locale-aware). The two inline copies use string template literals without `Intl`. The inline versions produce different output ("2 days ago" vs "2 days ago" via Intl — subtle differences exist for edge cases like "yesterday" vs "1 day ago"). This creates inconsistent UI output and makes future fixes require three edits.

**Fix:** Delete the inline implementations and import from `@/lib/utils`:
```typescript
import { formatRelativeTime } from '@/lib/utils'
```

---

### WR-07: `communityDisplay` Fallback `'[community]'` Creates a Broken Breadcrumb Link

**File:** `services/frontend/app/r/[community]/submit/page.tsx:158`
**Issue:** When `community` is still `''` (which it is on SSR and initial render before `window.location` is read), `communityDisplay` becomes `'[community]'`. The breadcrumb renders `<Link href="/r/[community]">r/[community]</Link>`. This is a broken route — clicking it navigates to the literal path `/r/[community]` which will 404 (since that is a Next.js dynamic route segment placeholder, not a real community slug). This surfaces to users momentarily on every page load.

This is a direct consequence of CR-03 but is a distinct user-visible behavior even if CR-03 is partially addressed without a full fix.

**Fix:** Resolved entirely by fixing CR-03. With `community` always populated from `React.use(params)`, `communityDisplay` is never needed.

---

### WR-08: Optimistic Vote Score Calculation Is Stale-Closure Dependent

**File:** `services/frontend/components/vote/vote-strip.tsx:62-68`
**Issue:** The score delta calculation in `onMutate` reads from `optimisticScore` and `optimisticVote` state values captured at the time `onMutate` is called, but the rollback in `onError` restores `previousScore`/`previousVote` which were also captured at that moment. If two votes are fired in rapid succession (e.g., user clicks up then immediately clicks down before the first mutation settles), the second mutation's `onMutate` reads the optimistic score from the first mutation, but `onError` for the second rolls back to the state before the second mutation — which is already the first mutation's optimistic state, not the true server state. The result is a wrong score displayed until the next `invalidateQueries` resolves.

**Fix:** Use `useRef` for the canonical "last-known server score" and only apply deltas relative to the last server-confirmed value:
```typescript
const serverScore = React.useRef(initialScore)
const serverVote = React.useRef<1 | -1 | 0>((initialVote as 1 | -1 | 0) ?? 0)
// In onSettled: update serverScore.current / serverVote.current from query cache
// In onError: reset to serverScore.current / serverVote.current
```

---

### WR-09: All Proxy Test Cases Are Stub `expect(true).toBe(true)` — No Real Coverage

**File:** `services/frontend/app/api/__tests__/proxy.test.ts:4-20`
**File:** `services/frontend/components/editorial/__tests__/design-tokens.test.tsx:4-12`
**Issue:** The proxy test file has four test cases, all asserting `expect(true).toBe(true)` with a comment "Wave 0 stub: will test ... in Plan 02". These are passing tests that assert nothing. They create a false sense of test coverage for the most security-critical code in the codebase (the BFF proxy that injects auth tokens). The design-tokens test file has the same pattern. The test suite will report 100% pass rate even though the proxy's path-traversal guard, token injection, and cookie-setting behavior are completely untested.

**Fix:** Replace stubs with real tests using MSW to mock `fetch`. At minimum:
- Test that a non-`/api/*` path returns 400
- Test that a valid path without a session cookie omits the Authorization header
- Test that a valid path with a session cookie adds `Authorization: Bearer <token>`
- Test that login sets the HttpOnly cookie and does not return the token in the body

---

## Info

### IN-01: Search Page Renders Skeleton Placeholders When No Query Is Present

**File:** `services/frontend/app/search/page.tsx:106-119`
**Issue:** When the user navigates to `/search` without a `q` parameter, the page renders five skeleton loading cards (lines 106-119) instead of a clean empty state or search prompt. These skeletons imply content is loading, but no fetch is in progress. The user sees a confusing "loading" state that never resolves.

**Fix:** Replace the no-query path with a help prompt: "Enter a search term above to find posts and communities."

---

### IN-02: `communityDisplay` Comment Says "future update" in Production Code

**File:** `services/frontend/app/r/[community]/comments/[postId]/page.tsx:297-299`
**Issue:** The sidebar on the post detail page contains `<p>Community sidebar will be loaded in a future update.</p>`. This placeholder is rendered in production code with no TODO/issue tracking reference.

**Fix:** Either implement the community sidebar (using the existing `CommunitySidebar` component) or remove the sidebar column from the layout until it is ready.

---

### IN-03: `_postQueryKey` Is Assigned but Never Used

**File:** `services/frontend/app/r/[community]/comments/[postId]/page.tsx:113`
**Issue:** `const _postQueryKey = postKeys.detail(postId)` is computed and immediately abandoned. The leading underscore signals intent to suppress TypeScript's unused variable warning, but the value is never consumed. The import of `postKeys` from `@/lib/query-keys` is also only serving this dead assignment.

**Fix:** Remove both the assignment and the `postKeys` import.

---

### IN-04: `ogImage` in `LinkPreviewCard` Uses a Plain `<img>` Tag Bypassing Next.js Image Optimization

**File:** `services/frontend/components/media/link-preview-card.tsx:37-42`
**Issue:** The OG image uses `// eslint-disable-next-line @next/next/no-img-element` to silence the Next.js lint rule that recommends using the `<Image>` component. The comment acknowledges the lint rule was deliberately bypassed. OG images come from arbitrary external URLs and therefore cannot be listed in `next.config.ts`'s `remotePatterns`. The `<img>` tag is acceptable here, but the XSS surface is the `src` attribute value — OG image URLs come from the backend (not validated client-side). If the backend stores a `data:` or `javascript:` URI as an OG image URL, it would be set as the `src`.

**Fix:** Validate the OG image URL protocol before rendering:
```typescript
const safeOgImage = ogImage && /^https?:\/\//.test(ogImage) ? ogImage : undefined
```

---

_Reviewed: 2026-05-11T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
