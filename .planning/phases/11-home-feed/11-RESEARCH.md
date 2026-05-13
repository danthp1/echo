# Phase 11: Home Feed - Research

**Researched:** 2026-05-13
**Domain:** Next.js Server Components, Framer Motion, Tailwind CSS v4, existing feed component patterns
**Confidence:** HIGH

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| UI-FEED-01 | Home page shows a featured editorial hero card (large image, category tag, read-time, Playfair Display title, excerpt, author avatar + name) | New `HomeHeroCard` component specified in UI-SPEC; `Post` type has all required fields; `serverFetch` + `cookies()` pattern confirmed in `app/r/[community]/page.tsx` |
| UI-FEED-02 | Home page has a trending discussion sidebar panel (top posts with participant count and "Join Thread →" link) | New `TrendingDiscussionCard` component specified in UI-SPEC; `post.commentCount` field available; Lucide `Zap` and `ArrowRight` icons already installed |
| UI-FEED-03 | Home page has a "Curated Signals" secondary section (grid of smaller post cards below the hero) | Curated card layout specified in UI-SPEC; posts[2-4] from hot feed drive this section; secondary thread card is inline JSX |
| UI-FEED-04 | Feed post cards display category label in `label-caps` style, Playfair Display title, author, vote count, and comment count | `PostCard` modification: add `p.text-label-caps.text-muted-foreground.uppercase.mb-1` above existing `<Link>` headline block; `post.community` field confirmed present |
</phase_requirements>

---

## Summary

Phase 11 is a pure Next.js frontend phase. All work occurs inside `services/frontend/`. The design system (tokens, fonts, spacing) is fully established from Phase 10 — no globals.css changes are needed. The phase rewrites `app/page.tsx` from a static marketing page to a live server-side-fetched editorial homepage, creates two new feed components (`HomeHeroCard`, `TrendingDiscussionCard`), modifies `PostCard` to add a category label, and upgrades the `app/popular/` and `app/all/` stubs to render live `FeedList` data.

The existing codebase provides all necessary patterns: `app/r/[community]/page.tsx` demonstrates the exact `fetchWithAuth` + graceful error handling pattern for the home page server component. `FeedList` already accepts `community=""` semantically — it just passes the parameter to `apiFetch` for load-more. The `Post` type in `lib/types.ts` has every field the UI-SPEC requires (`imageUrl`, `community`, `body`, `author`, `commentCount`, `score`). Framer Motion `feedListVariants` / `feedItemVariants` are already exported from `lib/springs.ts` and used by `FeedList`.

The key implementation risk is that `app/page.tsx` must be a Server Component (no `'use client'`) that calls `cookies()` and `fetch` directly, while the new card components (`HomeHeroCard`, `TrendingDiscussionCard`) are also Server Components unless they contain interactive behavior — which they do not (the bookmark button is static in Phase 11, the "Join Thread" link is a plain `<Link>`). This is architecturally clean and avoids the `'use client'` boundary.

**Primary recommendation:** Follow the `app/r/[community]/page.tsx` server-side fetch pattern for `app/page.tsx`. Create `HomeHeroCard` and `TrendingDiscussionCard` as Server Components (no `'use client'`). Wrap the bento grid sections with `motion.div` using `feedListVariants`/`feedItemVariants` from the existing springs registry.

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Fetch top-5 hot posts for home page | Frontend Server (SSR) | — | Server Component reads HttpOnly cookie and calls backend directly via `BACKEND_URL`; no client-side fetch needed for initial render |
| Hero card, trending card, curated cards render | Frontend Server (SSR) | — | Pure presentational Server Components; no interactivity in Phase 11 |
| Bookmark button (static) | Browser / Client | — | Static button with no API call in Phase 11 — renders in Server Component but has no state |
| Load-more pagination (Popular/All) | Browser / Client | Frontend Server (SSR) | `FeedList` is a Client Component that handles incremental `apiFetch` via BFF proxy |
| Sort navigation (All page SortBar) | Browser / Client | — | `SortBar` is a Client Component using `useRouter`/`useSearchParams` — already handles this |
| Image rendering (`imageUrl` from MinIO) | CDN / Static | Browser / Client | Next.js `<Image>` with `remotePatterns` already configured for MinIO in `next.config.ts` |

---

## Standard Stack

### Core (all already installed in `services/frontend/`)

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Next.js | 16.2.6 | App Router SSR, Server Components, Route Handlers | Established in Phase 9; `app/` directory pattern confirmed [VERIFIED: package.json] |
| React | 19.2.6 | UI component model | Required by Next.js 16 [VERIFIED: package.json] |
| TypeScript | 6.0.3 | Type safety | Project standard [VERIFIED: package.json] |
| Tailwind CSS | 4.3.0 | Utility styling (CSS-first config, no tailwind.config.js) | Established in Phase 9; `@import "tailwindcss"` confirmed in globals.css [VERIFIED: globals.css] |
| Framer Motion | 12.38.0 | Entrance animations | `feedListVariants`, `feedItemVariants`, `springs` already in `lib/springs.ts` [VERIFIED: package.json + springs.ts] |
| Lucide React | (via shadcn) | Icons | `Zap`, `ArrowRight`, `ArrowUpRight`, `Bookmark` icons needed; Lucide already installed per `components.json` [VERIFIED: components.json declared `iconLibrary: lucide`] |

