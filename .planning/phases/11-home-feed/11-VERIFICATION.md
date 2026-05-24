---
phase: 11-home-feed
verified: 2026-05-13T22:30:00Z
status: human_needed
score: 9/9 must-haves verified
overrides_applied: 0
human_verification:
  - test: "Visual check — Home page hero card, trending sidebar, curated signals grid"
    expected: "Hero card (large image/placeholder, category pill, read-time, 32px Playfair title, excerpt, author avatar initials, bookmark button) renders in the left 8-column bento slot; TrendingDiscussionCard (blue #E6EBFF background with #0033ff border, Zap icon, participant count, Join Thread link) renders in right 4-column sidebar; Curated Signals grid appears below hairline divider when >= 4 posts exist — all with live data when backend is running"
    why_human: "Visual layout, responsive breakpoints, and Framer Motion stagger animations cannot be verified programmatically"
  - test: "Visual check — Popular page live feed"
    expected: "Popular page at /popular shows a FeedList with global hot-sorted posts (hero + 2-col grid), 'Nothing popular yet.' empty state when no posts, 'Popular — Editorial Echo' browser tab title"
    why_human: "Live SSR fetch requires running backend; empty-state copy and layout require visual confirmation"
  - test: "Visual check — All Posts page with SortBar"
    expected: "All Posts page at /all shows SortBar (hot/new/top buttons with range selector for top), FeedList updates when sort/range URL params change, 'All Posts — Editorial Echo' browser tab title, empty state 'Nothing here yet.' when no posts"
    why_human: "SortBar interaction and URL-param-driven re-fetch require browser testing; cannot verify param-driven refetch programmatically without running the app"
  - test: "Visual check — PostCard category label on community pages and /all feed"
    expected: "Every PostCard in any feed shows 'r/{community}' in label-caps style (small-caps uppercase) using text-muted-foreground (gray, NOT blue/accent) immediately above the Playfair Display title"
    why_human: "Visual typography appearance (label-caps rendering, muted color vs accent) requires browser confirmation"
---

# Phase 11: Home Feed Verification Report

**Phase Goal:** The home page presents content in the Soft Precision editorial magazine layout — a hero card, trending sidebar, and curated signals grid are all visible and populated with live data
**Verified:** 2026-05-13T22:30:00Z
**Status:** human_needed
**Re-verification:** No — initial verification

---

## Goal Achievement

### Observable Truths

All 9 must-have truths from the three PLANs, plus the 4 ROADMAP Success Criteria, are verified in the codebase. The phase goal is substantively achieved. Human verification is required only for visual/interactive confirmation.

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | HomeHeroCard renders large image, category pill, read-time, Playfair title, excerpt, author avatar, and bookmark button | VERIFIED | `home-hero-card.tsx`: `h-64 md:h-80` image div, `bg-primary text-primary-foreground text-label-caps uppercase px-3 py-1 rounded-full` pill, `{readTime} min read`, `text-[32px] font-display font-bold`, `excerpt = post.body?.slice(0, 200)`, author initials avatar + `u/{post.author}`, `aria-label="Bookmark post"` button — all present |
| 2 | TrendingDiscussionCard renders blue-background card with Zap icon, participant count, avatar stack, and Join Thread link | VERIFIED | `trending-discussion-card.tsx`: `bg-[#E6EBFF] border border-[#0033ff]`, `<Zap>` icon absolute-positioned, `+{post.commentCount} participating`, 3-div avatar stack, `Join Thread` Link with `<ArrowRight>` |
| 3 | HomeBentoGrid renders bento grid with hero (col-span-8), sidebar (col-span-4), hairline divider, and curated signals section | VERIFIED | `home-bento-grid.tsx`: `md:col-span-8` hero, `md:col-span-4` sidebar, `<hr className="border-border my-8">` divider, `Curated Signals` h3 heading, `CuratedCard` renders `posts.slice(3, 5)` |
| 4 | HomeBentoGrid shows empty state when posts array is empty | VERIFIED | `home-bento-grid.tsx` lines 16-27: `if (posts.length === 0)` returns `"Nothing yet."` heading and `"Be the first to post in any community."` body |
| 5 | Home page fetches live data from /api/posts?sort=hot&limit=5 server-side and renders the bento grid | VERIFIED | `app/page.tsx` line 37: `fetchWithAuth(\`${BACKEND_URL}/api/posts?sort=hot&limit=5\`)` — result assigned to `postsPage`, passed to `<HomeBentoGrid posts={postsPage.posts} />` |
| 6 | Home page shows empty state gracefully when backend is unreachable (no notFound(), no throw) | VERIFIED | `app/page.tsx` lines 41-43: bare `catch {}` no-op, no `notFound()` call, `postsPage` defaults to `{ posts: [], hasMore: false }` |
| 7 | Popular page renders live FeedList with posts sorted by hot from all communities | VERIFIED | `app/popular/page.tsx`: fetches `/api/posts?sort=hot&limit=20`, `<FeedList community="" sort="hot" emptyHeading="Nothing popular yet." .../>` |
| 8 | All page renders live FeedList with SortBar allowing hot/new/top sort selection | VERIFIED | `app/all/page.tsx`: reads `searchParams`, constructs `URLSearchParams` dynamically, renders `<SortBar currentSort={...} currentRange={...} />` then `<FeedList ... sort={sort} community="" />` |
| 9 | PostCard displays r/{community} category label in label-caps above the title | VERIFIED | `post-card.tsx` lines 54-57: `<p className="text-label-caps text-muted-foreground uppercase mb-1">r/{post.community}</p>` immediately before headline `<Link>` |

