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
| INFRA-01 | Phase 1 | Pending |
| INFRA-02 | Phase 1 | Pending |
| INFRA-03 | Phase 1 | Pending |
| INFRA-04 | Phase 1 | Pending |
| INFRA-05 | Phase 1 | Pending |
| INFRA-06 | Phase 8 | Pending |
| INFRA-07 | Phase 1 | Pending |
| INFRA-08 | Phase 8 | Pending |
| INFRA-09 | Phase 8 | Pending |
| INFRA-10 | Phase 1 | Pending |
| AUTH-01 | Phase 2 | Pending |
| AUTH-02 | Phase 2 | Pending |
| AUTH-03 | Phase 2 | Pending |
| AUTH-04 | Phase 2 | Pending |
| AUTH-05 | Phase 8 | Pending |
| COMM-01 | Phase 3 | Pending |
| COMM-02 | Phase 3 | Pending |
| COMM-03 | Phase 3 | Pending |
| COMM-04 | Phase 3 | Pending |
| COMM-05 | Phase 3 | Pending |
| POST-01 | Phase 3 | Pending |
| POST-02 | Phase 3 | Pending |
| POST-03 | Phase 3 | Pending |
| POST-04 | Phase 3 | Pending |
| POST-05 | Phase 3 | Pending |
| POST-06 | Phase 3 | Pending |
| POST-07 | Phase 3 | Pending |
| VOTE-01 | Phase 3 | Pending |
| VOTE-02 | Phase 4 | Pending |
| VOTE-03 | Phase 3 | Pending |
| VOTE-04 | Phase 3 | Pending |
| VOTE-05 | Phase 3 | Pending |
| VOTE-06 | Phase 3 | Pending |
| COMM-C-01 | Phase 4 | Pending |
| COMM-C-02 | Phase 4 | Pending |
| COMM-C-03 | Phase 4 | Pending |
| COMM-C-04 | Phase 4 | Pending |
| COMM-C-05 | Phase 4 | Pending |
| COMM-C-06 | Phase 4 | Pending |
| SRCH-01 | Phase 5 | Pending |
| SRCH-02 | Phase 5 | Pending |
| SRCH-03 | Phase 5 | Pending |
| SRCH-04 | Phase 5 | Pending |
| SRCH-05 | Phase 5 | Pending |
| MSG-01 | Phase 6 | Pending |
| MSG-02 | Phase 6 | Pending |
| MSG-03 | Phase 6 | Pending |
| MSG-04 | Phase 6 | Pending |
| MSG-05 | Phase 6 | Pending |
| NOTF-01 | Phase 6 | Pending |
| NOTF-02 | Phase 6 | Pending |
| NOTF-03 | Phase 6 | Pending |
| NOTF-04 | Phase 6 | Pending |
| NOTF-05 | Phase 6 | Pending |
| PROF-01 | Phase 4 | Pending |
| PROF-02 | Phase 4 | Pending |
| PROF-03 | Phase 4 | Pending |
| MOD-01 | Phase 7 | Pending |
| MOD-02 | Phase 7 | Pending |
| MOD-03 | Phase 7 | Pending |
| MOD-04 | Phase 7 | Pending |
| MOD-05 | Phase 7 | Pending |
| MOD-06 | Phase 7 | Pending |
| MEDIA-01 | Phase 7 | Pending |
| MEDIA-02 | Phase 7 | Pending |
| MEDIA-03 | Phase 7 | Pending |
| DESIGN-01 | Phase 9 | Pending |
| DESIGN-02 | Phase 9 | Pending |
| DESIGN-03 | Phase 9 | Pending |
| DESIGN-04 | Phase 9 | Pending |
| DESIGN-05 | Phase 9 | Pending |

**Coverage:**
- v1 requirements: 71 total
- Mapped to phases: 71
- Unmapped: 0 ✓

