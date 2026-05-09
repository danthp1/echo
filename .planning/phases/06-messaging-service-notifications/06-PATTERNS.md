# Phase 6: Messaging Service + Notifications - Pattern Map

**Mapped:** 2026-05-09
**Files analyzed:** 18 new/modified files
**Analogs found:** 17 / 18

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `services/messaging/cmd/server/main.go` | entrypoint | request-response + event-driven | `services/posts/cmd/server/main.go` | exact |
| `services/messaging/internal/config/config.go` | config | — | `services/posts/internal/config/config.go` | exact |
| `services/messaging/internal/migrate/migrate.go` | utility | — | `services/posts/internal/migrate/migrate.go` | exact |
| `services/messaging/migrations/fs.go` | utility | — | `services/posts/migrations/fs.go` | exact |
| `services/messaging/migrations/000001_create_conversations.up.sql` | migration | CRUD | `services/posts` migrations (pattern) | role-match |
| `services/messaging/migrations/000002_create_messages.up.sql` | migration | CRUD | `services/posts` migrations (pattern) | role-match |
| `services/messaging/migrations/000003_create_notifications.up.sql` | migration | CRUD | `services/posts` migrations (pattern) | role-match |
| `services/messaging/internal/service/auth.go` | utility | request-response | `services/posts/internal/service/auth.go` | exact |
| `services/messaging/internal/service/messaging_service.go` | service | CRUD | `services/posts/internal/service/comments_service.go` | role-match |
| `services/messaging/internal/service/messaging_service_test.go` | test | — | `services/posts/internal/service/comments_service_test.go` | exact |
| `services/messaging/internal/service/notifications_service.go` | service | CRUD | `services/posts/internal/service/posts_service.go` | role-match |
| `services/messaging/internal/service/notifications_service_test.go` | test | — | `services/posts/internal/service/posts_service_test.go` | exact |
| `services/messaging/internal/repository/message_repository.go` | repository | CRUD | `services/posts/internal/repository/post_repository.go` | exact |
| `services/messaging/internal/repository/message_repository_test.go` | test (integration) | — | `services/posts/internal/repository/community_repository_test.go` | exact |
| `services/messaging/internal/repository/notification_repository.go` | repository | CRUD | `services/posts/internal/repository/vote_repository.go` | role-match |
| `services/messaging/internal/repository/notification_repository_test.go` | test (integration) | — | `services/posts/internal/repository/community_repository_test.go` | exact |
| `services/messaging/internal/consumer/consumer.go` | consumer | event-driven | `services/search/internal/consumer/consumer.go` | exact |
| `services/messaging/Dockerfile` | config | — | `services/search/Dockerfile` | exact |
| `docker-compose.yml` (modify) | config | — | `docker-compose.yml` search-service block | exact |
| `go.work` (modify) | config | — | `go.work` (add `./services/messaging`) | exact |
| `services/posts/internal/service/comments_service.go` (modify) | service | event-driven | self | self |

---

## Pattern Assignments

### `services/messaging/internal/config/config.go` (config)

**Analog:** `services/posts/internal/config/config.go`

**Full pattern** (lines 1–34) — copy verbatim, change module path and defaults:

```go
// Package config provides configuration loading from environment variables.
package config

import "os"

// Config holds all configuration values for the messaging service.
type Config struct {
    DBUrl        string
    RedisAddr    string
    KafkaBrokers string
    GRPCPort     string
    HTTPPort     string
}

func Load() *Config {
    return &Config{
        DBUrl:        getEnv("DB_URL", "pgx5://postgres:postgres@localhost:5435/messaging_db?sslmode=disable"),
        RedisAddr:    getEnv("REDIS_ADDR", "localhost:6379"),
        KafkaBrokers: getEnv("KAFKA_BROKERS", "localhost:9092"),
        GRPCPort:     getEnv("GRPC_PORT", "50054"),
        HTTPPort:     getEnv("HTTP_PORT", "8080"),
    }
}

func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return fallback
}
```

**Key differences from posts config:** No `AuthGRPCAddr` field (messaging service does not call auth gRPC directly). Default DB port is `5435` (messaging_db). Default gRPC port is `50054`.

---

### `services/messaging/migrations/fs.go` (utility)

**Analog:** `services/posts/migrations/fs.go` (lines 1–11) — copy verbatim, only the package docstring changes.

```go
// Package migrations embeds the SQL migration files for use at runtime.
package migrations

import "embed"

// FS holds the embedded *.sql migration files.
//
//go:embed *.sql
var FS embed.FS
```

---

### `services/messaging/internal/migrate/migrate.go` (utility)

**Analog:** `services/posts/internal/migrate/migrate.go` (lines 1–42) — copy verbatim, change import path.

