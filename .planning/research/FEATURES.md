# Feature Landscape

**Domain:** Social Link Aggregation / Community Discussion Platform (Reddit Clone)
**Researched:** 2026-05-08
**Portfolio context:** Microservices architecture showcase with Midcentury Editorial design

---

## The Reddit Core Loop

Reddit's minimum viable community experience is a four-step cycle:

1. **Post** — A user submits content (link, text, or image) to a community
2. **Vote** — Others upvote or downvote to surface quality
3. **Discuss** — Threaded comments expand the conversation
4. **Discover** — Sorting algorithms (Hot/New/Top) surface the best content over time

Every feature either directly enables this loop or supports the humans who run communities. This framing determines what is table stakes vs. what is decoration.

---

## Table Stakes

Features users expect. Missing any of these causes the experience to feel broken.

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| Email/password auth (register, login, logout) | Without identity, no participation is possible | Low | JWT + bcrypt; no OAuth for v1 |
| Community creation (subreddits) | The atomic unit of Reddit — content lives inside communities | Low | Name, description, public/private type |
| Community membership (join/leave) | Users curate their own feed via subscriptions | Low | Many-to-many user–community relation |
| Text posts | Core content type; self-contained discussion starters | Low | Markdown body, 300-char title |
| Link posts | Original Reddit format; share external content | Low | URL + title; link preview optional |
| Image posts | Expected by all modern users | Medium | Static upload only; no video; serve via local object store or base64 for v1 |
| Upvote / downvote on posts | Primary quality signal; the mechanism that makes Reddit Reddit | Low | dir: 1, 0, -1; one vote per user per thing |
| Upvote / downvote on comments | Same signal at comment level | Low | Same mechanics as post votes |
| Vote score display | Users must see the result of the voting system | Low | Upvotes minus downvotes |
| Nested comments (threaded replies) | Reddit's differentiator from flat forums | Medium | Recursive parent–child relation; depth cap at ~8 levels to avoid runaway nesting |
| Comment sorting (Best/New/Top/Controversial) | Users expect to find the most relevant reply fast | Low | Server-side sort parameter; "Best" = confidence/Wilson score |
| Post feed sorting: Hot | Default experience; what makes Reddit feel alive | Medium | Time-decay algorithm (see Sorting Algorithms section) |
| Post feed sorting: New | Required; shows raw firehose; trusted by power users | Low | Simple ORDER BY created_at DESC |
| Post feed sorting: Top | Required; retrospective best-of; essential for dead communities | Low | ORDER BY score DESC + time filter (day/week/month/year/all) |
| Pagination / cursor-based listing | Without it, feeds become unusable past page 1 | Low | after/before cursors on all listings |
| User profile page | Basic identity and history; users expect to be able to inspect contributors | Low | Username, karma totals, post history, comment history |
| Post + comment karma | Core reputation signal; motivates participation | Low | Sum of net upvotes across posts / comments |
| Post detail view | Clicking a post must show it with all its comments | Low | URL slug + comment tree render |
| Delete own post/comment | Basic content ownership | Low | Soft-delete; show "[deleted]" placeholder |
| Edit own post/comment | Correction is expected | Low | Markdown edit with "edited" timestamp flag |
| Full-text search across posts and communities | Users immediately look for search when they want something | Medium | Elasticsearch with title + body + community name indexing |
| Direct messages (compose + inbox) | Expected for user-to-user contact | Medium | Async; inbox/sent/unread listings |
| In-app notifications (unread badge) | Users expect to know when they received a reply or message | Medium | Notification count in nav; inbox-style listing |
| Community sidebar / about page | Basic community context — description, rules (read-only for v1) | Low | Static markdown description; member count |
| Moderator role on a community | Someone must be able to manage the community they created | Low | Creator auto-assigned as first mod |
| Mod: Remove posts/comments | Essential moderation action | Low | Soft-remove; show "[removed]" placeholder |
| Mod: Ban user from community | Block bad actors | Low | Community-scoped ban; user can still use others |

---

## Differentiators