### No New Packages Needed

All Phase 11 work uses existing installed dependencies. No `npm install` step required.

---

## Architecture Patterns

### System Architecture Diagram

```
Browser Request → Next.js Server (app/page.tsx, Server Component)
                      │
                      ├── cookies() → session token (HttpOnly)
                      │
                      └── fetch(BACKEND_URL/api/posts?sort=hot&limit=5)
                              │
                              ├── Network error → empty PostsPage { posts: [], hasMore: false }
                              └── 200 OK → PostsPage { posts: Post[5], hasMore, cursor }
                                              │
                                              ├── posts[0] → HomeHeroCard (col-span-8)
                                              ├── posts[1] → TrendingDiscussionCard (col-span-4)
                                              ├── posts[2] → Secondary Thread Card (inline JSX)
                                              └── posts[3-4] → CuratedCard × 2 (col-span-4 each)
                                                  (3rd curated slot — out of scope Phase 11)

app/popular/page.tsx (Server Component)
  └── fetch(BACKEND_URL/api/posts?sort=hot&limit=20) → PostsPage
        └── <FeedList posts hasMore cursor community="" sort="hot" />
                └── Client Component: load-more via apiFetch('/posts?community=&sort=hot')

app/all/page.tsx (Server Component)
  └── fetch(BACKEND_URL/api/posts?sort={sort}&limit=20) → PostsPage
        └── <SortBar /> (Client Component, updates URL params)
        └── <FeedList posts hasMore cursor community="" sort={sort} />
```

### Recommended Project Structure (new files only)

```
services/frontend/
├── app/
│   ├── page.tsx                          [MODIFY — full rewrite]
│   ├── popular/page.tsx                  [MODIFY — remove stub, add live fetch]
│   └── all/page.tsx                      [MODIFY — remove stub, add live fetch + SortBar]
└── components/
    └── feed/
        ├── home-hero-card.tsx            [CREATE — new component]
        ├── trending-discussion-card.tsx  [CREATE — new component]
        └── post-card.tsx                 [MODIFY — add category label]
```

### Pattern 1: Server Component with fetchWithAuth + Graceful Degradation

**What:** Server Component calls `cookies()` to get session token, calls `fetch()` directly to `BACKEND_URL`, wraps network call in try/catch to return empty state on failure.

**When to use:** `app/page.tsx`, `app/popular/page.tsx`, `app/all/page.tsx`.

**Exact pattern from `app/r/[community]/page.tsx`:**
```tsx
// Source: services/frontend/app/r/[community]/page.tsx (VERIFIED)
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import type { PostsPage } from '@/lib/types'

async function fetchWithAuth(url: string) {
  const cookieStore = await cookies()
  const sessionToken = cookieStore.get('session')?.value
  const headers: HeadersInit = {}
  if (sessionToken) {
    headers['Authorization'] = `Bearer ${sessionToken}`
  }
  return fetch(url, { headers, next: { revalidate: 0 } })
}

// In the page component:
let postsPage: PostsPage = { posts: [], hasMore: false }
try {
  const postsRes = await fetchWithAuth(
    `${BACKEND_URL}/api/posts?sort=hot&limit=5`
  )
  if (postsRes.ok) {
    postsPage = await postsRes.json()
  }
} catch {
  // Network error — render with empty posts (graceful degradation)
}
```

**Key difference for `app/page.tsx`:** Do NOT call `notFound()` or `throw` on network error for the home page — the UI-SPEC mandates graceful empty-state rendering (unlike the community page which calls `notFound()` when the backend is unreachable).

### Pattern 2: Server Component Card (no `'use client'`)

**What:** `HomeHeroCard` and `TrendingDiscussionCard` receive a `Post` prop and return JSX. No hooks, no event handlers requiring client-side hydration (bookmark button is static in Phase 11).

**Why Server Component:** Reduces JS bundle, avoids unnecessary hydration. The motion animations are applied in `app/page.tsx` as wrappers, not inside the card components themselves.

```tsx
// Source: UI-SPEC Component Specification §3 (VERIFIED against spec)
// components/feed/home-hero-card.tsx — NO 'use client'
import Link from 'next/link'
import { Bookmark } from 'lucide-react'
import type { Post } from '@/lib/types'

interface HomeHeroCardProps {
  post: Post
}

export function HomeHeroCard({ post }: HomeHeroCardProps) {
  const postUrl = `/r/${post.community}/comments/${post.id}`
  const categoryLabel = post.community.replace(/^r\//, '')
    .replace(/^\w/, c => c.toUpperCase())
  const wordCount = post.body ? post.body.split(/\s+/).length : 0
  const readTime = wordCount > 0 ? Math.ceil(wordCount / 200) : 2

  return (
    <article className="bg-card border border-border rounded-[var(--radius)] overflow-hidden flex flex-col group cursor-pointer shadow-[0px_10px_30px_rgba(0,51,255,0.04)]">
      {/* Image or placeholder */}
      {/* Content area */}
      {/* Bottom row: author + bookmark */}
    </article>
  )
}
```