```go
package migrate

import (
    "fmt"

    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/source/iofs"
    _ "github.com/golang-migrate/migrate/v4/database/pgx/v5"

    "github.com/dthoesen/reddit-clone/services/messaging/migrations"
)

var migrationsFS = migrations.FS

func RunMigrations(dbURL string) error {
    src, err := iofs.New(migrationsFS, ".")
    if err != nil {
        return fmt.Errorf("migrate: create iofs source: %w", err)
    }
    m, err := migrate.NewWithSourceInstance("iofs", src, dbURL)
    if err != nil {
        return fmt.Errorf("migrate: create migrator: %w", err)
    }
    defer m.Close()
    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        return fmt.Errorf("migrate: run up: %w", err)
    }
    return nil
}
```

---

### `services/messaging/internal/service/auth.go` (utility — auth extraction)

**Analog:** `services/posts/internal/service/auth.go` (lines 1–27) — copy **verbatim**, only change the package-level comment.

```go
// Package service provides gRPC service implementations for the messaging service.
package service

import (
    "context"
    "strings"

    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/metadata"
    "google.golang.org/grpc/status"
)

func extractUserID(ctx context.Context) (string, error) {
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return "", status.Error(codes.Unauthenticated, "missing metadata")
    }
    values := md.Get("x-user-id")
    if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
        return "", status.Error(codes.Unauthenticated, "x-user-id header is required")
    }
    return values[0], nil
}
```

---

### `services/messaging/internal/repository/message_repository.go` (repository, CRUD)

**Analog:** `services/posts/internal/repository/post_repository.go`

**Imports pattern** (lines 1–12):
```go
package repository

import (
    "context"
    "errors"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)
```

**Interface + struct pattern** (lines 37–82):
```go
// ErrConversationNotFound / ErrMessageNotFound follow the same sentinel error pattern.
var ErrMessageNotFound = errors.New("message not found")

type MessagesRepository interface {
    UpsertConversation(ctx context.Context, senderID, recipientID string) (string, error)
    InsertMessage(ctx context.Context, conversationID, senderID, body string) (*Message, error)
    MarkConversationRead(ctx context.Context, conversationID, recipientID string) (int64, error)
    ListInbox(ctx context.Context, userID string, limit int, cursor string) ([]*ConversationSummary, error)
    ListSentMessages(ctx context.Context, senderID string, limit int, cursor string) ([]*Message, error)
    GetConversation(ctx context.Context, userID, otherUserID string, limit int, cursor string) ([]*Message, error)
    CountUnreadMessages(ctx context.Context, userID string) (int64, error)
}

type postgresMessagesRepository struct {
    pool *pgxpool.Pool
}

func NewPostgresMessagesRepository(pool *pgxpool.Pool) MessagesRepository {
    return &postgresMessagesRepository{pool: pool}
}
```

**Transaction pattern for UpsertConversation + InsertMessage** — copy from `services/posts/internal/repository/vote_repository.go` lines 61–85 (the `pool.Begin` / `defer tx.Rollback` / `tx.Commit` pattern):
```go
func (r *postgresMessagesRepository) UpsertConversationAndInsertMessage(
    ctx context.Context, senderID, recipientID, body string,
) (*Message, error) {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback(ctx) //nolint:errcheck

    const upsertConvSQL = `
        INSERT INTO conversations (participant_a_id, participant_b_id, last_message_at)
        VALUES (LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid), now())
        ON CONFLICT (participant_a_id, participant_b_id)
        DO UPDATE SET last_message_at = EXCLUDED.last_message_at
        RETURNING id`

    var convID string
    if err := tx.QueryRow(ctx, upsertConvSQL, senderID, recipientID).Scan(&convID); err != nil {
        return nil, err
    }

    const insertMsgSQL = `
        INSERT INTO messages (conversation_id, sender_id, body)
        VALUES ($1, $2, $3)
        RETURNING id, conversation_id, sender_id, body, read_at, created_at`
    // ... scan into Message struct ...

    return tx.Commit(ctx) // return message
}
```

**Rows scan pattern** (from `services/posts/internal/repository/post_repository.go` lines 291–324):
```go
rows, err := r.pool.Query(ctx, query, args...)
if err != nil {
    return nil, err
}
defer rows.Close()

var items []*Message
for rows.Next() {
    m := &Message{}
    if err := rows.Scan(&m.ID, &m.ConversationID, /* ... */); err != nil {
        return nil, err
    }
    items = append(items, m)
}
if err := rows.Err(); err != nil {
    return nil, err
}
return items, nil
```

**Error sentinel pattern** (from `services/posts/internal/repository/post_repository.go` lines 131–145):
```go
if errors.Is(err, pgx.ErrNoRows) {
    return nil, ErrMessageNotFound
}
return nil, err
```

---

### `services/messaging/internal/repository/notification_repository.go` (repository, CRUD)

