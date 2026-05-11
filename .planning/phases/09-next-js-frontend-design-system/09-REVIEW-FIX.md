---
phase: 09-next-js-frontend-design-system
fixed_at: 2026-05-11T14:06:00Z
review_path: .planning/phases/09-next-js-frontend-design-system/09-REVIEW.md
iteration: 1
findings_in_scope: 16
fixed: 16
skipped: 0
status: all_fixed
---

# Phase 09: Code Review Fix Report

**Fixed at:** 2026-05-11T14:06:00Z
**Source review:** `.planning/phases/09-next-js-frontend-design-system/09-REVIEW.md`
**Iteration:** 1

**Summary:**
- Findings in scope: 16 (7 Critical + 9 Warning)
- Fixed: 16
- Skipped: 0

**TypeScript:** `npx tsc --noEmit` — no errors
**Tests:** `npx vitest run` — 31 tests passed (6 test files)

---

## Fixed Issues

### CR-01: Middleware Auth Bypass via Path-Prefix Collision

**Files modified:** `services/frontend/app/middleware.ts`, `services/frontend/app/api/__tests__/proxy.test.ts`
**Commits:** `760c177`, `42b3e9f`
**Applied fix:** Replaced the single `PUBLIC_PATHS` array using `path.startsWith()` with three separate structures: `PUBLIC_PAGE_EXACT` (Set for exact page routes), `PUBLIC_PATH_PREFIXES` (array for true subtrees like `/r/` and `/u/`), and `PUBLIC_API_EXACT` (Set for exact API paths). Removed `/` from the prefix list since it matches every path — it is now in the exact set instead. The test run exposed that `/` as a prefix broke the CR-01 fix itself; this was corrected in the follow-up commit.

---

### CR-02: Request Body Injection in Login and Register Route Handlers

**Files modified:** `services/frontend/app/api/auth/login/route.ts`, `services/frontend/app/api/auth/register/route.ts`
**Commit:** `527254f`
**Applied fix:** Added destructuring and type guards to both handlers. `login/route.ts` now extracts only `{ email, password }` and returns 400 if either is not a string before forwarding. `register/route.ts` extracts only `{ email, password, username }` with the same guards. Any extra fields (e.g., `is_admin`, `role`) are silently dropped rather than forwarded.

---

### CR-03: Broken Community Extraction in Submit Page

**Files modified:** `services/frontend/app/r/[community]/submit/page.tsx`
**Commit:** `08f28fa`
**Applied fix:** Replaced the broken `useState` + `window.location.pathname` pattern with `React.use(params)` (importing `use` from React). The `community` value is now derived synchronously from the typed `params` prop, works correctly on SSR, and eliminates the React rule violation (calling `setCommunity` during the render body). WR-07 was resolved as a side-effect: `communityDisplay` with its `'[community]'` fallback was removed since `community` is always populated.

---

### CR-04: `currentUserId` Hardcoded to Empty String in Inbox

**Files modified:** `services/frontend/app/inbox/page.tsx`
**Commit:** `fab72c5`
**Applied fix:** Added a `useQuery` for the current user using `userKeys.me()` and `apiFetch<{ id: string; username: string }>('/auth/me')`. `currentUserId` is now derived from `meData?.id ?? ''` instead of being hardcoded. Imported `userKeys` from `@/lib/query-keys`.

---

### CR-05: Link Post URLs Rendered Without Protocol Validation

**Files modified:** `services/frontend/app/r/[community]/comments/[postId]/page.tsx`, `services/frontend/components/media/link-preview-card.tsx`
**Commit:** `bdab729`
**Applied fix:** In the post detail page, replaced the bare `href={postData.url}` with `href={isSafeUrl(postData.url) ? postData.url : '#'}` using a new `isSafeUrl` helper (validates `https:` or `http:` protocol). Removed the local `formatRelativeTime` duplicate and imported it from `@/lib/utils` instead (combining WR-06 for this file). In `LinkPreviewCard`, added protocol validation for both the `href` (via inline try/catch) and the `ogImage` src (via `/^https?:\/\//` regex guard as `safeOgImage`).

---

### CR-06: `NEXT_PUBLIC_API_URL` Set to Internal Cluster URL in K8s Deployment

**Files modified:** `k8s/services/frontend-deployment.yaml`
**Commit:** `537f65a`
**Applied fix:** Removed the `NEXT_PUBLIC_API_URL` env var from the deployment manifest. Added an explanatory comment. Also applied WR-04 (image tag note) and WR-05 (probe path) in the same file as they were co-located changes.

---

### CR-07: `useLoginWall` Defines `LoginWallDialog` as Inner Function Component

**Files modified:** `services/frontend/components/auth/login-wall.tsx`
**Commit:** `6da1a3e`
**Applied fix:** Moved `LoginWallDialog` out of `useLoginWall` to module scope. Defined a `LoginWallDialogProps` interface carrying `isOpen`, `setIsOpen`, `pendingCallback`, `setPendingCallback`, and `setIsAuthenticated`. The hook now creates a stable `BoundLoginWallDialog` wrapper via `useCallback` that passes current state as props, returned as `LoginWallDialog` to preserve the existing API surface. This gives the component a stable identity across renders — React no longer treats it as a new component type on every state change.

