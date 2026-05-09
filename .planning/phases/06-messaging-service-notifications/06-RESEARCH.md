# Phase 6: Messaging Service + Notifications - Research

**Researched:** 2026-05-09
**Domain:** New Go microservice — PostgreSQL messaging_db, Redis unread counters, Kafka consumer for notifications, gRPC + grpc-gateway
**Confidence:** HIGH

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| MSG-01 | Logged-in user can send a direct message to another user | `conversations` + `messages` table schema; SendMessage gRPC handler; auth pattern from existing services |
| MSG-02 | User can view their inbox (received messages, grouped by conversation) | `conversations` table with `participant_a_id`/`participant_b_id`; ListInbox handler with unread count from Redis |
| MSG-03 | User can view their sent messages | ListSentMessages handler using `sender_id` on `messages` table |
| MSG-04 | User can mark messages as read | MarkRead handler sets `read_at`; Redis `DECR` unread DM counter |
| MSG-05 | Unread DM count badge visible in navigation bar | Redis key `unread:dm:{user_id}`; GetUnreadDMCount handler |
| NOTF-01 | Notification when someone replies to their post (top-level comment) | Kafka consumer reads `comment.created`; needs `post_author_id` in event payload; creates notification row |
| NOTF-02 | Notification when someone replies to their comment | Kafka consumer reads `comment.created`; needs `parent_comment_author_id` in event payload |
| NOTF-03 | Notification when they receive a direct message | SendMessage handler produces `dm.created` Kafka event; notification consumer OR inline notification write in same TX |
| NOTF-04 | Unread notification count badge visible in navigation bar | Redis key `unread:notif:{user_id}`; GetUnreadNotifCount handler |
| NOTF-05 | Notifications generated asynchronously via Kafka events | Kafka consumer goroutine (same pattern as search service) reading `comment.created`; does not block Comments service |
</phase_requirements>

---

## Summary

Phase 6 introduces a brand-new `messaging-service` Go microservice — a clean greenfield service with its own Go module, Docker Compose entry, and dedicated `messaging_db` PostgreSQL instance. The `postgres-messages` container and `postgres_messages_data` volume are already defined in `docker-compose.yml` and just need the service binary added.

The service has three distinct responsibilities: (1) direct message CRUD (SendMessage, ListInbox, ListSentMessages, MarkRead); (2) notification management (ListNotifications, MarkNotificationRead, GetUnreadCounts); and (3) an async Kafka consumer goroutine that creates notification rows by consuming `comment.created` events — identical in structure to the search service's Kafka consumer. All three responsibilities run in one binary.

The dominant technical challenges are: (1) **the `comment.created` Kafka event payload is missing `post_author_id` and `parent_comment_author_id`** — without these, the notification consumer cannot determine whom to notify for NOTF-01 and NOTF-02. The `CommentsServer` currently only has access to `commentRepo` (not `postRepo`), so it cannot resolve the post author at event-produce time without injecting a second repository. This requires an additive payload change to the posts service. (2) **Conversation deduplication** — a direct message conversation between User A and User B must be represented by a single row regardless of who initiates it, requiring a canonical ordering (`MIN(a,b)`, `MAX(a,b)`) or a `UNIQUE(LEAST(a,b), GREATEST(a,b))` constraint. (3) **Redis unread counters** must be initialized from the DB on service restart to handle Redis cache misses.

The service is a new Go module (`services/messaging/go.mod`) requiring no truly new dependencies — all required packages (`pgx/v5`, `go-redis/v9`, `kafka-go`, `grpc`, `grpc-gateway`, `zap`, `validator`, `testify`, `testcontainers-go`) are already in the workspace.

**Primary recommendation:** Create a new `services/messaging/` microservice with two proto services (`MessagingService` + `NotificationsService`), one PostgreSQL DB (`messaging_db`), Redis for unread counters, one Kafka consumer goroutine (same `FetchMessage`/`CommitMessages` pattern as search service), and ports 50054 (gRPC) / 8084 (HTTP). Enrich the `comment.created` event payload in the posts service to include `post_author_id`, `parent_comment_id`, and `parent_comment_author_id` before the consumer can work.

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Direct message CRUD (send/inbox/sent/mark-read) | API / Backend (messaging service) | Database / Storage | Write + read operations require auth; conversation grouping is a DB query |
| Conversation grouping (inbox grouped by conversation) | Database / Storage (messaging_db) | API / Backend | `conversations` table with canonical participant ordering; `GROUP BY` or join in PostgreSQL |
| Unread DM counter | Database / Storage (Redis) | API / Backend | `INCR`/`DECR` on `unread:dm:{user_id}` key; O(1) reads for badge rendering |
| Unread notification counter | Database / Storage (Redis) | API / Backend | `INCR`/`DECR` on `unread:notif:{user_id}` key |
| Notification creation (comment reply events) | API / Backend (messaging service — Kafka consumer) | — | Consumer goroutine writes notification rows; does NOT block Comments service write path |
| Notification creation (DM received) | API / Backend (messaging service) | — | Inline write in SendMessage handler (same TX as message insert) OR Kafka consumer of `dm.created` |
| `comment.created` event payload enrichment | API / Backend (posts service producer) | — | `post_author_id` + `parent_comment_author_id` must be added at produce time to avoid cross-service calls in consumer hot path |
| Notification list / mark-read | API / Backend (messaging service) | Database / Storage | Standard CRUD on `notifications` table; mark-read triggers Redis `DECR` |
| Docker Compose service registration | Infrastructure | — | New `messaging-service` block depending on `postgres-messages`, `redis`, `kafka` |

---

## Standard Stack