### Pattern 3: Motion Wrapper in Page (not in card component)

**What:** Framer Motion `motion.article` / `motion.div` wrappers are applied at the page level, not inside the card components. This keeps card components as pure Server Components.

```tsx
// Source: components/feed/feed-list.tsx lines 70-87 (VERIFIED)
import { motion } from 'framer-motion'
import { feedListVariants, feedItemVariants } from '@/lib/springs'

// In app/page.tsx (note: this section needs 'use client' OR motion wrappers
// must be extracted to a client component)
<motion.div
  variants={feedListVariants}
  initial="hidden"
  animate="visible"
>
  <motion.div variants={feedItemVariants}>
    <HomeHeroCard post={heroPost} />
  </motion.div>
</motion.div>
```

**Critical pitfall:** `app/page.tsx` is a Server Component. You cannot use `motion.*` JSX directly in a Server Component — Framer Motion requires `'use client'`. The solution: extract the animated bento grid into a Client Component (`components/feed/home-bento-grid.tsx`) that accepts `PostsPage` data as props and renders the cards with motion wrappers. The Server Component does the fetch and passes data down.

### Pattern 4: FeedList for Popular and All Pages

**What:** `FeedList` is a Client Component that accepts initial posts + pagination state and handles load-more via `apiFetch`. It takes a `community` prop that is passed as a query parameter for load-more requests.

**When `community=""` (empty string):** The `apiFetch` call in `loadMore()` sends `?community=&sort=hot` — the backend must support empty community as "all communities." This is how the Posts service was designed (community filter is optional).

```tsx
// Source: components/feed/feed-list.tsx lines 35-52 (VERIFIED)
// community="" produces: /posts?community=&sort=hot
const params = new URLSearchParams({ community, sort })
// For Popular page: community="" → global feed
<FeedList
  posts={postsPage.posts}
  hasMore={postsPage.hasMore}
  cursor={postsPage.cursor}
  community=""
  sort="hot"
/>
```

### Pattern 5: `getEditorialDate()` Retention

The existing `app/page.tsx` has a `getEditorialDate()` function that formats the date as "Weekday, Month Day". The UI-SPEC requires retaining this logic for the masthead subtitle. Copy the function verbatim into the rewritten page.

```tsx
// Source: services/frontend/app/page.tsx lines 34-42 (VERIFIED)
function getEditorialDate() {
  const now = new Date()
  const weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
  const months = ['January', 'February', 'March', 'April', 'May', 'June',
    'July', 'August', 'September', 'October', 'November', 'December']
  return `${weekdays[now.getDay()]}, ${months[now.getMonth()]} ${now.getDate()}`
}
```

### Anti-Patterns to Avoid

- **Anti-pattern: Framer Motion in Server Components.** `motion.*` JSX requires `'use client'`. Do not import `motion` directly in `app/page.tsx`. Extract animated sections into a dedicated Client Component wrapper.
- **Anti-pattern: Using `notFound()` for the home page on network error.** The community page calls `notFound()` when the backend is unreachable. The home page must NOT do this — the UI-SPEC explicitly requires silent graceful degradation with empty state.
- **Anti-pattern: Using Next.js `<Image>` for `imageUrl` without checking the `remotePatterns` config.** `next.config.ts` only allows MinIO hostnames (`minio:9000`, `localhost:9000`). Use a plain `<img>` tag for hero images (since sources may be external/OGP URLs), or use `<Image>` only if the source is confirmed MinIO. The UI-SPEC shows `img` not `<Image>`, and `PostCardHero` uses `<Image>` for image-type posts specifically. For the `HomeHeroCard`, use a plain `<img>` with `object-cover` since `imageUrl` could be an OGP image from any domain. Alternatively, add unoptimized prop or configure Next.js with a wildcard hostname. See Open Questions.
- **Anti-pattern: Changing `FeedList` for the Popular/All pages.** `FeedList` is used as-is. The `community=""` empty string is the correct parameter to pass for global feeds — do not add a new prop or modify the component.
- **Anti-pattern: Declaring metadata with "The Daily Discourse".** Both `popular/page.tsx` and `all/page.tsx` currently have stale metadata titles. The new titles must be "Popular — Editorial Echo" and "All Posts — Editorial Echo".

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Read-time calculation | Custom word-count util | `Math.ceil(post.body.split(/\s+/).length / 200)` inline | One-liner; no utility needed |
| Category label from community slug | Custom formatter | `post.community.replace(/^r\//, '').replace(/^\w/, c => c.toUpperCase())` inline | Simple string transform |
| Animated list stagger | Custom motion variant object | `feedListVariants`/`feedItemVariants` from `@/lib/springs` | Already defined and used in `FeedList` |
| Sort navigation | Custom tab component | Existing `<SortBar>` component | Already handles `useSearchParams` and URL updates; it is a Client Component wrapped in `Suspense` |
| Pagination (load-more) | Custom pagination component | Existing `<FeedList>` | Already handles pagination state, load-more button, and incremental fetch |
| Error boundary for backend unreachability | Custom error page | try/catch + empty state (`PostsPage = { posts: [], hasMore: false }`) | Pattern already established in community page |

