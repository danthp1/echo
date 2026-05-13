# Phase 11: Home Feed - Pattern Map

**Mapped:** 2026-05-13
**Files analyzed:** 7 (6 from UI-SPEC file table + 1 new `home-bento-grid.tsx` required by anti-pattern resolution)
**Analogs found:** 7 / 7

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `services/frontend/app/page.tsx` | page (Server Component) | request-response | `services/frontend/app/r/[community]/page.tsx` | exact |
| `services/frontend/components/feed/home-bento-grid.tsx` | component (Client Component) | event-driven (motion) | `services/frontend/components/feed/feed-list.tsx` | exact |
| `services/frontend/components/feed/home-hero-card.tsx` | component (Server Component) | request-response | `services/frontend/components/feed/post-card-hero.tsx` | role-match |
| `services/frontend/components/feed/trending-discussion-card.tsx` | component (Server Component) | request-response | `services/frontend/components/feed/post-card-hero.tsx` | role-match |
| `services/frontend/components/feed/post-card.tsx` | component (Client Component) | request-response | `services/frontend/components/feed/post-card.tsx` (self) | self-modify |
| `services/frontend/app/popular/page.tsx` | page (Server Component) | request-response | `services/frontend/app/r/[community]/page.tsx` | role-match |
| `services/frontend/app/all/page.tsx` | page (Server Component) | request-response | `services/frontend/app/r/[community]/page.tsx` | exact |

---

## Pattern Assignments

### `services/frontend/app/page.tsx` (page, request-response)

**Action:** Full rewrite — remove static arrays, add server-side fetch, replace JSX with bento grid.

**Analog:** `services/frontend/app/r/[community]/page.tsx`

**Imports pattern** (lines 1–11):
```tsx
import type { Metadata } from 'next'
import { cookies } from 'next/headers'
import { notFound, redirect } from 'next/navigation'
import { FeedList } from '@/components/feed/feed-list'
import { SortBar } from '@/components/feed/sort-bar'
import { CommunitySidebar } from '@/components/community/community-sidebar'
import { Separator } from '@/components/ui/separator'
import { EditorialRule } from '@/components/ui/editorial-rule'
import type { Community, PostsPage } from '@/lib/types'
import { BACKEND_URL } from '@/lib/api'
```

For `app/page.tsx`, replace with:
```tsx
import type { Metadata } from 'next'
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import type { PostsPage } from '@/lib/types'
import { HomeBentoGrid } from '@/components/feed/home-bento-grid'
```

**fetchWithAuth pattern** (lines 24–34 of community page — copy verbatim):
```tsx
async function fetchWithAuth(url: string) {
  const cookieStore = await cookies()
  const sessionToken = cookieStore.get('session')?.value

  const headers: HeadersInit = {}
  if (sessionToken) {
    headers['Authorization'] = `Bearer ${sessionToken}`
  }

  return fetch(url, { headers, next: { revalidate: 0 } })
}
```

**Graceful degradation pattern** (lines 77–87 of community page — posts fetch block):
```tsx
let postsPage: PostsPage = { posts: [], hasMore: false }
try {
  const postsRes = await fetchWithAuth(
    `${BACKEND_URL}/api/posts?${postsParams.toString()}`
  )
  if (postsRes.ok) {
    postsPage = await postsRes.json()
  }
} catch {
  // Network error — render with empty posts
}
```

**CRITICAL DIFFERENCE for home page:** Do NOT call `notFound()` in the catch block (unlike community page lines 50–53). The home page catch must be a silent no-op. The community page pattern uses `notFound()` for its community fetch; copy only the posts-fetch block pattern.

**`getEditorialDate()` function** (lines 34–42 of current `app/page.tsx` — retain verbatim):
```tsx
function getEditorialDate() {
  const now = new Date()
  const weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday']
  const months = [
    'January', 'February', 'March', 'April', 'May', 'June',
    'July', 'August', 'September', 'October', 'November', 'December',
  ]
  return `${weekdays[now.getDay()]}, ${months[now.getMonth()]} ${now.getDate()}`
}
```