Features that set this project apart. Not expected by users, but add competitive or portfolio value.

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| Midcentury Editorial design system | Unmistakable visual identity — serif fonts, column grid, magazine whitespace | Medium | The primary portfolio differentiator; must be consistent across every surface |
| Magazine-style post card layout | Posts rendered as editorial cards (headline + deck + byline) instead of compact link rows | Medium | Demonstrates design system discipline; makes the feed feel like a print spread |
| Typography-first comment threading | Visual hierarchy through indentation, rule lines, and type scale instead of colored borders | Medium | Most Reddit clones ignore comment design; this one treats it editorially |
| "Cover story" / pinned post treatment | Top post rendered hero-sized like a magazine cover feature | Low | A single CSS variant; high visual payoff for low effort |
| Readable post body formatting | Markdown rendered with editorial paragraph spacing, drop caps, pull quotes | Medium | Goes beyond basic MD rendering; reinforces the print aesthetic |
| Community "issue" framing | Communities presented as ongoing publications, not just topic buckets | Low | Copywriting + naming convention; no code change |
| Microservices architecture | Demonstrates Kubernetes-ready distributed system design for portfolio viewers | High | The main technical differentiator vs. monolith Reddit clones |
| gRPC inter-service communication | Type-safe contracts between services; unusual in portfolio projects | Medium | Protobuf definitions are a portfolio artifact in themselves |
| Kafka async event propagation | Vote count updates and notifications routed through event bus | High | Shows event-driven architecture; prevents tight coupling |
| Independent service deployability | Each service has its own Dockerfile, health checks, and k8s manifest | Medium | Required by architecture; visible in repo structure |

---

## Anti-Features

Things to deliberately NOT build for portfolio-focused v1. Each has a clear reason.

| Anti-Feature | Why Avoid | What to Do Instead |
|--------------|-----------|-------------------|
| OAuth / social login (Google, GitHub) | Adds Auth service complexity, credential storage, callback flows — not the point | Email/password auth proves identity management without the OAuth dance |
| Video uploads | Requires S3/CDN-class object storage, transcoding pipeline, player component — a separate project | Static image uploads only; link posts can embed YouTube/Vimeo via URL |
| Live streaming | Dedicated real-time infrastructure (WebRTC, HLS) far outside portfolio scope | Out of scope per PROJECT.md |
| Awards / coins / karma marketplace | Reddit's monetization layer; no business model needed here | Karma points are sufficient reputation signal |
| Promoted / sponsored content | No ad targeting, no advertiser API, no business model | Out of scope per PROJECT.md |
| Native mobile apps | Architecture showcase lives in the web tier | Responsive web; PWA meta tags are sufficient |
| Email notifications | SMTP infrastructure, template management, unsubscribe compliance (CAN-SPAM/GDPR) — a whole sub-project | In-app notification badge + inbox listing satisfies the notification requirement |
| Subreddit wiki / documentation pages | Complex permission model, versioning, history — not core loop | Community sidebar description covers the informational need |
| Flair system (user flair, post flair) | Adds a tags/taxonomy layer; real value only at scale | Deferred; post type (text/link/image) is enough categorization for v1 |
| Report / spam queue / automod | Full moderation pipeline is a product in itself | Mod remove + ban is sufficient v1 moderation; report button can be a stub |
| Cross-posting | Requires tracking post lineage across communities; adds UI complexity | Deferred; users can manually share links |
| Live comment updates (WebSocket) | Real-time infra is a separate architecture concern | Page reload / manual refresh is acceptable for v1 |
| Saved posts / bookmarks | Convenience feature; not in the core loop | Deferred to v2 |
| User settings / preferences | Profile display name change is sufficient; theme preferences, notification prefs — deferred | Default settings only; consistent editorial theme is the point |
| NSFW / content warnings | Requires age-gate, per-community toggle, and content filtering pipeline | Not needed for a portfolio demo; communities are implicitly SFW |
| Subreddit discovery / "Popular" / "All" global feed | Cross-community feed adds feed service complexity and cold-start problem | Home feed shows subscribed communities; "Popular" is v2 |
| Related posts / recommendations | ML/recommendation system is a separate discipline | Deferred indefinitely |
| Polls | Separate vote-type that pollutes the voting data model | Out of scope |
| Chat rooms per community | Real-time infra; separate from the async discussion model | Out of scope per PROJECT.md |
| Two-factor authentication | Security feature; valuable in production but not the portfolio focus | Single-factor email/password auth is sufficient for demo |

