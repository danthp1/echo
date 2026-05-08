# Project Research Summary

**Project:** Reddit Clone — Midcentury Editorial
**Domain:** Social Link Aggregation / Community Discussion Platform (Microservices)
**Researched:** 2026-05-08
**Confidence:** HIGH

## Executive Summary

This is a full Reddit clone built as a portfolio-grade microservices showcase with a distinctive Midcentury Editorial design identity (magazine-style typography, serif fonts, column grids). Research confirms the standard expert approach: a feature-based microservice split in Go, with gRPC for inter-service communication, grpc-gateway + Traefik for external REST ingress, per-service PostgreSQL databases, Redis for caching and sessions, Kafka for async event propagation, and Elasticsearch for full-text search. The frontend is Next.js with App Router, using Route Handlers as a thin BFF proxy and Tailwind CSS v4 for the editorial design system. The entire stack is FOSS and self-hostable, matching the project's constraints.

The recommended build approach follows a strict dependency graph: infrastructure first, then Auth Service (the universal blocker), then Posts and Comments (the core loop), then Search and Messaging (discovery and communication), then API gateway configuration and the frontend last. This order is non-negotiable — Posts, Comments, and Messaging services all require Auth's `ValidateToken` gRPC endpoint to exist before integration testing is possible, and the frontend cannot be completed without a finalized gateway routing table.

The highest-risk areas are Elasticsearch index integrity (dynamic mapping must be disabled before any indexing occurs or the index is permanently corrupt), Kafka consumer offset management (auto-commit in kafka-go will silently drop messages on crash — explicit `FetchMessage`/`CommitMessages` is required), and vote idempotency (missing a unique constraint on the votes table allows phantom counts that are nearly impossible to correct after the fact). These three pitfalls have HIGH recovery cost and must be addressed at schema/initialization time, not retrofitted later. All other pitfalls are moderate risk with LOW recovery cost.

---

## Key Findings

### Recommended Stack

The Go microservices stack is well-validated with all versions confirmed against official registries. Every service runs two listeners in the same binary: a gRPC server (`:5005X`) for internal mesh calls and a grpc-gateway HTTP mux (`:808X`) for Traefik ingress. Traefik v3 routes by path prefix, validates JWTs using built-in middleware, and forwards `X-User-ID`/`X-Username` headers downstream — services trust these headers and perform no redundant JWT crypto. Kafka 4.0 is KRaft-native (no Zookeeper container required), which simplifies the Docker Compose topology meaningfully.

See `.planning/research/STACK.md` for full version table and installation commands.

**Core technologies:**
- Go 1.26.3: all backend microservices — static binaries, first-class gRPC and Kubernetes tooling
- Next.js 16.2.6 (TypeScript 6, React 19): frontend with App Router SSR and Route Handler BFF proxy
- Tailwind CSS 4.3.0 + `@tailwindcss/typography`: Midcentury Editorial design system, CSS-first config
- gRPC-Go v1.81.0 + grpc-gateway v2.29.0: type-safe inter-service contracts + REST/JSON external API
- buf CLI v1.69.0: replaces raw protoc; single `buf generate` produces all Go stubs and OpenAPI specs
- PostgreSQL 17 (pgx/v5): one database instance per service — database-per-service isolation enforced
- Redis 8.6 (go-redis/v9): session tokens, hot-post sorted sets, unread counters, comment counts
- Apache Kafka 4.0.2 KRaft (kafka-go v0.4.51): async event bus for post/comment/vote events
- Elasticsearch 8.19.15 AGPL (go-elasticsearch/v9): full-text search index, read-side projection
- Traefik v3.6.15: API gateway, JWT middleware, path-prefix routing, Docker label discovery

**Avoid:** `github.com/golang/protobuf` (deprecated), `github.com/dgrijalva/jwt-go` (CVE), `lib/pq` (maintenance mode), Zookeeper with Kafka 4.x, `olivere/elastic` (unmaintained), Next.js Pages Router, Docker Compose v1.

### Expected Features