**Phase distribution:**
- Phase 1 (Infrastructure Foundation): INFRA-01, INFRA-02, INFRA-03, INFRA-04, INFRA-05, INFRA-07, INFRA-10 — 7 requirements
- Phase 2 (Auth Service): AUTH-01, AUTH-02, AUTH-03, AUTH-04 — 4 requirements
- Phase 3 (Posts Service + Communities): COMM-01–05, POST-01–07, VOTE-01, VOTE-03–06 — 17 requirements
- Phase 4 (Comments Service + User Profiles): COMM-C-01–06, VOTE-02, PROF-01–03 — 10 requirements
- Phase 5 (Search Service): SRCH-01–05 — 5 requirements
- Phase 6 (Messaging Service + Notifications): MSG-01–05, NOTF-01–05 — 10 requirements
- Phase 7 (Moderation + Media): MOD-01–06, MEDIA-01–03 — 9 requirements
- Phase 8 (API Gateway + Kubernetes): INFRA-06, INFRA-08, INFRA-09, AUTH-05 — 4 requirements
- Phase 9 (Next.js Frontend + Design System): DESIGN-01–05 — 5 requirements

---
*Requirements defined: 2026-05-08*
*Last updated: 2026-05-11 — v1.1 requirements added (DS, UI-AUTH, UI-FEED, UI-COMM, UI-PROF, UI-POST, UI-MSG)*

---

## v1.1 Requirements — Iterating on the UI

Design system overhaul and missing feature UIs. Design reference: `UI mocks/` + `soft_precision/DESIGN.md`.

### Design System (DS)

- [ ] **DS-01**: App uses "Soft Precision" color palette — Electric Blue `#0024c1` primary, off-white `#fbf9f8` background, full neutral scale as specified in `UI mocks/soft_precision/DESIGN.md`
- [ ] **DS-02**: App uses Playfair Display (headings/display) + Hanken Grotesk (body/UI) as the sole type pairing
- [ ] **DS-03**: All interactive containers (buttons, inputs, cards) use 16px corner radius as default
- [ ] **DS-04**: Primary button is Electric Blue fill + white text; secondary is outlined Electric Blue; ghost is text-only
- [ ] **DS-05**: Input fields have 1px border, focus state transitions to Electric Blue, label positioned above field
- [ ] **DS-06**: Cards use 1px hairline border, flat depth with subtle tonal surface shift (no heavy box shadows)
- [ ] **DS-07**: Left sidebar navigation replaces top navbar (Home, Popular, All sections + Create Post + Settings/Help)
- [ ] **DS-08**: App is rebranded to "Editorial Echo" / "Soft Precision News"

### Auth Pages (UI-AUTH)

- [ ] **UI-AUTH-01**: Login page shows centered card with logo, "Editorial Echo" title, email + password fields, "Remember me" checkbox, "Forgot password?" link, and Sign In button
- [ ] **UI-AUTH-02**: Register page shows logo at top, "Join the Echo" heading, first name + last name side-by-side, email field, password with visibility toggle and "Must be at least 8 characters" hint, and "Create Account →" button

### Home Feed (UI-FEED)

- [ ] **UI-FEED-01**: Home page shows a featured editorial hero card (large image, category tag, read-time, Playfair Display title, excerpt, author avatar + name)
- [ ] **UI-FEED-02**: Home page has a trending discussion sidebar panel (top posts with participant count and "Join Thread →" link)
- [ ] **UI-FEED-03**: Home page has a "Curated Signals" secondary section (grid of smaller post cards below the hero)
- [ ] **UI-FEED-04**: Feed post cards display category label in `label-caps` style, Playfair Display title, author, vote count, and comment count

### Community Page (UI-COMM)

- [ ] **UI-COMM-01**: Community page has a header with banner image, community avatar, name, member count, and post count
- [ ] **UI-COMM-02**: Community page has a Join/Leave toggle button that reflects current membership state
- [ ] **UI-COMM-03**: Community page shows an About sidebar with description, creation date, and moderator list
- [ ] **UI-COMM-04**: Community post list uses the DS editorial card style with inline vote controls (upvote/downvote + score)

### User Profile (UI-PROF)