---

## Sorting Algorithms

The ranking algorithms are a non-trivial implementation detail. Document the exact formulas to implement.

### Hot (default feed sort)

Reddit's hot algorithm weights recency heavily — a new post starts high and decays:

```
score = log10(max(abs(ups - downs), 1)) + sign(ups - downs) * seconds_since_epoch / 45000
```

Key properties:
- Logarithmic score compression: going from 1 to 10 votes matters as much as 10 to 100
- Time component based on Unix epoch (not relative to post creation) — older posts have a permanent offset disadvantage
- Posts decay without needing re-calculation; re-ranking is just ORDER BY score DESC

Implementation note: Compute `hot_score` at vote-write time, store in DB, index for fast ORDER BY. Kafka vote events trigger score recalculation.

### Top

```
ORDER BY (upvotes - downvotes) DESC
```

With time filters: `hour | day | week | month | year | all` applied to `created_at`. Pure score; no decay.

### New

```
ORDER BY created_at DESC
```

Trivial. Most important for fresh communities.

### Controversial

```
ORDER BY (upvotes + downvotes) DESC WHERE (upvotes / (upvotes + downvotes)) BETWEEN 0.4 AND 0.6
```

Surface posts where the community is divided. Compute `controversy_score` at vote time.

### Rising

Short time window (last 6 hours) normalized by age — catches posts gaining traction quickly. Lower priority for v1; can start with just Hot/New/Top.

### Comment sort: Best (Wilson Score Lower Bound)

```
wilson_score = (ups + 1.9208) / (ups + downs) - 1.96 * sqrt((ups * downs / (ups + downs)) + 0.9604) / (ups + downs)
wilson_score = wilson_score / (1 + 3.8416 / (ups + downs))
```

This is the statistically correct sort for ranking comments with few votes. Confidence interval lower bound — a comment with 10 upvotes, 0 downvotes scores higher than one with 100 upvotes, 5 downvotes, because the smaller sample is less certain.

---

## Comment Threading

### Depth

