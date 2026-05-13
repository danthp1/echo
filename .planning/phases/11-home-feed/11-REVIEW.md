---
phase: 11-home-feed
reviewed: 2026-05-13T00:00:00Z
depth: standard
files_reviewed: 12
files_reviewed_list:
  - services/frontend/app/all/page.tsx
  - services/frontend/app/page.tsx
  - services/frontend/app/popular/page.tsx
  - services/frontend/components/feed/__tests__/home-bento-grid.test.tsx
  - services/frontend/components/feed/__tests__/home-hero-card.test.tsx
  - services/frontend/components/feed/__tests__/post-card.test.tsx
  - services/frontend/components/feed/__tests__/trending-discussion-card.test.tsx
  - services/frontend/components/feed/feed-list.tsx
  - services/frontend/components/feed/home-bento-grid.tsx
  - services/frontend/components/feed/home-hero-card.tsx
  - services/frontend/components/feed/post-card.tsx
  - services/frontend/components/feed/trending-discussion-card.tsx
findings:
  critical: 3
  warning: 6
  info: 4
  total: 13
status: issues_found
---

# Phase 11: Code Review Report

**Reviewed:** 2026-05-13T00:00:00Z
**Depth:** standard
**Files Reviewed:** 12
**Status:** issues_found

## Summary

This phase delivers the home feed layout: a bento-grid homepage, `/popular`, `/all` listing pages, and a set of feed card components (`PostCard`, `HomeHeroCard`, `TrendingDiscussionCard`, `HomeBentoGrid`, `FeedList`). The implementation is largely coherent, but several correctness and security issues were found:

- Three critical issues: unvalidated external image URLs rendered directly via `<img>` (XSS / content-injection risk), unvalidated and potentially attacker-controlled `sort` and `range` query parameters forwarded verbatim to the backend, and an empty-string `community` parameter in the `FeedList` load-more path that silently produces incorrect backend queries.
- Six warnings covering logic errors (read-time always produces `2` for empty body, regex capitalisation only works on ASCII, `Curated Signals` section tests the wrong length boundary, nested `initial`/`animate` on stagger children reset the animation), missing error feedback for the load-more action, and a `SortBar` not rendered on the `/popular` page despite the page supporting the `hot` sort.
- Four info-level items: all-todo test suites give zero coverage, `eslint-disable` comments that suppress a legitimate Next.js warning, magic-number slice lengths repeated across components, and commented-out code in eslint suppression blocks.

---

## Critical Issues

### CR-01: Unvalidated external image URLs rendered via `<img>` — XSS / content-injection vector

**File:** `services/frontend/components/feed/home-hero-card.tsx:22-25`, `services/frontend/components/feed/home-bento-grid.tsx:135-139`

**Issue:** Both `HomeHeroCard` and `CuratedCard` suppress the `@next/next/no-img-element` ESLint rule and render `post.imageUrl` directly in a plain `<img src={post.imageUrl}>` tag without any URL validation. The comment justification ("imageUrl may be non-MinIO OGP URL") acknowledges that arbitrary third-party URLs reach this attribute.

A `javascript:` URI or a `data:` URI in `imageUrl` (which any backend-stored post could contain if input validation on the server is insufficient) will execute in some browsers when the image loads or when the element is clicked in older Chromium/Firefox contexts. More concretely, even without script execution, an attacker-controlled URL can beacon the visitor's IP to an external host, load tracking pixels, or cause mixed-content warnings that break HTTPS pages.

The project uses `next/image` everywhere else precisely to avoid this — only these two cards bypass it without a compensating URL allow-list check.

**Fix:** Either validate `imageUrl` before rendering (accept only `https://` URLs pointing to the MinIO origin or a known CDN allow-list), or switch to Next.js `<Image>` with the appropriate `remotePatterns` config, which performs this validation at the framework level:

```tsx
// next.config.ts
images: {
  remotePatterns: [
    { protocol: 'https', hostname: 'minio', port: '9000', pathname: '/**' },
    // add OGP CDN hostnames as needed
  ],
},

// component — replace <img> with:
import Image from 'next/image'
<Image src={post.imageUrl} alt={post.title} fill className="object-cover ..." />
```

If OGP URLs from arbitrary domains are truly required, at minimum sanitise the URL before use:

```tsx
function isSafeImageUrl(url: string): boolean {
  try {
    const parsed = new URL(url)
    return parsed.protocol === 'https:'
  } catch {
    return false
  }
}
// Only render the <img> when isSafeImageUrl(post.imageUrl) is true.
```

---

### CR-02: `sort` and `range` query parameters forwarded to backend without validation

**File:** `services/frontend/app/all/page.tsx:18-21`

**Issue:** `sort` and `range` are read directly from `searchParams` and forwarded to the backend API URL without any allowlist check:

```ts
const { sort = 'new', range = 'week' } = await searchParams
const postsParams = new URLSearchParams({ sort, limit: '20' })
if (sort === 'top') postsParams.set('range', range)
```

`sort` is passed as-is to `/api/posts?sort=<attacker-value>`. An attacker can supply arbitrary strings (e.g. `sort=../../../../etc/passwd` or `sort=__proto__`) as query-string values. Even if the backend rejects unknown sort values cleanly, the raw value also appears in the rendered page via the `SortBar` `currentSort` prop (line 45: `sort as 'hot' | 'new' | 'top'`) where a TypeScript cast hides the mismatch at compile time — an unexpected value will be passed into SortBar's tab-active comparison. The `range` value is similarly unvalidated.

**Fix:** Validate against an explicit allowlist before use:

```ts
const VALID_SORTS = ['hot', 'new', 'top'] as const
const VALID_RANGES = ['day', 'week', 'month', 'year', 'all'] as const
type SortMode = typeof VALID_SORTS[number]
type TopRange  = typeof VALID_RANGES[number]

const rawSort  = (await searchParams).sort  ?? 'new'
const rawRange = (await searchParams).range ?? 'week'
const sort:  SortMode  = (VALID_SORTS  as readonly string[]).includes(rawSort)  ? rawSort  as SortMode  : 'new'
const range: TopRange  = (VALID_RANGES as readonly string[]).includes(rawRange) ? rawRange as TopRange  : 'week'
```

This also removes the need for the `as` casts on lines 45–46.

---

### CR-03: `community` parameter is always empty string in `FeedList` load-more fetch, producing incorrect queries

**File:** `services/frontend/components/feed/feed-list.tsx:43-46`, `services/frontend/app/all/page.tsx:53`, `services/frontend/app/popular/page.tsx:34`

**Issue:** Both `/all/page.tsx` (line 53) and `/popular/page.tsx` (line 34) pass `community=""` to `FeedList`. Inside `loadMore`, this empty string is unconditionally included in the backend query parameters:

```ts
const params = new URLSearchParams({ community, sort })
// produces: community=&sort=hot&cursor=...
```

The backend will receive `community=` (an empty string) rather than no community filter at all. Depending on the backend implementation, this either:
1. Returns zero results (treating `""` as a literal community name that matches nothing), silently ending pagination after the first load, or
2. Errors out with a 400/422 that is caught and silently swallowed by the empty `catch` block.

In either case, "Load more" on `/all` and `/popular` is broken for all users.

**Fix:** Only append `community` when it is non-empty:

```ts
const params = new URLSearchParams({ sort })
if (community) params.set('community', community)
if (cursor)    params.set('cursor', cursor)
```

---

## Warnings

### WR-01: `readTime` always returns `2` when `post.body` is absent — misleading label

**File:** `services/frontend/components/feed/home-hero-card.tsx:12-13`

**Issue:**

```ts
const wordCount = post.body ? post.body.split(/\s+/).length : 0
const readTime  = wordCount > 0 ? Math.ceil(wordCount / 200) : 2
```

When `post.body` is absent (link posts, image posts), `wordCount` is `0`, so `readTime` falls back to the literal `2`. The card then displays "2 min read" for every non-text post regardless of whether that makes sense. A link post has no body to read; displaying "2 min read" is incorrect. More importantly, if the fallback intent is "don't show read time", rendering a fabricated value is misleading.

**Fix:** Return `null` (or `undefined`) when `wordCount === 0` and conditionally omit the label:

```tsx
const readTime = wordCount > 0 ? Math.ceil(wordCount / 200) : null

// In JSX:
{readTime !== null && (
  <span className="text-label-caps text-muted-foreground">{readTime} min read</span>
)}
```

---

### WR-02: Community name capitalisation regex only matches the first ASCII character

**File:** `services/frontend/components/feed/home-bento-grid.tsx:93`, `services/frontend/components/feed/home-bento-grid.tsx:125`, `services/frontend/components/feed/home-hero-card.tsx:11`

