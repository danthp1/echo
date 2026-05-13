---
phase: 11-home-feed
plan: "01"
subsystem: frontend
tags: [components, feed, home-page, framer-motion, server-components]
dependency_graph:
  requires: []
  provides:
    - HomeHeroCard component (services/frontend/components/feed/home-hero-card.tsx)
    - TrendingDiscussionCard component (services/frontend/components/feed/trending-discussion-card.tsx)
    - HomeBentoGrid component (services/frontend/components/feed/home-bento-grid.tsx)
  affects:
    - services/frontend/app/page.tsx (consumed in Plan 11-02)
tech_stack:
  added: []
  patterns:
    - Server Component pattern (no 'use client') for HomeHeroCard and TrendingDiscussionCard
    - Client Component pattern ('use client') for HomeBentoGrid using Framer Motion
    - feedListVariants/feedItemVariants stagger animations from @/lib/springs
    - Plain <img> for mixed-origin imageUrl (avoids Next.js Image hostname restriction)
    - Inline private components (SecondaryThreadCard, CuratedCard) within HomeBentoGrid
key_files:
  created:
    - services/frontend/components/feed/home-hero-card.tsx
    - services/frontend/components/feed/trending-discussion-card.tsx
    - services/frontend/components/feed/home-bento-grid.tsx
    - services/frontend/components/feed/__tests__/home-hero-card.test.tsx
    - services/frontend/components/feed/__tests__/trending-discussion-card.test.tsx
    - services/frontend/components/feed/__tests__/home-bento-grid.test.tsx
    - services/frontend/components/feed/__tests__/post-card.test.tsx
  modified: []
decisions:
  - "HomeHeroCard and TrendingDiscussionCard are Server Components — no hooks or event handlers requiring hydration in Phase 11"
  - "Plain <img> used instead of Next.js <Image> for hero card — imageUrl may come from non-MinIO OGP sources not in remotePatterns"
  - "SecondaryThreadCard and CuratedCard are inline private functions in home-bento-grid.tsx — no separate files per UI-SPEC"
  - "HomeBentoGrid wraps all motion.* usage as 'use client' client component — Server Component app/page.tsx passes Post[] as props"
metrics:
  duration: "~5 min"
  completed: "2026-05-13"
  tasks_completed: 3
  files_created: 7
  files_modified: 0
---

# Phase 11 Plan 01: Home Feed Components Summary

**One-liner:** Three editorial home feed components — HomeHeroCard (image-top Server Component), TrendingDiscussionCard (blue-accented Server Component), and HomeBentoGrid (Client Component with Framer Motion 12-col bento layout).

---

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| Wave 0 | Unit test stubs for Phase 11 feed components | d1e2eba | `__tests__/home-hero-card.test.tsx`, `__tests__/trending-discussion-card.test.tsx`, `__tests__/home-bento-grid.test.tsx`, `__tests__/post-card.test.tsx` |
| Task 1 | HomeHeroCard and TrendingDiscussionCard Server Components | 03f3388 | `home-hero-card.tsx`, `trending-discussion-card.tsx` |
| Task 2 | HomeBentoGrid Client Component with Framer Motion animations | cd8a99d | `home-bento-grid.tsx` |

---

## What Was Built

### Wave 0: Test Stubs
Created four `it.todo` test stub files in `services/frontend/components/feed/__tests__/` covering UI-FEED-01 through UI-FEED-04. These scaffold the test structure for the vitest runner. The 23 todo items appear in the test output and will be filled in when components are stable.