**Analog:** `services/posts/internal/repository/vote_repository.go`

**Interface pattern** (similar to VoteRepository interface at lines 24–32):
```go
type NotificationsRepository interface {
    CreateNotification(ctx context.Context, userID, actorID, notifType, referenceID, referenceType string) error
    ListNotifications(ctx context.Context, userID string, limit int, cursor string) ([]*Notification, error)
    MarkNotificationRead(ctx context.Context, notificationID, userID string) error
    CountUnreadNotifications(ctx context.Context, userID string) (int64, error)
}

type postgresNotificationsRepository struct {
    pool *pgxpool.Pool
}

func NewPostgresNotificationsRepository(pool *pgxpool.Pool) NotificationsRepository {
    return &postgresNotificationsRepository{pool: pool}
}
```

**INSERT with RETURNING pattern** (from `services/posts/internal/repository/post_repository.go` lines 115–126):
```go
const query = `
    INSERT INTO notifications (user_id, actor_id, type, reference_id, reference_type)
    VALUES ($1, $2, $3, $4, $5)
    ON CONFLICT (user_id, reference_id, type) DO NOTHING`  -- idempotency constraint

_, err := r.pool.Exec(ctx, query, userID, actorID, notifType, referenceID, referenceType)
return err
```

---

### `services/messaging/internal/service/messaging_service.go` (service, CRUD)

**Analog:** `services/posts/internal/service/comments_service.go`

**Struct + constructor pattern** (lines 18–35):
```go
type MessagingServer struct {
    messagingv1.UnimplementedMessagingServiceServer
    msgRepo   repository.MessagesRepository
    notifRepo repository.NotificationsRepository
    rdb       *redis.Client
    logger    *zap.Logger
    validate  *validator.Validate
}

func NewMessagingServer(
    msgRepo repository.MessagesRepository,
    notifRepo repository.NotificationsRepository,
    rdb *redis.Client,
    logger *zap.Logger,
) *MessagingServer {
    return &MessagingServer{
        msgRepo:   msgRepo,
        notifRepo: notifRepo,
        rdb:       rdb,
        logger:    logger,
        validate:  validator.New(),
    }
}
```

**Input validation pattern** (lines 37–59 of comments_service.go):
```go
type sendMessageInput struct {
    RecipientID string `validate:"required"`
    Body        string `validate:"required,max=5000"`
}

inp := sendMessageInput{RecipientID: req.GetRecipientId(), Body: req.GetBody()}
if err := s.validate.Struct(inp); err != nil {
    s.logger.Warn("send message validation failed", zap.Error(err))
    return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
}
```

**auth extraction + ownership check pattern** (lines 46–50 of comments_service.go):
```go
userID, err := extractUserID(ctx)
if err != nil {
    return nil, err
}
```

**Error handling pattern** (lines 86–93 of comments_service.go):
```go
if err != nil {
    s.logger.Error("operation failed",
        zap.String("user_id", userID),
        zap.Error(err),
    )
    return nil, status.Error(codes.Internal, "failed to send message")
}
```

**Redis INCR pattern** — after successful DB insert, fire-and-forget (non-fatal):
```go
dmKey := fmt.Sprintf("unread:dm:%s", recipientID)
if _, err := s.rdb.Incr(ctx, dmKey).Result(); err != nil {
    s.logger.Warn("redis INCR failed for unread DM",
        zap.String("user_id", recipientID), zap.Error(err))
    // Non-fatal — badge may be temporarily stale
}
```

**Redis GET with cache-miss fallback pattern** (RESEARCH.md Pattern 5):
```go
key := fmt.Sprintf("unread:dm:%s", userID)
val, err := s.rdb.Get(ctx, key).Result()
if errors.Is(err, redis.Nil) {
    // Cache miss — count from DB and seed the key
    count, err := s.msgRepo.CountUnreadMessages(ctx, userID)
    if err != nil {
        return nil, status.Error(codes.Internal, "failed to count unread messages")
    }
    s.rdb.Set(ctx, key, count, 0)
    return &messagingv1.GetUnreadDMCountResponse{Count: int64(count)}, nil
}
if err != nil {
    return nil, status.Error(codes.Internal, "redis unavailable")
}
count, _ := strconv.ParseInt(val, 10, 64)
return &messagingv1.GetUnreadDMCountResponse{Count: count}, nil
```

**Redis DECR Lua guard pattern** (RESEARCH.md Pattern 5 — prevents negative counters):
```go
const luaDecr = `
    local v = redis.call("DECR", KEYS[1])
    if v < 0 then
        redis.call("SET", KEYS[1], 0)
        return 0
    end
    return v`
_, err = s.rdb.Eval(ctx, luaDecr, []string{key}).Result()
```

---