See `.planning/research/FEATURES.md` for full feature table with complexity ratings and dependency tree.

**Must have (table stakes) — v1:**
- Auth: register/login/logout (email/password, JWT + bcrypt, no OAuth)
- Communities: create, join/leave, sidebar/description
- Posts: text, link, and image post types; create/edit/delete
- Voting: upvote/downvote on posts and comments; score display
- Feed sorting: Hot (time-decay formula), New, Top — computed `hot_score` column, not on-read
- Comment threading: nested replies, depth cap 8, recursive CTE query for full tree in one DB call
- Comment sorting: Best (Wilson Score lower bound), New, Top
- User profiles: post karma, comment karma, posts tab, comments tab
- Moderation: remove post/comment, ban/unban user from community, edit community settings
- Direct messages: inbox/sent/unread, mark-as-read, soft-delete
- In-app notifications: reply-to-post, reply-to-comment, DM received (Kafka-driven, async)
- Full-text search: posts (title + body) and communities, global + community-scoped

**Should have (competitive differentiators):**
- Midcentury Editorial design system: the primary visual differentiator — must be consistent across every surface
- Magazine-style post cards and editorial comment threading
- "Cover story" hero treatment for top/pinned post
- Open Graph link preview scraping (async Kafka worker after post creation)
- Microservices architecture, gRPC contracts, and Kafka event bus as visible portfolio artifacts

**Defer to v2+:**
- OAuth/social login, video uploads, email notifications, NSFW system, subreddit wikis, flair, cross-posting, polls, saved posts, Rising sort, live comment updates, global "Popular" feed, user settings/preferences

### Architecture Approach

The system uses a feature-based microservice split with five Go services (Auth, Posts, Comments, Search, Messaging), each owning its own PostgreSQL database and communicating exclusively via gRPC calls or Kafka events — no cross-service DB queries. Traefik is the single external ingress point; it validates JWTs and forwards identity headers. The Next.js frontend uses Server Components for SSR and Route Handlers as a cookie-aware BFF proxy, eliminating the need for a separate BFF service. State is stateless in all service containers; persistence flows through PostgreSQL, Redis, and Kafka, making horizontal scaling via Kubernetes HPA straightforward.

See `.planning/research/ARCHITECTURE.md` for full component boundaries, data ownership map, Kafka topic structure, Kubernetes manifests patterns, and port conventions.

**Major components:**
1. Auth Service (`:50051`/`:8081`) — user credentials, JWT lifecycle, refresh tokens in Redis; the universal dependency
2. Posts Service (`:50052`/`:8082`) — communities, posts, voting, karma, feed ranking; primary Kafka producer
3. Comments Service (`:50053`/`:8083`) — threaded comments, comment voting; recursive CTE tree fetch
4. Search Service (`:50054`/`:8084`) — Elasticsearch read projection; Kafka consumer only; no PostgreSQL
5. Messaging Service (`:50055`/`:8085`) — direct messages, unread counters in Redis
6. Traefik v3 — API gateway, JWT validation, path-prefix routing, claim header forwarding
7. Next.js Frontend (`:3000`) — SSR via Server Components, BFF via Route Handlers, Midcentury design

### Critical Pitfalls

See `.planning/research/PITFALLS.md` for complete list of 10 critical pitfalls with code samples and recovery strategies.

1. **Elasticsearch dynamic mapping (index corruption)** — Disable `dynamic: true` immediately; define explicit index mappings in a startup migration before any Kafka consumer runs. Recovery from mapping conflicts requires full index deletion and event replay. Address in Phase 5 (Search Service), day one.

2. **Kafka auto-commit message loss** — `kafka-go`'s `ReadMessage` auto-commits before processing. Use `FetchMessage` + `CommitMessages` (explicit commit) so the Search service only advances its offset after a confirmed Elasticsearch write. The Elasticsearch upsert must use `_id = post_id` for idempotency. Address in Phase 5.

3. **Vote idempotency missing** — Without `PRIMARY KEY (user_id, post_id)` on the votes table and `ON CONFLICT DO UPDATE` in the vote handler, double-clicks and network retries inflate scores permanently. Define the constraint in the initial migration. Address in Phase 3 (Posts Service) and Phase 4 (Comments Service).