**Outer container pattern** (lines 90–91 of community page):
```tsx
<main className="min-h-screen py-[var(--space-2xl)]">
  <div className="grid grid-cols-1 lg:grid-cols-12 gap-[var(--space-xl)] max-w-[var(--page-max-width)] mx-auto px-[var(--space-md)] lg:px-[var(--space-xl)]">
```

For home page (UI-SPEC §1 outer container):
```tsx
<main className="min-h-screen py-[var(--space-2xl)]">
  <div className="max-w-[var(--page-max-width)] mx-auto px-[var(--space-md)] md:px-[var(--space-3xl)]">
```

**Metadata pattern** (lines 19–22 of community page):
```tsx
export async function generateMetadata({ params }: PageProps): Promise<Metadata> {
  const { community } = await params
  return { title: `r/${community} — The Daily Discourse` }
}
```

For home page (static metadata, no params):
```tsx
export const metadata: Metadata = {
  title: 'Editorial Echo',
  description: 'Soft Precision News — a curated editorial community',
}
```

---

### `services/frontend/components/feed/home-bento-grid.tsx` (component, event-driven)

**Action:** Create new Client Component. Server Component `app/page.tsx` passes `Post[]` as props; this component owns all Framer Motion wrappers and renders `HomeHeroCard`, `TrendingDiscussionCard`, secondary thread card, and curated cards.

**Analog:** `services/frontend/components/feed/feed-list.tsx`

**`'use client'` directive and imports pattern** (lines 1–10 of feed-list.tsx):
```tsx
'use client'

import { useState } from 'react'
import { motion } from 'framer-motion'
import { feedListVariants, feedItemVariants } from '@/lib/springs'
import { PostCardHero } from '@/components/feed/post-card-hero'
import { PostCard } from '@/components/feed/post-card'
import type { Post } from '@/lib/types'
import { apiFetch } from '@/lib/api'
```

For `home-bento-grid.tsx`:
```tsx
'use client'

import { motion } from 'framer-motion'
import { feedListVariants, feedItemVariants } from '@/lib/springs'
import { HomeHeroCard } from '@/components/feed/home-hero-card'
import { TrendingDiscussionCard } from '@/components/feed/trending-discussion-card'
import Link from 'next/link'
import { ArrowUpRight } from 'lucide-react'
import type { Post } from '@/lib/types'
```

**Motion stagger wrapper pattern** (lines 70–79 of feed-list.tsx):
```tsx
<motion.div
  variants={feedListVariants}
  initial="hidden"
  animate="visible"
  className="space-y-[var(--space-2xl)]"
>
  {/* Hero card — first post gets cover story treatment */}
  <motion.div variants={feedItemVariants}>
    <PostCardHero post={heroPost} />
  </motion.div>
```

For `home-bento-grid.tsx` — stagger with 0.1s between sidebar items (per UI-SPEC §Framer Motion):
```tsx
<motion.div variants={feedListVariants} initial="hidden" animate="visible">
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
      {secondaryPost && (
        <motion.div variants={feedItemVariants}>
          {/* secondary thread card inline JSX */}
        </motion.div>
      )}
    </div>
  </div>
</motion.div>
```

**Empty state pattern** (lines 54–65 of feed-list.tsx):
```tsx
if (posts.length === 0) {
  return (
    <div className="flex flex-col items-center justify-center py-[var(--space-3xl)] text-center">
      <p className="text-heading font-display font-bold text-muted-foreground mb-2">
        Nothing here yet.
      </p>
      <p className="text-body text-muted-foreground">
        Be the first to post in this community.
      </p>
    </div>
  )
}
```

For `home-bento-grid.tsx`, copy the structure but use Phase 11 copy: heading = "Nothing yet." and body = "Be the first to post in any community."

---

### `services/frontend/components/feed/home-hero-card.tsx` (component, Server Component)

**Action:** Create new file. No `'use client'` — pure Server Component. Receives a single `Post` prop.

**Analog:** `services/frontend/components/feed/post-card-hero.tsx`

