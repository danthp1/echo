---
phase: 11-home-feed
plan: "02"
subsystem: frontend
tags: [pages, feed, server-components, live-data, editorial-echo]
dependency_graph:
  requires:
    - 11-01 (HomeBentoGrid component)
  provides:
    - Live home page with HomeBentoGrid and server-side fetch
    - Live popular page with FeedList sort=hot
    - Live all-posts page with SortBar and sort/range searchParams
    - PostCard category label (r/{community})
    - FeedList optional emptyHeading/emptyBody props
  affects:
    - services/frontend/app/page.tsx
    - services/frontend/app/popular/page.tsx
    - services/frontend/app/all/page.tsx
    - services/frontend/components/feed/post-card.tsx
    - services/frontend/components/feed/feed-list.tsx
tech_stack:
  added: []
  patterns:
    - Server Component SSR fetch pattern with fetchWithAuth and next/headers cookies
    - Graceful degradation — catch block is no-op, empty PostsPage on backend error
    - searchParams Promise<{ sort?: string; range?: string }> for App Router page props
    - URLSearchParams construction for dynamic API query parameters
    - Optional prop with default values pattern for FeedList empty state copy
key_files:
  created:
    - services/frontend/app/popular/page.tsx
    - services/frontend/app/all/page.tsx
  modified:
    - services/frontend/app/page.tsx
    - services/frontend/components/feed/post-card.tsx
    - services/frontend/components/feed/feed-list.tsx
decisions:
  - "fetchWithAuth inlined in each Server Component page (not shared utility) — matches existing pattern in community page"
  - "PostCard category label uses text-muted-foreground (not accent) per UI-SPEC §7 subordinate metadata rule"
  - "FeedList emptyHeading/emptyBody have backward-compatible defaults — existing community page usage unaffected"
metrics:
  duration: "~2 min"
  completed: "2026-05-13"
  tasks_completed: 2
  files_created: 2
  files_modified: 3
---

# Phase 11 Plan 02: Live Feed Pages Summary

**One-liner:** Three main feed pages rewritten from static stubs to live SSR Server Components fetching real post data from the backend, with PostCard category labels and FeedList configurable empty states.

---

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Rewrite app/page.tsx with live data fetch and HomeBentoGrid | e4b8b1c | `app/page.tsx` |
| 2 | Rewrite Popular and All pages + PostCard category label + FeedList empty state props | 8c5ccfa | `app/popular/page.tsx`, `app/all/page.tsx`, `components/feed/post-card.tsx`, `components/feed/feed-list.tsx` |

---

## What Was Built

### Task 1: Home Page (app/page.tsx)

Complete rewrite of the home page from a static editorial layout to a live Server Component:

- Removed all static data (`TRENDING_ITEMS`, `CURATED_ITEMS`, old JSX)
- Added `fetchWithAuth` pattern (copied from `app/r/[community]/page.tsx`) calling `${BACKEND_URL}/api/posts?sort=hot&limit=5`
- Graceful degradation: `try/catch` no-op — backend unreachable renders empty `HomeBentoGrid`
- Masthead: "Today's Edition" heading at `text-[40px] md:text-[64px]` with `border-b border-border pb-6 mb-12` hairline
- Metadata title updated to `'Editorial Echo'` (removed "The Daily Discourse")
- `HomeBentoGrid` receives `postsPage.posts` (the `Post[]` array)

### Task 2: Popular Page (app/popular/page.tsx)

New Server Component replacing the "Coming Soon" stub:

- Server-side fetch of `/api/posts?sort=hot&limit=20` with session cookie auth
- Renders `FeedList` with `community=""` and `sort="hot"` for global hot feed
- Custom empty state: "Nothing popular yet." / "Post something great and watch it rise."
- Metadata: `'Popular — Editorial Echo'`

### Task 2: All Posts Page (app/all/page.tsx)

New Server Component replacing the "Coming Soon" stub:

- Reads `sort` (default: `new`) and `range` (default: `week`) from `searchParams`
- Constructs `URLSearchParams` dynamically — adds `range` only when `sort === 'top'`
- Renders `SortBar` with current sort and range, then `FeedList` below
- Custom empty state: "Nothing here yet." / "All communities are quiet. Be the first to post."
- Metadata: `'All Posts — Editorial Echo'`
- T-11-03 mitigation: `sort` cast to `'hot' | 'new' | 'top'` union before passing to `SortBar`

### Task 2: PostCard Category Label

Added one JSX block immediately after `<div className="p-[var(--space-md)]">` and before the headline:

```tsx
{/* Category label — UI-FEED-04 */}
<p className="text-label-caps text-muted-foreground uppercase mb-1">
  r/{post.community}
</p>
```

Uses `text-muted-foreground` (gray), not `text-primary` (blue) — per UI-SPEC §7.

### Task 2: FeedList Optional Empty State Props

Added `emptyHeading?: string` and `emptyBody?: string` to `FeedListProps` interface with backward-compatible defaults:
- `emptyHeading` defaults to `'Nothing here yet.'`
- `emptyBody` defaults to `'Be the first to post in this community.'`

Existing community page usage unchanged — no defaults broken.

---

## Deviations from Plan

None — plan executed exactly as written.

---

## Known Stubs

None — all pages fetch live data. Empty states are intentional fallbacks for unreachable backend (portfolio demo pattern), not stubs.

---

## Threat Flags

No new threat surface beyond the plan's threat register. T-11-03 (searchParams sort/range tampering) mitigated by TypeScript union cast — invalid values produce empty FeedList results without crashing.

---

## Self-Check: PASSED

- [x] `services/frontend/app/page.tsx` — modified, live SSR + HomeBentoGrid ✓
- [x] `services/frontend/app/popular/page.tsx` — created, live FeedList ✓
- [x] `services/frontend/app/all/page.tsx` — created, live FeedList + SortBar ✓
- [x] `services/frontend/components/feed/post-card.tsx` — modified, category label added ✓
- [x] `services/frontend/components/feed/feed-list.tsx` — modified, emptyHeading/emptyBody props ✓
- [x] Commit e4b8b1c (Task 1) — exists in git log ✓
- [x] Commit 8c5ccfa (Task 2) — exists in git log ✓
- [x] TypeScript: no errors (npx tsc --noEmit passes) ✓