4. **Hot score computed on read** — Inlining the hot formula into `ORDER BY` causes full table scans. Store `hot_score DOUBLE PRECISION` as a column, recompute at vote time, and add `CREATE INDEX ON posts(community_id, hot_score DESC)`. Feed queries become `O(log n)`. Address in Phase 3 schema migration — never defer.

5. **`X-User-ID` header injection** — Services that trust `X-User-ID` from any caller are vulnerable to spoofing if ports are exposed directly. In Docker Compose, do not publish service ports (only Traefik). In Kubernetes, apply `NetworkPolicy` restricting ingress to the Traefik namespace only. Address in Phase 1 (Docker Compose) and Phase 7 (K8s).

---

## Implications for Roadmap

Based on the dependency graph from ARCHITECTURE.md and feature ordering from FEATURES.md, the following 8-phase structure is recommended. The ordering is not stylistic — it reflects hard build dependencies.

### Phase 1: Infrastructure Foundation
**Rationale:** All services depend on PostgreSQL, Redis, Kafka, and Elasticsearch being available and healthy. Docker Compose is the local development runtime; its correctness gates all subsequent phases. This is also when port exposure security must be set correctly (X-User-ID spoofing pitfall). Kubernetes namespace and manifest templates can be scaffolded here.
**Delivers:** Docker Compose file with all infrastructure services, health checks, and correct port exposure; Kubernetes namespace definitions; Makefile targets; buf workspace and proto directory structure; README for proto field numbering rules.
**Addresses:** X-User-ID header injection (Docker Compose port exposure), protobuf field numbering discipline, Kafka advertised listener configuration.
**Avoids:** Port exposure security hole, Zookeeper (use Kafka 4.0 KRaft), shared PostgreSQL across services.

### Phase 2: Auth Service
**Rationale:** Auth is the universal blocker. Posts, Comments, and Messaging all need `ValidateToken`. The gRPC keepalive pattern and protobuf field numbering convention established here must be copied to every subsequent service. JWT secret management and bcrypt cost are security decisions made once.
**Delivers:** `AuthService` gRPC + grpc-gateway HTTP; register, login, logout, token refresh, `ValidateToken` endpoints; `auth_db` migrations; Redis refresh token storage; Traefik routes for `/api/auth/*`.
**Implements:** Auth Service component boundary, JWT lifecycle, Redis session pattern.
**Avoids:** gRPC connection starvation (establish keepalive pattern here), protobuf field renumbering (document rule in proto README), bcrypt rounds too low (use cost 12).
**Research flag:** Standard patterns — well-documented JWT + bcrypt + gRPC. Skip research phase.

### Phase 3: Posts Service (Core Loop — Part 1)
**Rationale:** Communities and posts are the foundation of the content model. Voting and feed sorting complete the primary user loop. This phase establishes the Kafka producer pattern used by all subsequent services, and the vote idempotency and hot score patterns that cannot be retrofitted later.
**Delivers:** `PostsService` gRPC + HTTP; community CRUD + membership; text/link post CRUD; post voting with UPSERT idempotency; hot/new/top feed listing with `hot_score` column and index; user profile (karma aggregates); Kafka producer for `post.created`, `post.updated`, `post.deleted`, `vote.cast`.
**Addresses:** Vote idempotency (unique constraint + UPSERT), hot score pre-computation (column + index), service-level authorization (ownership checks on edit/delete).
**Avoids:** Hot score computed on read, missing vote unique constraint, gateway-as-orchestrator.
**Research flag:** Standard patterns — skip research phase.

