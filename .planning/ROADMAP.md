# Roadmap: Reddit Clone — Midcentury Editorial

## Overview

A 9-phase build that delivers a production-grade Reddit clone on a Go microservices stack, deployed locally via Docker Compose and to Kubernetes. The build order is strictly dependency-driven: infrastructure first, then Auth (the universal blocker), then the core content loop (Posts, Comments), then discovery and communication services (Search, Messaging), then hardening (Moderation, Media), then the API gateway and Kubernetes manifests, and finally the Next.js frontend with the Midcentury Editorial design system. Each phase delivers a coherent, independently verifiable capability.

## Phases

**Phase Numbering:**
- Integer phases (1–9): Planned milestone work
- Decimal phases (e.g., 2.1): Urgent insertions via `/gsd-insert-phase`

- [x] **Phase 1: Infrastructure Foundation** - Docker Compose scaffold, proto workspace, K8s namespace skeleton, all infra containers running (completed 2026-05-09)
- [x] **Phase 2: Auth Service** - Register, login, logout, JWT lifecycle, refresh tokens — the universal dependency (completed 2026-05-09)
- [x] **Phase 3: Posts Service + Communities** - Core loop part 1: community CRUD, post CRUD, voting, feed sorting (completed 2026-05-09)
- [ ] **Phase 4: Comments Service + User Profiles** - Core loop part 2: threaded comments, comment voting, karma, user profiles
- [ ] **Phase 5: Search Service** - Elasticsearch full-text search + community autocomplete via Kafka event consumers
- [ ] **Phase 6: Messaging Service + Notifications** - Direct messages, inbox/unread, async in-app notifications via Kafka
- [ ] **Phase 7: Moderation + Media** - Mod actions, image upload to MinIO, OGP link preview scraping
- [ ] **Phase 8: API Gateway + Kubernetes** - Traefik IngressRoute with JWT middleware, full K8s manifests, HPA, network policies
- [ ] **Phase 9: Next.js Frontend + Design System** - Full UI with Midcentury Editorial design system, BFF proxy, SSR pages

## Phase Details