### `services/messaging/internal/service/notifications_service.go` (service, CRUD)

**Analog:** `services/posts/internal/service/posts_service.go` (struct + constructor + handler pattern)

**Struct + constructor pattern**:
```go
type NotificationsServer struct {
    messagingv1.UnimplementedNotificationsServiceServer
    notifRepo repository.NotificationsRepository
    rdb       *redis.Client
    logger    *zap.Logger
}

func NewNotificationsServer(
    notifRepo repository.NotificationsRepository,
    rdb *redis.Client,
    logger *zap.Logger,
) *NotificationsServer {
    return &NotificationsServer{notifRepo: notifRepo, rdb: rdb, logger: logger}
}
```

Apply the same `extractUserID`, error handling, and Redis GET-with-fallback patterns as `messaging_service.go` above.

---

### `services/messaging/internal/consumer/consumer.go` (consumer, event-driven)

**Analog:** `services/search/internal/consumer/consumer.go` — copy the entire file structure verbatim, replacing the IndexerInterface with a NotifRepoInterface and changing GroupID/topic.

**Struct + constructor** (lines 12–34):
```go
type NotifRepoInterface interface {
    CreateNotification(ctx context.Context, userID, actorID, notifType, referenceID, referenceType string) error
}

type Consumer struct {
    brokers   []string
    notifRepo NotifRepoInterface
    rdb       *redis.Client
    logger    *zap.Logger
}

func NewConsumer(brokers []string, notifRepo NotifRepoInterface, rdb *redis.Client, logger *zap.Logger) *Consumer {
    return &Consumer{brokers: brokers, notifRepo: notifRepo, rdb: rdb, logger: logger}
}
```

**Run loop** (lines 39–73 of search consumer) — copy verbatim, change GroupID and Topic:
```go
func (c *Consumer) Run(ctx context.Context) {
    r := kafka.NewReader(kafka.ReaderConfig{
        Brokers:  c.brokers,
        GroupID:  "messaging-service-comments",  // distinct from "search-service-posts"
        Topic:    "comment.created",
        MaxBytes: 10e6,
    })
    defer r.Close()

    c.logger.Info("kafka consumer started",
        zap.String("topic", "comment.created"),
        zap.String("group", "messaging-service-comments"))

    for {
        msg, err := r.FetchMessage(ctx)
        if err != nil {
            if ctx.Err() != nil {
                c.logger.Info("kafka consumer shutting down")
                return
            }
            c.logger.Error("kafka fetch error", zap.Error(err))
            continue
        }

        if err := c.processMessage(ctx, msg); err != nil {
            c.logger.Error("failed to process message -- NOT committing offset",
                zap.String("topic", msg.Topic),
                zap.Int64("offset", msg.Offset),
                zap.Error(err))
            continue // do NOT commit -- Kafka redelivers
        }

        if err := r.CommitMessages(ctx, msg); err != nil {
            c.logger.Error("failed to commit kafka offset", zap.Error(err))
        }
    }
}
```

**Event struct + processMessage switch** (lines 77–148 of search consumer) — same pattern, different event struct and handler:
```go
type eventEnvelope struct {
    Type string `json:"type"`
}

type commentCreatedEvent struct {
    Type                  string `json:"type"`
    CommentID             string `json:"comment_id"`
    PostID                string `json:"post_id"`
    AuthorID              string `json:"author_id"`
    ParentCommentID       string `json:"parent_comment_id"`
    PostAuthorID          string `json:"post_author_id"`
    ParentCommentAuthorID string `json:"parent_comment_author_id"`
}

func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) error {
    var env eventEnvelope
    if err := json.Unmarshal(msg.Value, &env); err != nil {
        c.logger.Warn("unrecognized event payload -- skipping", zap.Error(err))
        return nil // malformed messages do not block offset
    }
    switch env.Type {
    case "comment.created":
        var e commentCreatedEvent
        if err := json.Unmarshal(msg.Value, &e); err != nil {
            return nil // malformed, skip
        }
        return c.processCommentCreated(ctx, e)
    default:
        c.logger.Debug("unknown event type -- ignoring", zap.String("type", env.Type))
        return nil
    }
}
```

---

### `services/messaging/cmd/server/main.go` (entrypoint, request-response + event-driven)

**Primary analog:** `services/posts/cmd/server/main.go`
**Secondary analog for Kafka goroutine:** `services/search/cmd/server/main.go` (lines 54–59)

**Startup sequence** — copy from posts main.go with these differences:

1. Config load + logger (lines 43–53 of posts main.go) — identical
2. Migrations (lines 55–59) — identical call to `migrate.RunMigrations`
3. pgxpool (lines 62–74) — identical
4. Redis client (lines 77–83) — identical
5. NO Kafka producer (messaging service consumes but only needs a producer for optional `dm.created` topic)
6. Repositories — `NewPostgresMessagesRepository(pool)` + `NewPostgresNotificationsRepository(pool)`
7. Services — `NewMessagingServer(...)` + `NewNotificationsServer(...)`
8. Kafka consumer goroutine (from search main.go lines 54–59):