### Phase 4: Comments Service (Core Loop — Part 2)
**Rationale:** Nested comments complete the core Reddit loop. The CTE query for tree fetching must be written correctly from the start; N+1 query patterns are catastrophic and hard to find later. Comment voting follows the same idempotency pattern established in Phase 3.
**Delivers:** `CommentsService` gRPC + HTTP; threaded comments with `parent_comment_id` adjacency list; recursive CTE tree query (single DB round trip); comment voting with UPSERT idempotency; Wilson Score comment sorting; Redis comment count per post; Kafka producer for `comment.created`, `comment.deleted`, `vote.cast`.
**Addresses:** Comment tree N+1 queries (recursive CTE from day one), comment vote idempotency.
**Avoids:** Per-node recursive Go loading, missing comment vote unique constraint.
**Research flag:** Standard patterns — recursive CTE is well-documented PostgreSQL feature. Skip research phase.

### Phase 5: Search Service
**Rationale:** Search is a pure read-side projection — it has no write path from users and depends entirely on Kafka events from Posts and Comments. The Elasticsearch explicit mappings and `FetchMessage`/`CommitMessages` consumer pattern are the two highest-recovery-cost pitfalls in the entire project; they must be correct on day one.
**Delivers:** `SearchService` gRPC + HTTP; Elasticsearch index initialization with explicit mappings for `posts` and `communities` indices; Kafka consumers for all Post/Community/Comment events; `Search` gRPC endpoint with relevance and new sort; search-after-delete and search-after-edit consumers.
**Addresses:** Elasticsearch dynamic mapping corruption (explicit mappings before first event), Kafka auto-commit message loss (FetchMessage/CommitMessages), Elasticsearch Bulk API silent errors (per-item error checking).
**Avoids:** Dynamic mapping, auto-commit, silently incomplete index.
**Research flag:** Moderate complexity — Elasticsearch mapping setup and kafka-go explicit commit are non-obvious. Consider a brief research task during planning for the Bulk API error-handling pattern.

### Phase 6: Messaging Service
**Rationale:** Direct messages have no dependencies on Posts or Comments (only Auth), so this phase can be deprioritized. It is architecturally simpler than other services — no Kafka, no Elasticsearch, just PostgreSQL + Redis unread counters.
**Delivers:** `MessagingService` gRPC + HTTP; send message, list conversations, get messages, mark-as-read; Redis unread counter per user; soft-delete (recipient-side); Kafka-driven in-app notifications for DMs.
**Addresses:** Flat DM model (no threading complexity), polling-based delivery (no WebSocket).
**Research flag:** Standard patterns — skip research phase.

### Phase 7: API Gateway and Kubernetes
**Rationale:** Traefik configuration and Kubernetes manifests can only be finalized once all backend services are available and health-checking. This phase hardens security (network policies, graceful shutdown hooks, resource limits for HPA) and produces the deployment artifacts that are a core portfolio deliverable.
**Delivers:** Traefik `IngressRoute` CRD with JWT middleware per route; Kubernetes Deployments, Services, HPAs for all services; `reddit-clone` and `reddit-infra` namespaces; `NetworkPolicy` restricting direct service access; `preStop` hooks and `terminationGracePeriodSeconds`; Kubernetes Secrets for all service credentials; Helm chart for Traefik IngressController.
**Addresses:** X-User-ID header injection (network policy), graceful shutdown (preStop hooks), HPA broken without resource requests (explicit resource requests/limits), Docker Compose port exposure cleanup.
**Avoids:** Missing network policies, pods without resource limits, HPA showing `<unknown>/70%`.
**Research flag:** Kubernetes network policy syntax and Traefik IngressRoute middleware reference syntax benefit from a brief research pass during planning. Consider a targeted research task.

### Phase 8: Next.js Frontend and Design System
**Rationale:** Frontend can develop UI components against mocked API responses early, but full integration requires gateway routing to be finalized. The Midcentury Editorial design system is the primary visual differentiator and must be implemented consistently across every surface — it is not an afterthought.
**Delivers:** Next.js App Router frontend; Tailwind CSS v4 Midcentury Editorial design system (serif typography, column grid, magazine whitespace); Server Components for SSR post/community pages; Route Handler BFF proxy with HttpOnly cookie auth; React Query for client-side vote UI; magazine-style post cards, hero cover story treatment, editorial comment threading; all page routes integrated with gateway.
**Addresses:** Next.js BFF auth forwarding (explicit Authorization header injection from cookie), Optimistic vote UI with error reversion, cursor-based pagination to survive votes without position reset.
**Avoids:** Pages Router, JWT accessible via JavaScript, page-reload-based vote UI.
**Research flag:** Tailwind CSS v4 CSS-first config and `@tailwindcss/typography` editorial customization may benefit from a focused research pass during design system planning. The Midcentury theme requires deliberate typographic decisions.