- Recommend cap at depth 8 (Reddit's effective limit). Beyond this, columns collapse to unusable widths.
- Store `depth` and `path` (materialized path pattern, e.g. `0001.0003.0012`) on the comment row for efficient subtree queries without recursion.
- Alternative: adjacency list (parent_id only) with recursive CTE in PostgreSQL. Simpler schema but slower for deep subtrees.
- **Recommendation:** Materialized path for v1. Simpler queries, works well with PostgreSQL.

### Collapse behavior

- Comments below a score threshold collapse by default (Reddit uses ~-4 as the threshold)
- Deep subtrees show "load more comments" stub after depth 3 visible — fetch lazily via the `/api/morechildren` pattern
- This is a frontend concern; backend returns full tree, frontend collapses

### Pagination within threads

- Top-level comments paginate normally (cursor-based)
- Replies load in full up to the depth cap; "continue this thread" links for extremely deep chains
- Infinite scroll within a thread is UX complexity that isn't worth it for v1; static load is fine

---

## Search

### What to index

| Field | Index? | Why |
|-------|--------|-----|
| Post title | Yes | Primary search target |
| Post body (text posts) | Yes | Full content search |
| Post URL (link posts) | Yes (domain extract) | Domain filtering |
| Community name | Yes | Community discovery |
| Community description | Yes | Discovery |
| Comment body | No for v1 | High index volume, low ROI; defer |
| Username | No for v1 | Profile lookup by exact match in DB is sufficient |

### Sort options for search results

`relevance | hot | top | new | comments` — same as Reddit's search sort. Implement relevance (Elasticsearch score) and new for v1; others are easy additions.

### Scoped vs. global search

- Global search (across all communities): required
- Scoped search (`/r/community/search`): implement the same endpoint with a community filter applied; low additional cost

### Autocomplete

- Community name autocomplete on post submission: use Elasticsearch prefix query on community name field
- User search autocomplete: PostgreSQL LIKE or trigram index; no ES needed

---

## Content Types

| Type | v1 | Notes |
|------|-----|-------|
| Text (selfpost) | Yes | Markdown body, required |
| Link | Yes | URL + title; link preview is a "nice to have" |
| Image (static) | Yes | Upload to local storage; single image only |
| Gallery (multi-image) | No | Complexity not justified for v1 |
| Video | No | Out of scope per PROJECT.md |
| Poll | No | Out of scope |
| Link preview (OGP scrape) | Medium priority | Scrape og:title + og:image on submit; store with post; shows editorial card image |

Link preview (Open Graph Protocol scraping) is the one borderline case. It dramatically improves the visual richness of link post cards — important for the magazine aesthetic. Implement as an async Kafka event after post creation: post-service emits `post.created`, a preview-scraper worker fetches OGP tags and updates the post record. No blocking on submit path.

---

## User Profile

What users expect to see on a profile page:

| Element | Include in v1 | Notes |
|---------|--------------|-------|
| Username | Yes | Display name = username for v1 |
| Account created date | Yes | "Member since" |
| Post karma | Yes | Sum of net post upvotes |
| Comment karma | Yes | Sum of net comment upvotes |
| Posts tab | Yes | Paginated list of the user's posts |
| Comments tab | Yes | Paginated list of the user's comments |
| Overview tab (combined) | Nice to have | Mixed posts + comments by recency |
| Saved tab | No | Deferred (save feature not in v1) |
| Awarded tab | No | No awards system |
| Avatar / profile photo | Low priority | Default generated avatar (initials or geometric) is fine; upload is deferred |
| Bio / description | Low priority | Single text field; low value for portfolio demo |

---

## Moderation

### Minimum viable community management

| Action | Who | v1 | Notes |
|--------|-----|----|-------|
| Assign moderators | Mod | No for v1 | Community creator is sole mod; mod invite system deferred |
| Remove (hide) post | Mod | Yes | Soft-remove; show `[removed]` |
| Remove (hide) comment | Mod | Yes | Same |
| Lock post (no new comments) | Mod | Low priority | Useful but not critical |
| Ban user from community | Mod | Yes | Community-scoped ban record |
| Unban user | Mod | Yes | Delete ban record |
| Edit community description/rules | Mod | Yes | Basic community settings |
| Mod log (action history) | Mod | No | Valuable for accountability but deferred; adds schema and UI |
| Sticky post (pinned to top) | Mod | Low priority | Useful for announcements; a single DB flag |
| Automod / spam filter | Mod | No | Out of scope |

---

## Private Messaging

| Aspect | Decision for v1 | Rationale |
|--------|-----------------|-----------|
| Thread model | Flat conversation per pair of users | Threading adds complexity (subject lines, replies-within-messages); flat DMs are simpler and sufficient |
| Real-time delivery | No | Page refresh or manual inbox check is fine for a portfolio demo; WebSocket is a separate architectural concern |
| Inbox / Sent / Unread views | Yes | Three listing endpoints; standard inbox pattern |
| Mark as read | Yes | Required for unread count badge |
| Delete message | Recipient-side soft delete | Standard; sender still sees sent copy |
| Group messages | No | One-to-one only; groups are a separate product |
| Block user | Low priority | Deferred; not in core loop |

---

## Notifications

| Notification type | v1 | Delivery |
|------------------|----|---------|
| Reply to my comment | Yes | In-app inbox item |
| Reply to my post (top-level comment) | Yes | In-app inbox item |
| Direct message received | Yes | In-app inbox item (merged with messages) |
| Mention (`u/username`) | No | Parsing usernames in markdown is complex; deferred |
| Mod action on my post | No | Deferred |
| Community announcement | No | Deferred |
| Email notifications | No | Out of scope (see Anti-Features) |

The notification service should be event-driven: comment-service emits `comment.created`, notification-service consumes it, creates an inbox item for the parent content's author. Kafka makes this clean.

---

## Media / Link Previews

| Feature | v1 | Notes |
|---------|-----|-------|
| Static image upload | Yes | Multipart upload to local MinIO (S3-compatible) or serve from the post service |
| Image display in feed | Yes | Thumbnail in post card; full image on post detail |
| Open Graph preview for link posts | Medium priority | Async scrape on post creation; og:image + og:title stored |
| Inline image rendering in comments | No | Deferred; markdown image syntax allowed but no upload UI |
| GIF support | No | Treat as static image; no animation controls |
| Video | No | Out of scope |
| External video embed (YouTube) | No | Deferred; link posts can link to YouTube but no embed |

---

## Feature Dependencies

```
Auth (register/login)
  └── Community creation (requires logged-in user)
        └── Community membership (join/leave)
              └── Post creation (requires community + auth)
                    ├── Post voting (requires auth + post)
                    ├── Image upload (requires post creation flow)
                    └── Comment creation (requires post)
                          ├── Comment voting (requires auth + comment)
                          └── Comment reply (recursive; requires comment)

Post creation
  └── Link preview scrape (async; non-blocking)

Comment creation
  └── Notification creation (async via Kafka; non-blocking)

Direct message send
  └── Notification creation (async; in-app only)

Vote (post or comment)
  └── Score recalculation → hot_score / controversy_score update

Search
  ├── Post indexing (triggered on post.created event)
  └── Community indexing (triggered on community.created / community.updated)

User profile view
  ├── Post history (requires posts)
  └── Comment history (requires comments)

Moderation
  ├── Remove post/comment (requires mod role on community)
  └── Ban user (requires mod role on community)
```

---

## MVP Recommendation

For a portfolio-focused v1 that demonstrates the full core loop and architectural depth, build in this order:

**Phase 1 — Core loop (must ship together to be meaningful)**
1. Auth (register/login/logout)
2. Community creation + membership
3. Text and link post creation
4. Post voting + hot/new/top sorting
5. Nested comments + comment voting
6. User profile (posts + comments history)

**Phase 2 — Discovery and communication**
7. Full-text search (posts + communities)
8. Direct messages (inbox/sent/unread)
9. In-app notifications (reply + DM)

**Phase 3 — Content richness and moderation**
10. Image post upload
11. Link preview scraping (async OGP)
12. Mod: remove post/comment, ban user
13. Community settings edit

**Defer to "nice to have" layer (not needed for portfolio)**
- Rising sort (implement Hot/New/Top first; Rising adds marginal value)
- Sticky posts (mod convenience; low impact on demo)
- Lock post (moderator ergonomic; not core)
- Overview tab on profile (combined posts + comments)
- Comment collapse threshold (frontend enhancement)
- OGP link previews (visual enhancement; async, low risk to add in Phase 3)

---

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Core loop features | HIGH | Verified against Reddit API spec (Context7) |
| Sorting algorithm formulas | HIGH | Hot formula from Reddit source (well-documented); Wilson score is established statistics |
| Comment threading patterns | HIGH | Verified against Reddit API `morechildren` endpoint behavior |
| Search scope and fields | HIGH | Verified against Reddit API search endpoint |
| Moderation feature set | HIGH | Verified against Reddit API mod endpoints |
| Messaging model | HIGH | Verified against Reddit API message inbox endpoints |
| Anti-feature rationale | MEDIUM | Based on project constraints + portfolio best practices |
| Link preview OGP pattern | MEDIUM | Standard web pattern; not Reddit-specific |

---

## Sources

- Reddit API — Official API reference: https://www.reddit.com/dev/api (via Context7 `/websites/reddit_dev_api`)
- PRAW (Python Reddit API Wrapper) — Model documentation: https://praw.readthedocs.io/en/stable/ (via Context7 `/websites/praw_readthedocs_io_en_stable`)
- Wilson score lower bound: originally described by Edwin Wilson (1927); widely documented for comment ranking
- Hot ranking: Reddit open-sourced the algorithm in 2009; formula is canonical and unchanged
- PROJECT.md constraints: `/Users/I570118/Downloads/Reddit Clone/.planning/PROJECT.md`