### Task 1: HomeHeroCard
Server Component at `services/frontend/components/feed/home-hero-card.tsx`:
- Image-top layout with `h-64 md:h-80` fixed height and `group-hover:scale-105` transition
- Plain `<img>` tag (not Next.js `<Image>`) to support non-MinIO OGP imageUrl sources
- Category pill: `bg-primary text-primary-foreground uppercase rounded-full` — community name with leading `r/` stripped and first letter capitalized
- Read-time computed as `Math.ceil(wordCount / 200)` with 2-min default for posts without body
- Title: `text-[32px] font-display font-bold` Playfair Display with `group-hover:text-primary`
- Excerpt: `post.body?.slice(0, 200)` with `line-clamp-3`
- Author row: initials avatar `div.w-8.h-8.rounded-full.bg-muted` + `u/{author}` label
- Static Bookmark button with `aria-label="Bookmark post"` (no API call in Phase 11)

### Task 1: TrendingDiscussionCard
Server Component at `services/frontend/components/feed/trending-discussion-card.tsx`:
- Blue background `bg-[#E6EBFF] border border-[#0033ff]` matching mock exactly
- Decorative Lucide `Zap` icon absolute-positioned at top-right: `opacity-10 group-hover:opacity-20`
- "Trending Discussion" label in `text-label-caps text-primary uppercase tracking-widest`
- Title: `text-[24px] font-display font-bold` with `group-hover:text-primary`
- Avatar stack: 3 placeholder `div.w-6.h-6.rounded-full.bg-muted.border-2.border-[#E6EBFF]`
- Participant count: `+{post.commentCount} participating`
- "Join Thread" link with Lucide `ArrowRight` icon

### Task 2: HomeBentoGrid
Client Component at `services/frontend/components/feed/home-bento-grid.tsx`:
- `'use client'` — required for Framer Motion `motion.*` elements
- Imports `feedListVariants` and `feedItemVariants` from `@/lib/springs` (exact same pattern as `feed-list.tsx`)
- 12-column bento layout: `grid-cols-12` with hero at `md:col-span-8` and sidebar at `md:col-span-4`
- Post assignment: `heroPost = posts[0]`, `trendingPost = posts[1]`, `secondaryPost = posts[2]`, `curatedPosts = posts[3-4]`
- Sidebar renders `TrendingDiscussionCard` + `SecondaryThreadCard` (inline private component)
- Hairline divider `<hr className="border-border my-8">` before Curated Signals section
- Curated Signals: `h3.text-headline.font-display` heading + `grid-cols-3` card grid
- `CuratedCard` inline private component: `h-48` image, category label, `text-[20px]` title, `text-[15px]` excerpt
- Empty state: "Nothing yet." heading + "Be the first to post in any community." body

---

## Deviations from Plan

None — plan executed exactly as written.

---

## Known Stubs

None — all components render real post data. The "placeholder" comment in `home-bento-grid.tsx` (line 131) is a structural comment for the image/empty-placeholder conditional branch, not a stub.

The avatar stack in `TrendingDiscussionCard` intentionally uses placeholder `div` elements (not real user avatars) per UI-SPEC §4: "show placeholders always in Phase 11." This is by design, not a stub.

---

## Threat Flags

No new threat surface introduced. All items in the plan's `<threat_model>` were reviewed:
- T-11-01 (HomeHeroCard `<img src={post.imageUrl}>`): accepted as per threat register
- T-11-02 (HomeBentoGrid post data from server-side fetch): accepted as per threat register

---

## Self-Check: PASSED

- [x] `services/frontend/components/feed/home-hero-card.tsx` — exists ✓
- [x] `services/frontend/components/feed/trending-discussion-card.tsx` — exists ✓
- [x] `services/frontend/components/feed/home-bento-grid.tsx` — exists ✓
- [x] `services/frontend/components/feed/__tests__/home-hero-card.test.tsx` — exists ✓
- [x] `services/frontend/components/feed/__tests__/trending-discussion-card.test.tsx` — exists ✓
- [x] `services/frontend/components/feed/__tests__/home-bento-grid.test.tsx` — exists ✓
- [x] `services/frontend/components/feed/__tests__/post-card.test.tsx` — exists ✓
- [x] Commits d1e2eba, 03f3388, cd8a99d — all exist in git log ✓
- [x] TypeScript: no errors in new component files (verified via main repo tsc) ✓
