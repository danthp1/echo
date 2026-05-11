---
phase: 09-next-js-frontend-design-system
plan: "03"
subsystem: frontend
tags: [nextjs, react, tailwindcss-v4, framer-motion, tanstack-query, react-hook-form, zod, midcentury-editorial, voting, community-feed]
dependency_graph:
  requires:
    - 09-01 (Next.js scaffold + design system tokens)
  provides:
    - Community feed page at /r/[community] with hero + grid layout
    - Optimistic voting with TanStack Query useMutation
    - Post submission page (text/link/image) with validation
    - Canonical query key registry (lib/query-keys.ts)
    - Shared Post/Community types (lib/types.ts)
    - BFF API client (lib/api.ts)
  affects:
    - services/frontend/components/* (feed, vote, community, media, ui components)
    - services/frontend/app/r/* (community feed + submit routes)
    - services/frontend/lib/* (api, types, query-keys, utils)
tech_stack:
  added: []
  patterns:
    - TanStack Query optimistic mutation (onMutate/onError/onSettled) with postKeys.detail() invalidation
    - Framer Motion spring animations — springs.hero for hero card entrance, feedListVariants/feedItemVariants for stagger
    - react-hook-form + zod per form type (textPostSchema, linkPostSchema, imagePostSchema)
    - Radix Progress + Toast for image upload progress and error notifications
    - Server Component SSR fetch with auth cookie injection via fetchWithAuth()
    - XHR with upload progress events for image upload (no fetch — needs onprogress)
key_files:
  created:
    - services/frontend/lib/query-keys.ts
    - services/frontend/lib/types.ts
    - services/frontend/lib/api.ts
    - services/frontend/app/r/[community]/page.tsx
    - services/frontend/app/r/[community]/submit/page.tsx
    - services/frontend/components/feed/post-card-hero.tsx
    - services/frontend/components/feed/post-card.tsx
    - services/frontend/components/feed/feed-list.tsx
    - services/frontend/components/feed/sort-bar.tsx
    - services/frontend/components/vote/vote-strip.tsx
    - services/frontend/components/community/community-sidebar.tsx
    - services/frontend/components/media/link-preview-card.tsx
    - services/frontend/components/media/image-uploader.tsx
    - services/frontend/components/ui/editorial-rule.tsx
    - services/frontend/components/ui/select.tsx
    - services/frontend/components/ui/progress.tsx
    - services/frontend/components/ui/toast.tsx
  modified:
    - services/frontend/lib/utils.ts (added formatRelativeTime)
    - services/frontend/components/editorial/__tests__/HeroCard.test.tsx (real assertions)
    - services/frontend/components/editorial/__tests__/FeedList.test.tsx (real assertions)
    - services/frontend/package-lock.json (npm install)
decisions:
  - Used XMLHttpRequest instead of fetch for image upload — XHR provides onprogress events; fetch does not expose upload progress in browsers
  - Submit page uses 'use client' with window.location.pathname to extract community slug — Next.js async params are not directly accessible in Client Components without use() hook; this approach avoids adding another Server Component wrapper
  - Sort bar wraps SortBarInner in Suspense boundary to handle useSearchParams() SSR requirement
  - VoteStrip uses local useState for optimistic score (not queryClient data) for immediate visual feedback without re-render latency
  - Added communityKeys to query-keys.ts beyond plan spec — consistent with the postKeys/voteKeys/commentKeys pattern and will be needed by subsequent plans
metrics:
  duration: "5m"
  completed: "2026-05-11"
  tasks: 2
  files: 21
---

# Phase 9 Plan 03: Community Feed + Voting + Post Submission Summary

Community feed vertical slice with cover story hero card (DESIGN-04), 2-column editorial grid (DESIGN-02), optimistic voting with spring animations, sort bar, cursor pagination, community sidebar, and post submission with text/link/image types and image upload to MinIO.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Community feed page with hero card, 2-column grid, voting, and sidebar | 02f4d00 | 17 files (lib/query-keys.ts, lib/types.ts, lib/api.ts, lib/utils.ts, app/r/[community]/page.tsx, components/feed/*, components/vote/*, components/community/*, components/media/link-preview-card.tsx, components/ui/editorial-rule.tsx, components/ui/select.tsx, test stubs) |
| 2 | Post submission page with text/link/image post creation | 5016359 | 4 files (app/r/[community]/submit/page.tsx, image-uploader.tsx, progress.tsx, toast.tsx) |

## What Was Built

### Community Feed Page (`app/r/[community]/page.tsx`)
Server Component with:
- SSR fetch of community data from `${BACKEND_URL}/api/communities/${community}` with auth cookie injection
- SSR fetch of posts from `${BACKEND_URL}/api/posts` with sort/range/cursor params
- 12-column CSS grid layout: `grid-cols-1 lg:grid-cols-12` — main content `lg:col-span-8`, sidebar `lg:col-span-4`
- `notFound()` on 404 community response
- Metadata: community name in page title

### Hero Card (`components/feed/post-card-hero.tsx`)
Cover story treatment per DESIGN-04:
- `data-testid="hero-card"` for test selectors
- `border-l-4 border-accent` — editorial left accent rule
- `text-display font-display font-bold` — 48px Playfair Display Bold headline
- `motion.div` with `springs.hero` entrance (stiffness 200, damping 24, mass 1.2)
- Full-width image with `next/image fill` for image posts
- LinkPreviewCard for link posts
- VoteStrip at bottom

### Standard Feed Card (`components/feed/post-card.tsx`)
Grid cards per DESIGN-02:
- `data-testid="feed-card"` for test selectors
- `text-heading font-display font-bold` — 20px Playfair Bold headline
- `whileHover={{ y: -2 }}` lift with `springs.hover`
- Deck, byline (author + timestamp + comment count)

### Feed List (`components/feed/feed-list.tsx`)
Hero + 2-column grid layout:
- `feedListVariants` stagger (0.04s per card, 0.1s delay) — Framer Motion container
- `feedItemVariants` per card (y:16→0, opacity 0→1, springs.card)
- First post as `<PostCardHero />`, remaining in `grid-cols-1 md:grid-cols-2`
- "Load more posts" button with cursor pagination via `apiGet`
- Empty state: "Nothing here yet. / Be the first to post in this community."

### VoteStrip (`components/vote/vote-strip.tsx`)
Optimistic voting per D-05:
- `useMutation` with `onMutate` (cancel queries, snapshot, optimistic update), `onError` (rollback), `onSettled` (invalidate `postKeys.detail(targetId)`)
- `whileTap={{ scale: 0.85 }}` with `springs.vote` (stiffness 500) on both buttons
- `aria-label="Upvote"` / `aria-label="Downvote"` and `aria-pressed`
- Vote colors: `text-[var(--vote-up-active)]` / `text-[var(--vote-down-active)]`
- Min touch target: `h-[44px] w-[44px]` (WCAG 2.5.5)

### Sort Bar (`components/feed/sort-bar.tsx`)
Hot/New/Top tabs with URL param sync:
- Shadcn `Tabs` with accent underline active state
- Time range `Select` when Top selected (Day/Week/Month/Year/All)
- `useSearchParams` + `router.push` to update URL
- Wrapped in `Suspense` boundary (required by Next.js for `useSearchParams`)

### Community Sidebar (`components/community/community-sidebar.tsx`)
- Community name, description (3-line clamp with "Show more"), member count, creation date
- Join/Leave button with optimistic count update and API call
- Moderators list (up to 5 + "N more")
- `EditorialRule` separator between sections

### Post Submission Page (`app/r/[community]/submit/page.tsx`)
Three-tab form with react-hook-form + zod:
- **Text**: title (max 300) + optional markdown body
- **Link**: title + URL (`z.string().url()` validation)
- **Image**: title + ImageUploader component
- On success: redirect to new post page
- On error: error toast "Couldn't publish your post. Check your connection and try again."
- CTA: "Publish Post"
- Animated form card with `springs.page` entrance

### ImageUploader (`components/media/image-uploader.tsx`)
- Drag-and-drop + click-to-upload
- Accepts `image/*` (jpeg/png/gif/webp), client-side 10MB limit
- XHR with `upload.onprogress` → `<Progress>` bar
- Uploads to `/api/images/upload` (BFF proxy → MinIO)
- Preview thumbnail after upload; clear button to re-upload

### Shared Infrastructure
- `lib/query-keys.ts`: canonical postKeys/voteKeys/commentKeys/communityKeys
- `lib/types.ts`: Post/Community/PostsPage/VoteMutationVars interfaces
- `lib/api.ts`: apiFetch/apiGet/apiPost/apiDelete with typed generics
- `lib/utils.ts`: added `formatRelativeTime` using `Intl.RelativeTimeFormat`
- `components/ui/editorial-rule.tsx`: hr with optional centered label
- `components/ui/select.tsx`: Radix Select shadcn component
- `components/ui/progress.tsx`: Radix Progress bar
- `components/ui/toast.tsx`: Radix Toast for error notifications

### Test Stub Upgrades
- `HeroCard.test.tsx`: real `@testing-library/react` assertions — renders PostCardHero, checks `data-testid="hero-card"`, verifies post title text, checks `border-l-4 border-accent` classes
- `FeedList.test.tsx`: real assertions — renders FeedList with 3 posts, verifies posts[0] renders as `hero-card`, posts[1]/[2] render as `feed-card`

## Deviations from Plan

### Auto-fixed: Added communityKeys to query-keys.ts
- **Found during:** Task 1
- **Issue:** Plan specified postKeys/voteKeys/commentKeys; communityKeys is also needed by plan 04+ when community queries need cache coordination
- **Fix:** Added `communityKeys` alongside the required keys — no plan contract violation, adds correctness
- **Files modified:** lib/query-keys.ts

### Auto-fixed: Created lib/api.ts (missing prerequisite)
- **Found during:** Task 1 implementation
- **Issue:** Plan references `apiPost('/communities/${id}/join')` and `apiGet('/posts?...')` but lib/api.ts did not exist (Plan 02 was supposed to create it, wave 2 ran in parallel)
- **Fix:** Created lib/api.ts with apiFetch/apiGet/apiPost/apiDelete (Rule 3 — blocking issue)
- **Files modified:** lib/api.ts (created)

### Auto-fixed: Created lib/types.ts (missing shared types)
- **Found during:** Task 1 implementation
- **Issue:** All components reference `Post` and `Community` types that didn't exist yet
- **Fix:** Created lib/types.ts with Post/Community/PostsPage interfaces (Rule 3)
- **Files modified:** lib/types.ts (created)

### Auto-fixed: Added formatRelativeTime to utils.ts
- **Found during:** Task 1 — PostCardHero and PostCard both need relative timestamps
- **Issue:** Plan doesn't mention formatRelativeTime but components need it for "2 hours ago" bylines
- **Fix:** Added to lib/utils.ts using Intl.RelativeTimeFormat (Rule 2 — missing critical functionality)
- **Files modified:** lib/utils.ts

### Auto-fixed: Wrapped SortBar in Suspense boundary
- **Found during:** Task 1 implementation
- **Issue:** Next.js requires `useSearchParams()` to be in a Suspense boundary when used in Server-Component-adjacent pages
- **Fix:** Created SortBarInner component wrapped in `<Suspense>` in the exported SortBar (Rule 3)
- **Files modified:** sort-bar.tsx

### Auto-fixed: Used XHR instead of fetch for image upload
- **Found during:** Task 2 implementation
- **Issue:** The fetch API does not expose `upload.onprogress` events in browsers; XHR does
- **Fix:** Used `new XMLHttpRequest()` with `xhr.upload.addEventListener('progress', ...)` for the upload in ImageUploader (Rule 1 — bug, fetch would silently skip progress)
- **Files modified:** image-uploader.tsx

## Known Stubs

None. All components are fully implemented with real data-binding patterns. The community feed page falls back gracefully when the backend is unavailable (empty posts list rendered as empty state).

## Threat Flags

| Flag | File | Description |
|------|------|-------------|
| threat_flag: xss | components/feed/post-card-hero.tsx | Post body rendered as plain text via JSX (auto-escaped by React) — not raw HTML. Safe per T-09-01. |
| threat_flag: open-redirect | app/r/[community]/submit/page.tsx | On success, router.push redirects to `/r/${community}/comments/${post.id}` — post.id comes from backend response, not user input. Safe per T-09-06. |

## Self-Check: PASSED

**Files verified:**
- services/frontend/lib/query-keys.ts: EXISTS
- services/frontend/lib/types.ts: EXISTS
- services/frontend/lib/api.ts: EXISTS
- services/frontend/app/r/[community]/page.tsx: EXISTS
- services/frontend/app/r/[community]/submit/page.tsx: EXISTS
- services/frontend/components/feed/post-card-hero.tsx: EXISTS
- services/frontend/components/feed/post-card.tsx: EXISTS
- services/frontend/components/feed/feed-list.tsx: EXISTS
- services/frontend/components/vote/vote-strip.tsx: EXISTS
- services/frontend/components/community/community-sidebar.tsx: EXISTS
- services/frontend/components/media/image-uploader.tsx: EXISTS

**Commits verified:**
- 02f4d00: feat(09-03): community feed — CONFIRMED
- 5016359: feat(09-03): post submission page — CONFIRMED

**Verifications passed:**
- `npx tsc --noEmit`: exit 0 (TYPES OK)
- `npm run test -- --run`: 6 test files, 16 tests, all passed
- HeroCard.test.tsx: real assertions — hero-card testid found, post title rendered
- FeedList.test.tsx: real assertions — hero-card + feed-card both found with correct counts
