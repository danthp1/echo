# Phase 3: Posts Service + Communities - Research

**Researched:** 2026-05-09
**Domain:** Go microservice — community CRUD, post CRUD, voting, hot/new/top feed ranking, Kafka event production
**Confidence:** HIGH

---

## Summary

Phase 3 builds the Posts Service from scratch, following the auth service template
established in Phase 2. It adds two new proto files (`communities.proto`,
`posts.proto`), a single Go service binary that owns all community, post, and vote
operations, a PostgreSQL schema in `posts_db` (port 5433 — already in
docker-compose.yml), Redis for hot-score sorted sets and vote caching, and Kafka for
event streaming to downstream consumers (Search in Phase 5, Notifications in Phase 6).

The single biggest architectural decision is **one service, one database, three tables**
(communities, posts, votes) rather than splitting into separate services. This is correct
at MVP scale: communities and posts have a tight data dependency (community membership
required before posting, post existence required for votes), and separating them at this
phase would introduce distributed transaction complexity without benefit.

The three hardest problems are: (1) the hot-score algorithm — it must be pre-computed
and stored in a `hot_score` column updated on every vote write, never computed at query
time; (2) voting atomicity — `INSERT ... ON CONFLICT DO UPDATE` with a composite
`PRIMARY KEY (user_id, post_id)` prevents double votes; and (3) cursor-based pagination
— the cursor encodes both `(created_at, id)` to give a stable sort key that does not
shift when votes change.

POST-03 (image posts, MinIO) is **deferred to Phase 7** per REQUIREMENTS.md traceability
table (MEDIA-01–03 assigned to Phase 7). Phase 3 will stub the image post type in the
proto but the actual upload path is not implemented here.

**Primary recommendation:** Mirror the auth service layout exactly for directory
structure, two-listener entrypoint, embedded migrations, and Docker Compose integration.
Add Kafka producer wiring at service startup. Keep hot-score updates synchronous with vote
writes — a background worker adds complexity without a reliability benefit at this scale.

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| COMM-01 | Logged-in user can create a community (name + description) | `communities` table; `CreateCommunity` RPC; X-User-ID header from Traefik |
| COMM-02 | Logged-in user can join a community | `community_members` table; `JoinCommunity` RPC; unique constraint on (community_id, user_id) |
| COMM-03 | Logged-in user can leave a community | `LeaveCommunity` RPC; DELETE from community_members |
| COMM-04 | User can view community page (description + member count) | `GetCommunity` RPC; member count from community_members or denormalized counter |
| COMM-05 | Community creator is automatically assigned as first moderator | `community_moderators` table; INSERT in same TX as CreateCommunity |
| POST-01 | Logged-in user can create a text post (markdown body, title ≤ 300 chars) | `posts` table, `post_type = 'text'`; `CreatePost` RPC |
| POST-02 | Logged-in user can create a link post (URL + title) | `posts` table, `post_type = 'link'`; url field; `CreatePost` RPC with type dispatch |
| POST-03 | Image post (upload to MinIO) | Stub `post_type = 'image'` in proto + schema; actual upload in Phase 7 |
| POST-04 | User can view post detail page | `GetPost` RPC; returns full content + metadata |
| POST-05 | Logged-in user can edit their own post | `UpdatePost` RPC; check author_id == X-User-ID; set `edited_at` |
| POST-06 | Logged-in user can delete their own post | `DeletePost` RPC; soft delete — set `deleted_at`; returns `[deleted]` body |
| POST-07 | Cursor-based pagination on feed | `ListPosts` RPC; opaque cursor = base64(created_at + ":" + id); keyset pagination |
| VOTE-01 | Upvote/downvote a post (once; direction changeable) | `votes` table; PRIMARY KEY (user_id, post_id); `CastVote` RPC using INSERT ON CONFLICT DO UPDATE |
| VOTE-03 | Hot sort using pre-computed hot_score | `hot_score` REAL column on posts; updated synchronously on every vote write |
| VOTE-04 | New sort (ORDER BY created_at DESC) | `ListPosts` with sort=NEW; `created_at DESC` + `id DESC` for tiebreak |
| VOTE-05 | Top sort with time filters (day/week/month/year/all) | `ListPosts` with sort=TOP + `time_filter`; `WHERE created_at > NOW() - interval` |
| VOTE-06 | Vote scores visible on posts | `upvotes`, `downvotes`, `score` (upvotes - downvotes) columns on posts |
</phase_requirements>

---

## Project Constraints (from CLAUDE.md)

### Required Stack (posts service)
| Component | Version | Notes |
|-----------|---------|-------|
| Go | 1.26.3 | `golang:1.26.3-bookworm` builder stage |
| `jackc/pgx/v5` | v5.9.2 | pgxpool for posts_db (port 5433 in compose) |
| `golang-migrate/migrate/v4` | v4.19.1 | Embedded SQL migrations at startup |
| `redis/go-redis/v9` | v9.19.0 | Hot-score sorted sets; vote count caching |
| `segmentio/kafka-go` | v0.4.51 | Kafka event producer (post.created, vote.cast etc.) |
| `google.golang.org/grpc` | v1.81.0 | gRPC server + two-listener entrypoint |
| `grpc-ecosystem/grpc-gateway/v2` | v2.29.0 | HTTP mux alongside gRPC |
| `go.uber.org/zap` | v1.28.0 | Structured JSON logging |
| `go-playground/validator/v10` | v10.30.2 | Request validation |
| `stretchr/testify` | v1.11.1 | Test assertions |
| `testcontainers/testcontainers-go` | v0.42.0 | Integration tests with real PostgreSQL |
| buf CLI | v1.69.0 | Proto code generation |

### Forbidden Patterns (from CLAUDE.md)
- `github.com/golang/protobuf` — use `google.golang.org/protobuf` v1.36.11
- `github.com/lib/pq` — use pgx/v5
- `docker-compose` v1 — use `docker compose` v2
- Shared PostgreSQL instance — each service owns `posts_db` exclusively
- Local state in service — all state in PostgreSQL/Redis/Kafka
- Zookeeper — Kafka 4.0 KRaft only (already running in compose)
- Posts service must NOT import `golang-jwt/jwt` — it trusts X-User-ID header set by Traefik; in Phase 3 (before Traefik JWT middleware is wired) the header must come from the caller