### Core (new Go module — no truly new library dependencies)

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/jackc/pgx/v5` | v5.9.2 | PostgreSQL driver + pgxpool | Already in workspace (posts service); direct pool.Query pattern established |
| `github.com/redis/go-redis/v9` | v9.19.0 | Unread counters via INCR/DECR | Already in workspace (posts service imports it); `Incr`/`Decr`/`Get` for badge counters |
| `github.com/segmentio/kafka-go` | v0.4.51 | Kafka consumer (FetchMessage/CommitMessages) | Already in workspace; exact pattern in search service consumer |
| `google.golang.org/grpc` | v1.81.0 | gRPC server | Already in workspace |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | v2.29.0 | REST/JSON HTTP proxy | Already in workspace |
| `google.golang.org/protobuf` | v1.36.11 | Protobuf runtime | Already in workspace |
| `github.com/go-playground/validator/v10` | v10.30.2 | Input validation | Already in workspace |
| `github.com/golang-migrate/migrate/v4` | v4.19.1 | SQL migrations | Already in workspace (posts service); embedded FS pattern established |
| `go.uber.org/zap` | v1.28.0 | Structured logging | Already in workspace |
| `github.com/stretchr/testify` | v1.11.1 | Test assertions + mocks | Already in workspace |
| `github.com/testcontainers/testcontainers-go` | v0.42.0 | Integration tests with real PostgreSQL | Already in workspace |

**No `go get` of new libraries required** — all packages above are already in the Go module proxy and established in at least one existing service.

[VERIFIED: services/posts/go.mod — pgx/v5, go-redis/v9, kafka-go, grpc, grpc-gateway, protobuf, validator, golang-migrate, zap, testify, testcontainers all present]

### Supporting (inherited from workspace)

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/testcontainers/testcontainers-go/modules/postgres` | v0.42.0 | PostgreSQL container in integration tests | Repository-layer integration tests (`TestMain` starts postgres container) |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| Inline notification write in SendMessage TX | `dm.created` Kafka event + consumer | Kafka event adds async fan-out flexibility but is over-engineered for a single notification type; inline write in the SendMessage handler is simpler and keeps the notification consistent with the DM write (same transaction) |
| Redis for unread counters | PostgreSQL `COUNT(*)` on read | DB count is accurate but O(n) per request; Redis INCR/DECR is O(1) and the pattern is explicitly mentioned in CLAUDE.md (Redis for unread counters) |
| Separate notifications service | Notifications co-located with messaging | A separate binary adds a container with no architectural benefit at portfolio scale; messaging and notifications share the same DB and Redis client |

---

## Architecture Patterns

### System Architecture Diagram

```
Kafka topics (produced by posts-service/messaging-service):
  "comment.created"  → type: "comment.created"  (Phase 4 already produces this)
  "dm.created"       → optional topic for DM notifications (OR inline write)
           |
           v
[messaging-service Kafka Consumer goroutine]
  comment-consumer  ← reads "comment.created" topic, GroupID: "messaging-service-comments"
  (FetchMessage → decode type + recipient_id → INSERT notification → INCR Redis → CommitMessages)
           |
           +----- comment.created (depth==0, post_author != author) → NOTF-01 notification
           +----- comment.created (parent_comment_author != author) → NOTF-02 notification
           |
           v
[messaging_db — PostgreSQL 17]
  Table: conversations
    - id (UUID PK)
    - participant_a_id (UUID, NOT NULL)   -- LEAST(sender, recipient)
    - participant_b_id (UUID, NOT NULL)   -- GREATEST(sender, recipient)
    - last_message_at (TIMESTAMPTZ)
    - UNIQUE(participant_a_id, participant_b_id)
  Table: messages
    - id (UUID PK)
    - conversation_id (UUID FK → conversations)
    - sender_id (UUID NOT NULL)
    - body (TEXT NOT NULL, max 5000 chars)
    - read_at (TIMESTAMPTZ NULL)          -- NULL = unread
    - created_at (TIMESTAMPTZ)
  Table: notifications
    - id (UUID PK)
    - user_id (UUID NOT NULL)             -- recipient
    - actor_id (UUID NOT NULL)            -- person who triggered the notification
    - type (notif_type ENUM: 'comment_reply', 'post_reply', 'dm')
    - reference_id (UUID)                 -- comment_id or message_id
    - reference_type (TEXT)               -- 'comment' or 'message'
    - read_at (TIMESTAMPTZ NULL)
    - created_at (TIMESTAMPTZ)
    - INDEX on user_id + read_at

HTTP Request (X-User-ID header from client)
           |
           v
[grpc-gateway HTTP mux :8084]
           |
           v
[gRPC Server :50054]
  MessagingService:
    - SendMessage(recipient_id, body) → Message
    - ListInbox(cursor, limit) → [ConversationSummary]
    - ListSentMessages(cursor, limit) → [Message]
    - GetConversation(other_user_id, cursor, limit) → [Message]
    - MarkMessageRead(message_id) → {}
    - GetUnreadDMCount() → count
  NotificationsService:
    - ListNotifications(cursor, limit) → [Notification]
    - MarkNotificationRead(notification_id) → {}
    - GetUnreadNotificationCount() → count

[Redis :6379]
  Key: unread:dm:{user_id}          → INCR on SendMessage, DECR on MarkMessageRead
  Key: unread:notif:{user_id}       → INCR in notification consumer, DECR on MarkNotificationRead
```

### Recommended Project Structure

```
services/messaging/
├── cmd/server/
│   └── main.go              # Three goroutines: gRPC/HTTP server + Kafka consumer loop
├── migrations/
│   ├── 000001_create_conversations.up.sql
│   ├── 000001_create_conversations.down.sql
│   ├── 000002_create_messages.up.sql
│   ├── 000002_create_messages.down.sql
│   ├── 000003_create_notifications.up.sql
│   ├── 000003_create_notifications.down.sql
│   └── fs.go                # //go:embed *.sql (same pattern as posts migrations)
├── internal/
│   ├── config/
│   │   └── config.go        # DB_URL, REDIS_ADDR, KAFKA_BROKERS, GRPC_PORT, HTTP_PORT env vars
│   ├── consumer/
│   │   └── consumer.go      # Kafka consumer loop (FetchMessage/CommitMessages pattern)
│   ├── migrate/
│   │   └── migrate.go       # RunMigrations (iofs + pgx/v5 driver — exact copy from posts)
│   └── repository/
│       ├── message_repository.go       # ConversationsRepository + MessagesRepository
│       ├── message_repository_test.go
│       ├── notification_repository.go  # NotificationsRepository
│       └── notification_repository_test.go
│   └── service/
│       ├── auth.go           # extractUserID (copy from posts service auth.go)
│       ├── messaging_service.go        # MessagingServer gRPC handler
│       ├── messaging_service_test.go
│       ├── notifications_service.go    # NotificationsServer gRPC handler
│       └── notifications_service_test.go
├── go.mod                   # module github.com/dthoesen/reddit-clone/services/messaging
├── go.sum
└── Dockerfile               # Mirrors posts/Dockerfile workspace-aware pattern
proto/
└── messaging/
    └── v1/
        └── messaging.proto  # MessagingService + NotificationsService
gen/go/
└── messaging/
    └── v1/                  # Generated by buf generate
        ├── messaging.pb.go
        ├── messaging_grpc.pb.go
        └── messaging.pb.gw.go
```

### Pattern 1: Conversations Table — Canonical Participant Ordering

**What:** A conversation between User A and User B must be unique regardless of who sends first. Use `LEAST(a,b)` / `GREATEST(a,b)` ordering enforced by a `UNIQUE` constraint.
**When to use:** `000001_create_conversations.up.sql`