**Interface pattern** (lines 13–15 of post-card-hero.tsx):
```tsx
interface PostCardHeroProps {
  post: Post
}
```

For `home-hero-card.tsx`:
```tsx
interface HomeHeroCardProps {
  post: Post
}
```

**postUrl + deckText derivation pattern** (lines 22–27 of post-card-hero.tsx):
```tsx
const postUrl = `/r/${post.community}/comments/${post.id}`
const deckText =
  post.body
    ? post.body.slice(0, 150) + (post.body.length > 150 ? '…' : '')
    : post.url ?? ''
```

For `home-hero-card.tsx`, add category and read-time derivation:
```tsx
const postUrl = `/r/${post.community}/comments/${post.id}`
const categoryLabel = post.community.replace(/^r\//, '').replace(/^\w/, c => c.toUpperCase())
const wordCount = post.body ? post.body.split(/\s+/).length : 0
const readTime = wordCount > 0 ? Math.ceil(wordCount / 200) : 2
const excerpt = post.body?.slice(0, 200)
```

**Container article pattern** — new design (image-top, not border-l-4). Do NOT copy the `border-l-4 border-accent` from `post-card-hero.tsx` line 34. Use UI-SPEC §3 instead:
```tsx
<article className="bg-card border border-border rounded-[var(--radius)] overflow-hidden flex flex-col group cursor-pointer shadow-[0px_10px_30px_rgba(0,51,255,0.04)]">
```

**Image section** — use plain `<img>` (not Next.js `<Image>`) because `imageUrl` may be a non-MinIO OGP URL. Refer to `post-card-hero.tsx` lines 37–47 for the aspect-ratio image pattern, but switch to plain `<img>`:
```tsx
{/* post-card-hero.tsx analog for reference (uses <Image fill> for MinIO-only images): */}
{post.type === 'image' && post.imageUrl && (
  <div className="relative w-full aspect-[21/9] overflow-hidden">
    <Image src={post.imageUrl} alt={post.title} fill className="object-cover" />
  </div>
)}
```

For `home-hero-card.tsx` (plain `<img>`, fixed height, any imageUrl source):
```tsx
<div className="relative h-64 md:h-80 w-full overflow-hidden bg-muted">
  {post.imageUrl ? (
    // eslint-disable-next-line @next/next/no-img-element
    <img
      src={post.imageUrl}
      alt={post.title}
      className="w-full h-full object-cover transition-transform duration-500 group-hover:scale-105"
    />
  ) : (
    <div className="h-64 md:h-80 w-full bg-muted" aria-hidden="true" />
  )}
</div>
```

**Community badge pattern** (lines 51–59 of post-card-hero.tsx):
```tsx
<div className="flex items-center gap-2 mb-3">
  <Link
    href={`/r/${post.community}`}
    className="text-label font-medium text-accent uppercase tracking-wider hover:underline"
    onClick={(e) => e.stopPropagation()}
  >
    r/{post.community}
  </Link>
</div>
```

For `home-hero-card.tsx`, the badge is a pill (not a link):
```tsx
<div className="flex items-center gap-3 mb-4">
  <span className="bg-primary text-primary-foreground text-label-caps uppercase px-3 py-1 rounded-full">
    {categoryLabel}
  </span>
  <span className="text-label-caps text-muted-foreground">{readTime} min read</span>
</div>
```

**Headline link pattern** (lines 62–65 of post-card-hero.tsx):
```tsx
<Link href={postUrl} className="group block">
  <h2 className="text-display font-display font-bold text-foreground group-hover:text-accent transition-colors leading-tight mb-4">
    {post.title}
  </h2>
</Link>
```

For `home-hero-card.tsx` (h3, 32px, `text-primary` not `text-accent`):
```tsx
<Link href={postUrl} className="block mb-4">
  <h3 className="text-[32px] font-display font-bold text-foreground leading-[1.3] group-hover:text-primary transition-colors">
    {post.title}
  </h3>
</Link>
```