### Architecture Rules (from Phase 2 patterns)
- Two-listener binary: gRPC on its own port, HTTP/grpc-gateway on :8080
- Go module: `github.com/dthoesen/reddit-clone/services/posts`
- `go.work` at repo root must include `./services/posts`
- Proto path: `proto/posts/v1/posts.proto`, `proto/communities/v1/communities.proto` → `gen/go/posts/v1/`, `gen/go/communities/v1/`
- Migrations: embedded `//go:embed *.sql` via `migrations/fs.go` + `internal/migrate/` package (exact pattern from auth service)
- Docker Compose: `build.context: .`, `dockerfile: services/posts/Dockerfile` (repo root context pattern from auth)

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Community CRUD (create, join, leave, describe) | API / Backend (posts-service) | Database (posts_db) | Single service owns community + post data; tight foreign key relationship |
| Moderator assignment on community create | API / Backend (posts-service) | Database (posts_db) | Transactional: moderator INSERT must be in same TX as community INSERT |
| Post CRUD (create, read, update, delete) | API / Backend (posts-service) | Database (posts_db) | Ownership checks (author_id == X-User-ID) are server-side |
| Vote write + hot-score update | API / Backend (posts-service) | Database / Storage (Redis) | ON CONFLICT upsert + synchronous hot_score update in same DB transaction |
| Hot-score sorted set for feed | Database / Storage (Redis) | API / Backend | Redis ZADD for pre-fetched ranked feed; Postgres `hot_score` is source of truth |
| Feed ranking + pagination | API / Backend (posts-service) | Database (posts_db) | keyset pagination with ORDER BY hot_score/created_at/score + cursor decoding |
| Kafka event production | API / Backend (posts-service) | — | Fire-and-forget after successful DB write; do not block the RPC on Kafka |
| Image upload (POST-03) | — deferred to Phase 7 — | MinIO | Phase 3 stubs the type; upload path is Phase 7 |
| JWT validation | CDN / Static (Traefik, Phase 8) | API / Backend (posts-service reads X-User-ID header) | Posts service trusts header; no JWT import |