**Issue:** All three files use the same two-step transform:

```ts
post.community.replace(/^r\//, '').replace(/^\w/, c => c.toUpperCase())
```

`\w` matches only `[A-Za-z0-9_]`. For a community whose slug begins with a digit (`123news`) or any non-ASCII Unicode letter, the second replacement matches `\d` (capitalising a digit — a no-op) or fails to match at all, leaving the label uncapitalised. This is a logic error for communities with numeric-leading names.

Additionally, `post.community` may already contain `r/` as a prefix (e.g. `"r/programming"`), or may not (e.g. `"programming"`). The `replace(/^r\//, '')` handles the `r/` case but leaves the bare-slug case unchanged. Both formats exist in the `Post` type depending on which backend endpoint supplied the data, so the displayed label is inconsistent across the UI.

**Fix:** Use a locale-aware capitalisation and normalise the input:

```ts
const slug = post.community.replace(/^r\//, '')
const categoryLabel = slug.charAt(0).toUpperCase() + slug.slice(1)
```

---

### WR-03: Nested stagger animation broken — `HomeBentoGrid` re-initialises the "Curated Signals" inner `motion.div`

**File:** `services/frontend/components/feed/home-bento-grid.tsx:71-76`

**Issue:** The "Curated Signals" grid is a second `<motion.div>` with its own `variants={feedListVariants} initial="hidden" animate="visible"`:

```tsx
<motion.div
  variants={feedListVariants}
  initial="hidden"
  animate="visible"
  className="grid ..."
>
```

This creates an independent animation context rather than inheriting from the parent `HomeBentoGrid` stagger container. The `feedListVariants` parent already defines `staggerChildren: 0.04` and `delayChildren: 0.1`, but when `initial` and `animate` are explicitly set on a nested `motion.div`, Framer Motion treats it as a new root — the parent stagger timing is reset and the curated cards all animate simultaneously instead of staggering from the overall feed entrance.

**Fix:** Remove `initial` and `animate` from the nested container and let the variant propagate from the parent:

```tsx
<motion.div
  variants={feedListVariants}
  className="grid ..."
>
```

---

### WR-04: No user-visible error feedback on `loadMore` failure

**File:** `services/frontend/components/feed/feed-list.tsx:51-53`

**Issue:** When the `loadMore` fetch fails, the error is silently swallowed:

```ts
} catch {
  // silently fail — user can retry
}
```

The loading spinner disappears and the button re-enables, but the user receives no indication that loading failed. From the user's perspective the button "did nothing". This is especially problematic on a slow connection where the user may click multiple times, each time receiving no feedback, and exhaust server resources with duplicate requests.

**Fix:** Add minimal error state to display a retry message:

```tsx
const [loadError, setLoadError] = useState(false)

// in catch:
} catch {
  setLoadError(true)
} finally {
  setLoading(false)
}

// in JSX, below the button:
{loadError && (
  <p className="text-label text-destructive text-center mt-2">
    Could not load more posts. Please try again.
  </p>
)}
```

Reset `loadError` at the start of `loadMore` so a retry clears the message.

---

### WR-05: `Curated Signals` section threshold mismatch — renders with only 1 curated post instead of the expected 2

**File:** `services/frontend/components/feed/home-bento-grid.tsx:32`, lines 61–84

**Issue:**

```ts
const curatedPosts = posts.slice(3, 5)
```

`curatedPosts` will contain 1 item when `posts.length === 4`. The section then renders with a single card in a `grid-cols-3` container that spans only one column — a visually broken layout with two empty grid cells. The section comment and test spec (`home-bento-grid.test.tsx` line 8) both say "when posts.length >= 3", meaning the design intent is to show the curated section only when there are enough posts to fill it.

The section renders when `curatedPosts.length > 0`, i.e. when `posts.length >= 4`. But with `posts.length === 4` exactly, only one curated card is shown in a three-column grid. Either the slice should be `posts.slice(3, 6)` (to show up to 3 cards and accept 1–3), or the render condition should be `curatedPosts.length >= 2`.

**Fix:** Decide on the minimum and apply consistently:

```ts
// Option A — allow 1–3 curated cards (grid handles it gracefully):
const curatedPosts = posts.slice(3, 6)

// Option B — only show section if at least 2 curated posts available:
{curatedPosts.length >= 2 && ( ... )}
```