**Score: 9/9 truths verified**

### ROADMAP Success Criteria

| # | Success Criterion | Status | Evidence |
|---|------------------|--------|----------|
| SC1 | Home page renders featured editorial hero card (large image, category tag, read-time, Playfair Display title, excerpt, author avatar + name) | VERIFIED | `HomeHeroCard` in `home-hero-card.tsx` — all elements present and wired (see Truth 1) |
| SC2 | "Trending Discussion" sidebar panel displays top posts with participant counts and "Join Thread →" links; visually distinct from main feed column | VERIFIED | `TrendingDiscussionCard` in separate `md:col-span-4` sidebar, blue background `bg-[#E6EBFF] border border-[#0033ff]` distinctly styled from hero column |
| SC3 | "Curated Signals" section below the hero shows grid of smaller post cards drawn from live feed data | VERIFIED | `home-bento-grid.tsx`: `curatedPosts = posts.slice(3, 5)` — data from server fetch; `CuratedCard` renders `h-48` image, title, excerpt |
| SC4 | Every post card displays `label-caps` category label, Playfair Display title, author name, vote count, and comment count | VERIFIED | `post-card.tsx`: `text-label-caps` category label (line 55), `font-display font-bold` title (line 61), `u/{post.author}` (line 86), `{post.commentCount} comments` (line 96), `<VoteStrip initialScore={post.score}>` renders `{formatScore(optimisticScore)}` |

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `services/frontend/components/feed/home-hero-card.tsx` | Hero card Server Component | VERIFIED | Exists, 74 lines, substantive implementation, no `'use client'`, exports `HomeHeroCard` |
| `services/frontend/components/feed/trending-discussion-card.tsx` | Trending sidebar card Server Component | VERIFIED | Exists, 56 lines, substantive implementation, no `'use client'`, exports `TrendingDiscussionCard` |
| `services/frontend/components/feed/home-bento-grid.tsx` | Bento grid Client Component | VERIFIED | Exists, 167 lines, starts with `'use client'`, exports `HomeBentoGrid`, includes inline `SecondaryThreadCard` and `CuratedCard` |
| `services/frontend/app/page.tsx` | Home page Server Component with live data fetch | VERIFIED | Exists, 64 lines, `async` Server Component, `fetchWithAuth` + `BACKEND_URL`, `HomeBentoGrid` rendered with live data |
| `services/frontend/app/popular/page.tsx` | Popular page with live FeedList | VERIFIED | Exists, 47 lines, fetches `/api/posts?sort=hot&limit=20`, `FeedList community=""` |
| `services/frontend/app/all/page.tsx` | All-posts page with SortBar | VERIFIED | Exists, 63 lines, `searchParams: Promise<{sort?, range?}>`, `SortBar` + `FeedList` |
| `services/frontend/components/feed/post-card.tsx` | PostCard with category label | VERIFIED | `r/{post.community}` in `text-label-caps text-muted-foreground uppercase mb-1` at line 55-57 |
| `services/frontend/components/feed/feed-list.tsx` | FeedList with optional empty state props | VERIFIED | `emptyHeading?: string`, `emptyBody?: string` in interface; destructured with defaults; `{emptyHeading}` and `{emptyBody}` rendered in empty state JSX |

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `home-bento-grid.tsx` | `home-hero-card.tsx` | `import { HomeHeroCard }` | WIRED | Line 7: `import { HomeHeroCard } from '@/components/feed/home-hero-card'`; used at line 40 `<HomeHeroCard post={heroPost} />` |
| `home-bento-grid.tsx` | `trending-discussion-card.tsx` | `import { TrendingDiscussionCard }` | WIRED | Line 8: `import { TrendingDiscussionCard } from '@/components/feed/trending-discussion-card'`; used at line 47 `<TrendingDiscussionCard post={trendingPost} />` |
| `home-bento-grid.tsx` | `lib/springs.ts` | `import { feedListVariants, feedItemVariants }` | WIRED | Line 6: `import { feedListVariants, feedItemVariants } from '@/lib/springs'`; used in `motion.div variants={feedListVariants}` and `motion.div variants={feedItemVariants}` |
| `app/page.tsx` | `home-bento-grid.tsx` | `import { HomeBentoGrid }` | WIRED | Line 5: `import { HomeBentoGrid } from '@/components/feed/home-bento-grid'`; used at line 59 `<HomeBentoGrid posts={postsPage.posts} />` |
| `app/page.tsx` | BACKEND_URL/api/posts | `fetchWithAuth server-side call` | WIRED | Line 37: `` `${BACKEND_URL}/api/posts?sort=hot&limit=5` ``; result parsed and passed to `HomeBentoGrid` |
| `app/popular/page.tsx` | `feed-list.tsx` | `import { FeedList }` | WIRED | Line 4: `import { FeedList } from '@/components/feed/feed-list'`; used with `community=""`, `sort="hot"` |
| `app/all/page.tsx` | `sort-bar.tsx` | `import { SortBar }` | WIRED | Line 5: `import { SortBar } from '@/components/feed/sort-bar'`; used with `currentSort` and `currentRange` from searchParams |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|--------------|--------|--------------------|--------|
| `app/page.tsx` → `HomeBentoGrid` | `postsPage.posts` | `fetchWithAuth(${BACKEND_URL}/api/posts?sort=hot&limit=5)` with `res.json()` | Yes — API fetch; empty fallback only on error | FLOWING |
| `app/popular/page.tsx` → `FeedList` | `postsPage.posts` | `fetch(${BACKEND_URL}/api/posts?sort=hot&limit=20)` with `res.json()` | Yes — API fetch; empty fallback only on error | FLOWING |
| `app/all/page.tsx` → `FeedList` | `postsPage.posts` | `fetch(${BACKEND_URL}/api/posts?${postsParams})` with `res.json()` | Yes — dynamic URLSearchParams from searchParams; empty fallback only on error | FLOWING |
| `HomeBentoGrid` → `HomeHeroCard` | `heroPost = posts[0]` | Parent prop | Yes — derived from fetched posts array | FLOWING |
| `HomeBentoGrid` → `TrendingDiscussionCard` | `trendingPost = posts[1]` | Parent prop | Yes — derived from fetched posts array | FLOWING |
| `HomeBentoGrid` → `CuratedCard` | `curatedPosts = posts.slice(3, 5)` | Parent prop | Yes — derived from fetched posts array | FLOWING |