```sql
-- Source: [ASSUMED — standard SQL one-to-one conversation deduplication pattern]
CREATE TYPE notif_type AS ENUM ('post_reply', 'comment_reply', 'dm');

CREATE TABLE IF NOT EXISTS conversations (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    participant_a_id UUID        NOT NULL,    -- LEAST(sender_id, recipient_id)
    participant_b_id UUID        NOT NULL,    -- GREATEST(sender_id, recipient_id)
    last_message_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_participants UNIQUE (participant_a_id, participant_b_id),
    CONSTRAINT chk_ordering CHECK (participant_a_id < participant_b_id)
);

CREATE INDEX idx_conversations_participant_a ON conversations (participant_a_id, last_message_at DESC);
CREATE INDEX idx_conversations_participant_b ON conversations (participant_b_id, last_message_at DESC);
```

**Key insight:** The `CHECK (participant_a_id < participant_b_id)` constraint enforces that `participant_a_id` is always the lexicographically smaller UUID. The `SendMessage` handler computes `LEAST(sender, recipient)` and `GREATEST(sender, recipient)` before upsert.

### Pattern 2: Messages Table

**What:** Individual messages within a conversation.
**When to use:** `000002_create_messages.up.sql`

```sql
-- Source: [ASSUMED — standard DM schema pattern]
CREATE TABLE IF NOT EXISTS messages (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID        NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    sender_id       UUID        NOT NULL,
    body            TEXT        NOT NULL CHECK (char_length(body) <= 5000),
    read_at         TIMESTAMPTZ,             -- NULL = unread by recipient
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_messages_conversation ON messages (conversation_id, created_at DESC);
CREATE INDEX idx_messages_sender       ON messages (sender_id, created_at DESC);
-- Partial index for unread messages lookup (used by MarkRead and unread count):
CREATE INDEX idx_messages_unread ON messages (conversation_id) WHERE read_at IS NULL;
```

### Pattern 3: Notifications Table

**What:** In-app notifications created by the Kafka consumer (comment replies) and inline (DM received).
**When to use:** `000003_create_notifications.up.sql`

```sql
-- Source: [ASSUMED — standard notification table pattern]
-- notif_type ENUM created in migration 000001
CREATE TABLE IF NOT EXISTS notifications (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID        NOT NULL,    -- recipient
    actor_id       UUID        NOT NULL,    -- who triggered it (comment author or DM sender)
    type           notif_type  NOT NULL,
    reference_id   UUID,                    -- comment_id or message_id
    reference_type TEXT,                    -- 'comment' or 'message'
    read_at        TIMESTAMPTZ,             -- NULL = unread
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notifications_user    ON notifications (user_id, created_at DESC);
CREATE INDEX idx_notifications_unread  ON notifications (user_id) WHERE read_at IS NULL;
```

### Pattern 4: SendMessage Handler — Conversation Upsert + Message Insert

**What:** Create or find an existing conversation, insert the message, INCR Redis counter for recipient.
**When to use:** The `SendMessage` gRPC handler.

```go
// Source: [ASSUMED — standard upsert pattern with pgx/v5]
// Step 1: Upsert conversation (INSERT ... ON CONFLICT DO UPDATE)
const upsertConvQuery = `
    INSERT INTO conversations (participant_a_id, participant_b_id, last_message_at)
    VALUES (LEAST($1, $2), GREATEST($1, $2), now())
    ON CONFLICT (participant_a_id, participant_b_id)
    DO UPDATE SET last_message_at = EXCLUDED.last_message_at
    RETURNING id`

// Step 2: Insert message
const insertMsgQuery = `
    INSERT INTO messages (conversation_id, sender_id, body)
    VALUES ($1, $2, $3)
    RETURNING id, conversation_id, sender_id, body, read_at, created_at`

// Step 3: INCR Redis unread DM counter for recipient (not sender)
key := fmt.Sprintf("unread:dm:%s", recipientID)
rdb.Incr(ctx, key)

// Step 4: Insert notification row for recipient (inline — no Kafka needed for DM notif)
// INSERT INTO notifications (user_id, actor_id, type, reference_id, reference_type) VALUES (...)

// Step 5: INCR Redis unread notif counter for recipient
notifKey := fmt.Sprintf("unread:notif:%s", recipientID)
rdb.Incr(ctx, notifKey)
```

**Note on transactionality:** The conversation upsert and message insert should run in a `pgxpool` transaction. The Redis INCR and notification insert can be outside the transaction (eventual consistency is acceptable for unread counters — a missed INCR only affects the badge count, not the underlying data).

### Pattern 5: Redis Unread Counter Pattern

**What:** Atomic O(1) increment/decrement for unread badges using `go-redis/v9`.
**When to use:** Any time a message or notification is created (INCR) or read (DECR).

```go
// Source: [VERIFIED: Context7 /redis/go-redis — INCR/DECR pattern]
// Key naming: "unread:dm:{user_id}" and "unread:notif:{user_id}"

// INCR on new DM/notification:
key := fmt.Sprintf("unread:dm:%s", recipientID)
count, err := rdb.Incr(ctx, key).Result()
if err != nil {
    s.logger.Warn("redis INCR failed for unread DM", zap.String("user_id", recipientID), zap.Error(err))
    // Non-fatal: badge may be temporarily stale
}

// DECR on mark-as-read (guard against going below 0):
const luaDecr = `
    local v = redis.call("DECR", KEYS[1])
    if v < 0 then
        redis.call("SET", KEYS[1], 0)
        return 0
    end
    return v`
val, err := rdb.Eval(ctx, luaDecr, []string{key}).Result()

// GET for badge count:
val, err := rdb.Get(ctx, key).Result()
if errors.Is(err, redis.Nil) {
    // Key absent = 0 unread (or cache miss — initialize from DB)
    count = 0
}
```

**Cache miss handling:** When Redis restarts, all `unread:*` keys are lost. `GetUnreadDMCount` must fall back to a DB COUNT query when the Redis key is absent (`redis.Nil` error), then SET the key for subsequent reads.

[VERIFIED: Context7 /redis/go-redis — Incr/Decr methods confirmed with code examples]

### Pattern 6: Kafka Consumer — Notification Creation (FetchMessage/CommitMessages)

**What:** Identical structure to the search service consumer. Reads `comment.created` events, determines recipient(s), inserts notification row(s), INCRs Redis.
**When to use:** `consumer/consumer.go` in the messaging service.