---

### WR-06: `/popular` page has no sort controls — sort is silently hardcoded to `hot`

**File:** `services/frontend/app/popular/page.tsx:18-21`, `services/frontend/app/all/page.tsx:44-48`

**Issue:** The `/popular` page fetches with `sort=hot` and passes `sort="hot"` to `FeedList`. There is no `SortBar` component rendered, so users cannot change the sort order. This is inconsistent with the `/all` page which provides a `SortBar`. If this is intentional (popular = always hot), there is no heading-level explanation for the user. If it is an omission, the page silently provides a subset of functionality compared to `/all`.

Additionally, `FeedList` on `/popular` will use `sort="hot"` in its `loadMore` `URLSearchParams` (correct), but the load-more query also sends `community=` (see CR-03), which will break pagination.

**Fix (if sort controls are desired):** Add `SortBar` similarly to `/all`. If `popular` is intentionally always `hot`, document the decision and ensure users see a `Popular` badge or label that explains the curation.

---

## Info

### IN-01: All test files are entirely `it.todo` — zero executable test coverage

**File:** `services/frontend/components/feed/__tests__/home-bento-grid.test.tsx`, `home-hero-card.test.tsx`, `post-card.test.tsx`, `trending-discussion-card.test.tsx`

**Issue:** Every test case in all four test files is a `it.todo(...)` stub. Running the test suite produces 0 passing assertions and 18 pending todos. The tests exist as design contracts but provide no regression protection. The three bugs found in CR-02, WR-01, and WR-02 would have been caught by even basic render tests.

**Fix:** Implement at minimum the most critical render paths: empty-state rendering, correct URL construction for post links, and the read-time conditional logic. The existing todo descriptions are well-specified — convert them to real tests.

---

### IN-02: `eslint-disable` suppressing `@next/next/no-img-element` obscures the XSS risk

**File:** `services/frontend/components/feed/home-hero-card.tsx:21`, `services/frontend/components/feed/home-bento-grid.tsx:134`

**Issue:** Both files suppress the `no-img-element` ESLint rule with a comment. The rule exists precisely to direct developers toward `next/image` which enforces URL validation and prevents content from unvalidated sources. Suppressing the rule without a compensating URL validation (see CR-01) turns a detectable warning into invisible technical debt.

**Fix:** After implementing the URL validation in CR-01, remove the `eslint-disable` comment and use `<Image>` from `next/image`. If `<img>` must remain for OGP URL reasons, add an inline comment explaining the security justification and the compensating control, rather than suppressing the lint rule globally on the line.

---

### IN-03: Magic-number excerpt lengths duplicated across four components

**File:** `services/frontend/components/feed/home-hero-card.tsx:14`, `services/frontend/components/feed/home-bento-grid.tsx:94`, `services/frontend/components/feed/home-bento-grid.tsx:126`, `services/frontend/components/feed/feed-list.tsx:26`

**Issue:** The excerpt slice length appears four times as different magic numbers: `200` (HomeHeroCard), `100` (SecondaryThreadCard and FeedList deckText), `120` (CuratedCard), `150` (PostCardHero). There is no shared constant or design token for these values. When the design spec changes (e.g. "make excerpts shorter for mobile"), each value must be hunted down individually. The inconsistency also means cards in the same grid show excerpts of noticeably different lengths.

**Fix:** Define named constants in a shared location:

```ts
// lib/feed-constants.ts
export const EXCERPT_HERO_CHARS    = 200
export const EXCERPT_CURATED_CHARS = 120
export const EXCERPT_CARD_CHARS    = 100
```

---

### IN-04: `getEditorialDate()` in `app/page.tsx` uses server-side `new Date()` — timezone is always UTC in containers

**File:** `services/frontend/app/page.tsx:12-20`

**Issue:** `getEditorialDate()` calls `new Date()` on the server. In a Docker/Kubernetes container, the system timezone is typically UTC. A user in New York at 11:00 PM EST will see "Wednesday" in the masthead when their local date is still "Tuesday". This is a cosmetic inconsistency but is visible to all users in non-UTC timezones.

**Fix:** Either compute the editorial date on the client (via a small Client Component with `useEffect`) so it reflects the user's local timezone, or accept UTC and note that in a comment so the behaviour is intentional and documented rather than accidental.

---

_Reviewed: 2026-05-13T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