**Byline row pattern** (lines 87–106 of post-card-hero.tsx):
```tsx
<div className="flex items-center gap-3 text-label text-muted-foreground mb-4">
  <span className="flex items-center gap-1">
    <span className="font-medium text-foreground">u/{post.author}</span>
  </span>
  ...
</div>
```

For `home-hero-card.tsx` bottom row (author + bookmark, no vote strip — per UI-SPEC §3):
```tsx
<div className="flex items-center justify-between border-t border-border pt-4">
  <div className="flex items-center gap-2">
    <div className="w-8 h-8 rounded-full bg-muted flex items-center justify-center">
      <span className="text-label-caps font-medium text-muted-foreground">
        {post.author[0]?.toUpperCase()}
      </span>
    </div>
    <span className="text-label-caps font-medium text-foreground">u/{post.author}</span>
  </div>
  <button aria-label="Bookmark post" className="hover:text-primary transition-colors">
    <Bookmark className="h-4 w-4" aria-hidden="true" />
  </button>
</div>
```

---

### `services/frontend/components/feed/trending-discussion-card.tsx` (component, Server Component)

**Action:** Create new file. No `'use client'`. Receives a single `Post` prop.

**Analog:** `services/frontend/components/feed/post-card-hero.tsx` (structural reference for prop pattern + postUrl derivation)

**Imports** — new icons needed (not in post-card-hero.tsx):
```tsx
import Link from 'next/link'
import { Zap, ArrowRight } from 'lucide-react'
import type { Post } from '@/lib/types'
```

**Interface pattern** (mirrors post-card-hero.tsx lines 13–15):
```tsx
interface TrendingDiscussionCardProps {
  post: Post
}
```

**postUrl derivation** (mirrors post-card-hero.tsx line 22):
```tsx
const postUrl = `/r/${post.community}/comments/${post.id}`
```

**Container pattern** (UI-SPEC §4 — distinctive blue background):
```tsx
<article className="bg-[#E6EBFF] border border-[#0033ff] rounded-[var(--radius)] p-6 group cursor-pointer relative overflow-hidden shadow-[0px_10px_30px_rgba(0,51,255,0.04)]">
```

**Decorative bolt icon** (UI-SPEC §4):
```tsx
<Zap
  className="absolute top-0 right-0 p-4 text-primary opacity-10 group-hover:opacity-20 transition-opacity"
  style={{ width: '4rem', height: '4rem' }}
  aria-hidden="true"
/>
```

**Label pattern** (mirrors post-card-hero.tsx line 56 community link style but as a static `<span>`):
```tsx
<span className="text-label-caps text-primary uppercase tracking-widest">
  Trending Discussion
</span>
```

**Title link pattern** (mirrors post-card-hero.tsx lines 62–65):
```tsx
<Link href={postUrl} className="block mb-3">
  <h4 className="text-[24px] font-display font-bold text-foreground leading-[1.4] group-hover:text-primary transition-colors">
    {post.title}
  </h4>
</Link>
```

**Participant / avatar row** (no existing analog — new for Phase 11):
```tsx
<div className="flex items-center gap-3 mb-4">
  {/* 3 placeholder avatar divs */}
  <div className="flex -space-x-2">
    {[0, 1, 2].map((i) => (
      <div key={i} className="w-6 h-6 rounded-full bg-muted border-2 border-[#E6EBFF]" />
    ))}
  </div>
  <span className="text-label-caps text-muted-foreground">
    +{post.commentCount} participating
  </span>
</div>
```

**"Join Thread" link** (mirrors post-card-hero.tsx link pattern for `href`, but uses `ArrowRight`):
```tsx
<Link
  href={postUrl}
  className="text-primary text-label-caps font-medium hover:underline flex items-center gap-1"
>
  Join Thread
  <ArrowRight className="h-4 w-4" aria-hidden="true" />
</Link>
```

---

### `services/frontend/components/feed/post-card.tsx` (component, Client Component — modify)

**Action:** Add category label above the existing headline `<Link>` block. Minimal change.

**Analog:** Self — current file `services/frontend/components/feed/post-card.tsx`