```go
// Source: [VERIFIED: services/search/internal/consumer/consumer.go — FetchMessage/CommitMessages pattern]
// GroupID: "messaging-service-comments" (different from search service's "search-service-posts")
// Topic: "comment.created"

type commentCreatedEvent struct {
    Type                   string `json:"type"`
    CommentID              string `json:"comment_id"`
    PostID                 string `json:"post_id"`
    AuthorID               string `json:"author_id"`
    ParentCommentID        string `json:"parent_comment_id"`        // "" for top-level
    PostAuthorID           string `json:"post_author_id"`           // ADDED in posts service
    ParentCommentAuthorID  string `json:"parent_comment_author_id"` // ADDED in posts service ("" if no parent)
}

func (c *Consumer) processCommentCreated(ctx context.Context, e commentCreatedEvent) error {
    // NOTF-01: top-level comment on a post the actor doesn't own
    if e.ParentCommentID == "" && e.PostAuthorID != "" && e.PostAuthorID != e.AuthorID {
        if err := c.notifRepo.CreateNotification(ctx,
            e.PostAuthorID, e.AuthorID, "post_reply", e.CommentID, "comment",
        ); err != nil {
            return err // non-commit: retry will be safe (unique constraint on notification can prevent duplicate)
        }
        c.rdb.Incr(ctx, fmt.Sprintf("unread:notif:%s", e.PostAuthorID))
    }

    // NOTF-02: reply to a comment the actor doesn't own
    if e.ParentCommentID != "" && e.ParentCommentAuthorID != "" && e.ParentCommentAuthorID != e.AuthorID {
        if err := c.notifRepo.CreateNotification(ctx,
            e.ParentCommentAuthorID, e.AuthorID, "comment_reply", e.CommentID, "comment",
        ); err != nil {
            return err
        }
        c.rdb.Incr(ctx, fmt.Sprintf("unread:notif:%s", e.ParentCommentAuthorID))
    }
    return nil
}
```

**At-least-once safety:** Notification inserts are idempotent if a unique constraint is added on `(user_id, reference_id, type)` — redelivered events don't create duplicate notifications. This is recommended but not required for MVP.

### Pattern 7: Comment Event Payload Enrichment (Required Change to Posts Service)

**What:** The current `comment.created` event payload (produced by `CommentsServer.CreateComment` in `services/posts/internal/service/comments_service.go`) is missing `post_author_id` and `parent_comment_author_id`. Without these, the notification consumer cannot determine whom to notify.

**Current payload (lines 96-102 of comments_service.go):**
```go
// Source: [VERIFIED: services/posts/internal/service/comments_service.go lines 96-102]
s.producer.Produce(ctx, "comment.created", comment.ID, map[string]any{
    "type":       "comment.created",
    "comment_id": comment.ID,
    "post_id":    comment.PostID,
    "author_id":  comment.AuthorID,
    "body":       comment.Body,
})
```

**Required change — add post_author_id and parent fields:**
```go
// CommentsServer needs access to PostRepository to look up post.AuthorID.
// The CommentsServer struct currently has: commentRepo, producer, logger, validate.
// OPTION A (recommended): Inject postRepo into CommentsServer at construction time.
//   - CommentsServer.CreateComment already calls commentRepo.GetComment for parent validation.
//   - Adding a GetPost call before event production is one extra DB round-trip.
// OPTION B: Add post_author_id to the Comment struct from a JOIN in CreateComment query.
//   - More efficient but requires schema change to the CREATE/RETURNING query.

// Recommended approach (Option A — matches existing pattern of injecting repos):
type CommentsServer struct {
    commentsv1.UnimplementedCommentsServiceServer
    commentRepo repository.CommentsRepository
    postRepo    repository.PostRepository    // ADD: needed for post_author_id lookup
    producer    *events.EventProducer
    logger      *zap.Logger
    validate    *validator.Validate
}

// In CreateComment, after successful comment insert:
post, err := s.postRepo.GetPost(ctx, comment.PostID)
// (handle error gracefully — do not fail the comment creation if post lookup fails)
postAuthorID := ""
if err == nil { postAuthorID = post.AuthorID }

parentCommentAuthorID := ""
if comment.ParentCommentID != nil {
    parent, _ := s.commentRepo.GetComment(ctx, *comment.ParentCommentID)
    if parent != nil { parentCommentAuthorID = parent.AuthorID }
}

s.producer.Produce(ctx, "comment.created", comment.ID, map[string]any{
    "type":                    "comment.created",
    "comment_id":              comment.ID,
    "post_id":                 comment.PostID,
    "author_id":               comment.AuthorID,
    "body":                    comment.Body,
    "parent_comment_id":       safeDeref(comment.ParentCommentID), // "" if nil
    "post_author_id":          postAuthorID,
    "parent_comment_author_id": parentCommentAuthorID,
})
```

**This is a required change to the Phase 4 codebase (services/posts/internal/service/comments_service.go).** The change is additive — existing consumers (search service) ignore unknown JSON fields.

[VERIFIED: services/posts/internal/service/comments_service.go lines 96-102 — payload confirmed missing post_author_id]
[VERIFIED: services/posts/internal/service/comments_service.go lines 18-35 — CommentsServer struct has no postRepo field]

### Pattern 8: MessagingService gRPC Server Struct

**What:** New gRPC server struct following the exact established pattern.
**When to use:** All new service structs in Phase 6.

```go
// Source: [VERIFIED: services/posts/internal/service/posts_service.go — service struct pattern]
type MessagingServer struct {
    messagingv1.UnimplementedMessagingServiceServer
    msgRepo  repository.MessagesRepository
    convRepo repository.ConversationsRepository
    rdb      *redis.Client
    producer *events.EventProducer  // for dm.created if needed
    logger   *zap.Logger
    validate *validator.Validate
}

type NotificationsServer struct {
    messagingv1.UnimplementedNotificationsServiceServer
    notifRepo repository.NotificationsRepository
    rdb       *redis.Client
    logger    *zap.Logger
}
```

### Pattern 9: Inbox Query — Conversations With Last Message

**What:** List all conversations for a user, ordered by last message date, with unread count per conversation.
**When to use:** `ListInbox` handler.

```sql
-- Source: [ASSUMED — standard conversation inbox query pattern]
SELECT
    c.id              AS conversation_id,
    c.participant_a_id,
    c.participant_b_id,
    c.last_message_at,
    m.id              AS last_message_id,
    m.sender_id       AS last_message_sender_id,
    m.body            AS last_message_body,
    m.created_at      AS last_message_created_at,
    (SELECT COUNT(*) FROM messages
     WHERE conversation_id = c.id
       AND sender_id != $1         -- messages sent TO me (by the other participant)
       AND read_at IS NULL) AS unread_count
FROM conversations c
JOIN messages m ON m.id = (
    SELECT id FROM messages
    WHERE conversation_id = c.id
    ORDER BY created_at DESC LIMIT 1
)
WHERE c.participant_a_id = $1 OR c.participant_b_id = $1
ORDER BY c.last_message_at DESC
LIMIT $2
```

**Alternative (simpler):** Fetch conversations first, then fetch last message + unread count per conversation in separate queries. For portfolio scale, the correlated subquery approach above is acceptable.

