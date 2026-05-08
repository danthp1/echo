# Requirements: Reddit Clone — Midcentury Editorial

**Defined:** 2026-05-08
**Core Value:** Eine vollständig funktionsfähige Reddit-Alternative die lokal per Docker demonstriert und auf Kubernetes deployed werden kann — mit einem unverwechselbaren Midcentury-Print-Look der es von jedem anderen Klon unterscheidet.

## v1 Requirements

Requirements for initial release. Each maps to roadmap phases.

### Infrastructure

- [ ] **INFRA-01**: Full stack runs locally with a single `docker compose up` command
- [ ] **INFRA-02**: Each microservice has its own PostgreSQL database (no shared DB)
- [ ] **INFRA-03**: Redis cluster available for sessions, caching, and unread counts
- [ ] **INFRA-04**: Kafka broker + Zookeeper available for async event propagation
- [ ] **INFRA-05**: Elasticsearch cluster available for full-text search indexing
- [ ] **INFRA-06**: Traefik v3 API Gateway routes HTTP to backend services with JWT middleware
- [ ] **INFRA-07**: Each service exposes a `/health` endpoint for Docker health checks and Kubernetes liveness probes
- [ ] **INFRA-08**: Kubernetes manifests exist for all services (Deployment, Service, HPA) in a `k8s/` directory
- [ ] **INFRA-09**: Kubernetes manifests exist for all infrastructure components (PostgreSQL, Redis, Kafka, Elasticsearch) using two namespaces: `reddit-clone` and `reddit-infra`
- [ ] **INFRA-10**: MinIO (S3-compatible) available locally for image storage

### Authentication

- [ ] **AUTH-01**: User can register with email and password
- [ ] **AUTH-02**: User can log in with email and password and receive a JWT access token (15 min TTL) + refresh token (7 days, stored in Redis)
- [ ] **AUTH-03**: User can log out — refresh token invalidated in Redis
- [ ] **AUTH-04**: User session persists across browser refresh via HttpOnly cookie managed by Next.js Route Handler
- [ ] **AUTH-05**: JWT is validated at the API Gateway (Traefik) — services trust `X-User-ID` header forwarded by gateway

### Communities

- [ ] **COMM-01**: Logged-in user can create a community (subreddit) with name and description
- [ ] **COMM-02**: Logged-in user can join a community
- [ ] **COMM-03**: Logged-in user can leave a community
- [ ] **COMM-04**: User can view a community page with sidebar (description, member count)
- [ ] **COMM-05**: Community creator is automatically assigned as the first moderator

### Posts

- [ ] **POST-01**: Logged-in user can create a text post (markdown body, title max 300 chars) in a community
- [ ] **POST-02**: Logged-in user can create a link post (URL + title) in a community
- [ ] **POST-03**: Logged-in user can create an image post (static image upload to MinIO) in a community
- [ ] **POST-04**: User can view post detail page with full content and comments
- [ ] **POST-05**: Logged-in user can edit their own post (body/title) — "edited" timestamp shown
- [ ] **POST-06**: Logged-in user can delete their own post — shows `[deleted]` placeholder
- [ ] **POST-07**: Post feed is paginated with cursor-based pagination

### Voting & Ranking

- [ ] **VOTE-01**: Logged-in user can upvote or downvote a post (one vote per user per post; changeable)
- [ ] **VOTE-02**: Logged-in user can upvote or downvote a comment
- [ ] **VOTE-03**: Post feed supports Hot sort (Reddit hot algorithm: log10 + time decay)
- [ ] **VOTE-04**: Post feed supports New sort (ORDER BY created_at DESC)
- [ ] **VOTE-05**: Post feed supports Top sort (score DESC, with time filters: day/week/month/year/all)
- [ ] **VOTE-06**: Vote scores are visible on posts and comments

### Comments

- [ ] **COMM-C-01**: Logged-in user can create a top-level comment on a post
- [ ] **COMM-C-02**: Logged-in user can reply to any comment (nested threading, max depth 8)
- [ ] **COMM-C-03**: Logged-in user can edit their own comment — "edited" timestamp shown
- [ ] **COMM-C-04**: Logged-in user can delete their own comment — shows `[deleted]` placeholder
- [ ] **COMM-C-05**: Comment thread supports Best sort (Wilson score lower bound), New, Top, Controversial
- [ ] **COMM-C-06**: Comment tree is stored with adjacency list (`parent_comment_id`) and queried via recursive CTE

### Search

- [ ] **SRCH-01**: User can search posts by title and body (full-text via Elasticsearch)
- [ ] **SRCH-02**: User can search communities by name and description
- [ ] **SRCH-03**: Search results can be scoped to a specific community
- [ ] **SRCH-04**: Search index is updated asynchronously via Kafka events (`post.created`, `post.updated`, `post.deleted`, `community.created`)
- [ ] **SRCH-05**: Community name autocomplete works on the post-creation form

### Messaging

- [ ] **MSG-01**: Logged-in user can send a direct message to another user
- [ ] **MSG-02**: User can view their inbox (received messages, grouped by conversation)
- [ ] **MSG-03**: User can view their sent messages
- [ ] **MSG-04**: User can mark messages as read
- [ ] **MSG-05**: Unread DM count badge is visible in the navigation bar

### Notifications

- [ ] **NOTF-01**: User receives an in-app notification when someone replies to their post (top-level comment)
- [ ] **NOTF-02**: User receives an in-app notification when someone replies to their comment
- [ ] **NOTF-03**: User receives an in-app notification when they receive a direct message
- [ ] **NOTF-04**: Unread notification count badge is visible in the navigation bar
- [ ] **NOTF-05**: Notifications are generated asynchronously via Kafka events (`comment.created`) consumed by a notification service