**Current insertion point** (lines 53–59 of post-card.tsx — the headline block):
```tsx
      <div className="p-[var(--space-md)]">
        {/* Headline */}
        <Link href={postUrl} className="group block mb-2">
          <h3 className="text-heading font-display font-bold text-foreground group-hover:text-accent transition-colors leading-tight">
            {post.title}
          </h3>
        </Link>
```

**Addition** — insert immediately after `<div className="p-[var(--space-md)]">` and before the headline `<Link>`:
```tsx
        {/* Category label — UI-FEED-04 */}
        <p className="text-label-caps text-muted-foreground uppercase mb-1">
          r/{post.community}
        </p>
```

No other changes to `post-card.tsx`. All existing structure (deck, link preview, byline, VoteStrip) remains unchanged. The `post.community` field is already available in the `Post` type (confirmed `lib/types.ts` line 17).

**Color note:** Use `text-muted-foreground` (NOT `text-primary` or `text-accent`). The UI-SPEC §7 explicitly marks this "NOT accent color (subordinate metadata)."

---

### `services/frontend/app/popular/page.tsx` (page, Server Component — modify)

**Action:** Replace stub content with server-side fetch + `FeedList`. Remove `EditorialRule`, `Button`, `TrendingUp` imports.

**Analog:** `services/frontend/app/r/[community]/page.tsx`

**Imports pattern** (combining community page lines 1–10 and feed-list lines 1–10):
```tsx
import type { Metadata } from 'next'
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import { FeedList } from '@/components/feed/feed-list'
import type { PostsPage } from '@/lib/types'
```

**Metadata** — update stale title from current stub line 7–10:
```tsx
// Current (stale):
export const metadata: Metadata = {
  title: 'Popular — The Daily Discourse',
  description: 'The most popular posts on The Daily Discourse right now.',
}

// New:
export const metadata: Metadata = {
  title: 'Popular — Editorial Echo',
  description: 'The most discussed posts across all communities.',
}
```

**Server fetch pattern** (from community page lines 77–87, adapted — no community param):
```tsx
let postsPage: PostsPage = { posts: [], hasMore: false }
try {
  const cookieStore = await cookies()
  const token = cookieStore.get('session')?.value
  const headers: HeadersInit = token ? { Authorization: `Bearer ${token}` } : {}
  const res = await fetch(`${BACKEND_URL}/api/posts?sort=hot&limit=20`, {
    headers,
    next: { revalidate: 0 },
  })
  if (res.ok) postsPage = await res.json()
} catch {
  // Backend unreachable — render empty state gracefully
}
```

**Layout pattern** (matches community page line 90–91 outer container, stripped to single column):
```tsx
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
```

**FeedList `community=""` pattern** (confirmed `feed-list.tsx` lines 39–42): Passing `community=""` causes `loadMore` to build `?community=&sort=hot` — the backend accepts empty community as "all communities."

**FeedList empty state copy issue:** The current `FeedList` empty state (lines 55–65) says "Nothing here yet. / Be the first to post in this community." The Popular page needs "Nothing popular yet. / Post something great and watch it rise." Resolution: add optional `emptyHeading` and `emptyBody` props to `FeedList` with defaults, OR pass custom empty state from the page above `FeedList` when `postsPage.posts.length === 0`.

---

### `services/frontend/app/all/page.tsx` (page, Server Component — modify)

**Action:** Replace stub content with server-side fetch + `SortBar` + `FeedList`. Handle `sort` and `range` searchParams.

**Analog:** `services/frontend/app/r/[community]/page.tsx` (exact match — same pattern with searchParams)

**Imports pattern** (community page lines 1–10, adapted):
```tsx
import type { Metadata } from 'next'
import { cookies } from 'next/headers'
import { BACKEND_URL } from '@/lib/api'
import { FeedList } from '@/components/feed/feed-list'
import { SortBar } from '@/components/feed/sort-bar'
import type { PostsPage } from '@/lib/types'
```

**searchParams handling** (community page lines 36–38):
```tsx
interface PageProps {
  searchParams: Promise<{ sort?: string; range?: string }>
}

// In page function:
const { sort = 'new', range = 'week' } = await searchParams
```