**Key insight:** This phase is almost entirely composition — the infrastructure (fetch pattern, types, animation variants, pagination component, sort component) is already built. The new work is 2 new card components + 3 page rewrites.

---

## Current Codebase State (Verified)

### `app/page.tsx` — Current State

**What it renders:** A static marketing page with hardcoded `TRENDING_ITEMS` and `CURATED_ITEMS` arrays. No API calls. Has a working `getEditorialDate()` function. Uses "The Daily Discourse" branding (stale). Uses `EditorialRule` component, `Separator`, `Button`.

**What must change:** Complete JSX rewrite. Remove static arrays. Add `fetchWithAuth` + server-side fetch. Replace hero with `HomeHeroCard`, sidebar with `TrendingDiscussionCard`, curated section with real post cards. Change "The Daily Discourse" to "Today's Edition" masthead title.

**What to retain:** `getEditorialDate()` function (exact logic), general outer container structure (`max-w-[var(--page-max-width)] mx-auto px-[var(--space-md)]`).

### `Post` Type — Field Availability

[VERIFIED: `services/frontend/lib/types.ts`]

| Field | Available | Notes |
|-------|-----------|-------|
| `id` | Yes | Required for link construction |
| `title` | Yes | Hero card title |
| `body` | Yes (optional) | Excerpt source; may be `undefined` for link/image posts |
| `url` | Yes (optional) | Link post URL |
| `imageUrl` | Yes (optional) | Hero card image; may be `undefined` |
| `type` | Yes | `'text' | 'link' | 'image'` |
| `author` | Yes | Author display name |
| `community` | Yes | Used as category label |
| `score` | Yes | Vote count |
| `userVote` | Yes | Current user's vote direction |
| `commentCount` | Yes | Participant count in trending card |
| `createdAt` | Yes | ISO timestamp |
| `ogImage` | Yes (optional) | OGP image for link posts |

**No missing fields.** All UI-SPEC requirements are satisfiable with the current `Post` type.

### `serverFetch` vs `fetchWithAuth`

Two patterns exist:

1. **`serverFetch` from `lib/api.ts`** — takes `(path, token, options)`. Requires the caller to extract the token from cookies separately. Throws `ApiError` on non-OK responses (except 404 which returns `null`).

2. **`fetchWithAuth` local function in `app/r/[community]/page.tsx`** — reads cookies internally, returns the raw `Response` object, does not throw on non-OK. More flexible for custom error handling.

**Recommendation for `app/page.tsx`:** Use the `fetchWithAuth` local pattern (copy from community page) since the home page needs to silently ignore all errors and render empty state. `serverFetch` would throw on non-200 responses, requiring extra try/catch complexity.

### `FeedList` — `community=""` Behavior

[VERIFIED: `components/feed/feed-list.tsx` lines 39-42]

The `loadMore` function in `FeedList` builds: `new URLSearchParams({ community, sort })`. When `community=""`, this produces `?community=&sort=hot`. The backend Posts service treats empty `community` as "no community filter" (all communities). This is the correct way to implement Popular and All pages.

### Framer Motion Conflict with Server Components

[VERIFIED: `components/feed/feed-list.tsx` line 1 — `'use client'`]

`FeedList` is a Client Component (has `'use client'`). When `app/page.tsx` is a Server Component, it cannot render `motion.*` elements directly. The home page needs a wrapper client component for animations.

**Solution:** Create `components/feed/home-bento-grid.tsx` as a Client Component that:
- Accepts `{ posts: Post[] }` as props
- Contains the Framer Motion `motion.div` wrappers
- Renders `HomeHeroCard`, `TrendingDiscussionCard`, secondary thread card, and curated cards
- Is imported by `app/page.tsx` (Server Component) as a child

This pattern is standard Next.js App Router: Server Component fetches data, passes it as serializable props to a Client Component that handles animations.

### Existing Component Reuse

| Component | Reused In Phase 11 | Notes |
|-----------|-------------------|-------|
| `FeedList` | Popular page, All page | Used as-is; `community=""` for global feed |
| `SortBar` | All page | Used as-is; wrapped in `Suspense` already |
| `PostCard` | Modified only | Add category label above title block |
| `PostCardHero` | NOT used in home page | Home page uses new `HomeHeroCard` instead; `PostCardHero` unchanged for community feeds |
| `feedListVariants` / `feedItemVariants` | `home-bento-grid.tsx` | Import from `lib/springs` |
| `EditorialRule` | May be removed from home page | UI-SPEC uses `<hr>` style hairline divider, not `EditorialRule` component |