### User Profiles

- [ ] **PROF-01**: User profile page shows username, account creation date, post karma, and comment karma
- [ ] **PROF-02**: User profile has a Posts tab (paginated list of user's posts)
- [ ] **PROF-03**: User profile has a Comments tab (paginated list of user's comments)

### Moderation

- [ ] **MOD-01**: Community moderator can remove (soft-delete) any post in their community — shows `[removed]`
- [ ] **MOD-02**: Community moderator can remove (soft-delete) any comment in their community — shows `[removed]`
- [ ] **MOD-03**: Community moderator can ban a user from their community (community-scoped ban)
- [ ] **MOD-04**: Community moderator can unban a user from their community
- [ ] **MOD-05**: Community moderator can edit the community description and sidebar
- [ ] **MOD-06**: Community moderator can sticky/pin one post to the top of the community feed

### Media

- [ ] **MEDIA-01**: Image posts support static image upload (single image) stored in MinIO
- [ ] **MEDIA-02**: Images are displayed as thumbnails in feed cards and full-size on post detail
- [ ] **MEDIA-03**: Link posts trigger async Open Graph Protocol scraping on creation (via Kafka `post.created` event) — `og:title` and `og:image` stored and shown in post cards

### Design System

- [ ] **DESIGN-01**: All pages use the Midcentury Editorial design system: serif fonts (e.g., Playfair Display or similar), column grid, magazine whitespace
- [ ] **DESIGN-02**: Post feed renders cards in an editorial magazine layout (headline + deck + byline)
- [ ] **DESIGN-03**: Comment threading uses typographic hierarchy (indentation, rule lines, type scale) — not colored borders
- [ ] **DESIGN-04**: Top-ranked post on a community feed gets "cover story" hero treatment (larger card, prominent display)
- [ ] **DESIGN-05**: Markdown in post bodies is rendered with editorial paragraph spacing; pull quote and drop cap support

---

## v2 Requirements

Deferred to future release. Tracked but not in current roadmap.

### Social & Discovery

- **SOCL-01**: Global "Popular" feed (posts from all communities ranked by hot score)
- **SOCL-02**: Saved posts / bookmarks
- **SOCL-03**: Cross-posting (share post to multiple communities)
- **SOCL-04**: User mentions (`u/username` in comments/posts triggers notification)

### Notifications v2

- **NOTF-V2-01**: Email notifications (requires SMTP, CAN-SPAM/GDPR compliance)
- **NOTF-V2-02**: Notification preference settings

### Moderation v2

- **MOD-V2-01**: Moderator invite system (assign multiple mods to a community)
- **MOD-V2-02**: Mod action log (history of remove/ban actions)
- **MOD-V2-03**: Post lock (disable new comments)
- **MOD-V2-04**: Report button + spam queue

### Profile v2

- **PROF-V2-01**: Avatar upload / custom profile image
- **PROF-V2-02**: Bio / description field on profile
- **PROF-V2-03**: Overview tab (combined posts + comments feed)
- **PROF-V2-04**: User settings / preferences

### Auth v2

- **AUTH-V2-01**: OAuth login (Google, GitHub)
- **AUTH-V2-02**: Two-factor authentication

### Content v2

- **CONT-V2-01**: Rising feed sort
- **CONT-V2-02**: Post flair / tags
- **CONT-V2-03**: Subreddit wiki / documentation pages
- **CONT-V2-04**: Gallery posts (multi-image)
- **CONT-V2-05**: Comment search (Elasticsearch index expansion)

---

## Out of Scope

Explicitly excluded. Documented to prevent scope creep.

| Feature | Reason |
|---------|--------|
| Video uploads | S3/CDN + transcoding pipeline — a separate project |
| Awards / coins / karma marketplace | Reddit monetization layer; no business model needed |
| Live-chat / streaming | Requires WebRTC/HLS infrastructure; separate architectural concern |
| Native mobile apps | Portfolio focus is architecture, not platform coverage |
| Ads / promoted content | No business model needed for portfolio |
| Real-time comment updates (WebSocket) | Page refresh is acceptable for v1; WebSocket is a future architectural addition |
| Email notifications | SMTP + template management + unsubscribe compliance is a sub-project; in-app notifications suffice |
| NSFW / content warnings | Not needed for portfolio demo; communities are implicitly SFW |
| Polls | Pollutes voting data model; out of scope |
| Group messages | One-to-one DMs only for v1 |
| Chat rooms per community | Requires real-time infrastructure |
| External video embeds (YouTube) | Deferred; link posts can reference YouTube but no embed |

---

## Traceability

Which phases cover which requirements. Updated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| INFRA-01 – INFRA-10 | Phase 1 | Pending |
| AUTH-01 – AUTH-05 | Phase 1 | Pending |
| COMM-01 – COMM-05 | Phase 2 | Pending |
| POST-01 – POST-07 | Phase 2 | Pending |
| VOTE-01 – VOTE-06 | Phase 2 | Pending |
| COMM-C-01 – COMM-C-06 | Phase 3 | Pending |
| SRCH-01 – SRCH-05 | Phase 4 | Pending |
| MSG-01 – MSG-05 | Phase 5 | Pending |
| NOTF-01 – NOTF-05 | Phase 5 | Pending |
| PROF-01 – PROF-03 | Phase 3 | Pending |
| MOD-01 – MOD-06 | Phase 6 | Pending |
| MEDIA-01 – MEDIA-03 | Phase 2 | Pending |
| DESIGN-01 – DESIGN-05 | Phase 2 | Pending |

**Coverage:**
- v1 requirements: 57 total
- Mapped to phases: 57
- Unmapped: 0 ✓

---
*Requirements defined: 2026-05-08*
*Last updated: 2026-05-08 after initial definition*