### Pattern 10: Port Assignment

**What:** Each service claims unique gRPC and HTTP ports.
**Current assignments (verified from docker-compose.yml):**

| Service | gRPC Port | HTTP Host Port |
|---------|-----------|----------------|
| auth-service | 50051 | 8081 |
| posts-service | 50052 | 8082 |
| search-service | 50053 | 8083 |
| **messaging-service** | **50054** | **8084** |

[VERIFIED: docker-compose.yml — 50054 and 8084 are free; 50051/8081, 50052/8082, 50053/8083 confirmed assigned]

### Anti-Patterns to Avoid

- **Single-row per message direction in conversations table:** Storing `(sender_id, recipient_id)` without canonical ordering means User A→B and User B→A create two rows. Always use `LEAST(a,b)` / `GREATEST(a,b)` + `UNIQUE` constraint.
- **Blocking comment creation on notification creation:** The notification consumer goroutine is separate from the Comments service write path. Never make the Comments service wait for notification delivery (NOTF-05 requirement).
- **Using `ReadMessage` instead of `FetchMessage`/`CommitMessages`:** Same pitfall as the search service — auto-commit loses events on failed notification inserts. Use explicit commit.
- **Not guarding Redis DECR below zero:** Redis `DECR` can go negative if a message is marked read multiple times or counters fall out of sync. Use a Lua script or `MAX(0, DECR)` pattern.
- **Fetching `post_author_id` in the notification consumer via gRPC call to posts service:** This creates synchronous coupling in the consumer hot path. The correct approach is to include these fields in the Kafka event payload at produce time (Pattern 7).
- **Duplicate notifications on Kafka message redelivery:** Without a unique constraint on `(user_id, reference_id, type)` in the notifications table, a redelivered `comment.created` event creates a duplicate notification. Add the constraint for idempotency.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Conversation deduplication | Application-level SELECT-then-INSERT | `INSERT ... ON CONFLICT (participant_a_id, participant_b_id) DO UPDATE` | DB-level constraint; race-condition-free; same `ON CONFLICT` pattern as vote idempotency |
| Unread count | `SELECT COUNT(*) FROM messages WHERE read_at IS NULL` on every badge render | Redis `INCR`/`DECR` on `unread:dm:{user_id}` | DB count is O(n) per request; Redis is O(1); explicitly recommended in CLAUDE.md for unread counters |
| Atomic DECR-no-below-zero | Go-level `if count > 0 { DECR }` (race condition) | Redis Lua script (`DECR` + `SET 0 if < 0`) | Lua scripts are atomic in Redis; Go-level check has a TOCTOU race |
| Migration embedding | Separate binary for migrations | `embed.FS` + `iofs` driver (`//go:embed *.sql`) | Already established in `services/posts/migrations/fs.go` — copy pattern verbatim |
| Kafka offset management | Manual offset tracking | `FetchMessage` + `CommitMessages` with consumer group | Same as search service — kafka-go consumer groups manage partition assignments |

**Key insight:** The `notifications` table + Redis counter combination provides both durability (Postgres) and O(1) badge counts (Redis). Never try to do both with a single mechanism.

---

## Critical Payload Mismatch Discovery

The current `comment.created` Kafka event payload is **incomplete for notification routing**. This is a breaking issue for NOTF-01 and NOTF-02.

### Current State vs Required State

| Event | Topic | Current Payload | Missing for Notifications |
|-------|-------|-----------------|--------------------------|
| `comment.created` | `comment.created` | `comment_id`, `post_id`, `author_id`, `body` | `parent_comment_id`, `post_author_id`, `parent_comment_author_id` |

**Fix required in Phase 6 Wave 0:** Modify `CommentsServer.CreateComment` in `services/posts/internal/service/comments_service.go` to:
1. Inject `PostRepository` into `CommentsServer` (one line change to struct + constructor + `main.go`)
2. Call `postRepo.GetPost(ctx, comment.PostID)` after comment creation to get `post_author_id`
3. Resolve `parent_comment_author_id` from the parent comment already fetched during depth validation
4. Include all three new fields in the event payload

These are additive JSON changes — existing consumers (search service) safely ignore unknown fields.

[VERIFIED: services/posts/internal/service/comments_service.go — payload confirmed at lines 96-102]
[VERIFIED: services/posts/internal/service/comments_service.go — CommentsServer struct at lines 18-35 has no postRepo]
[VERIFIED: services/posts/cmd/server/main.go line 100 — `commentsSvc := service.NewCommentsServer(commentRepo, producer, logger)` — no postRepo passed]

---

## Common Pitfalls

### Pitfall 1: Conversation Duplicate Row on Concurrent SendMessage

**What goes wrong:** Two users send their first message to each other simultaneously. Without `ON CONFLICT`, two `conversations` rows are created — the inbox shows duplicate conversations; one message is orphaned.
**Why it happens:** Naively using `SELECT ... INSERT` instead of upsert.
**How to avoid:** Always use `INSERT INTO conversations ... ON CONFLICT (participant_a_id, participant_b_id) DO UPDATE SET last_message_at = now() RETURNING id`. The `UNIQUE` constraint + `ON CONFLICT` is a DB-level guarantee.
**Warning signs:** Inbox shows the same user listed twice; unread counts are split across two conversations.

### Pitfall 2: Negative Redis Unread Counter

**What goes wrong:** A message marked as read multiple times (client-side retry, double click) causes repeated `DECR` calls, driving the counter negative. The badge shows `-1` or a large number after key expiry.
**Why it happens:** No guard on the `DECR` operation.
**How to avoid:** Use a Redis Lua script that atomically decrements and clamps to 0. Pattern 5 above includes this script.
**Warning signs:** Unread badge shows negative numbers or anomalous large values after service restart.

### Pitfall 3: `post_author_id` Missing from Event — NOTF-01 Never Fires

**What goes wrong:** The notification consumer receives `comment.created` events with no `post_author_id` field. Every post-reply notification check finds an empty string and skips notification creation. NOTF-01 test passes on the unit test (where the field is mocked) but fails in integration.
**Why it happens:** Payload enrichment step was skipped or deferred.
**How to avoid:** Wave 0 must include the payload enrichment in `posts/internal/service/comments_service.go` before any notification consumer is tested end-to-end.
**Warning signs:** No notification rows are created in the `notifications` table even after creating comments on other users' posts.

### Pitfall 4: Notification Consumer Blocks on Failed DB Insert