---

## Common Pitfalls

### Pitfall 1: Framer Motion in Server Component

**What goes wrong:** TypeScript/Next.js build error — "You're importing a component that needs `useState`" or hydration error when `motion.*` JSX is in a Server Component.

**Why it happens:** `framer-motion` uses React hooks internally. Server Components cannot use hooks or browser APIs.

**How to avoid:** Extract the animated bento grid into `components/feed/home-bento-grid.tsx` with `'use client'`. The Server Component (`app/page.tsx`) passes `PostsPage` data as props.

**Warning signs:** Build error mentioning `useState`, or the page failing to SSR.

### Pitfall 2: Next.js `<Image>` Component with Non-MinIO URLs

**What goes wrong:** Next.js `<Image>` throws a runtime error when `src` points to a hostname not listed in `remotePatterns` in `next.config.ts`.

**Why it happens:** `next.config.ts` only allows `minio:9000` and `localhost:9000`. Hero card `imageUrl` could be a MinIO URL for image posts, or an OGP `ogImage` URL (any hostname) for link posts.

**How to avoid:** Use a plain `<img>` tag for `HomeHeroCard` and `CuratedCard` images (not Next.js `<Image>`). Alternatively, use `<Image unoptimized>`. The UI-SPEC uses `img` not `<Image>` in its component specs. This is the correct approach for an editorial phase with mixed image sources.

**Warning signs:** `InvalidURL` or "hostname not configured" error in Next.js dev server.

### Pitfall 3: `app/page.tsx` Calling `notFound()` on Network Error

**What goes wrong:** The home page shows a 404 error page when the backend is unreachable (e.g., Docker not running locally).

**Why it happens:** The community page pattern uses `notFound()` for unreachable backend. If copied verbatim without reading the UI-SPEC, the same pattern would be applied to the home page.

**How to avoid:** The home page `catch` block must set `postsPage = { posts: [], hasMore: false }` — never `notFound()`, never `throw`.

**Warning signs:** Home page renders "404 Not Found" instead of "Nothing yet." when Docker is not running.

### Pitfall 4: Missing `metadata` Title Update in Popular/All Pages

**What goes wrong:** Popular page still shows "Popular — The Daily Discourse" in browser tab.

**Why it happens:** Both `app/popular/page.tsx` and `app/all/page.tsx` have hardcoded stale metadata.

**How to avoid:** Update `metadata.title` to "Popular — Editorial Echo" and "All Posts — Editorial Echo" as part of the stub removal.

**Warning signs:** Old branding in browser tab or og:title.

### Pitfall 5: Category Label Styling Mismatch in `PostCard`

**What goes wrong:** The new category label in `PostCard` uses `text-primary` (blue) instead of `text-muted-foreground` (gray), making it look like an accent/action element.

**Why it happens:** The category pill in `HomeHeroCard` uses `bg-primary` (blue), which might be copied by mistake to `PostCard`. The UI-SPEC explicitly states PostCard category label uses `text-muted-foreground` — "NOT accent color (subordinate metadata)."

**How to avoid:** Use `p.text-label-caps.text-muted-foreground.uppercase.mb-1` for `PostCard`. Reserve `bg-primary text-primary-foreground` for `HomeHeroCard`'s category pill only.

### Pitfall 6: `FeedList` Empty State Text Mismatch

**What goes wrong:** Popular and All pages show "Be the first to post in this community." instead of "Nothing popular yet." / "All communities are quiet."

**Why it happens:** `FeedList` has hardcoded empty state text for community feeds. When reused for global feeds, the copy is wrong.

**How to avoid:** Check `FeedList`'s empty state text. It currently says "Be the first to post in this community." The UI-SPEC requires different copy for Popular and All pages. Options: (a) add an `emptyStateMessage` prop to `FeedList`, or (b) render a custom empty state above/below `FeedList`. **Recommended:** Add optional `emptyMessage` prop to `FeedList` with a default.

---

## Code Examples

### Home Page — fetchWithAuth + graceful degradation

