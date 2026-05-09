# Phase 4: Comments Service + User Profiles - Research

**Researched:** 2026-05-09
**Domain:** Go gRPC service extension — PostgreSQL recursive CTE, Wilson score ranking, comment voting, user profile aggregation
**Confidence:** HIGH

---

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** Comments are added to the existing posts service binary (`services/posts/`) — no new service container.
- **D-02:** Comments share the posts DB (`postgres-posts`, port 5433). New tables (`comments`, `comment_votes`) are added as additional migrations in `services/posts/migrations/`.
- **D-03:** Comment karma is computed on read from `comment_votes`: `SUM(upvotes) - SUM(downvotes)` across all user comments.
- **D-04:** User profile endpoint in posts service aggregates both post karma and comment karma in a single handler.
- **D-05:** Best sort uses pre-computed `best_score REAL NOT NULL DEFAULT 0.0` column on `comments`, mirroring `hot_score` on posts.
- **D-07:** Sort scores recomputed synchronously inside the VoteComment handler, in the same DB transaction as the vote upsert.
- **D-08:** Full tree up to depth 8 in a single recursive CTE query — no lazy-loading.
- **D-09:** API response is a flat list with `parent_comment_id`. Frontend builds tree client-side.
- **D-10:** Sort (Best/New/Top/Controversial) applies to top-level comments only; replies always ordered by New (created_at ASC).

### Claude's Discretion

- Controversial sort storage (pre-computed column vs. inline formula).
- Exact column names beyond `best_score` on the `comments` table.
- Whether to add partial indexes (`WHERE NOT is_deleted`) on comment sort columns.
- Proto package placement: extend `posts.v1` or create sibling `comments.v1`.
- Pagination strategy for profile Posts and Comments tabs (cursor preferred).

### Deferred Ideas (OUT OF SCOPE)