**What goes wrong:** A transient PostgreSQL write failure causes `processCommentCreated` to return an error. Without committing the offset, Kafka redelivers indefinitely. If the failure is permanent (schema mismatch), the consumer is stuck.
**Why it happens:** Returning errors from `processMessage` always prevents offset commit.
**How to avoid:** Distinguish retryable errors (connection timeout → return error, retry) from permanent errors (constraint violation → log + skip, commit offset). For notification inserts, a unique constraint violation means the notification already exists — treat as success.
**Warning signs:** Consumer lag grows continuously; messaging service logs show repeated identical errors.

### Pitfall 5: go.work Not Updated for New Module

**What goes wrong:** `services/messaging/go.mod` is created but `go.work` is not updated. Workspace builds fail with "cannot find module".
**Why it happens:** Same pitfall as search service (Phase 5 Pitfall 3).
**How to avoid:** Run `go work use ./services/messaging` immediately after creating `go.mod`.
**Warning signs:** `go: workspace does not contain module providing package github.com/dthoesen/reddit-clone/services/messaging/...`

[VERIFIED: go.work — currently has `.`, `./services/auth`, `./services/posts`, `./services/search` — messaging must be added]

### Pitfall 6: Dockerfile Missing workspace module go.mod Files

**What goes wrong:** The messaging service Dockerfile copies only its own `go.mod` but not the other workspace members. `go mod download` fails during Docker build.
**Why it happens:** Same pitfall as search service (Phase 5 Pitfall 4).
**How to avoid:** Mirror `services/posts/Dockerfile` exactly for the workspace copy section — copy `go.work`, root `go.mod`, and ALL `services/*/go.mod` files (auth, posts, search, messaging) before `go mod download`.

[VERIFIED: services/posts/Dockerfile — workspace-aware copy pattern at lines 8-15]

### Pitfall 7: grpc-gateway gwmux Missing X-User-ID Matcher

**What goes wrong:** The messaging service `main.go` creates `runtime.NewServeMux()` without the `WithIncomingHeaderMatcher` option. `extractUserID(ctx)` returns `codes.Unauthenticated` for all requests because the `x-user-id` header is not forwarded from HTTP to gRPC metadata.
**Why it happens:** The search service (which is public) does NOT include this matcher — copy-pasting from search instead of posts.
**How to avoid:** The messaging service `main.go` MUST use the same `WithIncomingHeaderMatcher` that the posts service uses (lines 151-158 of posts `main.go`). Every authenticated service needs this matcher.
**Warning signs:** All messaging endpoints return 401; `grpcurl` works but HTTP requests fail.

[VERIFIED: services/posts/cmd/server/main.go lines 151-158 — WithIncomingHeaderMatcher confirmed]

### Pitfall 8: Self-Notification on Own Comment

**What goes wrong:** When a user comments on their own post, a `post_reply` notification is created with `user_id == actor_id`. The user sees a spurious notification saying "you replied to your own post".
**Why it happens:** The consumer creates notifications without checking `post_author_id != author_id`.
**How to avoid:** Pattern 6 explicitly checks `e.PostAuthorID != e.AuthorID` before creating the NOTF-01 notification. Same for NOTF-02.
**Warning signs:** Notification list shows self-notifications.

---

## Code Examples

### Conversation Upsert in Transaction

```go
// Source: [VERIFIED: services/posts/internal/repository/vote_repository.go — ON CONFLICT DO UPDATE pattern]
// Replicated for conversation upsert:
const upsertConvSQL = `
    INSERT INTO conversations (participant_a_id, participant_b_id, last_message_at)
    VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid), now())
    ON CONFLICT (participant_a_id, participant_b_id)
    DO UPDATE SET last_message_at = EXCLUDED.last_message_at
    RETURNING id`

tx, err := pool.Begin(ctx)
if err != nil { ... }
defer tx.Rollback(ctx)

var convID string
err = tx.QueryRow(ctx, upsertConvSQL, senderID, recipientID).Scan(&convID)
// then INSERT message, then tx.Commit(ctx)
```

### Redis Cache Miss Fallback for Unread Count

```go
// Source: [VERIFIED: Context7 /redis/go-redis — redis.Nil handling]
func (s *MessagingServer) GetUnreadDMCount(ctx context.Context, req *messagingv1.GetUnreadDMCountRequest) (*messagingv1.GetUnreadDMCountResponse, error) {
    userID, err := extractUserID(ctx)
    if err != nil { return nil, err }

    key := fmt.Sprintf("unread:dm:%s", userID)
    val, err := s.rdb.Get(ctx, key).Result()
    if errors.Is(err, redis.Nil) {
        // Cache miss — count from DB and seed the key
        count, err := s.msgRepo.CountUnreadMessages(ctx, userID)
        if err != nil {
            return nil, status.Error(codes.Internal, "failed to count unread messages")
        }
        s.rdb.Set(ctx, key, count, 0) // no expiry — counter is maintained by INCR/DECR
        return &messagingv1.GetUnreadDMCountResponse{Count: int64(count)}, nil
    }
    if err != nil {
        return nil, status.Error(codes.Internal, "redis unavailable")
    }
    count, _ := strconv.ParseInt(val, 10, 64)
    return &messagingv1.GetUnreadDMCountResponse{Count: count}, nil
}
```

### Notification Consumer FetchMessage Loop

```go
// Source: [VERIFIED: services/search/internal/consumer/consumer.go — FetchMessage/CommitMessages pattern]
// Messaging service consumer uses different GroupID and topic:
r := kafka.NewReader(kafka.ReaderConfig{
    Brokers:  c.brokers,
    GroupID:  "messaging-service-comments",  // independent from search-service-posts
    Topic:    "comment.created",
    MaxBytes: 10e6,
})
```

### Proto File Header (messaging service)