```go
cancelCtx, cancel := context.WithCancel(context.Background())
defer cancel()
go func() {
    consumer.NewConsumer(strings.Split(cfg.KafkaBrokers, ","), notifRepo, rdb, logger).Run(cancelCtx)
}()
```

9. gRPC server (lines 113–134 of posts main.go) — register two services: `MessagingServiceServer` + `NotificationsServiceServer`

10. grpc-gateway gwmux — MUST use `WithIncomingHeaderMatcher` (lines 151–158 of posts main.go — NOT search which omits it):

```go
gwmux := runtime.NewServeMux(
    runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
        if strings.ToLower(key) == "x-user-id" {
            return key, true
        }
        return runtime.DefaultHeaderMatcher(key)
    }),
)
```

11. Register two gateway handlers: `RegisterMessagingServiceHandler` + `RegisterNotificationsServiceHandler`

12. /healthz endpoint (lines 180–185 of posts main.go) — identical

---

### `services/messaging/Dockerfile` (config)

**Analog:** `services/search/Dockerfile` — copy verbatim, add messaging module files to workspace copy section.

The search Dockerfile copies `services/search`, `services/auth`, and `services/posts` module files. The messaging Dockerfile must copy **all four** workspace members (auth, posts, search, messaging) to satisfy `go.work`:

```dockerfile
# ─── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.26.3-bookworm AS builder
WORKDIR /app

COPY go.work go.work
COPY go.mod go.sum ./

# All four workspace members required — go.work references them all
COPY services/messaging/go.mod services/messaging/go.sum ./services/messaging/
COPY services/auth/go.mod services/auth/go.sum ./services/auth/
COPY services/posts/go.mod services/posts/go.sum ./services/posts/
COPY services/search/go.mod services/search/go.sum ./services/search/

COPY gen/ ./gen/

RUN cd services/messaging && go mod download

COPY services/messaging/ ./services/messaging/

RUN cd services/messaging && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -o /messaging-server ./cmd/server

# ─── Runtime stage ────────────────────────────────────────────────────────────
FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends curl ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /messaging-server /messaging-server

EXPOSE 50054 8080

ENTRYPOINT ["/messaging-server"]
```

**Critical:** After creating `services/messaging/go.mod`, run `go work use ./services/messaging` to add it to `go.work`. Without this, workspace builds fail.

---

### `docker-compose.yml` modification (config)

**Analog:** `docker-compose.yml` search-service block (lines 269–298)

Copy the search-service block, adapt for messaging:

```yaml
  # ─── Messaging Service ───────────────────────────────────────────────────────
  messaging-service:
    build:
      context: .
      dockerfile: services/messaging/Dockerfile
    container_name: messaging-service
    environment:
      DB_URL: "pgx5://postgres:postgres@postgres-messages:5432/messaging_db?sslmode=disable"
      REDIS_ADDR: "redis:6379"
      KAFKA_BROKERS: "kafka:19092"
      GRPC_PORT: "50054"
      HTTP_PORT: "8080"
    ports:
      - "50054:50054"
      - "8084:8080"
    depends_on:
      postgres-messages:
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
      - "traefik.http.routers.messaging.rule=PathPrefix(`/api/messages`) || PathPrefix(`/api/notifications`)"
      - "traefik.http.routers.messaging.entrypoints=web"
      - "traefik.http.services.messaging.loadbalancer.server.port=8080"
```

Note: `postgres-messages` container and `postgres_messages_data` volume are already defined in docker-compose.yml — only the service block is new.

---

### `services/messaging/migrations/000001_create_conversations.up.sql` (migration, CRUD)

No existing migration analog covers conversation deduplication. Use RESEARCH.md Pattern 1 directly (standard SQL one-to-one conversation pattern):

```sql
CREATE TYPE notif_type AS ENUM ('post_reply', 'comment_reply', 'dm');

CREATE TABLE IF NOT EXISTS conversations (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    participant_a_id UUID        NOT NULL,
    participant_b_id UUID        NOT NULL,
    last_message_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_participants UNIQUE (participant_a_id, participant_b_id),
    CONSTRAINT chk_ordering CHECK (participant_a_id < participant_b_id)
);

CREATE INDEX idx_conversations_participant_a ON conversations (participant_a_id, last_message_at DESC);
CREATE INDEX idx_conversations_participant_b ON conversations (participant_b_id, last_message_at DESC);
```

**Key insight:** The `notif_type` ENUM is created here (migration 000001) so it is available when `000003_create_notifications` references it.

---