```tsx
// Source: Verified pattern from app/r/[community]/page.tsx (adapted)
// app/page.tsx — Server Component (NO 'use client')
import type { Metadata } from 'next'
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import type { PostsPage } from '@/lib/types'
import { HomeBentoGrid } from '@/components/feed/home-bento-grid'

export const metadata: Metadata = {
  title: 'Editorial Echo',
  description: 'Soft Precision News — a curated editorial community',
}

function getEditorialDate() {
  const now = new Date()
  const weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
  const months = ['January', 'February', 'March', 'April', 'May', 'June',
    'July', 'August', 'September', 'October', 'November', 'December']
  return `${weekdays[now.getDay()]}, ${months[now.getMonth()]} ${now.getDate()}`
}

async function fetchWithAuth(url: string) {
  const cookieStore = await cookies()
  const sessionToken = cookieStore.get('session')?.value
  const headers: HeadersInit = {}
  if (sessionToken) headers['Authorization'] = `Bearer ${sessionToken}`
  return fetch(url, { headers, next: { revalidate: 0 } })
}

export default async function HomePage() {
  const dateLabel = getEditorialDate()

  let postsPage: PostsPage = { posts: [], hasMore: false }
  try {
    const res = await fetchWithAuth(`${BACKEND_URL}/api/posts?sort=hot&limit=5`)
    if (res.ok) postsPage = await res.json()
  } catch {
    // Backend unreachable — render empty state silently
  }

  return (
    <main className="min-h-screen py-[var(--space-2xl)]">
      <div className="max-w-[var(--page-max-width)] mx-auto px-[var(--space-md)] md:px-[var(--space-3xl)]">
        {/* Masthead */}
        <section className="border-b border-border pb-6 mb-12">
          <h1 className="text-[40px] md:text-[64px] font-display font-bold text-foreground leading-[1.1] tracking-[-0.02em]">
            Today&apos;s Edition
          </h1>
          <p className="text-body text-muted-foreground">
            Curated insights for the modern intellect. {dateLabel}.
          </p>
        </section>

        {/* Animated bento grid — Client Component */}
        <HomeBentoGrid posts={postsPage.posts} />
      </div>
    </main>
  )
}
```

### HomeBentoGrid — Client Component wrapper

```tsx
// Source: Pattern derived from feed-list.tsx (VERIFIED) + UI-SPEC layout
// components/feed/home-bento-grid.tsx
'use client'

import { motion } from 'framer-motion'
import { feedListVariants, feedItemVariants } from '@/lib/springs'
import { HomeHeroCard } from '@/components/feed/home-hero-card'
import { TrendingDiscussionCard } from '@/components/feed/trending-discussion-card'
import type { Post } from '@/lib/types'

interface HomeBentoGridProps {
  posts: Post[]
}

export function HomeBentoGrid({ posts }: HomeBentoGridProps) {
  if (posts.length === 0) {
    return (
      <div className="py-[var(--space-3xl)] text-center">
        <p className="text-headline font-display font-bold text-muted-foreground mb-2">
          Nothing yet.
        </p>
        <p className="text-body text-muted-foreground">
          Be the first to post in any community.
        </p>
      </div>
    )
  }

  const [heroPost, trendingPost, secondaryPost, ...curatedPosts] = posts

  return (
    <motion.div variants={feedListVariants} initial="hidden" animate="visible">
      {/* Hero + Sidebar grid */}
      <div className="grid grid-cols-1 md:grid-cols-12 gap-[var(--space-lg)] mb-8">
        {heroPost && (
          <motion.div variants={feedItemVariants} className="md:col-span-8">
            <HomeHeroCard post={heroPost} />
          </motion.div>
        )}
        <div className="md:col-span-4 flex flex-col gap-[var(--space-lg)]">
          {trendingPost && (
            <motion.div variants={feedItemVariants}>
              <TrendingDiscussionCard post={trendingPost} />
            </motion.div>
          )}
          {/* Secondary thread card — inline */}
          {secondaryPost && (
            <motion.div variants={feedItemVariants}>
              {/* SecondaryThreadCard JSX */}
            </motion.div>
          )}
        </div>
      </div>
      {/* Hairline divider */}
      {/* Curated Signals section */}
    </motion.div>
  )
}
```

### PostCard Category Label Addition

```tsx
// Source: UI-SPEC §7 + PostCard analysis (VERIFIED)
// Modification to components/feed/post-card.tsx
// ADD above the existing <Link href={postUrl}> block:

<p className="text-label-caps text-muted-foreground uppercase mb-1">
  r/{post.community}
</p>

{/* Existing headline link: */}
<Link href={postUrl} className="group block mb-2">
  <h3 className="text-heading font-display font-bold text-foreground group-hover:text-accent transition-colors leading-tight">
    {post.title}
  </h3>
</Link>
```

### Popular Page — Server Component with FeedList

