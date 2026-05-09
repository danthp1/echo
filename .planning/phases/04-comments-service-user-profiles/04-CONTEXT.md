# Phase 4: Comments Service + User Profiles - Context

**Gathered:** 2026-05-09
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 4 extends the existing **posts service** (`services/posts/`) to add:
- Threaded comment CRUD (create, edit, delete) with adjacency-list storage and recursive CTE fetch
- Comment voting (upvote/downvote, idempotent) with Wilson-score-based sort pre-computation
- Comment thread sorting: Best (Wilson lower bound), New, Top, Controversial
- User profile endpoint: username, account creation date, post karma, comment karma, paginated Posts tab, paginated Comments tab
- Kafka event publication: `comment.created` and `comment.deleted` events (consumed by Phase 5 Search)

**Not in this phase:** separate comments microservice, comments DB container, frontend rendering (Phase 9), search indexing of comments (Phase 5), notifications on comment replies (Phase 6).

</domain>

<decisions>
## Implementation Decisions

### Service & Database Boundary
- **D-01:** Comments (and comment votes) are added to the **existing posts service binary** (`services/posts/`) — no new service container or Go binary. The posts service becomes the Posts + Comments + Profiles service.
- **D-02:** Comments share the **posts DB** (`postgres-posts`, port 5433). New tables (`comments`, `comment_votes`) are added as additional migrations within `services/posts/migrations/`. No new PostgreSQL container for Phase 4.
- **D-03:** Comment karma is **computed on read** from the `comment_votes` table: `SUM(upvotes) - SUM(downvotes)` across all user comments. No counter column on users table.
- **D-04:** The user profile endpoint lives in the **posts service** and aggregates both post karma (from `votes` table) and comment karma (from `comment_votes` table) in a single handler. No cross-service calls needed since both tables are in the posts DB.

### Comment Sort Algorithm Storage
- **D-05:** Best sort uses a **pre-computed `best_score REAL NOT NULL DEFAULT 0.0` column** on the `comments` table, indexed for fast ORDER BY scans. Pattern mirrors `hot_score` in the `posts` table.
- **D-06:** Controversial sort storage is **Claude's discretion** — given `best_score` is pre-computed, Claude may choose to pre-compute `controversial_score` as well or compute it inline in ORDER BY (formula: `(upvotes + downvotes) / (ABS(upvotes - downvotes) + 1)`).
- **D-07:** Sort scores (`best_score`, any other pre-computed scores) are **recomputed synchronously inside the VoteComment handler**, in the same database transaction as the vote upsert. Matches the synchronous `hot_score` update pattern in the posts vote handler.

### Comment Tree Shape & Depth
- **D-08:** The API always fetches the **full tree up to depth 8** in a single recursive CTE query. No lazy-loading or "load more replies" pagination in this phase.
- **D-09:** The API response is a **flat list of comments with `parent_comment_id` fields**. The frontend (Phase 9) builds the tree client-side from the flat list.
- **D-10:** Sort order (Best/New/Top/Controversial) applies to **top-level comments only**. Replies within each sub-thread are always ordered by New (created_at ASC). This matches Reddit's sort behavior.

### Claude's Discretion
- Controversial sort storage (pre-computed column vs. inline formula) — Claude chooses the most efficient approach given `best_score` is already pre-computed.
- Exact column names beyond `best_score` for the comments table schema.
- Whether to add partial indexes (e.g., `WHERE NOT is_deleted`) on comment sort columns (recommended, matching posts pattern).
- gRPC service name and proto package for the new comment and profile RPCs within `posts.v1` or a new `comments.v1` proto package.
- Pagination strategy for user profile Posts and Comments tabs (cursor-based or offset — cursor preferred for consistency with posts feed).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Stack & Version Constraints
- `CLAUDE.md` §Technology Stack — All pinned versions (Go 1.26.3, grpc v1.81.0, pgx v5.9.2, kafka-go v0.4.51, etc.)
- `CLAUDE.md` §What NOT to Use — Explicitly banned patterns
- `CLAUDE.md` §Stack Patterns by Context — Docker Compose patterns for single-node services

### Phase Requirements
- `.planning/REQUIREMENTS.md` §Comments — COMM-C-01 through COMM-C-06
- `.planning/REQUIREMENTS.md` §Votes — VOTE-02 (comment voting)
- `.planning/REQUIREMENTS.md` §User Profiles — PROF-01, PROF-02, PROF-03
- `.planning/ROADMAP.md` §Phase 4 — Success criteria (5 items) that define done