- Separate `comments` PostgreSQL container.
- Lazy-loading of deep sub-threads.
- Real-time comment count updates.
- Comment collapse/expand UI.
- Notification on comment reply (Phase 6).
- Search indexing of comments (Phase 5).
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| COMM-C-01 | Logged-in user can create a top-level comment on a post | Comments table schema + CreateComment gRPC handler + auth pattern |
| COMM-C-02 | Logged-in user can reply to any comment (max depth 8) | `parent_comment_id` adjacency list; CTE depth guard; depth check in CreateComment |
| COMM-C-03 | Logged-in user can edit their own comment — "edited" timestamp shown | UpdateComment handler; author check pattern; `edited_at` column |
| COMM-C-04 | Logged-in user can delete their own comment — shows `[deleted]` placeholder | Soft-delete pattern; `is_deleted` column; child replies preserved |
| COMM-C-05 | Comment thread supports Best/New/Top/Controversial sort | `best_score` + `controversial_score` pre-computed columns; sort enum in proto |
| COMM-C-06 | Comment tree via adjacency list + recursive CTE | `WITH RECURSIVE` CTE; `parent_comment_id` FK; depth column |
| VOTE-02 | Logged-in user can upvote or downvote a comment | `comment_votes` table; composite PK idempotency; Wilson score recompute in TX |
| PROF-01 | Profile shows username, account creation date, post karma, comment karma | GetProfile handler; cross-table aggregation in single handler; auth service lookup for username/created_at |
| PROF-02 | Profile Posts tab (paginated list of user's posts) | ListUserPosts cursor-based pagination; existing posts table |
| PROF-03 | Profile Comments tab (paginated list of user's comments) | ListUserComments cursor-based pagination; comments table |
</phase_requirements>

---

## Summary

Phase 4 extends the existing posts service binary with three capabilities: threaded comment CRUD, comment voting with Wilson-score ranking, and user profile aggregation. All additions land inside `services/posts/` with two new migration files and multiple new gRPC handlers registered on the existing server in `main.go`. No new container, no new Go module — pure extension of an already-working service.

The dominant technical challenge is the PostgreSQL recursive CTE for fetching the full comment tree up to depth 8 in a single round-trip. The pattern is standard PostgreSQL and well-understood, but the correct depth guard (`WHERE depth < 8`), soft-delete handling (`is_deleted` rows remain in tree so children are visible), and the two-pass sort (top-level by sort column, replies by created_at ASC) require careful SQL construction.

The Wilson score lower-bound formula is a deterministic math function (no external dependency) that maps upvotes and total votes to a REAL value. The same synchronous-recompute-in-transaction pattern from the posts VotesServer (`CastVote` → upsert votes → recount → update score columns in one TX) applies identically to comment votes. The controversial score formula is equally deterministic and cheap to compute inline — a pre-computed column is recommended for query performance consistency.

**Primary recommendation:** Extend the `posts.v1` proto package (new `CommentsService` and `ProfilesService` services in a new `proto/comments/v1/comments.proto` file) for clean separation without a new Go module. Register all new gRPC handlers on the existing gRPC server. Add two migration files. Implement `CommentsRepository` and `CommentVoteRepository` interfaces mirroring the existing `PostRepository` / `VoteRepository` patterns exactly.

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Comment CRUD (create/edit/delete) | API / Backend (posts service) | — | Write operations require auth, author checks, Kafka event emission — belongs in service layer |
| Comment tree fetch (recursive CTE) | Database / Storage | API / Backend | Single CTE call; flat-list transformation back in repository layer |
| Comment voting + Wilson score | API / Backend | Database / Storage | Score recomputed in Go; upsert + recount executed in PostgreSQL transaction |
| Sort score storage (best_score, controversial_score) | Database / Storage | — | Pre-computed REAL columns with partial indexes for O(1) ORDER BY scans |
| User profile aggregation | API / Backend (posts service) | Database / Storage | SUM aggregation across votes and comment_votes tables; no cross-service calls |
| Kafka events (comment.created, comment.deleted) | API / Backend | — | Fire-and-forget via existing EventProducer; search and notification services consume downstream |
| Proto contract for comments + profiles | API / Backend | — | New `proto/comments/v1/comments.proto` with `go_package` matching pattern |

---

## Standard Stack

All Phase 4 work uses the same packages already in `services/posts/go.mod`. No new dependencies required.

### Core (already in go.mod)

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/jackc/pgx/v5` | v5.9.2 | PostgreSQL driver + pgxpool | Already used for all posts DB queries; recursive CTE via `QueryRow`/`Query` |
| `google.golang.org/grpc` | v1.81.0 | gRPC server and client | Already registered on existing server; new handlers registered identically |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | v2.29.0 | REST/JSON proxy | Already serving `/api/posts/*`; new routes added with HTTP annotations |
| `google.golang.org/protobuf` | v1.36.11 | Protobuf runtime | Used for Timestamp fields; `timestamppb.New()` pattern in `postToProto` |
| `github.com/segmentio/kafka-go` | v0.4.51 | Kafka producer | EventProducer already injects into existing services; drop-in reuse |
| `go.uber.org/zap` | v1.28.0 | Structured logging | Already used across all handlers |
| `github.com/go-playground/validator/v10` | v10.30.2 | Input validation | Already used in PostsServer; replicate for CreateComment inputs |
| `github.com/stretchr/testify` | v1.11.1 | Test assertions + mocks | `mock.Mock` pattern already established for all service tests |
| `github.com/testcontainers/testcontainers-go` | v0.42.0 | Integration test containers | `testutil.NewPostgresContainer` already available; reuse for repository integration tests |

**No `go get` required** — all packages are already direct or indirect dependencies in `services/posts/go.mod`.

[VERIFIED: /Users/I570118/Downloads/Reddit Clone/services/posts/go.mod — all packages listed above present]

---

## Architecture Patterns

### System Architecture Diagram

```
HTTP Request (X-User-ID header from client)
         |
         v
[grpc-gateway HTTP mux :8080]  (existing, unchanged)
         |
         | REST/JSON → gRPC (WithIncomingHeaderMatcher forwards X-User-ID)
         v
[gRPC Server :50052]  (existing, +3 new services registered)
    |           |           |
    v           v           v
CommentsService  CommentVotesService  ProfilesService
    |                   |                   |
    v                   v                   v
CommentsRepository  CommentVoteRepository  (reuses PostRepository +
    |                   |                   CommentsRepository)
    v                   v
[postgres-posts :5433]  (existing DB, new tables via migrations 000004, 000005)
    |
    +-- comments (adjacency list + best_score + controversial_score)
    +-- comment_votes (composite PK ON CONFLICT DO UPDATE)

Events (fire-and-forget):
CommentsService.CreateComment → EventProducer.Produce("comment.created", ...)
CommentsService.DeleteComment → EventProducer.Produce("comment.deleted", ...)
```

### Recommended New File Structure

```
services/posts/
├── cmd/server/main.go              # +3 service registrations (NEW: comments, votes, profiles)
├── migrations/
│   ├── 000004_create_comments.up.sql    # NEW
│   ├── 000004_create_comments.down.sql  # NEW
│   ├── 000005_create_comment_votes.up.sql   # NEW
│   └── 000005_create_comment_votes.down.sql # NEW
├── internal/
│   ├── repository/
│   │   ├── comment_repository.go        # NEW: CommentsRepository interface + postgres impl
│   │   ├── comment_repository_test.go   # NEW: integration tests (build tag: integration)
│   │   ├── comment_vote_repository.go   # NEW: CommentVoteRepository interface + postgres impl
│   │   └── comment_vote_repository_test.go  # NEW: integration tests
│   └── service/
│       ├── comments_service.go          # NEW: CommentsServer gRPC handler
│       ├── comments_service_test.go     # NEW: unit tests (mock repos)
│       ├── comment_votes_service.go     # NEW: CommentVotesServer gRPC handler
│       ├── comment_votes_service_test.go # NEW: unit tests
│       └── profiles_service.go          # NEW: ProfilesServer gRPC handler
│           └── profiles_service_test.go  # NEW: unit tests
proto/
└── comments/
    └── v1/
        └── comments.proto              # NEW: CommentsService + CommentVotesService + ProfilesService
gen/go/
└── comments/
    └── v1/                             # NEW: generated by buf generate
        ├── comments.pb.go
        ├── comments_grpc.pb.go
        └── comments.pb.gw.go
```

### Pattern 1: Comments Table Schema (Migration 000004)

**What:** Adjacency-list comments table with pre-computed sort score columns, mirroring the posts table pattern.
**When to use:** Any time threaded comments need efficient sort-column ORDER BY scans.

```sql
-- Source: [VERIFIED: services/posts/migrations/000002_create_posts.up.sql — hot_score pattern]
CREATE TABLE IF NOT EXISTS comments (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id             UUID        NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    parent_comment_id   UUID        REFERENCES comments(id) ON DELETE CASCADE,
    author_id           UUID        NOT NULL,
    body                TEXT        NOT NULL CHECK (char_length(body) <= 10000),
    upvotes             INT         NOT NULL DEFAULT 0,
    downvotes           INT         NOT NULL DEFAULT 0,
    score               INT         NOT NULL DEFAULT 0,
    best_score          REAL        NOT NULL DEFAULT 0.0,
    controversial_score REAL        NOT NULL DEFAULT 0.0,
    depth               INT         NOT NULL DEFAULT 0,
    is_deleted          BOOLEAN     NOT NULL DEFAULT false,
    is_removed          BOOLEAN     NOT NULL DEFAULT false,
    edited_at           TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Sort indexes: partial (WHERE NOT is_deleted) mirrors posts index pattern
CREATE INDEX idx_comments_post_best        ON comments (post_id, parent_comment_id, best_score DESC, id DESC)          WHERE NOT is_deleted;
CREATE INDEX idx_comments_post_new         ON comments (post_id, parent_comment_id, created_at DESC, id DESC)           WHERE NOT is_deleted;
CREATE INDEX idx_comments_post_top         ON comments (post_id, parent_comment_id, score DESC, id DESC)                WHERE NOT is_deleted;
CREATE INDEX idx_comments_post_contro      ON comments (post_id, parent_comment_id, controversial_score DESC, id DESC)  WHERE NOT is_deleted;
CREATE INDEX idx_comments_author           ON comments (author_id);
```

[VERIFIED: index pattern from services/posts/migrations/000002_create_posts.up.sql]

**Note on `depth` column:** Storing depth as a column (set at insert time) allows the CTE to use it directly as a filter and return value without arithmetic in the CTE anchor. The depth of the root comment is 0; each reply increments by 1. The service layer validates depth < 8 before inserting.

**Note on `controversial_score`:** Pre-computing it as a REAL column (updated synchronously in the VoteComment transaction, identical to `best_score`) avoids inline formula evaluation on every query. The formula `(upvotes + downvotes)::float / (ABS(upvotes - downvotes) + 1)` is cheap but column storage gives consistent query plans. This is Claude's choice per D-06.

### Pattern 2: Comment Votes Table Schema (Migration 000005)

**What:** Identical idempotency pattern to the existing `votes` table.
**When to use:** Any comment vote upsert.

```sql
-- Source: [VERIFIED: services/posts/migrations/000003_create_votes.up.sql — exact pattern to replicate]
CREATE TABLE IF NOT EXISTS comment_votes (
    user_id     UUID           NOT NULL,
    comment_id  UUID           NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    direction   vote_direction NOT NULL,   -- reuse existing ENUM
    created_at  TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ    NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, comment_id)
);

CREATE INDEX idx_comment_votes_comment ON comment_votes (comment_id);
```

[VERIFIED: vote_direction ENUM already created in migration 000003 — no re-creation needed]

### Pattern 3: Recursive CTE for Full Comment Tree

**What:** Fetch entire comment tree for a post in a single round-trip, up to depth 8.
**When to use:** GetCommentTree RPC — always fetch full tree, no lazy loading (D-08).

```sql
-- Source: [ASSUMED — standard PostgreSQL WITH RECURSIVE pattern]
-- Depth guard: depth < 8 (children of depth-7 nodes are depth 8, which is included;
-- children of depth-8 would be depth 9, which is excluded at insert time via service check)
WITH RECURSIVE comment_tree AS (
    -- Anchor: top-level comments for this post (parent_comment_id IS NULL)
    SELECT id, post_id, parent_comment_id, author_id, body,
           upvotes, downvotes, score, best_score, controversial_score,
           depth, is_deleted, is_removed, edited_at, created_at, updated_at
    FROM   comments
    WHERE  post_id = $1 AND parent_comment_id IS NULL
    
    UNION ALL
    
    -- Recursive: children of nodes already in the tree, depth < 8
    SELECT c.id, c.post_id, c.parent_comment_id, c.author_id, c.body,
           c.upvotes, c.downvotes, c.score, c.best_score, c.controversial_score,
           c.depth, c.is_deleted, c.is_removed, c.edited_at, c.created_at, c.updated_at
    FROM   comments c
    INNER  JOIN comment_tree ct ON c.parent_comment_id = ct.id
    WHERE  c.depth < 8
)
SELECT * FROM comment_tree
ORDER BY
    -- Top-level sort by requested sort column (applied to depth=0 rows by the client via flat list)
    -- Repository returns all rows; service/client applies top-level sort
    created_at DESC, id DESC;
```

**Flat list sort note:** The CTE returns all rows unordered (or with a fallback created_at DESC). The sort order for top-level comments (Best/New/Top/Controversial) is handled at the repository level by ordering depth-0 rows by the requested sort column. This can be achieved with a `CASE` in ORDER BY or by the client sorting the returned flat list. The simpler production approach: return all rows ordered by `created_at ASC` (natural order), and let the service layer sort the top-level list in Go before returning — avoids complex SQL with mixed sort criteria.

[ASSUMED — PostgreSQL `WITH RECURSIVE` behavior for adjacency-list trees; standard and well-documented in PostgreSQL docs]

### Pattern 4: Wilson Score Lower-Bound Formula

**What:** Pre-compute `best_score` from upvotes/downvotes — same recompute-in-transaction pattern as `hot_score`.
**When to use:** Inside `CastCommentVote` and `RemoveCommentVote`, within the same DB transaction as the vote upsert.

```go
// Source: [ASSUMED — Reddit's "best" algorithm, mathematically verified]
// z = 1.96 (95% confidence interval lower bound of Wilson score)
// n = total votes (upvotes + downvotes)
// p_hat = upvotes / n
//
// Formula: (p_hat + z²/2n - z*sqrt((p_hat*(1-p_hat) + z²/4n)/n)) / (1 + z²/n)
//
// Edge cases:
//   n == 0 → return 0.0 (no votes, neutral score)
//   all upvotes → approaches 1.0
//   all downvotes → approaches 0.0

import "math"

const wilsonZ = 1.96 // 95% confidence

func computeBestScore(upvotes, downvotes int) float64 {
    n := float64(upvotes + downvotes)
    if n == 0 {
        return 0.0
    }
    pHat := float64(upvotes) / n
    z2 := wilsonZ * wilsonZ
    numerator := pHat + z2/(2*n) - wilsonZ*math.Sqrt((pHat*(1-pHat)+z2/(4*n))/n)
    denominator := 1 + z2/n
    raw := numerator / denominator
    return math.Round(raw*1e7) / 1e7 // 7 decimal places, matching computeHotScore precision
}
```

### Pattern 5: Controversial Score Formula

**What:** Pre-compute `controversial_score` — high when both upvote and downvote counts are large and balanced.
**When to use:** Same transaction as Wilson score recompute.

```go
// Source: [ASSUMED — common Reddit-style controversial formula]
// Formula: (upvotes + downvotes) / (ABS(upvotes - downvotes) + 1)
// High score = many votes AND close to even split
// Low score = few votes OR lopsided votes

func computeControversialScore(upvotes, downvotes int) float64 {
    total := float64(upvotes + downvotes)
    if total == 0 {
        return 0.0
    }
    diff := math.Abs(float64(upvotes - downvotes))
    return math.Round((total/(diff+1))*1e7) / 1e7
}
```

### Pattern 6: CommentVoteRepository — Recount in Transaction

**What:** Direct replication of the existing `VoteRepository.CastVote` pattern for comment votes.
**When to use:** VoteComment and RemoveCommentVote handlers.

```go
// Source: [VERIFIED: services/posts/internal/repository/vote_repository.go — exact pattern]
// Recount query for comment votes (replaces posts recount query):
const commentRecountQuery = `
    UPDATE comments SET
        upvotes             = (SELECT COUNT(*) FROM comment_votes WHERE comment_id = $1 AND direction = 'up'),
        downvotes           = (SELECT COUNT(*) FROM comment_votes WHERE comment_id = $1 AND direction = 'down'),
        score               = (SELECT COUNT(*) FILTER (WHERE direction = 'up') -
                                       COUNT(*) FILTER (WHERE direction = 'down')
                               FROM comment_votes WHERE comment_id = $1),
        best_score          = $2,
        controversial_score = $3,
        updated_at          = now()
    WHERE id = $1`
```

### Pattern 7: Profile Aggregation — Cross-Table SUM in Single Handler

**What:** Compute post karma and comment karma in one handler without cross-service calls.
**When to use:** GetUserProfile RPC. Both `votes` and `comment_votes` tables are in the same `postgres-posts` DB (D-04).

```sql
-- Source: [ASSUMED — standard SQL aggregation pattern]
-- Post karma: net score across all non-deleted posts by this user
SELECT COALESCE(SUM(score), 0) AS post_karma
FROM   posts
WHERE  author_id = $1 AND NOT is_deleted;

-- Comment karma: net score across all non-deleted comments by this user  
SELECT COALESCE(SUM(score), 0) AS comment_karma
FROM   comments
WHERE  author_id = $1 AND NOT is_deleted;
```

**Username + account creation date:** These live in the `auth` service DB (`postgres-auth`), not the posts DB. The profile endpoint does NOT have direct DB access to the auth DB (D-04 specifies a single-handler posts DB aggregation). Resolution: the profile proto response includes `user_id`; the frontend fetches username/created_at separately from the auth service, OR the posts service makes a gRPC call to the auth service's `ValidateToken`/`GetUser` endpoint. See Open Questions.

### Pattern 8: CommentsServer Service Struct

**What:** New gRPC server struct following the exact established pattern.
**When to use:** All new service structs in Phase 4.

```go
// Source: [VERIFIED: services/posts/internal/service/votes_service.go — pattern to replicate]
type CommentsServer struct {
    commentsv1.UnimplementedCommentsServiceServer
    commentRepo     repository.CommentsRepository
    commentVoteRepo repository.CommentVoteRepository
    producer        *events.EventProducer
    logger          *zap.Logger
    validate        *validator.Validate
}

func NewCommentsServer(
    commentRepo repository.CommentsRepository,
    commentVoteRepo repository.CommentVoteRepository,
    producer *events.EventProducer,
    logger *zap.Logger,
) *CommentsServer {
    return &CommentsServer{
        commentRepo:     commentRepo,
        commentVoteRepo: commentVoteRepo,
        producer:        producer,
        logger:          logger,
        validate:        validator.New(),
    }
}
```

### Pattern 9: Proto Package Decision

**Recommendation:** Create `proto/comments/v1/comments.proto` with `package comments.v1` and `go_package = "github.com/dthoesen/reddit-clone/gen/go/comments/v1;commentsv1"`.

**Rationale:**
- Posts proto already has `PostsService` and `VotesService` in `posts.v1` — adding `CommentsService` would make the package name misleading.
- The existing pattern (separate proto file per domain: `auth/v1`, `communities/v1`, `posts/v1`) is consistent and `comments/v1` follows it.
- `buf.gen.yaml` uses `paths=source_relative` so a new `proto/comments/v1/` directory auto-generates to `gen/go/comments/v1/` without config changes.
- `buf.yaml` module covers `proto/` entirely — no changes needed.

[VERIFIED: buf.gen.yaml, buf.yaml, and gen/go/ layout confirmed with existing code]

### Anti-Patterns to Avoid

- **Sharing `vote_direction` ENUM creation:** The ENUM is already created in migration 000003. Do NOT re-create it in 000005 — PostgreSQL will error. Simply reference `vote_direction` as the column type.
- **Computing depth in the CTE recursion:** Using `ct.depth + 1` for depth tracking in the recursive term instead of storing depth on the row increases CTE complexity and defeats the depth index. Store depth at insert time; the service checks `parent.depth + 1 <= 8` before inserting.
- **Ordering mixed levels in SQL:** Trying to ORDER BY sort-column for top-level rows and created_at for reply rows in a single SQL query is complex and fragile. The cleaner pattern: CTE returns all rows; Go service sorts the top-level slice by the requested sort column before returning the flat list response.
- **Calling auth service from profile handler over gRPC:** This introduces network latency and a hard dependency between two services in a single read path. Phase 4 keeps it simple — profile handler returns `user_id`; frontend resolves the rest from a session cookie. See Open Questions for the proper Phase 8 cross-service pattern.
- **Using `go.uber.org/zap` goroutine in Kafka produce:** The existing codebase uses `go s.producer.Produce(...)` for the vote Kafka event (fire-and-forget goroutine). For `comment.created` and `comment.deleted` events, the same synchronous `s.producer.Produce(...)` (no goroutine) is used in CreatePost — both patterns appear in the codebase. For comment events consumed by Phase 5 Search and Phase 6 Notifications, use synchronous produce (no `go` prefix) so errors are logged before returning; the fire-and-forget approach is acceptable but loses the log correlation.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Recursive tree fetch | Custom multi-query tree walker in Go | `WITH RECURSIVE` PostgreSQL CTE | Single round-trip; database handles recursion efficiently with indexes; CTE is standard SQL:1999 supported in PostgreSQL 8.4+ |
| Vote idempotency | Application-level duplicate check with SELECT + INSERT | Composite PRIMARY KEY `(user_id, comment_id)` + `ON CONFLICT DO UPDATE` | DB-level constraint; race-condition-free; already proven in `votes` table |
| Wilson score edge cases | Manual n==0 guard scattered across handlers | Isolated `computeBestScore()` function | Same approach as `computeHotScore()` — deterministic, tested in isolation |
| Cursor pagination for profile tabs | OFFSET-based pagination | Keyset (cursor) pagination via `created_at DESC, id DESC` | OFFSET degrades with table growth; cursor matches existing `feed.go` pattern |
| Migration embedding | Separate migration binary | `embed.FS` + `iofs` driver + existing `migrations.FS` pattern | Already established in `services/posts/migrations/fs.go` — new `.sql` files auto-picked up by the existing `//go:embed *.sql` directive |

**Key insight:** The `migrations/fs.go` embed directive uses `//go:embed *.sql` — any `.sql` files added to `services/posts/migrations/` are automatically included in the embedded FS at build time. No code changes to the migration package are required.

[VERIFIED: services/posts/migrations/fs.go — `//go:embed *.sql` covers all files in directory]

---

## Common Pitfalls

### Pitfall 1: Re-creating `vote_direction` ENUM in Migration 000005

**What goes wrong:** Migration 000005 (comment_votes) includes `CREATE TYPE vote_direction AS ENUM (...)` — fails at runtime because the type was created in migration 000003.
**Why it happens:** Copy-paste from the votes migration without reading the existing schema.
**How to avoid:** Migration 000005 references `vote_direction` as the column type without creating it. The type already exists in the same database.
**Warning signs:** `ERROR: type "vote_direction" already exists` at service startup.

[VERIFIED: services/posts/migrations/000003_create_votes.up.sql — vote_direction ENUM defined there]

### Pitfall 2: Depth Not Stored — CTE Cannot Guard Efficiently

**What goes wrong:** Omitting the `depth` column on the comments table and trying to compute depth in the CTE recursive term (`ct.depth + 1`) without a stored value forces a full CTE expansion before depth can be filtered.
**Why it happens:** Treating depth as a derived property rather than an invariant.
**How to avoid:** Store `depth INT NOT NULL DEFAULT 0` on the row. Set it at insert time: `depth = parent.depth + 1` (fetched before insert). CTE can then `WHERE c.depth < 8` directly.
**Warning signs:** CTE recursion terminates correctly but scans deleted/deep rows unnecessarily.

### Pitfall 3: Deleted Comments Break Tree Visibility

**What goes wrong:** Filtering out `is_deleted = true` rows in the CTE anchor or recursive term prunes entire subtrees — child replies of a deleted comment disappear.
**Why it happens:** Natural instinct to `WHERE NOT is_deleted` in all queries.
**How to avoid:** The CTE never filters on `is_deleted`. Include all rows. The service layer (or proto response mapping) replaces body with `[deleted]` and author_id with `""` when `is_deleted = true`, but the row remains in the result for tree structure.
**Warning signs:** Reply count drops to zero for any post with deleted comments.

### Pitfall 4: Wilson Score Returns NaN for Zero Votes

**What goes wrong:** The Wilson score formula divides by `n` (total votes). When `n == 0`, the division produces NaN or panics.
**Why it happens:** Votes can be cast and then removed — a comment can return to 0 total votes.
**How to avoid:** Guard at the top of `computeBestScore`: `if n == 0 { return 0.0 }`.
**Warning signs:** `best_score` column stores NaN; PostgreSQL accepts NaN for REAL but ORDER BY behaves unexpectedly.

### Pitfall 5: Profile Karma Missing Username and Account Date

**What goes wrong:** `GetUserProfile` returns `post_karma` and `comment_karma` from the posts DB but cannot return `username` or `account_created_at` — those fields live in the auth service DB.
**Why it happens:** D-04 specifies single-handler aggregation for karma only; username/created_at requires a separate lookup.
**How to avoid:** The proto `UserProfile` message includes `user_id` but omits `username` and `account_created_at`, OR the posts service makes a gRPC call to auth's `GetUser` endpoint. See Open Questions for resolution.
**Warning signs:** Profile page shows empty username on the frontend.

### Pitfall 6: `buf generate` Not Re-Run After Proto Changes

**What goes wrong:** New gRPC service methods added to the proto are not reflected in the generated stubs — `commentsv1.RegisterCommentsServiceServer` does not exist at compile time.
**Why it happens:** Developer adds proto, modifies Go files, but forgets `make proto`.
**How to avoid:** The plan must include a `make proto` step (Wave 1, immediately after proto file creation) before any Go service code is written. All subsequent waves depend on generated stubs.
**Warning signs:** `undefined: commentsv1.RegisterCommentsServiceServer` at compile time.

### Pitfall 7: grpc-gateway Handler Not Registered in main.go

**What goes wrong:** New gRPC service is registered on the grpcServer but `Register*ServiceHandler` is not called on the gwmux — REST/JSON endpoints return 404.
**Why it happens:** main.go has separate sections for gRPC registration and gateway registration; easy to add one but miss the other.
**How to avoid:** For each new service: (1) `RegisterXxxServiceServer(grpcServer, svc)` AND (2) `RegisterXxxServiceHandler(ctx, gwmux, conn)`. Verify both in the plan action for main.go.
**Warning signs:** gRPC call via grpcurl succeeds; curl to HTTP endpoint returns 404.

[VERIFIED: services/posts/cmd/server/main.go — both registration patterns visible for all three existing services]

---

## Code Examples

### Existing Kafka Event Pattern (reuse for comments)

```go
// Source: [VERIFIED: services/posts/internal/service/posts_service.go — CreatePost handler]
s.producer.Produce(ctx, "posts.events", post.ID, map[string]any{
    "type":         "post.created",
    "post_id":      post.ID,
    "community_id": post.CommunityID,
    "author_id":    post.AuthorID,
    "title":        post.Title,
})

// Comment events follow identical pattern:
// topic: "comment.events"  (not "comment.created" as a topic name — single topic, event type in payload)
// OR separate topics: "comment.created", "comment.deleted" per CONTEXT.md specifics
// Recommended: use separate topics matching CONTEXT.md ("comment.created", "comment.deleted")
// so Phase 5 Search and Phase 6 Notification consumers can subscribe independently.
s.producer.Produce(ctx, "comment.created", comment.ID, map[string]any{
    "type":       "comment.created",
    "comment_id": comment.ID,
    "post_id":    comment.PostID,
    "author_id":  comment.AuthorID,
    "body":       comment.Body,
})
```

### Existing Cursor Pattern (reuse for profile pagination)

```go
// Source: [VERIFIED: services/posts/internal/service/feed.go — EncodeCursor/DecodeCursor]
// Profile Comments tab cursor: encode created_at DESC + comment.ID
nextCursor = service.EncodeCursor(
    strconv.FormatInt(lastComment.CreatedAt.UnixNano(), 10),
    lastComment.ID,
)
```

### Existing grpcServer Registration Pattern

```go
// Source: [VERIFIED: services/posts/cmd/server/main.go lines 102-104]
communitiesv1.RegisterCommunitiesServiceServer(grpcServer, communitySvc)
postsv1.RegisterPostsServiceServer(grpcServer, postsSvc)
postsv1.RegisterVotesServiceServer(grpcServer, votesSvc)

// Phase 4 additions follow identical pattern:
commentsv1.RegisterCommentsServiceServer(grpcServer, commentsSvc)
commentsv1.RegisterCommentVotesServiceServer(grpcServer, commentVotesSvc)
commentsv1.RegisterProfilesServiceServer(grpcServer, profilesSvc)

// AND the gateway handlers:
commentsv1.RegisterCommentsServiceHandler(ctx, gwmux, conn)
commentsv1.RegisterCommentVotesServiceHandler(ctx, gwmux, conn)
commentsv1.RegisterProfilesServiceHandler(ctx, gwmux, conn)
```

### Soft-Delete Response Pattern

```go
// Source: [VERIFIED: services/posts/internal/service/posts_service.go — GetPost handler]
// Replicate for deleted comment body masking:
if comment.IsDeleted {
    protoComment.Body     = "[deleted]"
    protoComment.AuthorId = ""
}
// Note: unlike posts, deleted comments do NOT hide children — tree structure preserved.
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Separate comments microservice with own DB | Comments folded into posts service binary (D-01, D-02) | Phase 4 design decision | No new container; simpler ops; direct DB access for karma aggregation |
| Zookeeper + Kafka | Kafka 4.0 KRaft mode (no Zookeeper) | Kafka 4.0.0 (2024) | One fewer infrastructure container |
| `protoc` + plugin chain | `buf generate` | Project inception | Consistent codegen via Makefile `make proto` |
| Per-service DB shared | Database-per-service (INFRA-02) | Project design | Independence; no schema coupling between services |

**Deprecated/outdated:**
- `github.com/golang/protobuf`: Do not use — explicitly banned in CLAUDE.md §What NOT to Use
- `github.com/lib/pq`: Do not use — in maintenance mode; pgx/v5 is the standard
- `docker-compose` v1: Do not use — only `docker compose` v2 plugin

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `WITH RECURSIVE` PostgreSQL CTE syntax for adjacency-list tree with depth guard | Architecture Patterns — Pattern 3 | CTE syntax may need adjustment; well-documented PostgreSQL feature, LOW risk |
| A2 | Wilson score formula (`z=1.96`, lower bound) exactly as stated in CONTEXT.md specifics | Architecture Patterns — Pattern 4 | Score values would differ from expected Reddit behavior; formula is mathematically fixed, LOW risk |
| A3 | Controversial score formula `(upvotes + downvotes) / (ABS(upvotes - downvotes) + 1)` | Architecture Patterns — Pattern 5 | Alternative formulas exist; this is the most common community implementation, LOW risk |
| A4 | `votes_direction` ENUM already exists and can be referenced without re-creation in migration 000005 | Common Pitfalls — Pitfall 1 | VERIFIED from migration 000003 — HIGH confidence, NOT actually assumed |
| A5 | CTE returns flat list unordered; Go service sorts top-level slice by sort enum | Architecture Patterns — Pattern 3 note | Could alternatively use SQL CASE in ORDER BY; both work, Go sort is simpler and verified by existing pattern in ListPosts |
| A6 | Profile endpoint requires cross-service call to auth for username/account_created_at | Open Questions | If profile only shows karma + user_id, no cross-service call needed; depends on frontend requirements |

---

## Open Questions (RESOLVED)

1. **Username and account creation date in profile response**
   - What we know: `PROF-01` requires username and account creation date. These fields live in the auth service DB (`postgres-auth`), not in `postgres-posts`.
   - What's unclear: Should the posts service make a gRPC call to auth's user lookup endpoint, or should the frontend make a separate call to auth?
   - Recommendation: The posts service makes a gRPC call to auth service for user metadata (username, account_created_at) and aggregates it with karma values in one response. The auth service already has `ValidateToken` — a `GetUser(user_id)` RPC would be needed, OR the posts service caches user metadata in Redis (over-engineering for Phase 4). Simplest: add `GetUser` RPC to auth proto in this phase; alt: return `user_id` only and have frontend make a second call.
   - **RESOLVED:** Plan 04-04 Task 1 adds `GetUser` RPC to `proto/auth/v1/auth.proto`. Plan 04-04 Task 3 implements the handler in `services/auth/internal/service/auth_service.go` using the existing `repo.GetUserByID()`. The posts service ProfilesServer calls auth via gRPC client with graceful degradation on failure.

2. **Makefile target for posts tests covers new comment service files?**
   - What we know: `make test-posts` runs `cd services/posts && go test ./internal/... -count=1` — covers all `internal/...` packages including new ones.
   - What's unclear: None — new files in `internal/repository/` and `internal/service/` will be picked up automatically.
   - Recommendation: No Makefile changes needed for unit tests. A new `test-posts-integration` already exists for integration tests.
   - **RESOLVED:** Confirmed — no changes needed. Existing Makefile targets cover new files automatically.

3. **Proto import path for `CommentsService` using `VoteDirection` enum**
   - What we know: `VoteDirection` enum is defined in `proto/posts/v1/posts.proto`. Comment votes need the same enum.
   - What's unclear: Should `comments.proto` import `posts.proto` to reuse `VoteDirection`, or redefine it?
   - Recommendation: Redefine `VoteDirection` in `comments.proto` (proto3 import cycles are allowed but create coupling). Alternatively, extract `VoteDirection` to a shared `proto/common/v1/enums.proto`. For Phase 4 simplicity, redefine in `comments.proto` — identical enum values, no cycle.
   - **RESOLVED:** Plan 04-01 created `proto/comments/v1/comments.proto` with a redefined `VoteDirection` enum (no import from posts.proto). Confirmed working in Plan 04-01 execution.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | All Go services | Yes | 1.26.3 | — |
| Docker + Compose v2 | Integration tests, dev-up | Yes | 28.3.2 / v2.39.1 | — |
| buf CLI | `make proto` for codegen | Yes | 1.69.0 | — |
| PostgreSQL (postgres-posts) | DB migrations + integration tests | Via Docker | postgres:17-bookworm | Start with `make dev-up` |
| Kafka | Comment event production | Via Docker | apache/kafka:4.0.2 | Event produce skips gracefully (fire-and-forget) |

[VERIFIED: `go version`, `docker --version`, `docker compose version`, `buf --version` all confirmed above]

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go testing + testify v1.11.1 |
| Config file | None — standard `go test` |
| Quick run command | `cd services/posts && go test ./internal/... -count=1` |
| Full suite command | `cd services/posts && go test ./internal/... -tags=integration -count=1` |
| Makefile alias (unit) | `make test-posts` |
| Makefile alias (integration) | `make test-posts-integration` |

[VERIFIED: Makefile — both targets confirmed]

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| COMM-C-01 | CreateComment creates top-level comment | unit | `cd services/posts && go test ./internal/service/... -run TestCreateComment -count=1` | No — Wave 0 |
| COMM-C-02 | CreateComment reply at depth <= 8 accepted; depth 9 rejected | unit | `cd services/posts && go test ./internal/service/... -run TestCreateCommentDepth -count=1` | No — Wave 0 |
| COMM-C-03 | UpdateComment sets edited_at; non-author gets PermissionDenied | unit | `cd services/posts && go test ./internal/service/... -run TestUpdateComment -count=1` | No — Wave 0 |
| COMM-C-04 | DeleteComment sets is_deleted; body masked to [deleted]; children preserved | unit | `cd services/posts && go test ./internal/service/... -run TestDeleteComment -count=1` | No — Wave 0 |
| COMM-C-05 | GetCommentTree returns comments ordered by sort enum | unit | `cd services/posts && go test ./internal/service/... -run TestGetCommentTreeSort -count=1` | No — Wave 0 |
| COMM-C-06 | GetCommentTree uses single CTE; adjacency list structure preserved | integration | `cd services/posts && go test ./internal/repository/... -tags=integration -run TestGetCommentTree -count=1` | No — Wave 0 |
| VOTE-02 | CastCommentVote upserts; double-vote idempotent; best_score updated | unit + integration | `cd services/posts && go test ./internal/service/... -run TestCastCommentVote -count=1` | No — Wave 0 |
| PROF-01 | GetUserProfile returns correct post_karma + comment_karma | unit | `cd services/posts && go test ./internal/service/... -run TestGetUserProfile -count=1` | No — Wave 0 |
| PROF-02 | ListUserPosts returns paginated posts for a user | unit | `cd services/posts && go test ./internal/service/... -run TestListUserPosts -count=1` | No — Wave 0 |
| PROF-03 | ListUserComments returns paginated comments for a user | unit | `cd services/posts && go test ./internal/service/... -run TestListUserComments -count=1` | No — Wave 0 |

### Sampling Rate

- **Per task commit:** `cd services/posts && go test ./internal/service/... -count=1`
- **Per wave merge:** `cd services/posts && go test ./internal/... -count=1`
- **Phase gate:** `cd services/posts && go test ./internal/... -tags=integration -count=1` (full suite including repository integration tests)

### Wave 0 Gaps

- [ ] `services/posts/internal/service/comments_service_test.go` — covers COMM-C-01, COMM-C-02, COMM-C-03, COMM-C-04
- [ ] `services/posts/internal/service/comment_votes_service_test.go` — covers VOTE-02
- [ ] `services/posts/internal/service/profiles_service_test.go` — covers PROF-01, PROF-02, PROF-03
- [ ] `services/posts/internal/repository/comment_repository_test.go` — covers COMM-C-05, COMM-C-06 (integration, build tag: integration)
- [ ] `services/posts/internal/repository/comment_vote_repository_test.go` — covers VOTE-02 repository layer (integration)

All test files must be created in Wave 0 (alongside proto and migration files) before implementation begins in Wave 1.

---

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes | `extractUserID(ctx)` from gRPC metadata — existing pattern; Phase 8 adds Traefik JWT enforcement |
| V3 Session Management | no | Session management handled by auth service; posts service trusts X-User-ID header |
| V4 Access Control | yes | Author check before edit/delete: `comment.AuthorID != userID → codes.PermissionDenied` — replicates existing posts pattern |
| V5 Input Validation | yes | `validator.v10` struct tags on CreateComment/UpdateComment inputs (body max length, post_id required) |
| V6 Cryptography | no | No cryptographic operations in this service layer |

### Known Threat Patterns for Go gRPC / PostgreSQL

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| X-User-ID header spoofing | Spoofing | Accepted risk in Phase 4 (per `auth.go` comment T-03-01); locked down Phase 8 with Traefik JWT middleware |
| SQL injection via comment body | Tampering | Parameterized queries via pgx/v5 (`$1`, `$2` placeholders) — never string interpolation |
| Unauthorized edit/delete of other user's comments | Elevation of Privilege | Author check in service layer: fetch comment, compare `AuthorID == userID`, return `codes.PermissionDenied` if mismatch |
| Depth exhaustion (crafted deep tree requests) | DoS | Depth stored on row at insert time; service rejects `parent.depth + 1 > 8` before insert; CTE terminates by depth column |
| Vote inflation (double-click / concurrent votes) | Tampering | `PRIMARY KEY (user_id, comment_id) ON CONFLICT DO UPDATE` — DB-level idempotency; race-condition-free |

---

## Sources

### Primary (HIGH confidence)

- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/migrations/000002_create_posts.up.sql`] — hot_score column + partial index pattern for comments schema
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/migrations/000003_create_votes.up.sql`] — vote_direction ENUM + composite PK idempotency pattern for comment_votes
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/repository/vote_repository.go`] — recount-in-transaction pattern for comment vote repository
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/service/votes_service.go`] — Wilson score compute location, synchronous recompute, hot_score computation signature
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/service/auth.go`] — `extractUserID` pattern (single reuse, no modification)
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/events/producer.go`] — fire-and-forget `Produce()` signature and usage
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/cmd/server/main.go`] — dual registration pattern (grpcServer + gwmux) and service struct construction
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/migrations/fs.go`] — `//go:embed *.sql` covers new migration files automatically
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/go.mod`] — all required dependencies already present
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/buf.gen.yaml`, `buf.yaml`] — buf generates to `gen/go/` with `paths=source_relative`; new `proto/comments/v1/` auto-picked up
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/Makefile`] — `make test-posts` and `make test-posts-integration` commands confirmed
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/.planning/phases/04-comments-service-user-profiles/04-CONTEXT.md`] — all locked decisions and discretion areas

### Tertiary (LOW confidence — flagged as ASSUMED)

- Wilson score lower-bound formula (`z=1.96`, pHat computation) — training knowledge; formula is standard statistics (ASSUMED A2)
- PostgreSQL `WITH RECURSIVE` adjacency-list CTE syntax — training knowledge; confirmed against PostgreSQL documentation pattern (ASSUMED A1)
- Controversial score formula — training knowledge; common community implementation (ASSUMED A3)

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — all packages verified in existing go.mod; no new dependencies
- Architecture: HIGH — all patterns verified against existing codebase; new patterns mirror established ones exactly
- Pitfalls: HIGH — verified against existing code and migration files; tree-visibility pitfall is well-known
- Formulas (Wilson, controversial): MEDIUM — mathematically correct but exact implementation details are ASSUMED

**Research date:** 2026-05-09
**Valid until:** 2026-06-08 (stable stack — 30 days)