```tsx
// Source: Pattern from app/r/[community]/page.tsx (VERIFIED) + UI-SPEC §8
// app/popular/page.tsx
import type { Metadata } from 'next'
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import { FeedList } from '@/components/feed/feed-list'
import type { PostsPage } from '@/lib/types'

export const metadata: Metadata = {
  title: 'Popular — Editorial Echo',
  description: 'The most discussed posts across all communities.',
}

export default async function PopularPage() {
  let postsPage: PostsPage = { posts: [], hasMore: false }
  try {
    const cookieStore = await cookies()
    const token = cookieStore.get('session')?.value
    const headers: HeadersInit = token ? { Authorization: `Bearer ${token}` } : {}
    const res = await fetch(`${BACKEND_URL}/api/posts?sort=hot&limit=20`, {
      headers, next: { revalidate: 0 }
    })
    if (res.ok) postsPage = await res.json()
  } catch { /* Backend unreachable */ }

  return (
    <main className="py-[var(--space-2xl)]">
      <div className="max-w-[var(--content-width)] mx-auto px-[var(--space-md)]">
        <h1 className="text-headline font-display font-bold mb-2">Popular</h1>
        <p className="text-body text-muted-foreground mb-8">
          The most discussed posts across all communities.
        </p>
        <FeedList
          posts={postsPage.posts}
          hasMore={postsPage.hasMore}
          cursor={postsPage.cursor}
          community=""
          sort="hot"
        />
      </div>
    </main>
  )
}
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Static home page with hardcoded arrays | Server Component fetching live data from `/api/posts?sort=hot` | Phase 11 | Home page becomes dynamic |
| "The Daily Discourse" branding on home/popular/all | "Editorial Echo" + "Today's Edition" masthead | Phase 11 | Completes Phase 10 rebrand on remaining pages |
| Popular/All pages showing "Coming Soon" stub | Live `FeedList` with server-fetched posts | Phase 11 | Both pages become functional |
| `PostCard` without category label | `PostCard` with `r/{community}` label-caps above title | Phase 11 | Satisfies UI-FEED-04 |

**Deprecated/outdated in this phase:**
- `TRENDING_ITEMS` and `CURATED_ITEMS` static arrays in `app/page.tsx`: removed entirely
- "Coming Soon" stub JSX in `app/popular/page.tsx` and `app/all/page.tsx`: removed entirely
- `EditorialRule` import in `app/page.tsx`: may be removed if new masthead uses `border-b` directly

---

## Open Questions

1. **Plain `<img>` vs Next.js `<Image>` for hero card**
   - What we know: `next.config.ts` only allows MinIO origins (`minio:9000`, `localhost:9000`). `imageUrl` on posts can be a MinIO URL (image posts) or an OGP URL (any hostname, link posts).
   - What's unclear: Should we add `unoptimized` to `<Image>` or add a wildcard hostname to `remotePatterns`?
   - Recommendation: Use plain `<img>` for `HomeHeroCard` and `CuratedCard` — no `remotePatterns` change needed. The existing `PostCardHero` correctly uses `<Image>` because it is only rendered in community feeds where images are confirmed MinIO. For the home page, safety of unknown OGP hostnames requires plain `<img>`.

2. **`FeedList` empty state copy for Popular/All**
   - What we know: `FeedList` has hardcoded "Nothing here yet." / "Be the first to post in this community."
   - What's unclear: Should `FeedList` be modified to accept optional `emptyMessage` props, or should Popular/All pages wrap `FeedList` and pass their own empty states?
   - Recommendation: Add `emptyHeading?: string` and `emptyBody?: string` optional props to `FeedList` with defaults. This is a small, non-breaking change. Alternative: render empty state above `FeedList` when `posts.length === 0` in the page component — avoids `FeedList` modification entirely.

3. **`HomeBentoGrid` as Client Component — SSR implications**
   - What we know: The bento grid needs Framer Motion animations. Framer Motion requires `'use client'`. The `HomeBentoGrid` client component receives posts as props (serializable).
   - What's unclear: Does wrapping everything in a Client Component defeat the SSR benefit?
   - Recommendation: This is acceptable — the Server Component (`app/page.tsx`) does the data fetch, and the Client Component only adds animation behavior. The HTML content is still server-rendered via React's `renderToString`. The trade-off is the same as `FeedList`.

---

## Environment Availability

Step 2.6: SKIPPED for most dependencies (this is a pure frontend phase, all within `services/frontend/`).

| Dependency | Required By | Available | Version | Fallback |
|------------|-------------|-----------|---------|---------|
| Node.js | `npm run dev` | Confirmed (project is running) | 22 LTS | — |
| `framer-motion` | `HomeBentoGrid`, animations | Confirmed in `node_modules` | 12.38.0 | — |
| `lucide-react` | `HomeHeroCard` (Bookmark), `TrendingDiscussionCard` (Zap, ArrowRight) | Confirmed via `components.json` iconLibrary | (current) | — |
| Backend API (`/api/posts`) | Live data for home/popular/all | Not required for build; graceful degradation on unreachability | — | Empty state rendering |

All dependencies are available. No install step required.

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Vitest 4.1.5 + React Testing Library (jsdom) |
| Config file | `services/frontend/vitest.config.ts` |
| Setup file | `services/frontend/vitest.setup.ts` |
| Quick run command | `cd services/frontend && npm test -- --run` |
| Full suite command | `cd services/frontend && npm test -- --run` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| UI-FEED-01 | `HomeHeroCard` renders title, category pill, read-time, author | unit | `npm test -- --run components/feed/__tests__/home-hero-card.test.tsx` | ❌ Wave 0 |
| UI-FEED-02 | `TrendingDiscussionCard` renders trending label, participant count, Join Thread link | unit | `npm test -- --run components/feed/__tests__/trending-discussion-card.test.tsx` | ❌ Wave 0 |
| UI-FEED-03 | `HomeBentoGrid` renders curated section when posts ≥ 3 | unit | `npm test -- --run components/feed/__tests__/home-bento-grid.test.tsx` | ❌ Wave 0 |
| UI-FEED-04 | `PostCard` renders `r/{community}` label above title | unit | `npm test -- --run components/feed/__tests__/post-card.test.tsx` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `cd services/frontend && npm test -- --run`
- **Per wave merge:** `cd services/frontend && npm test -- --run`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `services/frontend/components/feed/__tests__/home-hero-card.test.tsx` — covers UI-FEED-01
- [ ] `services/frontend/components/feed/__tests__/trending-discussion-card.test.tsx` — covers UI-FEED-02
- [ ] `services/frontend/components/feed/__tests__/home-bento-grid.test.tsx` — covers UI-FEED-03
- [ ] `services/frontend/components/feed/__tests__/post-card.test.tsx` — covers UI-FEED-04 (modify existing if created in prior phase)

---

## Security Domain

This phase adds no authentication, authorization, or data-handling surfaces. All data flows from backend API (already secured by Traefik JWT middleware) through existing `serverFetch` patterns.

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | No | Auth handled by existing BFF proxy pattern |
| V3 Session Management | No | Session cookie read-only in Server Components; not modified |
| V4 Access Control | No | Posts endpoint is public (no auth required for reading) |
| V5 Input Validation | No | No user input in Phase 11 (all reads, no writes) |
| V6 Cryptography | No | No new crypto surfaces |

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Backend `/api/posts?sort=hot&limit=5` returns results without community filter when `community` param is absent | Code Examples | If backend requires `community` param, home/popular/all fetches return empty; pages show empty state gracefully |
| A2 | `FeedList` with `community=""` correctly passes empty string to backend `apiFetch` for load-more | Don't Hand-Roll | If backend rejects empty `community` param, load-more fails silently in FeedList (already wrapped in try/catch) |
| A3 | Framer Motion 12.x supports the `variants` prop pattern used by `feedListVariants`/`feedItemVariants` | Standard Stack | API breakage unlikely; same version used in FeedList |

---

## Sources

### Primary (HIGH confidence)

- `services/frontend/app/r/[community]/page.tsx` — VERIFIED fetchWithAuth pattern, graceful error handling, BACKEND_URL import
- `services/frontend/lib/api.ts` — VERIFIED serverFetch, BACKEND_URL export, apiFetch patterns
- `services/frontend/lib/types.ts` — VERIFIED Post type fields (imageUrl, community, body, author, commentCount, score, userVote)
- `services/frontend/components/feed/feed-list.tsx` — VERIFIED FeedList props, community="" behavior, feedListVariants import
- `services/frontend/lib/springs.ts` — VERIFIED feedListVariants, feedItemVariants, springs.card exports
- `services/frontend/app/globals.css` — VERIFIED all CSS tokens (--page-max-width, --content-width, --space-*, --font-display, --font-sans, color tokens)
- `services/frontend/app/page.tsx` — VERIFIED current static page structure, getEditorialDate() function
- `services/frontend/app/popular/page.tsx` — VERIFIED stub structure, stale metadata title
- `services/frontend/app/all/page.tsx` — VERIFIED stub structure, stale metadata title
- `services/frontend/components/feed/post-card.tsx` — VERIFIED current structure, insertion point for category label
- `services/frontend/components/feed/sort-bar.tsx` — VERIFIED SortBar props interface, Suspense wrapper
- `services/frontend/next.config.ts` — VERIFIED remotePatterns (MinIO only; no wildcard)
- `services/frontend/package.json` — VERIFIED package versions (Next.js 16.2.6, framer-motion 12.38.0, vitest 4.1.5)
- `.planning/phases/11-home-feed/11-UI-SPEC.md` — VERIFIED complete design contract, component specs, data fetching contract, file change list
- `CLAUDE.md` — VERIFIED technology stack, Tailwind v4 CSS-first config, FOSS constraint

### Secondary (MEDIUM confidence)

- `services/frontend/app/layout.tsx` — Phase 10 completed; layout wraps all pages with `md:pl-[var(--sidebar-width)]` confirmed; home page does not need to account for sidebar offset in its own container
- `services/frontend/components/feed/post-card-hero.tsx` — Confirmed unchanged by Phase 11 per UI-SPEC §Files NOT modified

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — all packages verified via package.json
- Architecture (Server Component + Client Component split): HIGH — verified against existing `app/r/[community]/page.tsx` and `feed-list.tsx` patterns
- Framer Motion in Server Component pitfall: HIGH — confirmed by `feed-list.tsx` line 1 `'use client'`
- Type availability: HIGH — all Post fields verified in `lib/types.ts`
- Image handling pitfall: HIGH — `next.config.ts` remotePatterns confirmed

**Research date:** 2026-05-13
**Valid until:** 2026-06-13 (30 days — stable frontend framework)