**Metadata** — update stale title from current stub line 7–10:
```tsx
// Current (stale):
export const metadata: Metadata = {
  title: 'All — The Daily Discourse',
  description: 'Every post across all communities on The Daily Discourse.',
}

// New:
export const metadata: Metadata = {
  title: 'All Posts — Editorial Echo',
  description: 'Every post across all communities.',
}
```

**Server fetch with sort param** (community page lines 70–87, adapted):
```tsx
const postsParams = new URLSearchParams({
  sort,
  ...(sort === 'top' && { range }),
})

let postsPage: PostsPage = { posts: [], hasMore: false }
try {
  const cookieStore = await cookies()
  const token = cookieStore.get('session')?.value
  const headers: HeadersInit = token ? { Authorization: `Bearer ${token}` } : {}
  const res = await fetch(`${BACKEND_URL}/api/posts?${postsParams.toString()}&limit=20`, {
    headers,
    next: { revalidate: 0 },
  })
  if (res.ok) postsPage = await res.json()
} catch { /* Backend unreachable */ }
```

**SortBar usage** (community page lines 112–116):
```tsx
<SortBar
  currentSort={sort as 'hot' | 'new' | 'top'}
  currentRange={range as 'day' | 'week' | 'month' | 'year' | 'all'}
/>
```

SortBar is already wrapped in `Suspense` internally (sort-bar.tsx line 97–101) — no external `Suspense` wrapper needed.

**Layout pattern** (single column, same as Popular):
```tsx
<main className="py-[var(--space-2xl)]">
  <div className="max-w-[var(--content-width)] mx-auto px-[var(--space-md)]">
    <h1 className="text-headline font-display font-bold mb-2">All Posts</h1>
    <p className="text-body text-muted-foreground mb-8">
      Every post across all communities.
    </p>
    <SortBar currentSort={sort as 'hot' | 'new' | 'top'} currentRange={range as 'day' | 'week' | 'month' | 'year' | 'all'} />
    <div className="mt-[var(--space-lg)]">
      <FeedList
        posts={postsPage.posts}
        hasMore={postsPage.hasMore}
        cursor={postsPage.cursor}
        community=""
        sort={sort}
      />
    </div>
  </div>
</main>
```

---

## Shared Patterns

### Server-Side Auth Token Injection
**Source:** `services/frontend/app/r/[community]/page.tsx` lines 24–34
**Apply to:** `app/page.tsx`, `app/popular/page.tsx`, `app/all/page.tsx`
```tsx
async function fetchWithAuth(url: string) {
  const cookieStore = await cookies()
  const sessionToken = cookieStore.get('session')?.value
  const headers: HeadersInit = {}
  if (sessionToken) {
    headers['Authorization'] = `Bearer ${sessionToken}`
  }
  return fetch(url, { headers, next: { revalidate: 0 } })
}
```

### Graceful Network Error Handling
**Source:** `services/frontend/app/r/[community]/page.tsx` lines 77–87
**Apply to:** All three page files — catch block must NOT call `notFound()` or `throw`
```tsx
let postsPage: PostsPage = { posts: [], hasMore: false }
try {
  const postsRes = await fetchWithAuth(`${BACKEND_URL}/api/posts?...`)
  if (postsRes.ok) {
    postsPage = await postsRes.json()
  }
} catch {
  // Network error — render with empty posts
}
```

### Framer Motion Stagger Animations
**Source:** `services/frontend/components/feed/feed-list.tsx` lines 5, 70–89; `services/frontend/lib/springs.ts` lines 36–54
**Apply to:** `home-bento-grid.tsx`
```tsx
import { feedListVariants, feedItemVariants } from '@/lib/springs'

// feedListVariants: staggerChildren: 0.04, delayChildren: 0.1
// feedItemVariants: hidden { opacity: 0, y: 16 } → visible { opacity: 1, y: 0 }

<motion.div variants={feedListVariants} initial="hidden" animate="visible">
  <motion.div variants={feedItemVariants}>
    {/* card content */}
  </motion.div>
</motion.div>
```