```protobuf
// Source: [VERIFIED: proto/search/v1/search.proto — pattern to replicate]
syntax = "proto3";

package messaging.v1;

import "google/api/annotations.proto";
import "google/protobuf/timestamp.proto";

option go_package = "github.com/dthoesen/reddit-clone/gen/go/messaging/v1;messagingv1";

service MessagingService {
  rpc SendMessage(SendMessageRequest) returns (SendMessageResponse) {
    option (google.api.http) = {
      post: "/api/messages"
      body: "*"
    };
  }
  rpc ListInbox(ListInboxRequest) returns (ListInboxResponse) {
    option (google.api.http) = { get: "/api/messages/inbox" };
  }
  rpc GetConversation(GetConversationRequest) returns (GetConversationResponse) {
    option (google.api.http) = { get: "/api/messages/conversations/{other_user_id}" };
  }
  rpc ListSentMessages(ListSentMessagesRequest) returns (ListSentMessagesResponse) {
    option (google.api.http) = { get: "/api/messages/sent" };
  }
  rpc MarkMessageRead(MarkMessageReadRequest) returns (MarkMessageReadResponse) {
    option (google.api.http) = {
      post: "/api/messages/{message_id}/read"
      body: "*"
    };
  }
  rpc GetUnreadDMCount(GetUnreadDMCountRequest) returns (GetUnreadDMCountResponse) {
    option (google.api.http) = { get: "/api/messages/unread-count" };
  }
}

service NotificationsService {
  rpc ListNotifications(ListNotificationsRequest) returns (ListNotificationsResponse) {
    option (google.api.http) = { get: "/api/notifications" };
  }
  rpc MarkNotificationRead(MarkNotificationReadRequest) returns (MarkNotificationReadResponse) {
    option (google.api.http) = {
      post: "/api/notifications/{notification_id}/read"
      body: "*"
    };
  }
  rpc GetUnreadNotificationCount(GetUnreadNotificationCountRequest) returns (GetUnreadNotificationCountResponse) {
    option (google.api.http) = { get: "/api/notifications/unread-count" };
  }
}
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| WebSocket for real-time DMs | Polling-based DM inbox (page refresh) | Project design — out of scope in v1 | Simpler implementation; WebSocket is a v2 addition |
| Separate notifications microservice | Notifications co-located with messaging binary | Project design | One container; shared DB and Redis client; simpler operations |
| Email notifications | In-app only (notification table + badge) | Project design — email is v2 (NOTF-V2-01) | No SMTP dependency in v1 |
| Group messages | 1:1 DMs only | Project constraint (REQUIREMENTS.md Out of Scope) | Conversation table uses 2-participant canonical ordering |
| Zookeeper + Kafka | Kafka 4.0 KRaft mode | Kafka 4.0.0 (2024) | No separate Zookeeper container |

**Deprecated/outdated:**
- `github.com/golang/protobuf`: Do not use — explicitly banned in CLAUDE.md
- `github.com/lib/pq`: Do not use — pgx/v5 is the standard
- `docker-compose` v1: Do not use — `docker compose` v2 only

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `LEAST(a,b)` / `GREATEST(a,b)` with UUID comparison produces stable canonical ordering | Pattern 1 (conversations table) | PostgreSQL UUID comparison is lexicographic — this works for deduplication. LOW risk. |
| A2 | Redis Lua script `DECR`-clamp-to-zero is the correct guard against negative counters | Pattern 5 | Alternative: use `MAX(0, current - 1)` via WATCH + MULTI/EXEC; Lua is simpler. LOW risk. |
| A3 | Injecting `PostRepository` into `CommentsServer` is the cleanest approach for getting `post_author_id` | Pattern 7 | Could also join posts table in the CreateComment DB query; both approaches valid. LOW risk. |
| A4 | `(user_id, reference_id, type)` unique constraint prevents duplicate notifications on Kafka redelivery | Pattern 6 | If not added, at-least-once delivery creates duplicate notifications. MEDIUM risk — explicitly recommended as Wave 0 task. |
| A5 | `notif_type` ENUM is created in migration 000001 (conversations) | Pattern 1 | If ENUM is created in a later migration, the notifications table migration fails. LOW risk — explicitly document the ENUM creation location. |
| A6 | DM notifications (NOTF-03) are written inline in SendMessage handler, not via Kafka | Pattern 4, Pattern 8 | If chosen via Kafka instead, a `dm.created` topic and a second consumer are needed. MEDIUM risk — inline is simpler, but either approach works. |

---

## Open Questions

1. **Should MarkMessageRead mark the entire conversation as read or individual messages?**
   - What we know: MSG-04 says "mark messages as read"; MSG-05 says "unread DM count badge updates accordingly". Reddit marks all messages in a conversation as read when you open the conversation.
   - What's unclear: Whether to expose a per-message endpoint or a per-conversation mark-read endpoint.
   - Recommendation: Per-conversation mark-read (`MarkConversationRead`) that sets `read_at = now()` on all unread messages in the conversation and recalculates the Redis counter. Simpler UX. The proto can expose `MarkMessageRead(conversation_id)` rather than `MarkMessageRead(message_id)`.

2. **Does `GetConversation` (thread view) need to be a separate endpoint from `ListInbox`?**
   - What we know: MSG-02 requires inbox grouped by conversation; Reddit shows individual messages when you click a conversation.
   - What's unclear: Whether Phase 9 frontend needs a dedicated `GetConversation(other_user_id, cursor, limit)` endpoint.
   - Recommendation: Yes — add `GetConversation` as a separate RPC that returns paginated messages within a conversation. The proto skeleton above includes it.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | All Go services | Yes | 1.26.3 | — |
| Docker + Compose v2 | Integration tests, dev-up | Yes | 28.3.2 / v2.39.1 | — |
| buf CLI | `make proto` for codegen | Yes | 1.69.0 | — |
| PostgreSQL (`postgres-messages`) | messaging_db migrations + integration tests | Via Docker | postgres:17-bookworm (container defined in docker-compose.yml) | Start with `make dev-up` |
| Redis | Unread counters | Via Docker | redis:8.6 (configured in docker-compose.yml) | Start with `make dev-up` |
| Kafka | Notification consumer | Via Docker | apache/kafka:4.0.2 KRaft (configured in docker-compose.yml) | Start with `make dev-up` |

[VERIFIED: go version go1.26.3 darwin/arm64]
[VERIFIED: Docker 28.3.2, Docker Compose v2.39.1-desktop.1]
[VERIFIED: buf 1.69.0]
[VERIFIED: docker-compose.yml — postgres-messages:5435 with messaging_db configured; redis:8.6 at 6379; kafka:4.0.2 KRaft at 19092 (internal)]

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go testing + testify v1.11.1 |
| Config file | None — standard `go test` |
| Quick run command | `cd services/messaging && go test ./internal/... -count=1` |
| Full suite command | `cd services/messaging && go test ./internal/... -tags=integration -count=1` |
| Makefile alias (unit) | `make test-messaging` (to be added) |
| Makefile alias (integration) | `make test-messaging-integration` (to be added) |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| MSG-01 | SendMessage creates conversation + message; INCR Redis DM counter | unit | `cd services/messaging && go test ./internal/service/... -run TestSendMessage -count=1` | No — Wave 0 |
| MSG-02 | ListInbox returns conversations grouped by participant | unit | `cd services/messaging && go test ./internal/service/... -run TestListInbox -count=1` | No — Wave 0 |
| MSG-03 | ListSentMessages returns messages by sender | unit | `cd services/messaging && go test ./internal/service/... -run TestListSentMessages -count=1` | No — Wave 0 |
| MSG-04 | MarkMessageRead sets read_at; DECR Redis DM counter | unit | `cd services/messaging && go test ./internal/service/... -run TestMarkMessageRead -count=1` | No — Wave 0 |
| MSG-05 | GetUnreadDMCount returns Redis counter; falls back to DB on cache miss | unit | `cd services/messaging && go test ./internal/service/... -run TestGetUnreadDMCount -count=1` | No — Wave 0 |
| NOTF-01 | comment.created with depth=0 creates post_reply notification for post author | unit | `cd services/messaging && go test ./internal/consumer/... -run TestProcessCommentCreatedPostReply -count=1` | No — Wave 0 |
| NOTF-02 | comment.created with parent creates comment_reply notification for parent author | unit | `cd services/messaging && go test ./internal/consumer/... -run TestProcessCommentCreatedCommentReply -count=1` | No — Wave 0 |
| NOTF-03 | SendMessage creates dm notification for recipient | unit | `cd services/messaging && go test ./internal/service/... -run TestSendMessageCreatesNotification -count=1` | No — Wave 0 |
| NOTF-04 | GetUnreadNotificationCount returns Redis counter; falls back to DB on cache miss | unit | `cd services/messaging && go test ./internal/service/... -run TestGetUnreadNotifCount -count=1` | No — Wave 0 |
| NOTF-05 | Comment creation does not block on notification delivery (async) | integration | `cd services/messaging && go test ./internal/consumer/... -tags=integration -run TestConsumerAsync -count=1` | No — Wave 0 |

### Sampling Rate

- **Per task commit:** `cd services/messaging && go test ./internal/service/... -count=1`
- **Per wave merge:** `cd services/messaging && go test ./internal/... -count=1`
- **Phase gate:** `cd services/messaging && go test ./internal/... -tags=integration -count=1` (full suite green before `/gsd-verify-work`)

### Wave 0 Gaps

- [ ] `services/messaging/internal/service/messaging_service_test.go` — covers MSG-01, MSG-02, MSG-03, MSG-04, MSG-05, NOTF-03
- [ ] `services/messaging/internal/service/notifications_service_test.go` — covers NOTF-04
- [ ] `services/messaging/internal/consumer/consumer_test.go` — covers NOTF-01, NOTF-02, NOTF-05
- [ ] `services/messaging/internal/repository/message_repository_test.go` — integration test for conversation/message DB operations
- [ ] `services/messaging/internal/repository/notification_repository_test.go` — integration test for notification DB operations
- [ ] Makefile targets `build-messaging test-messaging test-messaging-integration` (adds to existing Makefile)
- [ ] `services/posts/internal/service/comments_service_test.go` — existing tests must be updated after `postRepo` injection

---

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes | `extractUserID(ctx)` from gRPC metadata — same pattern as posts service; Phase 8 adds Traefik JWT enforcement |
| V3 Session Management | no | Session management handled by auth service |
| V4 Access Control | yes | Sender check: user can only read their own messages/notifications; `MarkMessageRead` validates recipient is the authenticated user |
| V5 Input Validation | yes | `validator.v10` struct tags on `SendMessageRequest` (body max 5000 chars, recipient_id required UUID) |
| V6 Cryptography | no | No cryptographic operations in this service |

### Known Threat Patterns for Messaging / Redis

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Reading another user's messages | Information Disclosure | Repository query always scopes to authenticated user_id; no admin bypass in this phase |
| Message flooding (DoS) | DoS | Rate limiting is a Phase 8 concern (Traefik middleware); for MVP, body max length check via validator prevents large payloads |
| Redis INCR inflation (crafted events) | Tampering | Kafka topics are not externally accessible; events originate only from authenticated service handlers |
| SQL injection in message body | Tampering | Parameterized queries via pgx/v5 (`$1`, `$2`) — never string interpolation |
| Negative unread counter (badge manipulation) | Tampering | Lua script clamps DECR to 0; counter is never trusted as authoritative count (DB is source of truth) |
| X-User-ID header spoofing | Spoofing | Accepted risk in Phase 6 (same T-03-01 comment); locked down in Phase 8 with Traefik JWT middleware |

---

## Sources

### Primary (HIGH confidence)

- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/service/comments_service.go`] — actual `comment.created` event payload (lines 96-102); `CommentsServer` struct (lines 18-35)
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/cmd/server/main.go`] — `NewCommentsServer(commentRepo, producer, logger)` call (line 100); `WithIncomingHeaderMatcher` pattern (lines 151-158)
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/repository/comment_repository.go`] — `CommentsRepository` interface; `Comment` struct fields (ParentCommentID)
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/repository/post_repository.go`] — `PostRepository.GetPost` signature
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/events/producer.go`] — `EventProducer.Produce()` fire-and-forget signature
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/search/internal/consumer/consumer.go`] — `FetchMessage`/`CommitMessages` consumer pattern (exact match to replicate)
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/docker-compose.yml`] — `postgres-messages` container at port 5435 with `messaging_db`; redis at 6379; ports 50054/8084 free
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/go.work`] — current workspace: `.`, `./services/auth`, `./services/posts`, `./services/search` — messaging module not yet added
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/Dockerfile`] — workspace-aware multi-stage Docker build copy pattern
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/migrations/fs.go`] — `//go:embed *.sql` migration embed pattern
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/migrate/migrate.go`] — `RunMigrations` iofs + pgx/v5 driver pattern
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/Makefile`] — existing test/build targets; `.PHONY` list to extend
- [VERIFIED: Context7 `/redis/go-redis`] — `Incr`/`Decr`/`Get`/`redis.Nil` patterns; pipeline usage
- [VERIFIED: Context7 `/segmentio/kafka-go`] — `FetchMessage`/`CommitMessages` pattern (same as Phase 5)

### Secondary (MEDIUM confidence)

- Lua script for Redis atomic DECR-clamp-zero — standard Redis Lua pattern, confirmed via go-redis docs as the recommended approach for guarding atomic counter operations

### Tertiary (LOW confidence — flagged as ASSUMED)

- Conversations schema with `LEAST`/`GREATEST` canonical ordering — standard SQL pattern for 2-party conversations (ASSUMED A1)
- Notifications table schema and ENUM approach — standard pattern for notification systems (ASSUMED A3)
- Inline notification write for DM received vs. Kafka fan-out (ASSUMED A6)

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — all packages verified in existing go.mod files; no new library dependencies
- Architecture: HIGH — all patterns verified against existing codebase; critical payload mismatch verified from source
- Kafka consumer pattern: HIGH — exact code verified in `services/search/internal/consumer/consumer.go`
- Redis counter pattern: HIGH — verified via Context7 go-redis documentation
- DB schema patterns: MEDIUM — standard SQL patterns for conversation/notification tables; not verified against a reference implementation
- Pitfalls: HIGH — payload mismatch, go.work, Dockerfile workspace copy all verified from source code

**Research date:** 2026-05-09
**Valid until:** 2026-06-08 (stable stack — 30 days)