### Phase 1: Infrastructure Foundation
**Goal**: All infrastructure containers run locally via a single `docker compose up` and the proto workspace compiles; Kubernetes namespace skeleton exists
**Mode:** mvp
**Depends on**: Nothing (first phase)
**Requirements**: INFRA-01, INFRA-02, INFRA-03, INFRA-04, INFRA-05, INFRA-07, INFRA-10
**Success Criteria** (what must be TRUE):
  1. `docker compose up` starts all infrastructure containers (PostgreSQL x4, Redis, Kafka KRaft, Elasticsearch, MinIO) and they all pass health checks
  2. `buf generate` compiles the proto workspace without errors and produces Go stubs
  3. No service ports for backend microservices are exposed directly to the host (only Traefik's 80/443/8080 are host-exposed), preventing X-User-ID spoofing
  4. Kubernetes namespace manifests (`reddit-clone`, `reddit-infra`) exist in `k8s/` and can be applied with `kubectl apply` against a local cluster
  5. A `Makefile` target `make dev-up` wraps `docker compose up` and a `make proto` target wraps `buf generate`
**Plans**: 3 plans
Plans:
- [x] 01-01-PLAN.md — Docker Compose infrastructure (all containers with healthchecks)
- [x] 01-02-PLAN.md — Proto workspace + buf generate (health.proto, Go stubs)
- [x] 01-03-PLAN.md — Makefile, K8s namespaces, end-to-end verification

### Phase 2: Auth Service
**Goal**: Users can register, log in, log out, and maintain sessions via JWT — all other services are unblocked for integration
**Mode:** mvp
**Depends on**: Phase 1
**Requirements**: AUTH-01, AUTH-02, AUTH-03, AUTH-04
**Success Criteria** (what must be TRUE):
  1. A new user can register with email and password and receive a 201 response with a JWT access token
  2. A registered user can log in and receive a JWT access token (15 min TTL) and a refresh token stored in Redis (7-day TTL)
  3. A logged-in user can log out and their refresh token is invalidated in Redis (subsequent refresh attempts are rejected with 401)
  4. After a browser refresh, the user remains logged in — the Next.js Route Handler reads the HttpOnly cookie and returns a valid session
  5. The `ValidateToken` gRPC endpoint exists and returns `UserClaims` — Posts, Comments, and Messaging services can call it during integration tests
**Plans**: 4 plans
Plans:
**Wave 1**
- [x] 02-01-PLAN.md — Proto + Go module + JWT package + migrations (contracts)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 02-02-PLAN.md — Register + Login (repository + service layer)
- [x] 02-03-PLAN.md — Logout + RefreshToken (session lifecycle)

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 02-04-PLAN.md — ValidateToken + Docker integration + E2E

### Phase 3: Posts Service + Communities
**Goal**: Logged-in users can create communities, post text/link content, vote, and see ranked feeds — the core Reddit loop is functional
**Mode:** mvp
**Depends on**: Phase 2
**Requirements**: COMM-01, COMM-02, COMM-03, COMM-04, COMM-05, POST-01, POST-02, POST-03, POST-04, POST-05, POST-06, POST-07, VOTE-01, VOTE-03, VOTE-04, VOTE-05, VOTE-06
**Success Criteria** (what must be TRUE):
  1. A logged-in user can create a community and is automatically assigned as its first moderator; a guest can view the community page with description and member count
  2. A logged-in user can create a text post or link post in a community; the post appears in the community feed immediately
  3. A logged-in user can upvote or downvote a post exactly once (changing direction is allowed); vote scores are visible on post cards; double-clicks do not inflate scores
  4. The community feed can be sorted by Hot, New, and Top (with time filters); Hot uses the pre-computed `hot_score` column — no full table scan
  5. Cursor-based pagination works on the feed: requesting the next page after voting does not cause posts to disappear or repeat
  6. Kafka produces `post.created`, `post.updated`, `post.deleted`, and `vote.cast` events that are consumable by downstream services
**Plans**: 4 plans
Plans:
**Wave 1**
- [x] 03-01-PLAN.md — Proto + Go module + Schema + Migrations (contracts + foundation)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 03-02-PLAN.md — Communities + Posts CRUD (repository + service + entrypoint)
- [x] 03-03-PLAN.md — Voting + Feed Ranking (vote upsert + hot_score + cursor pagination)

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 03-04-PLAN.md — Tests + Docker Integration + E2E verification

### Phase 4: Comments Service + User Profiles
**Goal**: Users can participate in threaded discussions on posts and view community karma on user profiles — the full core loop is complete
**Mode:** mvp
**Depends on**: Phase 3
**Requirements**: COMM-C-01, COMM-C-02, COMM-C-03, COMM-C-04, COMM-C-05, COMM-C-06, VOTE-02, PROF-01, PROF-02, PROF-03
**Success Criteria** (what must be TRUE):
  1. A logged-in user can post a top-level comment on a post and reply to any existing comment, up to depth 8; the full comment tree is fetched in a single recursive CTE database call
  2. A logged-in user can upvote or downvote a comment exactly once (changing direction is allowed); double-clicks do not inflate scores
  3. The comment thread can be sorted by Best (Wilson score), New, Top, and Controversial
  4. A user profile page shows username, account creation date, post karma, and comment karma, with a paginated Posts tab and a paginated Comments tab
  5. Kafka produces `comment.created` and `comment.deleted` events — the Search service can consume them in Phase 5
**Plans**: 4 plans
Plans:
**Wave 1**
- [x] 04-01-PLAN.md — Comment CRUD vertical slice (proto + migrations + repository + service + wiring)
- [x] 04-02-PLAN.md — Comment tree CTE + vote idempotency integration tests

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 04-03-PLAN.md — Comment voting + Wilson score + controversial score
- [x] 04-04-PLAN.md — User profiles (karma aggregation + auth gRPC + paginated tabs)

### Phase 5: Search Service
**Goal**: Users can search posts and communities with full-text relevance and get community name autocomplete — the Elasticsearch index is correct from day one
**Mode:** mvp
**Depends on**: Phase 4
**Requirements**: SRCH-01, SRCH-02, SRCH-03, SRCH-04, SRCH-05
**Success Criteria** (what must be TRUE):
  1. Searching for a term returns relevant posts (title + body match) and communities (name + description match) — Elasticsearch returns results ranked by relevance
  2. Search results can be scoped to a specific community by passing a community filter — results from other communities are excluded
  3. After a post is created or edited, it appears in search results within seconds (eventual consistency via Kafka consumer with explicit `FetchMessage`/`CommitMessages` — no auto-commit)
  4. After a post is deleted, it no longer appears in search results
  5. The community name autocomplete endpoint returns prefix-matched community names as a user types in the post-creation form
**Plans**: 4 plans
Plans:
**Wave 1**
- [x] 05-01-PLAN.md — Proto + Go module + Kafka payload enrichment (contracts + workspace)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 05-02-PLAN.md — ES index setup + indexer + Dockerfile + Docker Compose

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 05-03-PLAN.md — Consumer + Search handler + Autocomplete + main.go wiring

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 05-04-PLAN.md — Unit tests + Docker build + E2E verification

### Phase 6: Messaging Service + Notifications
**Goal**: Users can send and receive direct messages and see in-app notifications for replies and DMs
**Mode:** mvp
**Depends on**: Phase 4
**Requirements**: MSG-01, MSG-02, MSG-03, MSG-04, MSG-05, NOTF-01, NOTF-02, NOTF-03, NOTF-04, NOTF-05
**Success Criteria** (what must be TRUE):
  1. A logged-in user can send a direct message to another user; the recipient sees it in their inbox grouped by conversation
  2. A user can view their sent messages and mark received messages as read; the unread DM count badge in the navigation bar updates accordingly
  3. A user receives an in-app notification when someone posts a top-level comment on their post, when someone replies to their comment, or when they receive a direct message
  4. The unread notification count badge is visible in the navigation bar and reflects the actual unread count
  5. Notifications are generated asynchronously — consuming `comment.created` Kafka events does not block the Comments service write path
**Plans**: 5 plans
Plans:
**Wave 1**
- [x] 06-01-PLAN.md — Comment event enrichment in posts service (post_author_id, parent_comment_author_id)
- [x] 06-05-PLAN.md — Messaging module scaffolding (proto + Go module + migrations + test stubs)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 06-02-PLAN.md — Direct messaging vertical slice (send, inbox, sent, mark-read, unread count)
- [x] 06-03-PLAN.md — Notification consumer + notification CRUD (Kafka consumer + handlers)

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 06-04-PLAN.md — main.go wiring + Dockerfile + Docker Compose + unit tests + repository integration tests

### Phase 7: Moderation + Media
**Goal**: Community moderators can manage their communities and posts support image uploads and link previews
**Mode:** mvp
**Depends on**: Phase 4
**Requirements**: MOD-01, MOD-02, MOD-03, MOD-04, MOD-05, MOD-06, MEDIA-01, MEDIA-02, MEDIA-03
**Success Criteria** (what must be TRUE):
  1. A community moderator can remove any post or comment in their community — removed content shows `[removed]` to other users
  2. A community moderator can ban a user from their community (user cannot post or comment) and unban them; bans are community-scoped only
  3. A community moderator can edit the community description/sidebar and sticky one post to the top of the feed
  4. A user can upload a static image when creating an image post — the image is stored in MinIO and displayed as a thumbnail in feed cards and full-size on the post detail page
  5. After a link post is created, the OGP scraper asynchronously fetches `og:title` and `og:image` — within seconds the post card shows the link preview thumbnail
**Plans**: 5 plans
Plans:
**Wave 1**
- [x] 07-01-PLAN.md — DB migrations + proto contracts + repository methods + config (foundation)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 07-02-PLAN.md — Moderation service handlers (RemovePost, RemoveComment, BanUser, UnbanUser, UpdateCommunity, StickyPost)
- [x] 07-03-PLAN.md — Image upload handler + MinIO integration
- [x] 07-04-PLAN.md — OGP consumer + post.created event extension

**Wave 3** *(gap closure — blocked on Wave 2 completion)*
- [x] 07-05-PLAN.md — Gap closure: moderation handlers + cross-cutting service changes (9 failed truths)

### Phase 8: API Gateway + Kubernetes ✓ (2026-05-11)
**Goal**: All services are reachable through Traefik with JWT validation, and complete Kubernetes manifests exist for a full cluster deployment
**Mode:** mvp
**Depends on**: Phase 7
**Requirements**: INFRA-06, INFRA-08, INFRA-09, AUTH-05
**Success Criteria** (what must be TRUE):
  1. All API routes are served through Traefik — direct service ports are inaccessible from outside the Docker network; JWT middleware validates tokens and forwards `X-User-ID` to services
  2. Public routes (`/api/auth/login`, `/api/auth/register`, `/api/search/*`) are accessible without a JWT; all other routes return 401 without a valid token
  3. Kubernetes Deployment, Service, and HPA manifests exist in `k8s/` for all five backend services and the frontend; `kubectl apply -f k8s/` deploys the full stack to a cluster
  4. Kubernetes manifests exist for all infrastructure components (PostgreSQL, Redis, Kafka, Elasticsearch, MinIO) in the `reddit-infra` namespace
  5. NetworkPolicy restricts direct access to backend service pods — only traffic from the Traefik namespace is permitted
**Plans**: 4 plans
Plans:
**Wave 1**
- [x] 08-01-PLAN.md — Traefik JWT middleware in Docker Compose (static config + dynamic config + service labels)
- [x] 08-02-PLAN.md — K8s service Deployments + Services + HPAs (auth, posts, search, messaging, frontend)
- [x] 08-03-PLAN.md — K8s infra StatefulSets + PVCs (PostgreSQL x4, Redis, Kafka, ES, MinIO)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 08-04-PLAN.md — K8s IngressRoutes + JWT Middleware CRD + NetworkPolicies + Traefik Helm values
**UI hint**: no

### Phase 9: Next.js Frontend + Design System
**Goal**: The full Reddit clone is navigable in a browser with the Midcentury Editorial design system applied consistently across every page
**Mode:** mvp
**Depends on**: Phase 8
**Requirements**: DESIGN-01, DESIGN-02, DESIGN-03, DESIGN-04, DESIGN-05
**Success Criteria** (what must be TRUE):
  1. All pages use the Midcentury Editorial design system — serif fonts (Playfair Display or equivalent), column grid, and magazine whitespace are consistent across community, post, comment, profile, search, and inbox pages
  2. The post feed renders cards in an editorial magazine layout (headline, deck, byline); the top post receives the "cover story" hero treatment with a larger card and prominent display
  3. Comment threading uses typographic hierarchy — indentation, rule lines, and type scale — not colored borders; the visual treatment matches the print-editorial aesthetic
  4. Markdown in post bodies is rendered with editorial paragraph spacing, and supports pull quote and drop cap styling
  5. Session persists across browser refreshes via HttpOnly cookie managed by Next.js Route Handler BFF proxy; voting UI is optimistic (updates immediately, reverts on error)
**Plans**: 5 plans
Plans:
**Wave 1**
- [x] 09-01-PLAN.md — Project scaffold + design system tokens + test infrastructure + Wave 0 stubs
**Wave 2** *(blocked on Wave 1 completion)*
- [x] 09-02-PLAN.md — Auth BFF proxy + login/register pages + middleware + Docker/K8s integration
- [x] 09-03-PLAN.md — Community feed with hero card + voting + sort + pagination + post submission
- [x] 09-04-PLAN.md — Post detail + editorial markdown body + threaded comments
**Wave 3** *(blocked on Wave 2 completion)*
- [x] 09-05-PLAN.md — User profile + search results + inbox/notifications
**UI hint**: yes

## Progress

**Execution Order:**
Phases execute in numeric order: 1 → 2 → 3 → 4 → 5 → 6 → 7 → 8 → 9

Note: Phases 5, 6, and 7 depend on Phase 4 but are independent of each other — they can be planned in parallel after Phase 4 completes.

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Infrastructure Foundation | 3/3 | Complete | 2026-05-09 |
| 2. Auth Service | 4/4 | Complete | 2026-05-09 |
| 3. Posts Service + Communities | 0/4 | Planning complete | - |
| 4. Comments Service + User Profiles | 0/TBD | Not started | - |
| 5. Search Service | 0/4 | Planning complete | - |
| 6. Messaging Service + Notifications | 0/5 | Planning complete | - |
| 7. Moderation + Media | 4/5 | Gap closure planned | - |
| 8. API Gateway + Kubernetes | 0/4 | Planning complete | - |
| 9. Next.js Frontend + Design System | 0/5 | Planning complete | - |