### `services/messaging/migrations/000002_create_messages.up.sql` (migration, CRUD)

```sql
CREATE TABLE IF NOT EXISTS messages (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id UUID        NOT NULL REFERENCES conversations(id) ON DELETE CASCADE,
    sender_id       UUID        NOT NULL,
    body            TEXT        NOT NULL CHECK (char_length(body) <= 5000),
    read_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_messages_conversation ON messages (conversation_id, created_at DESC);
CREATE INDEX idx_messages_sender       ON messages (sender_id, created_at DESC);
CREATE INDEX idx_messages_unread       ON messages (conversation_id) WHERE read_at IS NULL;
```

---

### `services/messaging/migrations/000003_create_notifications.up.sql` (migration, CRUD)

```sql
-- notif_type ENUM created in 000001_create_conversations.up.sql
CREATE TABLE IF NOT EXISTS notifications (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID        NOT NULL,
    actor_id       UUID        NOT NULL,
    type           notif_type  NOT NULL,
    reference_id   UUID,
    reference_type TEXT,
    read_at        TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Idempotency: prevent duplicate notifications on Kafka redelivery
    CONSTRAINT uq_notification UNIQUE (user_id, reference_id, type)
);

CREATE INDEX idx_notifications_user   ON notifications (user_id, created_at DESC);
CREATE INDEX idx_notifications_unread ON notifications (user_id) WHERE read_at IS NULL;
```

---

### `services/messaging/internal/service/messaging_service_test.go` (test — unit)

**Analog:** `services/posts/internal/service/comments_service_test.go`

**Package + imports pattern** (lines 1–17):
```go
package service_test

import (
    "context"
    "testing"

    messagingv1 "github.com/dthoesen/reddit-clone/gen/go/messaging/v1"
    "github.com/dthoesen/reddit-clone/services/messaging/internal/repository"
    "github.com/dthoesen/reddit-clone/services/messaging/internal/service"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    "github.com/stretchr/testify/require"
    "go.uber.org/zap"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)
```

**Mock repository pattern** (lines 20–73 of comments_service_test.go) — define `mockMessagesRepository` and `mockNotificationsRepository` using `mock.Mock` with typed method signatures matching the interface.

**authCtx helper** (lines 77–79 of communities_service_test.go) — copy verbatim:
```go
func authCtx(userID string) context.Context {
    return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-user-id", userID))
}
```

**Mock Redis client** — for unit tests, inject a mock `*redis.Client` or use an interface wrapper. The simplest approach is to use `miniredis` or pass a real `*redis.Client` pointed at an unreachable address (same pattern as `newNoopProducer`):
```go
func newNoopRedis() *redis.Client {
    return redis.NewClient(&redis.Options{Addr: "localhost:9999"})
}
```

---

### `services/messaging/internal/repository/message_repository_test.go` (test — integration)

**Analog:** `services/posts/internal/repository/community_repository_test.go`

**TestMain + testcontainers pattern** (lines 31–83) — copy verbatim, change:
- `"posts_db"` → `"messaging_db"`
- migrations path: `filepath.Join(filepath.Dir(thisFile), "..", "..", "migrations")`

```go
//go:build integration

package repository_test

import (
    "context"
    "log"
    "os"
    "path/filepath"
    "runtime"
    "testing"
    "io/fs"

    "github.com/golang-migrate/migrate/v4"
    _ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
    "github.com/golang-migrate/migrate/v4/source/iofs"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/modules/postgres"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
    ctx := context.Background()

    pgContainer, err := postgres.Run(ctx,
        "postgres:17-bookworm",
        postgres.WithDatabase("messaging_db"),
        postgres.WithUsername("postgres"),
        postgres.WithPassword("postgres"),
        postgres.BasicWaitStrategies(),
    )
    // ... (identical to posts pattern, lines 41–82)
}
```

**uniqueName helper** (lines 86–94 of community_repository_test.go) — copy verbatim.

---

### `services/posts/internal/service/comments_service.go` modification (existing file — payload enrichment)

**File:** `services/posts/internal/service/comments_service.go`

**What changes:** Lines 18–35 (struct) and lines 27–35 (constructor) and lines 95–102 (Produce call).

**Current struct** (lines 18–25) — add `postRepo` field:
```go
// BEFORE (lines 19–25):
type CommentsServer struct {
    commentsv1.UnimplementedCommentsServiceServer
    commentRepo repository.CommentsRepository
    producer    *events.EventProducer
    logger      *zap.Logger
    validate    *validator.Validate
}

// AFTER — add postRepo:
type CommentsServer struct {
    commentsv1.UnimplementedCommentsServiceServer
    commentRepo repository.CommentsRepository
    postRepo    repository.PostRepository    // needed for post_author_id in event payload
    producer    *events.EventProducer
    logger      *zap.Logger
    validate    *validator.Validate
}
```