- [ ] **UI-PROF-01**: Profile page shows user avatar, `u/handle`, bio, Post Karma and Comment Karma counters, and Follow + Message action buttons
- [ ] **UI-PROF-02**: Profile page has Posts and Comments tab switcher (Saved tab visible but marked out of scope / not implemented)
- [ ] **UI-PROF-03**: Posts tab displays the user's posts as an editorial card grid with mixed featured and compact card sizes

### Post + Comment Flow (UI-POST)

- [ ] **UI-POST-01**: Post detail page renders the full post body below the title in an editorial reading layout (max-width prose, generous line-height)
- [ ] **UI-POST-02**: Post detail page shows a threaded comment tree with vote controls (upvote/downvote) per comment node
- [ ] **UI-POST-03**: Logged-in user can submit a reply to any comment or post root via an inline reply composer

### Messaging Inbox (UI-MSG)

- [ ] **UI-MSG-01**: Messaging page has a left panel with conversation list (avatar, name, message preview, timestamp) and a search conversations input
- [ ] **UI-MSG-02**: Messaging page has a right chat view with message bubbles (own messages right-aligned in Electric Blue, received left-aligned in gray) and timestamps
- [ ] **UI-MSG-03**: Logged-in user can type and send a new message via a bottom composer (text input + send button)

---

### Out of Scope for v1.1

| Feature | Reason |
|---------|--------|
| Saved posts tab (Profile) | No backend; deferred to v2 |
| Real-time message updates (WebSocket) | Page refresh acceptable; WebSocket is a future addition |
| Community creation UI | Existing form adequate; not in mocks |
| Search page redesign | Not covered by mocks in this milestone |

### Traceability (v1.1)

| Requirement | Phase | Status |
|-------------|-------|--------|
| DS-01 | Phase 10 | Pending |
| DS-02 | Phase 10 | Pending |
| DS-03 | Phase 10 | Pending |
| DS-04 | Phase 10 | Pending |
| DS-05 | Phase 10 | Pending |
| DS-06 | Phase 10 | Pending |
| DS-07 | Phase 10 | Pending |
| DS-08 | Phase 10 | Pending |
| UI-AUTH-01 | Phase 10 | Pending |
| UI-AUTH-02 | Phase 10 | Pending |
| UI-FEED-01 | Phase 11 | Pending |
| UI-FEED-02 | Phase 11 | Pending |
| UI-FEED-03 | Phase 11 | Pending |
| UI-FEED-04 | Phase 11 | Pending |
| UI-COMM-01 | Phase 12 | Pending |
| UI-COMM-02 | Phase 12 | Pending |
| UI-COMM-03 | Phase 12 | Pending |
| UI-COMM-04 | Phase 12 | Pending |
| UI-POST-01 | Phase 12 | Pending |
| UI-POST-02 | Phase 12 | Pending |
| UI-POST-03 | Phase 12 | Pending |
| UI-PROF-01 | Phase 13 | Pending |
| UI-PROF-02 | Phase 13 | Pending |
| UI-PROF-03 | Phase 13 | Pending |
| UI-MSG-01 | Phase 14 | Pending |
| UI-MSG-02 | Phase 14 | Pending |
| UI-MSG-03 | Phase 14 | Pending |

**Coverage:**
- v1.1 requirements: 27 total
- Mapped to phases: 27
- Unmapped: 0 ✓

**Phase distribution:**
- Phase 10 (Design System + Auth Pages): DS-01–DS-08, UI-AUTH-01–UI-AUTH-02 — 10 requirements
- Phase 11 (Home Feed): UI-FEED-01–UI-FEED-04 — 4 requirements
- Phase 12 (Community Page + Post Detail): UI-COMM-01–UI-COMM-04, UI-POST-01–UI-POST-03 — 7 requirements
- Phase 13 (User Profile Page): UI-PROF-01–UI-PROF-03 — 3 requirements
- Phase 14 (Messaging Inbox): UI-MSG-01–UI-MSG-03 — 3 requirements