### Phase Ordering Rationale

- Auth before everything else because `ValidateToken` is a hard dependency for Posts, Comments, and Messaging integration testing.
- Posts before Comments because comments reference `post_id` by value — but Posts does not need Comments running, so Phase 3 can be fully tested in isolation.
- Comments before Search because the Search service consumes `comment.created` events; Kafka topics must exist and have data before Search consumer testing is meaningful.
- Search after Comments (not before) because searching empty indices proves nothing; real data from Posts and Comments makes search verification meaningful.
- Messaging at Phase 6 (not Phase 2) because it has zero impact on the primary user loop and only depends on Auth — it can slip without blocking anything.
- Gateway at Phase 7 (not Phase 1) because Traefik's routing table is only stable once all backend health endpoints exist. Docker Compose Traefik labels are written per service in their own phase, not centrally.
- Frontend last because it integrates everything and benefits from complete, stable API contracts. UI component development can begin in parallel earlier, but full integration testing requires Phase 7 to be complete.

### Research Flags

Phases likely needing a deeper research pass during planning:
- **Phase 5 (Search Service):** Elasticsearch `FetchMessage`/`CommitMessages` pattern + Bulk API per-item error handling are non-obvious; a focused research task on the Search service's Kafka consumer loop is recommended.
- **Phase 7 (API Gateway / Kubernetes):** Traefik `IngressRoute` JWT middleware provider suffix syntax (`@kubernetescrd` vs `@docker`), Kubernetes `NetworkPolicy` podSelector syntax for namespace-scoped ingress restrictions, and HPA resource request requirements are worth a targeted research pass.
- **Phase 8 (Frontend):** Tailwind CSS v4 CSS-first configuration (no `tailwind.config.js`) and `@tailwindcss/typography` customization for the Midcentury Editorial theme are new enough that documentation patterns should be verified before implementation.

Phases with standard, well-documented patterns (skip `/gsd-research-phase`):
- **Phase 1 (Infrastructure):** Docker Compose v2 service definitions, health checks, and Kafka 4.0 KRaft configuration are well-documented with clear official examples.
- **Phase 2 (Auth Service):** JWT + bcrypt + gRPC + PostgreSQL is the most documented Go microservice pattern in existence.
- **Phase 3 (Posts Service):** PostgreSQL UPSERT, pre-computed columns, and composite index creation are standard SQL patterns.
- **Phase 4 (Comments Service):** Recursive CTE with depth cap is a documented PostgreSQL pattern with multiple official examples.
- **Phase 6 (Messaging Service):** Simple CRUD service with Redis counter — no novel patterns.

---

## Confidence Assessment

| Area | Confidence | Notes |
|------|------------|-------|
| Stack | HIGH | All versions verified against Go module proxy, npm registry, Docker Hub. Compatibility matrix explicitly checked. Alternatives considered and rejected with rationale. |
| Features | HIGH | Core loop and sorting algorithms verified against official Reddit API spec and open-source algorithm documentation. Anti-feature rationale is MEDIUM (based on project constraints + portfolio best practices, not user research). |
| Architecture | HIGH | Component boundaries, data ownership, Kafka topic structure, port conventions, and build order dependency graph all verified against official gRPC-Go, Traefik, Kubernetes, and Next.js docs. |
| Pitfalls | HIGH | All 10 critical pitfalls verified against official documentation (gRPC-Go keepalive docs, kafka-go README, Elasticsearch bulk API docs, Kubernetes HPA docs). Recovery strategies are based on real patterns. |

**Overall confidence:** HIGH

### Gaps to Address