**Current constructor** (lines 27–35) — add `postRepo` parameter:
```go
// BEFORE (line 28):
func NewCommentsServer(commentRepo repository.CommentsRepository, producer *events.EventProducer, logger *zap.Logger) *CommentsServer {
    return &CommentsServer{
        commentRepo: commentRepo,
        producer:    producer,
        logger:      logger,
        validate:    validator.New(),
    }
}

// AFTER:
func NewCommentsServer(commentRepo repository.CommentsRepository, postRepo repository.PostRepository, producer *events.EventProducer, logger *zap.Logger) *CommentsServer {
    return &CommentsServer{
        commentRepo: commentRepo,
        postRepo:    postRepo,
        producer:    producer,
        logger:      logger,
        validate:    validator.New(),
    }
}
```

**Current Produce call** (lines 96–102) — enrich payload with three new fields:
```go
// BEFORE (lines 96–102):
s.producer.Produce(ctx, "comment.created", comment.ID, map[string]any{
    "type":       "comment.created",
    "comment_id": comment.ID,
    "post_id":    comment.PostID,
    "author_id":  comment.AuthorID,
    "body":       comment.Body,
})

// AFTER — resolve post_author_id and parent_comment_author_id before Produce:
postAuthorID := ""
if post, err := s.postRepo.GetPost(ctx, comment.PostID); err == nil {
    postAuthorID = post.AuthorID
}

parentCommentAuthorID := ""
if comment.ParentCommentID != nil {
    if parent, err := s.commentRepo.GetComment(ctx, *comment.ParentCommentID); err == nil {
        parentCommentAuthorID = parent.AuthorID
    }
}

s.producer.Produce(ctx, "comment.created", comment.ID, map[string]any{
    "type":                    "comment.created",
    "comment_id":              comment.ID,
    "post_id":                 comment.PostID,
    "author_id":               comment.AuthorID,
    "body":                    comment.Body,
    "parent_comment_id":       safeDeref(comment.ParentCommentID),
    "post_author_id":          postAuthorID,
    "parent_comment_author_id": parentCommentAuthorID,
})
```

Where `safeDeref` is a helper: `func safeDeref(s *string) string { if s == nil { return "" }; return *s }`.

**Caller change in `services/posts/cmd/server/main.go` line 100:**
```go
// BEFORE:
commentsSvc := service.NewCommentsServer(commentRepo, producer, logger)

// AFTER:
commentsSvc := service.NewCommentsServer(commentRepo, postRepo, producer, logger)
```

`postRepo` is already created at line 91 of main.go: `postRepo := repository.NewPostgresPostRepository(pool)`.

---

### `proto/messaging/v1/messaging.proto` (config — proto contract)

**Analog:** `proto/search/v1/search.proto` (lines 1–7) — copy header pattern:

```protobuf
syntax = "proto3";

package messaging.v1;

import "google/api/annotations.proto";
import "google/protobuf/timestamp.proto";

option go_package = "github.com/dthoesen/reddit-clone/gen/go/messaging/v1;messagingv1";
```

Apply HTTP annotations in the same style as `proto/search/v1/search.proto` for GET/POST mappings. See RESEARCH.md Pattern (proto file header in Code Examples) for the full service definition.

---

### `services/messaging/go.mod` (new module)

**Analog:** `services/posts/go.mod` (lines 1–18)

Copy the `require` block from `services/posts/go.mod` exactly — all required packages are already there. Change only the module path:

```
module github.com/dthoesen/reddit-clone/services/messaging

go 1.26.3

require (
    github.com/go-playground/validator/v10 v10.30.2
    github.com/golang-migrate/migrate/v4 v4.19.1
    github.com/grpc-ecosystem/grpc-gateway/v2 v2.29.0
    github.com/jackc/pgx/v5 v5.9.2
    github.com/redis/go-redis/v9 v9.19.0
    github.com/segmentio/kafka-go v0.4.51
    github.com/stretchr/testify v1.11.1
    github.com/testcontainers/testcontainers-go v0.42.0
    github.com/testcontainers/testcontainers-go/modules/postgres v0.42.0
    go.uber.org/zap v1.28.0
    google.golang.org/grpc v1.81.0
    google.golang.org/protobuf v1.36.11
)
```

The `indirect` dependencies will be resolved by `go mod tidy` after the workspace is updated.

---

## Shared Patterns

### Authentication (extractUserID)

**Source:** `services/posts/internal/service/auth.go` (lines 1–27)
**Apply to:** `services/messaging/internal/service/auth.go`, all handler methods in `messaging_service.go` and `notifications_service.go`