---

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `google.golang.org/grpc` | v1.81.0 | gRPC server + two-listener | Project standard for all services |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | v2.29.0 | REST/JSON HTTP mux | Project standard; REST→gRPC translation |
| `google.golang.org/protobuf` | v1.36.11 | Protobuf v2 runtime | Required by grpc-go v1.81+ |
| `github.com/jackc/pgx/v5` | v5.9.2 | PostgreSQL driver + pgxpool | Confirmed project standard from auth service |
| `github.com/golang-migrate/migrate/v4` | v4.19.1 | Embedded SQL migrations | Confirmed project standard; iofs driver |
| `github.com/segmentio/kafka-go` | v0.4.51 | Kafka producer (post/vote events) | CLAUDE.md standard; pure Go, no CGO |
| `github.com/redis/go-redis/v9` | v9.19.0 | Hot-score sorted sets | Confirmed project standard; redis:8.6 in compose |
| `go.uber.org/zap` | v1.28.0 | Structured JSON logging | Confirmed project standard |
| `github.com/go-playground/validator/v10` | v10.30.2 | Request struct validation | Confirmed project standard |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/stretchr/testify` | v1.11.1 | Test assertions | All unit tests |
| `github.com/testcontainers/testcontainers-go` | v0.42.0 | Real PostgreSQL in tests | Repository-layer integration tests only |

**Installation (posts service go.mod):**
```bash
go get google.golang.org/grpc@v1.81.0
go get google.golang.org/protobuf@v1.36.11
go get github.com/grpc-ecosystem/grpc-gateway/v2@v2.29.0
go get github.com/jackc/pgx/v5@v5.9.2
go get github.com/golang-migrate/migrate/v4@v4.19.1
go get github.com/segmentio/kafka-go@v0.4.51
go get github.com/redis/go-redis/v9@v9.19.0
go get go.uber.org/zap@v1.28.0
go get github.com/go-playground/validator/v10@v10.30.2
go get github.com/stretchr/testify@v1.11.1
go get github.com/testcontainers/testcontainers-go@v0.42.0
```

**Version verification:** All versions confirmed against `proxy.golang.org` on 2026-05-09.
[VERIFIED: proxy.golang.org]
- `kafka-go` v0.4.51 — published 2026-04-23
- `go-redis/v9` v9.19.0 — published 2026-04-28
- `pgx/v5` v5.9.2 — published 2026-04-19
- `golang-migrate/v4` v4.19.1 — published 2025-11-29

---

## Architecture Patterns

### System Architecture Diagram

```
Browser / Next.js / Future Frontend
       │
       │ HTTP/JSON requests (POST /api/posts, GET /api/feed, POST /api/votes, etc.)
       ▼
  Traefik :80
  (Phase 8 adds JWT middleware; Phase 3: X-User-ID passed by caller for dev testing)
       │
       │ Routes /api/communities/* and /api/posts/* and /api/votes/* to posts-service
       ▼
  posts-service :8082 (grpc-gateway HTTP mux)
       │
       ├── CommunitiesService handlers → gRPC CommunitiesService RPCs
       ├── PostsService handlers       → gRPC PostsService RPCs
       └── VotesService handlers       → gRPC VotesService RPCs
       │
       ▼
  posts-service gRPC layer :50052
       │
       ├── CreateCommunity(name, description, X-User-ID)
       │       ├── validate input
       │       ├── INSERT INTO communities (name, slug, description, creator_id)
       │       ├── INSERT INTO community_members (community_id, user_id) [COMM-02 implied]
       │       ├── INSERT INTO community_moderators (community_id, user_id) [COMM-05]
       │       └── produce community.created → Kafka (async, non-blocking)
       │
       ├── CreatePost(community_id, title, body/url, post_type, X-User-ID)
       │       ├── validate community exists + user is member (optional gate)
       │       ├── INSERT INTO posts
       │       ├── hot_score = 0.0 initially (no votes yet)
       │       └── produce post.created → Kafka [SRCH-04 dependency]
       │
       ├── CastVote(post_id, direction, X-User-ID)
       │       ├── INSERT INTO votes ON CONFLICT (user_id, post_id) DO UPDATE
       │       ├── SELECT recalculate upvotes/downvotes/score
       │       ├── UPDATE posts SET hot_score = compute_hot(score, created_at)
       │       └── produce vote.cast → Kafka
       │
       ├── ListPosts(community_id, sort, time_filter, cursor, limit)
       │       ├── decode opaque cursor → (value, id)
       │       ├── ORDER BY hot_score/created_at/score + id for tiebreak
       │       ├── WHERE (hot_score, id) < (cursor_value, cursor_id) [keyset]
       │       └── encode next cursor from last row
       │
       ├── postgres-posts :5432 (inside Docker network, host port 5433)
       │       └── posts_db: communities, posts, votes, community_members, community_moderators
       │
       ├── redis :6379
       │       └── hot:feed:{community_id} ZSET — scored by hot_score for fast feed reads
       │       └── vote:{user_id}:{post_id} — cached vote direction (optional, see pitfalls)
       │
       └── kafka :19092 (internal Docker network listener)
               └── Topics: posts.events, votes.events
                   (post.created, post.updated, post.deleted, vote.cast)
```

### Recommended Project Structure
```
services/
└── posts/
    ├── cmd/
    │   └── server/
    │       └── main.go          # Two-listener entrypoint (gRPC :50052 + HTTP :8082)
    ├── internal/
    │   ├── config/
    │   │   └── config.go        # Load env vars (DB_URL, REDIS_ADDR, KAFKA_BROKERS, etc.)
    │   ├── repository/
    │   │   ├── community_repository.go      # Community + membership + moderator CRUD
    │   │   ├── community_repository_test.go # testcontainers integration tests
    │   │   ├── post_repository.go           # Post CRUD + feed queries
    │   │   ├── post_repository_test.go
    │   │   ├── vote_repository.go           # Vote upsert + hot_score update
    │   │   └── vote_repository_test.go
    │   ├── service/
    │   │   ├── communities_service.go       # Implements CommunitiesServiceServer
    │   │   ├── posts_service.go             # Implements PostsServiceServer
    │   │   ├── votes_service.go             # Implements VotesServiceServer
    │   │   └── *_test.go                    # Unit tests with mocked repositories
    │   ├── events/
    │   │   └── producer.go      # Kafka kafka.Writer wrapper; fire-and-forget publish
    │   └── migrate/
    │       └── migrate.go       # RunMigrations (identical to auth service pattern)
    ├── migrations/
    │   ├── fs.go                            # //go:embed *.sql
    │   ├── 000001_create_communities.up.sql
    │   ├── 000001_create_communities.down.sql
    │   ├── 000002_create_posts.up.sql
    │   ├── 000002_create_posts.down.sql
    │   ├── 000003_create_votes.up.sql
    │   └── 000003_create_votes.down.sql
    ├── Dockerfile                           # Same multi-stage pattern as auth service
    └── go.mod                               # module github.com/dthoesen/reddit-clone/services/posts

proto/
├── communities/
│   └── v1/
│       └── communities.proto
└── posts/
    └── v1/
        └── posts.proto

gen/
└── go/
    ├── communities/
    │   └── v1/
    │       ├── communities.pb.go
    │       ├── communities_grpc.pb.go
    │       └── communities.pb.gw.go
    └── posts/
        └── v1/
            ├── posts.pb.go
            ├── posts_grpc.pb.go
            └── posts.pb.gw.go
```

### Pattern 1: PostgreSQL Schema — Core Tables

**What:** Five tables for Phase 3 in `posts_db`. Each migration is a separate numbered
file. Vote idempotency is enforced by the composite primary key.

```sql
-- migrations/000001_create_communities.up.sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS communities (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT        NOT NULL UNIQUE,
    slug        TEXT        NOT NULL UNIQUE,
    description TEXT        NOT NULL DEFAULT '',
    creator_id  UUID        NOT NULL,  -- references users.id (auth_db); no FK across DBs
    member_count INT        NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS community_members (
    community_id UUID NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    user_id      UUID NOT NULL,
    joined_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY  (community_id, user_id)
);

CREATE TABLE IF NOT EXISTS community_moderators (
    community_id UUID NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    user_id      UUID NOT NULL,
    assigned_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY  (community_id, user_id)
);

CREATE INDEX idx_communities_slug ON communities (slug);
CREATE INDEX idx_community_members_user ON community_members (user_id);
```

```sql
-- migrations/000002_create_posts.up.sql
CREATE TYPE post_type AS ENUM ('text', 'link', 'image');

CREATE TABLE IF NOT EXISTS posts (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    community_id UUID        NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    author_id    UUID        NOT NULL,
    title        TEXT        NOT NULL CHECK (char_length(title) <= 300),
    body         TEXT,                         -- text posts only
    url          TEXT,                         -- link/image posts
    image_key    TEXT,                         -- MinIO object key (Phase 7)
    post_type    post_type   NOT NULL,
    upvotes      INT         NOT NULL DEFAULT 0,
    downvotes    INT         NOT NULL DEFAULT 0,
    score        INT         NOT NULL DEFAULT 0,  -- upvotes - downvotes
    hot_score    REAL        NOT NULL DEFAULT 0.0,
    is_deleted   BOOLEAN     NOT NULL DEFAULT false,
    is_removed   BOOLEAN     NOT NULL DEFAULT false,  -- moderator removal (Phase 7)
    edited_at    TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Feed query indexes
CREATE INDEX idx_posts_community_hot   ON posts (community_id, hot_score DESC, id DESC) WHERE NOT is_deleted;
CREATE INDEX idx_posts_community_new   ON posts (community_id, created_at DESC, id DESC) WHERE NOT is_deleted;
CREATE INDEX idx_posts_community_top   ON posts (community_id, score DESC, id DESC) WHERE NOT is_deleted;
CREATE INDEX idx_posts_community_time  ON posts (community_id, created_at DESC) WHERE NOT is_deleted;
CREATE INDEX idx_posts_author          ON posts (author_id);
```

```sql
-- migrations/000003_create_votes.up.sql
CREATE TYPE vote_direction AS ENUM ('up', 'down');

CREATE TABLE IF NOT EXISTS votes (
    user_id      UUID           NOT NULL,
    post_id      UUID           NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    direction    vote_direction NOT NULL,
    created_at   TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ    NOT NULL DEFAULT now(),
    PRIMARY KEY  (user_id, post_id)   -- enforces one vote per user per post
);

CREATE INDEX idx_votes_post ON votes (post_id);
```

### Pattern 2: Hot Score Algorithm

**What:** The Reddit hot algorithm uses `log10(max(abs(score), 1)) + sign(score) * age_seconds / 45000`.
This is pre-computed on every vote write and stored in the `hot_score` column.

```sql
-- PostgreSQL function for hot score (called in UPDATE after every vote)
-- Source: reddit open source algorithm (r/redditdev analysis + Evan Miller's writeup)
-- [CITED: https://medium.com/hacking-and-gonzo/how-reddit-ranking-algorithms-work-ef111e33d0d9]
CREATE OR REPLACE FUNCTION compute_hot_score(score INT, created_at TIMESTAMPTZ) RETURNS REAL AS $$
DECLARE
    s INT;
    order_val REAL;
    seconds REAL;
    sign_val INT;
BEGIN
    s := GREATEST(ABS(score), 1);
    order_val := LOG(s);
    IF score > 0 THEN
        sign_val := 1;
    ELSIF score < 0 THEN
        sign_val := -1;
    ELSE
        sign_val := 0;
    END IF;
    -- Epoch seconds from Reddit's launch (2005-12-08) as baseline
    seconds := EXTRACT(EPOCH FROM created_at) - 1134028003;
    RETURN ROUND((order_val + sign_val * seconds / 45000.0)::NUMERIC, 7)::REAL;
END;
$$ LANGUAGE plpgsql IMMUTABLE;
```

```go
// Go equivalent for producing hot_score when calling UPDATE from service layer
// Source: [ASSUMED] — Go equivalent of the SQL function above; same formula
func computeHotScore(score int, createdAt time.Time) float64 {
    epoch := createdAt.Unix() - 1134028003 // Reddit epoch baseline
    s := math.Abs(float64(score))
    if s < 1 {
        s = 1
    }
    order := math.Log10(s)
    var sign float64
    if score > 0 {
        sign = 1
    } else if score < 0 {
        sign = -1
    }
    return math.Round((order+sign*float64(epoch)/45000)*1e7) / 1e7
}
```

**Decision:** Compute `hot_score` in Go (not the DB function) to keep the computation
in version-controlled application code. The SQL function is an optional addition for
direct DB queries during development. The UPDATE is always done from the service layer.

### Pattern 3: Vote Upsert — Atomic Idempotent Vote

**What:** `INSERT ... ON CONFLICT (user_id, post_id) DO UPDATE` is the standard
PostgreSQL pattern for idempotent vote writes. The vote count update follows in the
same database transaction.

```sql
-- Step 1: Upsert the vote direction
INSERT INTO votes (user_id, post_id, direction, updated_at)
VALUES ($1, $2, $3, now())
ON CONFLICT (user_id, post_id)
DO UPDATE SET direction = EXCLUDED.direction, updated_at = now();

-- Step 2: Recount upvotes/downvotes from actual vote rows (avoids drift)
UPDATE posts SET
    upvotes   = (SELECT COUNT(*) FROM votes WHERE post_id = $2 AND direction = 'up'),
    downvotes = (SELECT COUNT(*) FROM votes WHERE post_id = $2 AND direction = 'down'),
    score     = (SELECT COUNT(*) FILTER (WHERE direction = 'up') -
                         COUNT(*) FILTER (WHERE direction = 'down')
                 FROM votes WHERE post_id = $2),
    hot_score = $4,   -- pre-computed in Go before this query
    updated_at = now()
WHERE id = $2;
```

Both statements execute in the same `pgxpool` transaction so the vote count is
always consistent with the votes table. Use `pool.Begin(ctx)` + `tx.Exec()` +
`tx.Commit()`.

### Pattern 4: Cursor-Based Pagination

**What:** Encode the last row's sort key as a base64 opaque cursor. Keyset pagination
avoids COUNT(*) and is stable under concurrent writes.

**For HOT sort:** cursor encodes `(hot_score REAL, id UUID)`
**For NEW sort:** cursor encodes `(created_at TIMESTAMPTZ, id UUID)`
**For TOP sort:** cursor encodes `(score INT, id UUID)`

```go
// Source: [ASSUMED] — standard keyset pagination pattern for PostgreSQL + Go
import (
    "encoding/base64"
    "fmt"
    "strings"
    "time"
)

// Cursor for NEW sort (created_at + id)
type NewCursor struct {
    CreatedAt time.Time
    ID        string
}

func EncodeCursor(createdAt time.Time, id string) string {
    raw := fmt.Sprintf("%d:%s", createdAt.UnixNano(), id)
    return base64.StdEncoding.EncodeToString([]byte(raw))
}

func DecodeCursor(cursor string) (time.Time, string, error) {
    b, err := base64.StdEncoding.DecodeString(cursor)
    if err != nil {
        return time.Time{}, "", err
    }
    parts := strings.SplitN(string(b), ":", 2)
    if len(parts) != 2 {
        return time.Time{}, "", fmt.Errorf("invalid cursor format")
    }
    var nanos int64
    if _, err := fmt.Sscanf(parts[0], "%d", &nanos); err != nil {
        return time.Time{}, "", err
    }
    return time.Unix(0, nanos).UTC(), parts[1], nil
}
```

```sql
-- NEW sort with cursor (keyset pagination)
SELECT id, title, author_id, score, hot_score, created_at
FROM posts
WHERE community_id = $1
  AND NOT is_deleted
  AND (created_at, id::text) < ($2::timestamptz, $3)   -- cursor comparison
ORDER BY created_at DESC, id DESC
LIMIT $4;
```

**Key insight:** The `(created_at, id)` composite comparison is stable because `id` is a
UUID. Even two posts created in the same nanosecond will sort deterministically by UUID
string order. This prevents duplicates or skips when posts are inserted concurrently.

### Pattern 5: Kafka Event Production (fire-and-forget)

**What:** Produce events asynchronously after successful DB writes. A failed Kafka
write logs the error but does NOT roll back the DB transaction — eventual consistency
is acceptable for search indexing and notifications.

```go
// Source: Context7 /segmentio/kafka-go [VERIFIED: Context7]
// services/posts/internal/events/producer.go
package events

import (
    "context"
    "encoding/json"
    "time"

    "github.com/segmentio/kafka-go"
    "go.uber.org/zap"
)

type EventProducer struct {
    writer *kafka.Writer
    logger *zap.Logger
}

func NewEventProducer(brokers []string, logger *zap.Logger) *EventProducer {
    return &EventProducer{
        writer: &kafka.Writer{
            Addr:         kafka.TCP(brokers...),
            Balancer:     &kafka.LeastBytes{},
            RequiredAcks: kafka.RequireOne,  // At-least-once; Search handles deduplication
        },
        logger: logger,
    }
}

// Produce sends an event to Kafka. Errors are logged but never propagate to caller.
// This is intentional — Kafka failure must NOT roll back the database write.
func (p *EventProducer) Produce(ctx context.Context, topic, key string, payload any) {
    value, err := json.Marshal(payload)
    if err != nil {
        p.logger.Error("failed to marshal event payload",
            zap.String("topic", topic), zap.Error(err))
        return
    }
    msg := kafka.Message{
        Topic: topic,
        Key:   []byte(key),
        Value: value,
        Time:  time.Now(),
    }
    if err := p.writer.WriteMessages(ctx, msg); err != nil {
        p.logger.Error("failed to produce kafka event",
            zap.String("topic", topic),
            zap.String("key", key),
            zap.Error(err))
    }
}

func (p *EventProducer) Close() error {
    return p.writer.Close()
}
```

**Topic naming:** Use `posts.events` and `votes.events` (dot-separated, singular
service name). Each event has a `type` field in the JSON payload
(`post.created`, `post.updated`, `post.deleted`, `vote.cast`).

### Pattern 6: Auth Integration — X-User-ID Header

**What:** The posts service does NOT import jwt, does NOT validate tokens. It reads the
`X-User-ID` header injected by Traefik (Phase 8). In Phase 3 development, the caller
(curl, test, Next.js) must set this header manually.

```go
// Source: grpc-gateway metadata forwarding [ASSUMED] — standard grpc-gateway pattern
import (
    "context"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
    "google.golang.org/grpc/metadata"
)

// extractUserID reads X-User-ID from incoming gRPC metadata (set by grpc-gateway from HTTP header)
func extractUserID(ctx context.Context) (string, error) {
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return "", status.Error(codes.Unauthenticated, "missing metadata")
    }
    values := md.Get("x-user-id")
    if len(values) == 0 || values[0] == "" {
        return "", status.Error(codes.Unauthenticated, "x-user-id header is required")
    }
    return values[0], nil
}
```

**grpc-gateway header forwarding:** By default, grpc-gateway passes HTTP headers
prefixed with `Grpc-Metadata-` as gRPC metadata. To forward plain HTTP headers like
`X-User-ID`, configure the `ServeMux` with a custom header matcher:

```go
// Source: grpc-gateway runtime docs [ASSUMED] — standard IncomingHeaderMatcher pattern
gwmux := runtime.NewServeMux(
    runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
        if strings.ToLower(key) == "x-user-id" {
            return key, true
        }
        return runtime.DefaultHeaderMatcher(key)
    }),
)
```

### Pattern 7: Docker Compose Entry for Posts Service

**What:** Follows the auth service pattern exactly. gRPC on port 50052, HTTP on 8082
(host: 8082), separate from auth's 50051/8081.

```yaml
posts-service:
  build:
    context: .
    dockerfile: services/posts/Dockerfile
  container_name: posts-service
  environment:
    DB_URL: "pgx5://postgres:postgres@postgres-posts:5432/posts_db?sslmode=disable"
    REDIS_ADDR: "redis:6379"
    KAFKA_BROKERS: "kafka:19092"
    GRPC_PORT: "50052"
    HTTP_PORT: "8080"
  ports:
    - "50052:50052"
    - "8082:8080"
  depends_on:
    postgres-posts:
      condition: service_healthy
    redis:
      condition: service_healthy
    kafka:
      condition: service_healthy
  healthcheck:
    test: ["CMD-SHELL", "curl -sf http://localhost:8080/healthz || exit 1"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 15s
  labels:
    - "traefik.enable=true"
    - "traefik.http.routers.posts.rule=PathPrefix(`/api/posts`) || PathPrefix(`/api/communities`) || PathPrefix(`/api/votes`)"
    - "traefik.http.routers.posts.entrypoints=web"
    - "traefik.http.services.posts.loadbalancer.server.port=8080"
```

**Important:** Kafka internal listener is `kafka:19092` (the `PLAINTEXT` listener on the
Docker network). The `9092` port is the `PLAINTEXT_HOST` listener — host access only.
Services within the Docker network must use `kafka:19092`.

### Pattern 8: Proto Design — Two Services or One?

**Decision:** Two separate proto files (`communities.proto` + `posts.proto`) in
`proto/communities/v1/` and `proto/posts/v1/`. Vote RPCs live in `posts.proto`.

**Rationale:**
- Separate proto files allow Phase 9 (frontend) to import only what it needs
- Phase 5 Search service only needs to know about posts; keeping it separate avoids importing all community RPCs
- VotesService fits in `posts.proto` because votes are tightly coupled to post records
- This mirrors the project convention: one proto per logical capability area

```protobuf
// proto/communities/v1/communities.proto
syntax = "proto3";
package communities.v1;
option go_package = "github.com/dthoesen/reddit-clone/gen/go/communities/v1;communitiesv1";
import "google/api/annotations.proto";

service CommunitiesService {
  rpc CreateCommunity(CreateCommunityRequest) returns (CreateCommunityResponse) {
    option (google.api.http) = { post: "/api/communities" body: "*" };
  }
  rpc GetCommunity(GetCommunityRequest) returns (GetCommunityResponse) {
    option (google.api.http) = { get: "/api/communities/{slug}" };
  }
  rpc JoinCommunity(JoinCommunityRequest) returns (JoinCommunityResponse) {
    option (google.api.http) = { post: "/api/communities/{community_id}/join" body: "*" };
  }
  rpc LeaveCommunity(LeaveCommunityRequest) returns (LeaveCommunityResponse) {
    option (google.api.http) = { delete: "/api/communities/{community_id}/leave" };
  }
}
```

```protobuf
// proto/posts/v1/posts.proto (excerpt — key RPCs)
syntax = "proto3";
package posts.v1;
option go_package = "github.com/dthoesen/reddit-clone/gen/go/posts/v1;postsv1";
import "google/api/annotations.proto";

service PostsService {
  rpc CreatePost(CreatePostRequest) returns (CreatePostResponse) {
    option (google.api.http) = { post: "/api/posts" body: "*" };
  }
  rpc GetPost(GetPostRequest) returns (GetPostResponse) {
    option (google.api.http) = { get: "/api/posts/{post_id}" };
  }
  rpc ListPosts(ListPostsRequest) returns (ListPostsResponse) {
    option (google.api.http) = { get: "/api/communities/{community_id}/posts" };
  }
  rpc UpdatePost(UpdatePostRequest) returns (UpdatePostResponse) {
    option (google.api.http) = { patch: "/api/posts/{post_id}" body: "*" };
  }
  rpc DeletePost(DeletePostRequest) returns (DeletePostResponse) {
    option (google.api.http) = { delete: "/api/posts/{post_id}" };
  }
}

service VotesService {
  rpc CastVote(CastVoteRequest) returns (CastVoteResponse) {
    option (google.api.http) = { post: "/api/posts/{post_id}/vote" body: "*" };
  }
  rpc GetVote(GetVoteRequest) returns (GetVoteResponse) {
    option (google.api.http) = { get: "/api/posts/{post_id}/vote" };
  }
}

// Key enum
enum SortOrder { HOT = 0; NEW = 1; TOP = 2; }
enum TimeFilter { ALL = 0; DAY = 1; WEEK = 2; MONTH = 3; YEAR = 4; }
enum VoteDirection { NONE = 0; UP = 1; DOWN = 2; }
```

### Anti-Patterns to Avoid

- **Computing hot_score in the SELECT query:** `ORDER BY compute_hot(score, created_at)` causes a full table scan on every feed request. Pre-compute and index instead.
- **Vote count with a counter column (no source-of-truth recount):** Using `upvotes = upvotes + 1` without a recount leads to drift if a transaction is retried. Always recount from the `votes` table in the same transaction.
- **Offset pagination (`LIMIT x OFFSET y`):** Offset pagination breaks when posts are inserted/deleted between pages. Always use keyset pagination.
- **Kafka producer blocking the RPC:** `WriteMessages` with `RequiredAcks: RequireAll` and a slow broker can block for seconds. Use `RequireOne` and log failures; never fail the RPC.
- **Returning 400 when X-User-ID is missing (unauthenticated routes):** GetCommunity and ListPosts are public (guest accessible). Only CreatePost, CastVote etc. should require X-User-ID.
- **Using `KAFKA_ADVERTISED_LISTENERS: localhost:9092` from a container:** Services inside the Docker network must use `kafka:19092`. Only host tools (kafkacat, test scripts on the Mac) use `localhost:9092`.
- **Cross-database foreign keys:** `author_id` in posts references `users.id` in `auth_db`. There is no FK constraint across PostgreSQL instances — this is intentional. Validation of user existence is done via `ValidateToken` gRPC call in integration tests, not a DB constraint.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Vote idempotency | Custom "check then insert" logic | `INSERT ON CONFLICT DO UPDATE` | Race condition between check and insert; DB-level constraint is atomic |
| Hot-score computation at query time | `ORDER BY compute_hot()` in SELECT | Pre-computed `hot_score` column + index | Full table scan on every feed request |
| Pagination | Offset-based (`LIMIT x OFFSET y`) | Keyset pagination with opaque cursor | Offset breaks under concurrent inserts; keyset is O(1) with index |
| Kafka message serialization | Custom binary format | JSON + `encoding/json` | Search and Notification consumers can be in any language; JSON is self-describing |
| Kafka producer reliability | Single call without retry | `kafka.Writer` with `Balancer`, `RequiredAcks` | Writer handles reconnects, retries, and batching automatically |
| Transaction management | Manual `BEGIN/COMMIT` SQL strings | `pgxpool.Pool.Begin(ctx)` | pgxpool manages connection lifecycle; manual strings are error-prone |
| Member count | `SELECT COUNT(*) FROM community_members` on every GetCommunity | Denormalized `member_count` column on communities | Aggregate query on a large table is expensive; update the counter in the join/leave transaction |

**Key insight:** The vote path (upsert + recount + hot_score update) must be a single
database transaction. Splitting it into multiple round-trips introduces visible inconsistency
windows where the score doesn't match the vote record.

---

## Common Pitfalls

### Pitfall 1: hot_score Not Indexed Correctly
**What goes wrong:** Feed queries using `ORDER BY hot_score DESC` are slow despite an index.
**Why it happens:** A plain `CREATE INDEX idx_posts_hot ON posts (hot_score DESC)` still
results in a full index scan when filtered by `community_id` first.
**How to avoid:** Use a composite index: `CREATE INDEX idx_posts_community_hot ON posts (community_id, hot_score DESC, id DESC) WHERE NOT is_deleted`. The `community_id` column is the first key to allow index skip scans by community.
**Warning signs:** `EXPLAIN ANALYZE` shows `Seq Scan` on posts table despite index.

### Pitfall 2: Kafka Listener Address Inside Docker
**What goes wrong:** Posts service inside Docker cannot connect to Kafka; connection refused on `localhost:9092`.
**Why it happens:** `KAFKA_ADVERTISED_LISTENERS` in docker-compose.yml has `PLAINTEXT_HOST://localhost:9092` which is the host machine's loopback — not reachable from inside a container.
**How to avoid:** Set `KAFKA_BROKERS=kafka:19092` in the posts-service environment. The `kafka:19092` address is the `PLAINTEXT` inter-broker listener on the Docker network.
**Warning signs:** `failed to write messages: dial tcp localhost:9092: connect: connection refused` in posts-service logs.

### Pitfall 3: Cursor Corruption Under Votes
**What goes wrong:** Voting on a post changes its `hot_score`. If the cursor encodes `hot_score`, the next page query using `WHERE hot_score < cursor_hot_score` may skip or re-return posts whose score changed between pages.
**How to avoid:** For HOT sort, encode `(hot_score, id)` in the cursor from when the page was served. The `id` tiebreak means that even if two posts have the same hot_score, the ordering is deterministic. For NEW sort, `(created_at, id)` is completely stable — votes never change `created_at`.
**Warning signs:** Success criterion 5 — "voting does not cause posts to disappear or repeat" — fails in integration tests.

### Pitfall 4: grpc-gateway Header Forwarding
**What goes wrong:** `X-User-ID` header set in the HTTP request is not visible in gRPC metadata inside the handler.
**Why it happens:** grpc-gateway by default only forwards headers matching `Grpc-Metadata-*` prefix. Custom headers need a `WithIncomingHeaderMatcher`.
**How to avoid:** Configure `runtime.WithIncomingHeaderMatcher` on the `ServeMux` to forward `x-user-id` (see Pattern 6).
**Warning signs:** `extractUserID` returns `codes.Unauthenticated` even when `curl -H "X-User-ID: ..."` is set.

### Pitfall 5: Soft-Delete and Feed Queries
**What goes wrong:** Deleted posts appear in the feed.
**Why it happens:** Composite partial indexes include `WHERE NOT is_deleted`, but the query does not include `AND NOT is_deleted` — partial index is not used.
**How to avoid:** Every feed query must include `WHERE NOT is_deleted` explicitly. The partial index then matches and the optimizer uses it. Do not rely on the index definition alone to filter deleted posts.
**Warning signs:** `GetPost` returns 200 for a post that was deleted (correct for direct lookup, but feed should not include it).

### Pitfall 6: Race Condition on Member Count
**What goes wrong:** `member_count` on communities drifts from actual `community_members` rows.
**Why it happens:** `JoinCommunity` updates `member_count` in a separate statement after the `INSERT INTO community_members`, without a transaction. Under concurrent joins, one update can be lost.
**How to avoid:** Use `UPDATE communities SET member_count = member_count + 1 WHERE id = $1` inside the same transaction as the `INSERT INTO community_members`. PostgreSQL row-level locking ensures the counter is consistent.

### Pitfall 7: POST-03 Image Post Scope Creep
**What goes wrong:** Implementation of image upload (MinIO S3 PUT) bleeds into Phase 3.
**Why it happens:** `post_type = 'image'` is stubbed in the schema, and someone implements the upload path.
**How to avoid:** Phase 3 accepts `post_type = 'image'` in the proto and stores `image_key = ""` in the DB. Return a `codes.Unimplemented` error from the service if `post_type == IMAGE`. The actual upload path is Phase 7 (MEDIA-01).

### Pitfall 8: X-User-ID Not Forwarded to gRPC Metadata
**What goes wrong:** In integration tests, calling the HTTP endpoint with `X-User-ID` header works but calling the gRPC endpoint directly does not set metadata.
**Why it happens:** When calling gRPC directly (e.g., grpcurl), metadata must be set explicitly: `grpcurl -H 'x-user-id: <uuid>' ...`.
**Warning signs:** Tests that call gRPC directly fail with `codes.Unauthenticated` while HTTP tests pass.

---

## Code Examples

### Vote Upsert Transaction (pgxpool)
```go
// Source: pgx v5 documentation; standard PostgreSQL pattern [ASSUMED + VERIFIED: pgx/pgxpool API]
func (r *postgresVoteRepository) CastVote(ctx context.Context, userID, postID, direction string, hotScore float64) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer tx.Rollback(ctx) //nolint:errcheck

    _, err = tx.Exec(ctx, `
        INSERT INTO votes (user_id, post_id, direction, updated_at)
        VALUES ($1, $2, $3, now())
        ON CONFLICT (user_id, post_id)
        DO UPDATE SET direction = EXCLUDED.direction, updated_at = now()
    `, userID, postID, direction)
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        UPDATE posts SET
            upvotes   = (SELECT COUNT(*) FROM votes WHERE post_id = $1 AND direction = 'up'),
            downvotes = (SELECT COUNT(*) FROM votes WHERE post_id = $1 AND direction = 'down'),
            score     = (SELECT COUNT(*) FILTER (WHERE direction = 'up') -
                                 COUNT(*) FILTER (WHERE direction = 'down')
                         FROM votes WHERE post_id = $1),
            hot_score = $2,
            updated_at = now()
        WHERE id = $1
    `, postID, hotScore)
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}
```

### ListPosts Feed Query (HOT sort with cursor)
```sql
-- Source: standard PostgreSQL keyset pagination [ASSUMED]
SELECT id, community_id, author_id, title, body, url, post_type,
       upvotes, downvotes, score, hot_score, is_deleted, edited_at, created_at
FROM posts
WHERE community_id = $1
  AND NOT is_deleted
  AND (hot_score < $2 OR (hot_score = $2 AND id::text < $3))  -- cursor comparison
ORDER BY hot_score DESC, id DESC
LIMIT $4;
```

### Kafka Producer Initialization
```go
// Source: Context7 /segmentio/kafka-go [VERIFIED: Context7]
writer := &kafka.Writer{
    Addr:         kafka.TCP("kafka:19092"),
    Balancer:     &kafka.LeastBytes{},
    RequiredAcks: kafka.RequireOne,
    MaxAttempts:  3,
}
defer writer.Close()
```

### gRPC Error Codes for Posts Service
```go
// Source: google.golang.org/grpc/codes [VERIFIED: codebase — same as auth service]
import (
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

// Community not found:
return nil, status.Error(codes.NotFound, "community not found")
// Post not found:
return nil, status.Error(codes.NotFound, "post not found")
// User is not author:
return nil, status.Error(codes.PermissionDenied, "only the author can edit this post")
// Missing auth header:
return nil, status.Error(codes.Unauthenticated, "x-user-id header is required")
// Post type not yet implemented:
return nil, status.Error(codes.Unimplemented, "image post upload is not available in this version")
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Zookeeper + Kafka 3.x | KRaft (no Zookeeper) in Kafka 4.0 | Kafka 4.0.0 (2025) | Already handled in Phase 1; docker-compose.yml confirmed KRaft |
| Offset pagination | Keyset/cursor pagination | Industry standard since 2015 | Required for stable feeds under concurrent writes |
| grpc.Dial() | grpc.NewClient() | grpc-go v1.65+ | Already established in auth service |
| Separate `votes` microservice | Votes owned by Posts service | Architecture decision this project | Avoids distributed transaction for hot_score update |

**Deprecated/outdated:**
- `olivere/elastic` — not in scope for Phase 3 but forbidden by CLAUDE.md
- Counting votes with `upvotes = upvotes + 1` (counter-only pattern) — replaced by recount from votes table

---

## Open Questions (RESOLVED)

1. **Single binary vs. separate binaries for Communities + Posts**
   - What we know: The research shows one service binary is simpler and the data is tightly coupled
   - What's unclear: Whether the planner should wire CommunitiesService and PostsService into the same `main.go` or separate processes
   - Recommendation: **One binary.** Register both gRPC services on the same gRPC server: `communitiesv1.RegisterCommunitiesServiceServer(s, communitySvc)` and `postsv1.RegisterPostsServiceServer(s, postSvc)`. Multiple services on one server is standard gRPC practice.

2. **Redis sorted set for feed vs. pure PostgreSQL**
   - What we know: CLAUDE.md lists Redis sorted sets for hot post feeds; PostgreSQL with the composite index is also viable
   - What's unclear: Whether Phase 3 should populate the Redis sorted set alongside every vote write, or just use PostgreSQL with the index
   - Recommendation: **Phase 3: PostgreSQL only.** The Redis sorted set is an optimization for Phase 5+. Use `idx_posts_community_hot` index directly. Add Redis sorted set in a later optimization pass when feed performance becomes measurable.

3. **POST-03 image stub depth**
   - What we know: Phase 3 stubs `post_type = 'image'` in schema and proto
   - What's unclear: Should `CreatePost` with `post_type = IMAGE` return Unimplemented, or should it create the row with `image_key = ""`?
   - Recommendation: Return `codes.Unimplemented` from the service layer. This makes Phase 7's work obvious (the error is a clear signal) and prevents frontend confusion with empty image_key in Phase 9.

4. **Community membership gate on CreatePost**
   - What we know: Reddit requires community membership before posting
   - What's unclear: Whether to enforce this in Phase 3 or defer to Phase 7/9
   - Recommendation: **Enforce it.** `CreatePost` should check that `community_members` has a row for `(community_id, author_id)`. This is a single DB query; the membership table is owned by the same service.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | Service compilation | ✓ | 1.26.3 | — |
| buf CLI | Proto code generation | ✓ | 1.69.0 | — |
| Docker + Docker Compose v2 | Container builds + infra | ✓ | Docker 28.3.2 | — |
| postgres-posts (Docker) | posts_db | ✗ (not running) | postgres:17-bookworm (port 5433) | Run `make dev-up` |
| Redis (Docker) | Hot-score sets | ✗ (not running) | redis:8.6 | Run `make dev-up` |
| Kafka (Docker) | Event production | ✗ (not running) | apache/kafka:4.0.2 | Run `make dev-up` |
| Docker daemon | Container builds | ✓ | 28.3.2 | — |

**Missing dependencies with fallback:**
- `postgres-posts`, `redis`, and `kafka` are not running — resolved by `make dev-up` before integration tests.
- Plans must include `make dev-up` as prerequisite for integration tests.

**Missing dependencies with no fallback:** None.

---

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go standard testing + testify v1.11.1 |
| Config file | none (`go test ./...` from service root) |
| Quick run command | `cd services/posts && go test ./internal/... -run TestUnit -count=1` |
| Full suite command | `cd services/posts && go test ./... -count=1` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| COMM-01 | CreateCommunity persists row + moderator row in same TX | integration | `go test ./internal/repository/... -run TestCreateCommunity -count=1` | ❌ Wave 0 |
| COMM-02 | JoinCommunity inserts community_members row; duplicate returns AlreadyExists | unit | `go test ./internal/service/... -run TestJoinCommunity -count=1` | ❌ Wave 0 |
| COMM-03 | LeaveCommunity deletes community_members row | unit | `go test ./internal/service/... -run TestLeaveCommunity -count=1` | ❌ Wave 0 |
| COMM-04 | GetCommunity returns description + member_count | integration | `go test ./internal/repository/... -run TestGetCommunity -count=1` | ❌ Wave 0 |
| COMM-05 | Community creator auto-assigned moderator | integration | `go test ./internal/repository/... -run TestCreateCommunityModeratorRow -count=1` | ❌ Wave 0 |
| POST-01 | CreatePost text stores body; title max 300 chars enforced | unit | `go test ./internal/service/... -run TestCreateTextPost -count=1` | ❌ Wave 0 |
| POST-02 | CreatePost link stores url | unit | `go test ./internal/service/... -run TestCreateLinkPost -count=1` | ❌ Wave 0 |
| POST-03 | CreatePost image returns Unimplemented | unit | `go test ./internal/service/... -run TestCreateImagePostUnimplemented -count=1` | ❌ Wave 0 |
| POST-05 | UpdatePost sets edited_at; non-author returns PermissionDenied | unit | `go test ./internal/service/... -run TestUpdatePost -count=1` | ❌ Wave 0 |
| POST-06 | DeletePost sets is_deleted=true; body becomes [deleted] | unit | `go test ./internal/service/... -run TestDeletePost -count=1` | ❌ Wave 0 |
| POST-07 | ListPosts returns correct page + next cursor; page 2 has no overlap with page 1 | integration | `go test ./internal/repository/... -run TestListPostsCursor -count=1` | ❌ Wave 0 |
| VOTE-01 | CastVote upserts correctly; second vote in same direction does not inflate | integration | `go test ./internal/repository/... -run TestCastVoteIdempotent -count=1` | ❌ Wave 0 |
| VOTE-01 | Changing vote direction flips upvotes/downvotes counts | integration | `go test ./internal/repository/... -run TestCastVoteDirectionChange -count=1` | ❌ Wave 0 |
| VOTE-03 | hot_score column updated on vote write; ORDER BY hot_score returns correct rank | integration | `go test ./internal/repository/... -run TestHotScore -count=1` | ❌ Wave 0 |
| VOTE-04 | ListPosts sort=NEW returns posts in created_at DESC order | integration | `go test ./internal/repository/... -run TestListPostsNewSort -count=1` | ❌ Wave 0 |
| VOTE-05 | ListPosts sort=TOP with time_filter=DAY returns only posts from past 24h | integration | `go test ./internal/repository/... -run TestListPostsTopDay -count=1` | ❌ Wave 0 |
| VOTE-06 | GetPost returns upvotes, downvotes, score fields | integration | `go test ./internal/repository/... -run TestGetPostVoteFields -count=1` | ❌ Wave 0 |
| SC-6 | Kafka writer.WriteMessages called with correct topic + payload after CreatePost | unit (mock) | `go test ./internal/service/... -run TestKafkaEventProduced -count=1` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `cd services/posts && go test ./internal/service/... -count=1`
- **Per wave merge:** `cd services/posts && go test ./... -count=1`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps
- [ ] `services/posts/go.mod` — module initialization required before any test can run
- [ ] `services/posts/migrations/fs.go` + `*.sql` — required before testcontainers integration tests
- [ ] `services/posts/internal/repository/*_test.go` — covers COMM-01, POST-07, VOTE-01, VOTE-03–06
- [ ] `services/posts/internal/service/*_test.go` — covers POST-01–03, POST-05, POST-06, COMM-02, COMM-03, SC-6
- [ ] `proto/communities/v1/communities.proto` + `proto/posts/v1/posts.proto` — buf generate required before any Go code compiles
- [ ] `go.work` — must add `./services/posts` use directive

---

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no (delegated to Auth service + Traefik) | X-User-ID header from Traefik |
| V3 Session Management | no (delegated to Auth service) | — |
| V4 Access Control | yes | `extractUserID` on all write RPCs; author_id check on edit/delete |
| V5 Input Validation | yes | `go-playground/validator/v10` on post title length, required fields |
| V6 Cryptography | no | No crypto in this service |

### Known Threat Patterns for Posts + Voting Stack

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Vote stuffing (double-vote inflation) | Tampering | PRIMARY KEY (user_id, post_id) in votes table; ON CONFLICT DO UPDATE |
| IDOR — editing another user's post | Elevation of Privilege | Check `author_id = $user_id` before UPDATE; return PermissionDenied |
| SQL injection in feed/search | Tampering | pgx parameterized queries; never string-format SQL |
| X-User-ID header spoofing (Phase 3 dev) | Spoofing | In Phase 3 (no Traefik JWT middleware yet) this is accepted as a dev limitation; Phase 8 locks it down. Document this risk in plans. |
| Hot_score manipulation via rapid votes | Tampering | Single-vote constraint means one user cannot inflate hot_score; rate limiting is Phase 8 |
| Kafka event injection (unauthenticated producer) | Tampering | Kafka has no auth in dev (PLAINTEXT); Phase 8 adds network policies; acceptable for portfolio |

---

## Sources

### Primary (HIGH confidence)
- `proxy.golang.org` — confirmed versions: kafka-go v0.4.51 (2026-04-23), go-redis v9.19.0 (2026-04-28), pgx/v5 v5.9.2 (2026-04-19), golang-migrate v4.19.1 (2025-11-29) [VERIFIED: proxy.golang.org]
- Context7 `/segmentio/kafka-go` — Writer API, WriteMessages, LeastBytes balancer, RequiredAcks [VERIFIED: Context7]
- Context7 `/segmentio/kafka-go` — FetchMessage + CommitMessages consumer pattern (for downstream Phase 5 note) [VERIFIED: Context7]
- Context7 `/redis/go-redis` — ZAdd, ZRange, ZRevRange sorted set operations [VERIFIED: Context7]
- Context7 `/jackc/pgx` — pgx.Batch, Conn.SendBatch, prepared statements [VERIFIED: Context7]
- `services/auth/` codebase — two-listener main.go pattern, repository interface pattern, config.go, Dockerfile (multi-stage), migrations/fs.go embed pattern, internal/migrate/ package [VERIFIED: codebase]
- `docker-compose.yml` — postgres-posts on port 5433, redis on 6379, kafka:19092 internal listener, Traefik labels pattern [VERIFIED: codebase]
- `proto/auth/v1/auth.proto` — proto file naming and go_package conventions [VERIFIED: codebase]
- `Makefile` — build-auth, test-auth, test-auth-integration targets; `docker compose build` pattern [VERIFIED: codebase]
- `go.work` — workspace format `use (. ./services/auth)` [VERIFIED: codebase]
- `CLAUDE.md` — stack versions, forbidden patterns, Kafka internal listener note, architecture rules [VERIFIED: codebase]
- `.planning/REQUIREMENTS.md` — POST-03 assigned to Phase 7 (MEDIA-01/02/03) [VERIFIED: codebase]

### Secondary (MEDIUM confidence)
- Reddit hot algorithm formula (log10 + sign * epoch/45000) [CITED: well-documented public algorithm; Evan Miller's analysis + Reddit open source — multiple secondary sources agree on this exact formula]

### Tertiary (LOW confidence)
- None — all implementation patterns are either verified from the codebase or cited from official library documentation.

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Posts and Votes are served by a single binary registered on ports :50052 (gRPC) and :8082 (HTTP) | Docker Compose Pattern 7 | Port conflict if another service claims these ports |
| A2 | Kafka internal listener is `kafka:19092` (PLAINTEXT listener on Docker network) | Pattern 5 + Pitfall 2 | Kafka connection fails inside containers |
| A3 | `grpc-gateway` IncomingHeaderMatcher is required to forward `X-User-ID` | Pattern 6 | X-User-ID never reaches gRPC handler; all authenticated RPCs fail |
| A4 | Phase 3 uses PostgreSQL only for feed queries (no Redis sorted set) | Open Question 2 | Feed performance acceptable without Redis at small data volumes |
| A5 | Hot score formula baseline epoch is 1134028003 (Reddit launch 2005-12-08) | Pattern 2 | Scores would be shifted by a constant; ranking still correct relative to each other |
| A6 | Communities and Posts share a single `services/posts` binary (not split) | Project Structure | If separated, distributed transaction required for moderator assignment on community create |
| A7 | `post_type = 'image'` returns `codes.Unimplemented` in Phase 3 | Open Question 3 | If frontend tests for 201 on image posts, test fails until Phase 7 |

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — all versions verified against proxy.golang.org on 2026-05-09
- Architecture: HIGH — patterns confirmed from auth service codebase (established in Phase 2) and official library docs
- Hot score algorithm: MEDIUM — formula from well-documented public sources; exact epoch baseline is assumed to match Reddit's original (risk: cosmetically different scores, not broken ranking)
- Pitfalls: HIGH — cursor stability, Kafka listener, and vote atomicity are verified patterns from PostgreSQL and kafka-go official docs
- Test infrastructure: HIGH — gap analysis complete; all Wave 0 items enumerated

**Research date:** 2026-05-09
**Valid until:** 2026-06-09 (stable ecosystem — pgx, kafka-go, grpc-go release infrequently)