### Behavioral Spot-Checks

| Behavior | Check | Result | Status |
|----------|-------|--------|--------|
| TypeScript compilation | `npx tsc --noEmit` | Exit code 0 (no output) | PASS |
| No stale branding | `grep "The Daily Discourse" app/page.tsx popular/page.tsx all/page.tsx` | No matches | PASS |
| No stub text | `grep "Coming Soon" popular/page.tsx all/page.tsx` | No matches | PASS |
| HomeHeroCard export | `grep -c "export function HomeHeroCard"` | 1 | PASS |
| TrendingDiscussionCard export | `grep -c "export function TrendingDiscussionCard"` | 1 | PASS |
| HomeBentoGrid export | `grep -c "export function HomeBentoGrid"` | 1 | PASS |
| PostCard category label class | `grep -c "text-label-caps text-muted-foreground uppercase mb-1"` in post-card.tsx | 1 | PASS |
| Git commits from SUMMARY | `git log --oneline` | d1e2eba, 03f3388, cd8a99d, e4b8b1c, 8c5ccfa — all confirmed | PASS |
| No `notFound()` in home page | `grep "notFound" app/page.tsx` | No matches | PASS |

### Requirements Coverage

All four Phase 11 requirement IDs are claimed in PLANs 01, 02, and 03. Evidence of implementation:

| Requirement | Source Plans | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| UI-FEED-01 | 11-01, 11-02, 11-03 | Home page shows featured editorial hero card (large image, category tag, read-time, Playfair Display title, excerpt, author avatar + name) | SATISFIED | `HomeHeroCard` renders all required elements; `app/page.tsx` renders it with live data |
| UI-FEED-02 | 11-01, 11-02, 11-03 | Home page has trending discussion sidebar panel (participant count, "Join Thread →" link) | SATISFIED | `TrendingDiscussionCard` renders blue-background sidebar card with `+{commentCount} participating` and `Join Thread` link; placed in `md:col-span-4` sidebar in `HomeBentoGrid` |
| UI-FEED-03 | 11-01, 11-02, 11-03 | Home page has "Curated Signals" secondary section (grid of smaller post cards) | SATISFIED | `HomeBentoGrid` renders "Curated Signals" `h3` heading and `CuratedCard` grid from `posts.slice(3, 5)` live data |
| UI-FEED-04 | 11-01, 11-02, 11-03 | Feed post cards display category label in `label-caps` style, Playfair Display title, author, vote count, and comment count | SATISFIED | `PostCard` adds `text-label-caps text-muted-foreground uppercase mb-1` `r/{community}` label; `font-display font-bold` title; `u/{post.author}`; `VoteStrip` renders score; `{commentCount} comments` shown |

**Orphaned requirements:** None. REQUIREMENTS.md maps only UI-FEED-01, UI-FEED-02, UI-FEED-03, UI-FEED-04 to Phase 11. All four are accounted for.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `home-bento-grid.tsx` | 131 | `{/* Image or placeholder */}` comment | Info | Structural JSX comment for the `post.imageUrl` conditional branch — NOT a stub. Real data renders `<img>` when `imageUrl` is present. |

No blocking anti-patterns found. The only hit on the placeholder scan is a structural comment inside a conditional rendering block, not a stub implementation.

### Human Verification Required

#### 1. Home Page Visual Layout

**Test:** Navigate to `http://localhost:3000` (with Docker stack running)
**Expected:** Masthead "Today's Edition" with editorial date; below it, a bento grid with a hero card (col-span-8) on the left showing a large image, category pill, read-time, Playfair Display title, excerpt, and author row; on the right (col-span-4) a blue TrendingDiscussionCard and a SecondaryThreadCard; below a hairline divider, a "Curated Signals" section with up to 2 CuratedCards in a 3-col grid
**Why human:** Visual layout, responsive columns, Framer Motion stagger animations, and Playfair Display rendering cannot be verified programmatically

#### 2. Popular Page Live Feed

**Test:** Navigate to `http://localhost:3000/popular`
**Expected:** "Popular" heading, "The most discussed posts across all communities." subtitle, FeedList with live posts from all communities sorted by hot score; "Nothing popular yet." empty state when no posts; browser tab shows "Popular — Editorial Echo"
**Why human:** Live SSR fetch requires running Docker stack; visual layout confirmation needed

#### 3. All Posts Page with SortBar Interaction

**Test:** Navigate to `http://localhost:3000/all`; click "New", "Hot", "Top" sort buttons; for "Top", select time range options
**Expected:** SortBar updates URL params (`?sort=new`, `?sort=hot`, `?sort=top&range=week`); FeedList re-renders with different sort order; browser tab shows "All Posts — Editorial Echo"
**Why human:** URL-param-driven fetch and SortBar interaction require browser testing

#### 4. PostCard Category Label Visual Appearance

**Test:** Navigate to any feed page (`/all`, `/popular`, `/r/{community}`) and observe PostCards
**Expected:** Above every post title, a small-caps gray label reads `r/{community}` — clearly subordinate, NOT in blue/accent color
**Why human:** The distinction between `text-muted-foreground` (gray) and `text-accent` (blue) requires visual color verification

---

## Summary

Phase 11 goal is **substantively achieved**. All 9 must-have truths are VERIFIED in the codebase:

- Three new editorial feed components (`HomeHeroCard`, `TrendingDiscussionCard`, `HomeBentoGrid`) are implemented as proper Server/Client Components with correct Framer Motion wiring and `@/lib/springs` animation variants
- All three main feed pages (`/`, `/popular`, `/all`) are live Server Components with `fetchWithAuth` patterns, graceful error handling, and proper "Editorial Echo" metadata branding
- `PostCard` has the UI-FEED-04 category label (`r/{community}` in `text-label-caps text-muted-foreground`)
- `FeedList` accepts configurable `emptyHeading`/`emptyBody` props with backward-compatible defaults
- TypeScript compilation passes with zero errors
- All five commits (d1e2eba, 03f3388, cd8a99d, e4b8b1c, 8c5ccfa) confirmed in git log
- No stale "The Daily Discourse" branding or "Coming Soon" stub text remains
- Data flows from backend API through server-side fetch into components; empty-array fallback only activates on network error

Status is `human_needed` (not `passed`) because the 4 items in the Human Verification section require browser testing to confirm visual layout, responsive behavior, Framer Motion animations, and SortBar interaction.

---

_Verified: 2026-05-13T22:30:00Z_
_Verifier: Claude (gsd-verifier)_