### Existing Code to Extend
- `services/posts/migrations/000003_create_votes.up.sql` — Vote table schema and idempotency pattern (`PRIMARY KEY (user_id, post_id) ON CONFLICT DO UPDATE`) — replicate for comment_votes
- `services/posts/migrations/000002_create_posts.up.sql` — `hot_score REAL` column + partial index pattern — replicate for `best_score` on comments
- `services/posts/internal/events/producer.go` — Kafka EventProducer pattern (fire-and-forget `Produce()`) — reuse for `comment.created`/`comment.deleted` events
- `services/posts/internal/service/` — `extractUserID()` pattern and service struct construction — replicate for comment/profile handlers
- `proto/posts/v1/posts.proto` — Existing proto structure, enum patterns, go_package option — extend or create sibling proto for comments

### Prior Phase Pitfalls (from STATE.md)
- Phase 3 pattern: `hot_score` computed synchronously on vote write, stored as column — same approach for `best_score`
- Phase 3 pattern: vote idempotency via composite PK + ON CONFLICT DO UPDATE — must replicate for comment votes

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `services/posts/internal/events/producer.go` — `EventProducer` struct with `Produce(ctx, topic, key, payload)` — drop-in reuse for comment events
- `services/posts/internal/service/` — `extractUserID(ctx)` helper — reuse without modification for comment handlers
- `services/posts/internal/migrate/` — Migration embed pattern (`fs.go`) — replicate for any new migration files
- `services/posts/migrations/000003_create_votes.up.sql` — Exact vote schema to copy-adapt for `comment_votes`

### Established Patterns
- **Vote idempotency**: `PRIMARY KEY (user_id, post_id) ON CONFLICT DO UPDATE SET direction=..., updated_at=now()` — apply identical pattern for (user_id, comment_id)
- **Pre-computed sort scores**: `hot_score REAL NOT NULL DEFAULT 0.0` column with partial index `WHERE NOT is_deleted` — apply to `best_score` on comments
- **gRPC service struct**: `UnimplementedXxxServer` embed + repo/producer/logger/validate fields — standard constructor pattern
- **Synchronous score update**: vote handler recomputes score in same DB transaction — apply to Wilson score update
- **Kafka events**: JSON-serialized event payload with topic + UUID key, fire-and-forget — topics: `comment.created`, `comment.deleted`

### Integration Points
- New migrations go into `services/posts/migrations/` with sequential numbering (`000004_create_comments.up.sql`, `000005_create_comment_votes.up.sql`)
- New gRPC handlers registered on the existing posts service gRPC server in `services/posts/cmd/server/main.go`
- New proto definitions extend the `proto/posts/v1/` package OR a new `proto/comments/v1/` package — Claude decides based on message coupling
- `docker-compose.yml` does NOT change for Phase 4 (no new containers)

</code_context>

<specifics>
## Specific Ideas

- Comment tree CTE should use `WITH RECURSIVE` PostgreSQL syntax with `depth` column to enforce max depth 8
- API flat list response: each comment item includes `id`, `parent_comment_id`, `author_id`, `body`, `depth`, `upvotes`, `downvotes`, `best_score`, `is_deleted`, `edited_at`, `created_at`
- Deleted comments show `[deleted]` body and `""` author_id — child replies remain visible (tree not pruned)
- Wilson score formula: `(p_hat + z²/2n - z*sqrt((p_hat*(1-p_hat) + z²/4n)/n)) / (1 + z²/n)` where z=1.96 (95% confidence), p_hat = upvotes/total — same as Reddit's Best formula

</specifics>

<deferred>
## Deferred Ideas

- Separate `comments` PostgreSQL container (own DB per service) → possible Phase 8 refactor if needed for scale
- Lazy-loading of deep comment sub-threads ("continue this thread" link) → Phase 9 frontend
- Real-time comment count updates (WebSocket/SSE) → Phase 9 or v2
- Comment collapse/expand UI behavior → Phase 9 frontend
- Notification on comment reply → Phase 6 (Messaging + Notifications)
- Search indexing of comments → Phase 5 (Search Service)

</deferred>

---

*Phase: 4-Comments-Service-User-Profiles*
*Context gathered: 2026-05-09*