### `postUrl` Construction
**Source:** `services/frontend/components/feed/post-card.tsx` line 24; `post-card-hero.tsx` line 22
**Apply to:** `home-hero-card.tsx`, `trending-discussion-card.tsx`, inline JSX in `home-bento-grid.tsx`
```tsx
const postUrl = `/r/${post.community}/comments/${post.id}`
```

### Card Container Shadow
**Source:** UI-SPEC §3 color table (Phase 10 auth card pattern)
**Apply to:** `home-hero-card.tsx`, `trending-discussion-card.tsx`, secondary thread card, curated cards
```tsx
className="... shadow-[0px_10px_30px_rgba(0,51,255,0.04)]"
```

### Image Hover Scale
**Source:** UI-SPEC §Interaction States
**Apply to:** `home-hero-card.tsx`, curated cards in `home-bento-grid.tsx`
```tsx
className="object-cover transition-transform duration-500 group-hover:scale-105"
// Requires parent: className="... overflow-hidden group"
```

### FeedList with Global Feed (`community=""`)
**Source:** `services/frontend/components/feed/feed-list.tsx` lines 39–42
**Apply to:** `app/popular/page.tsx`, `app/all/page.tsx`
```tsx
// community="" causes loadMore to build: ?community=&sort=hot
// Backend treats empty community as "no filter" (all communities)
<FeedList
  posts={postsPage.posts}
  hasMore={postsPage.hasMore}
  cursor={postsPage.cursor}
  community=""
  sort="hot"  // or sort={sort} for all page
/>
```

### Test File Structure
**Source:** `services/frontend/components/editorial/__tests__/HeroCard.test.tsx` (entire file)
**Apply to:** New test files for `home-hero-card.tsx`, `trending-discussion-card.tsx`, `home-bento-grid.tsx`, `post-card.tsx`
```tsx
import { describe, it, expect } from 'vitest'
import { render, screen } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ComponentUnderTest } from '@/components/feed/component-under-test'

function makeQueryClient() {
  return new QueryClient({ defaultOptions: { queries: { retry: false } } })
}
function Wrapper({ children }: { children: React.ReactNode }) {
  return (
    <QueryClientProvider client={makeQueryClient()}>{children}</QueryClientProvider>
  )
}

const mockPost = {
  id: '1',
  title: 'Test Post',
  body: 'Test body',
  author: 'testuser',
  community: 'testcommunity',
  score: 42,
  userVote: null as null,
  type: 'text' as const,
  createdAt: new Date().toISOString(),
  commentCount: 5,
}
```

---

## No Analog Found

All files have analogs. No entries in this section.

---

## Critical Anti-Patterns (extracted from RESEARCH.md)

| Anti-Pattern | Risk | Resolution |
|---|---|---|
| `motion.*` JSX in `app/page.tsx` (Server Component) | Build error — Framer Motion requires `'use client'` | Extract bento grid into `home-bento-grid.tsx` (Client Component); Server Component passes `Post[]` as props |
| Calling `notFound()` in home page catch block | Home page shows 404 when Docker not running | Catch block is a no-op; sets `postsPage = { posts: [], hasMore: false }` |
| `<Image>` for hero card with non-MinIO `imageUrl` | Runtime error — hostname not in `remotePatterns` | Use plain `<img>` tag in `HomeHeroCard` and curated cards |
| `text-primary` for PostCard category label | Category label looks like an action element | Use `text-muted-foreground` (gray), per UI-SPEC §7 explicit note |
| Stale metadata titles in Popular/All pages | Browser tab shows "The Daily Discourse" | Update to "Popular — Editorial Echo" and "All Posts — Editorial Echo" |
| Using `EditorialRule` for masthead hairline | Inconsistent with new masthead design | Use `border-b border-border pb-6` directly on the `<section>` |

---

## Metadata

**Analog search scope:** `services/frontend/app/`, `services/frontend/components/feed/`, `services/frontend/lib/`
**Files scanned:** 11 source files + 2 test files
**Pattern extraction date:** 2026-05-13