- **Kafka advertised listener config for Kubernetes:** ARCHITECTURE.md notes that `KAFKA_ADVERTISED_LISTENERS` must be set correctly per environment (Docker vs. K8s). The exact env var values for the KRaft Kafka 4.0 image in Kubernetes will need verification during Phase 1 and Phase 7.
- **Traefik JWT middleware (free tier vs. Hub):** PITFALLS.md notes the middleware is available "via plugin or Traefik Hub." The exact configuration for the free Traefik v3.6 JWT middleware (not Hub) should be confirmed during Phase 7 research. The STACK.md states it is built-in, but the configuration surface needs verification against the v3.6 changelog.
- **OGP link preview async worker:** FEATURES.md recommends an async Kafka-based OGP scraping worker as a Phase 3 addition. This worker is not assigned to any named service in ARCHITECTURE.md — it would likely be a goroutine within the Posts service consuming its own `post.created` events. The implementation pattern should be scoped during Phase 3 planning.
- **Wilson Score comment sorting performance:** The Wilson Score formula requires per-comment computation. Whether to store `wilson_score` as a column (like `hot_score`) or compute on read for comment-level data should be decided in Phase 4 planning. Given comment volumes are typically lower than post feed volumes, on-read computation may be acceptable — but the decision should be explicit.
- **Notification service placement:** FEATURES.md specifies notification creation as a Kafka consumer of `comment.created`. ARCHITECTURE.md does not define a dedicated Notification service — it is implied to live within the Messaging service. This needs explicit scoping during Phase 6 planning.

---

## Sources

### Primary (HIGH confidence)

- Go module proxy (`proxy.golang.org`) — all Go package versions
- npm registry (`registry.npmjs.org`) — Next.js, React, TypeScript, Tailwind versions
- Docker Hub (`hub.docker.com`) — Redis 8.6, Elasticsearch 8.19.15, Kafka 4.0.2, PostgreSQL 17
- Context7 `/grpc/grpc-go` — gRPC-Go keepalive, interceptors, service registration, anti-patterns, retry policy
- Context7 `/grpc-ecosystem/grpc-gateway` — HTTP/gRPC mux pattern, HTTP status mapping, error handling
- Context7 `/websites/doc_traefik_io_traefik` — JWT middleware, Docker Compose labels, IngressRoute CRDs
- Context7 `/websites/kubernetes_io` — HPA v2, NetworkPolicy, Secrets envFrom, preStop hooks
- Context7 `/segmentio/kafka-go` — consumer groups, FetchMessage/CommitMessages explicit commit pattern
- Context7 `/websites/elastic_co_guide_en_elasticsearch_reference_8_19` — dynamic mapping, bulk API errors, near-real-time refresh
- Context7 `/jackc/pgx` — pgxpool v5, connection pooling, PostgreSQL arrays
- Context7 `/golang-migrate/migrate` — CLI usage, PostgreSQL driver
- Context7 `/bufbuild/buf` — v2 config format, `buf generate`
- Context7 `/vercel/next.js` — App Router, Route Handler proxy pattern, authentication guide
- Context7 `/tailwindlabs/tailwindcss.com` — v4 CSS-first config, PostCSS plugin
- Context7 `/redis/go-redis` — v9 installation, pipeline, INCR, SET with TTL
- Reddit API official reference (`reddit.com/dev/api`) — core loop, sorting, moderation, messaging endpoints
- Elastic blog — AGPL re-open-source announcement for ES 8.x/9.x
- Reddit hot ranking algorithm — open-source canonical formula (2009, unchanged)
- Wilson Score lower bound — Edwin Wilson (1927), widely documented for ranking

### Secondary (MEDIUM confidence)

- Context7 `/golang-jwt/jwt` — v5 HS256 signing code patterns (source reputation medium per STACK.md)
- PRAW documentation (`praw.readthedocs.io`) — Reddit model documentation for feature verification
- Portfolio best practices — anti-feature rationale (project constraints + community consensus)

---

*Research completed: 2026-05-08*
*Ready for roadmap: yes*