```go
func extractUserID(ctx context.Context) (string, error) {
    md, ok := metadata.FromIncomingContext(ctx)
    if !ok {
        return "", status.Error(codes.Unauthenticated, "missing metadata")
    }
    values := md.Get("x-user-id")
    if len(values) == 0 || strings.TrimSpace(values[0]) == "" {
        return "", status.Error(codes.Unauthenticated, "x-user-id header is required")
    }
    return values[0], nil
}
```

### grpc-gateway Header Forwarding (X-User-ID)

**Source:** `services/posts/cmd/server/main.go` (lines 151–158)
**Apply to:** `services/messaging/cmd/server/main.go` gwmux creation
**Critical:** The search service does NOT use this matcher (it is public). Messaging service is authenticated and MUST use it.

```go
gwmux := runtime.NewServeMux(
    runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
        if strings.ToLower(key) == "x-user-id" {
            return key, true
        }
        return runtime.DefaultHeaderMatcher(key)
    }),
)
```

### gRPC Error Handling

**Source:** `services/posts/internal/service/comments_service.go` (lines 67–72, 86–93)
**Apply to:** All handler methods in messaging and notifications service

```go
// Sentinel errors map to gRPC status codes:
if errors.Is(err, repository.ErrMessageNotFound) {
    return nil, status.Error(codes.NotFound, "message not found")
}
s.logger.Error("operation failed", zap.String("user_id", userID), zap.Error(err))
return nil, status.Error(codes.Internal, "failed to [operation]")
```

### pgxpool Transaction Pattern

**Source:** `services/posts/internal/repository/vote_repository.go` (lines 61–85)
**Apply to:** `UpsertConversationAndInsertMessage` in `message_repository.go`

```go
tx, err := r.pool.Begin(ctx)
if err != nil {
    return nil, err
}
defer tx.Rollback(ctx) //nolint:errcheck

// ... transactional operations ...

return tx.Commit(ctx)
```

### Kafka Consumer FetchMessage/CommitMessages Loop

**Source:** `services/search/internal/consumer/consumer.go` (lines 39–73)
**Apply to:** `services/messaging/internal/consumer/consumer.go`
**Key rule:** Never use `ReadMessage` (auto-commit). Always use `FetchMessage` + explicit `CommitMessages`. Non-retryable errors (constraint violations) must be treated as success (skip + commit) to prevent consumer lag.

### Structured Logging

**Source:** `services/posts/internal/service/comments_service.go` (lines 104–109)
**Apply to:** All service and consumer files

```go
s.logger.Info("message sent",
    zap.String("message_id", msg.ID),
    zap.String("sender_id", userID),
    zap.String("recipient_id", recipientID),
)
```

### Workspace Module Registration (go.work)

**Source:** `go.work` (lines 1–8) — current state has 4 entries
**Apply to:** After creating `services/messaging/go.mod`, run:
```bash
go work use ./services/messaging
```
**Resulting go.work:**
```
go 1.26.3

use (
    .
    ./services/auth
    ./services/posts
    ./services/search
    ./services/messaging
)
```

### Dockerfile Workspace Copy Section

**Source:** `services/search/Dockerfile` (lines 1–24)
**Apply to:** `services/messaging/Dockerfile`
**Rule:** After adding `./services/messaging` to `go.work`, the messaging Dockerfile must copy module files for ALL five workspace members (root, auth, posts, search, messaging) before `go mod download`.

---

## No Analog Found

| File | Role | Data Flow | Reason |
|---|---|---|---|
| `services/messaging/migrations/000001_create_conversations.up.sql` | migration | CRUD | No conversation/DM table exists anywhere in the codebase; pattern sourced from RESEARCH.md Pattern 1 (standard SQL) |
| `services/messaging/migrations/000002_create_messages.up.sql` | migration | CRUD | Same — no prior DM messages table |
| `services/messaging/migrations/000003_create_notifications.up.sql` | migration | CRUD | No notification table exists; pattern sourced from RESEARCH.md Pattern 3 |

All other files have close analogs in the existing codebase.

---

## Metadata

**Analog search scope:** `services/posts/`, `services/search/`, `services/auth/`, `proto/`, root `docker-compose.yml`, `go.work`
**Files scanned:** 24
**Pattern extraction date:** 2026-05-09

**Confidence by section:**
- Config, migrate, migrations/fs.go, service/auth.go: HIGH — exact copies with minor substitutions
- consumer/consumer.go: HIGH — direct structural copy of search service consumer
- main.go: HIGH — direct structural copy of posts main.go + search goroutine pattern
- Dockerfile: HIGH — direct copy of search Dockerfile with one additional workspace member
- Repository layer: HIGH — pgx/v5 pool + transaction patterns established
- Redis INCR/DECR patterns: HIGH — sourced from verified go-redis examples in RESEARCH.md
- SQL migration schemas: MEDIUM — standard patterns, no prior conversation/notification tables in project