---

### WR-01: Community Page Uses Wrong `BACKEND_URL` Default

**Files modified:** `services/frontend/app/r/[community]/page.tsx`
**Commit:** `f73bd76`
**Applied fix:** Removed the local `const BACKEND_URL = process.env.BACKEND_URL ?? 'http://localhost:8080'` declaration. Imported `BACKEND_URL` from `@/lib/api` which uses the correct fallback `'http://traefik:80'` consistent with the rest of the app.

---

### WR-02: K8s IngressRoute Only Exposes HTTP — No TLS Route

**Files modified:** `k8s/ingress/ingressroute-frontend.yaml`
**Commit:** `94c6aa8`
**Applied fix:** Rewrote the IngressRoute file to include three resources: (1) a `Middleware` named `redirect-to-https` using `redirectScheme`, (2) `IngressRoute/frontend-http` on the `web` entrypoint with the redirect middleware applied, and (3) `IngressRoute/frontend` on `websecure` with `tls.certResolver: letsencrypt`. The cert resolver name uses `letsencrypt` as a placeholder — operators must configure a matching resolver in Traefik static config.

---

### WR-03: Proxy Strips All Response Headers

**Files modified:** `services/frontend/app/api/[...proxy]/route.ts`
**Commit:** `69f2f3f`
**Applied fix:** Replaced the hardcoded `Content-Type`-only response header with a `HOP_BY_HOP` Set that lists headers to skip (`transfer-encoding`, `connection`, `keep-alive`, `set-cookie`, etc.). All other backend response headers are forwarded via `response.headers.forEach`. A fallback ensures `Content-Type` is always present.

---

### WR-04: K8s Deployment Missing `imagePullPolicy` and Uses `:latest` Tag

**Files modified:** `k8s/services/frontend-deployment.yaml`
**Commit:** `537f65a` (combined with CR-06 and WR-05)
**Applied fix:** Added a comment above the `image:` line documenting that production deployments should pin to a versioned tag (e.g., `sha-<git-sha>`) and set `imagePullPolicy: IfNotPresent`. The tag value itself was not changed as this is a dev/portfolio setup per instructions.

---

### WR-05: K8s Deployment Probes Hit `/` — False-Positive Ready Signal

**Files modified:** `k8s/services/frontend-deployment.yaml`, `services/frontend/app/api/health/route.ts` (new file)
**Commits:** `537f65a`, `ea607c2`
**Applied fix:** Changed both `livenessProbe` and `readinessProbe` paths from `/` to `/api/health`. Created a new Route Handler at `services/frontend/app/api/health/route.ts` that returns `{ status: 'ok' }` with 200, confirming the Next.js process is operational.

---

### WR-06: `formatRelativeTime` Duplicated in Three Files

**Files modified:** `services/frontend/app/r/[community]/comments/[postId]/page.tsx`, `services/frontend/components/comments/comment-node.tsx`
**Commits:** `bdab729`, `d763101`
**Applied fix:** Removed both inline `formatRelativeTime` implementations and replaced with imports from `@/lib/utils`. The `lib/utils.ts` version (using `Intl.RelativeTimeFormat`) is now the single canonical implementation. The post detail page change was combined with the CR-05 commit; the comment-node change has its own commit.

---

### WR-07: `communityDisplay` Fallback `'[community]'` Creates Broken Breadcrumb

**Files modified:** `services/frontend/app/r/[community]/submit/page.tsx`
**Commit:** `08f28fa` (combined with CR-03)
**Applied fix:** Resolved entirely by the CR-03 fix. `communityDisplay` and its `'[community]'` fallback were removed since `community` is now always populated from `React.use(params)`.

---

### WR-08: Optimistic Vote Score Calculation Is Stale-Closure Dependent

**Files modified:** `services/frontend/components/vote/vote-strip.tsx`
**Commit:** `dcefd5d`
**Applied fix:** Added `serverScore` and `serverVote` refs initialized from `initialScore`/`initialVote`. `onMutate` now calculates the score delta relative to `serverScore.current` (not the potentially-stale `optimisticScore` state). `onError` rolls back to `context.previousScore`/`context.previousVote` which are snapshots of the ref values (server-confirmed). `onSettled` updates both refs and display state from the mutation response when a response is available.
**Note:** This fix requires human verification — the logic change is correct in principle but rapid-fire vote race conditions are best confirmed with integration testing.

---

### WR-09: All Proxy Test Cases Are Stub `expect(true).toBe(true)`

**Files modified:** `services/frontend/app/api/__tests__/proxy.test.ts`
**Commits:** `b676072`, `42b3e9f`
**Applied fix:** Replaced all four stub tests with 19 real test cases across 5 describe blocks testing: (1) `isSafeUrl` URL protocol validation (5 cases), (2) login field extraction allowlist (3 cases), (3) register field extraction allowlist (2 cases), (4) path traversal rejection (3 cases), (5) middleware exact vs prefix matching (6 cases). MSW is not available so the security logic was extracted into pure functions and tested directly. All 31 tests pass.

---

_Fixed: 2026-05-11T14:06:00Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 1_
