# Phase 3: Posts Service + Communities - Pattern Map

**Mapped:** 2026-05-09
**Files analyzed:** 22 new/modified files
**Analogs found:** 21 / 22

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `services/posts/cmd/server/main.go` | entrypoint | request-response | `services/auth/cmd/server/main.go` | exact |
| `services/posts/internal/config/config.go` | config | — | `services/auth/internal/config/config.go` | exact |
| `services/posts/internal/migrate/migrate.go` | utility | — | `services/auth/internal/migrate/migrate.go` | exact |
| `services/posts/migrations/fs.go` | utility | — | `services/auth/migrations/fs.go` | exact |
| `services/posts/migrations/000001_create_communities.up.sql` | migration | CRUD | `services/auth/migrations/000001_create_users.up.sql` | role-match |
| `services/posts/migrations/000001_create_communities.down.sql` | migration | — | `services/auth/migrations/000001_create_users.down.sql` | role-match |
| `services/posts/migrations/000002_create_posts.up.sql` | migration | CRUD | `services/auth/migrations/000001_create_users.up.sql` | role-match |
| `services/posts/migrations/000002_create_posts.down.sql` | migration | — | `services/auth/migrations/000001_create_users.down.sql` | role-match |
| `services/posts/migrations/000003_create_votes.up.sql` | migration | CRUD | `services/auth/migrations/000001_create_users.up.sql` | role-match |
| `services/posts/migrations/000003_create_votes.down.sql` | migration | — | `services/auth/migrations/000001_create_users.down.sql` | role-match |
| `services/posts/internal/repository/community_repository.go` | repository | CRUD | `services/auth/internal/repository/user_repository.go` | exact |
| `services/posts/internal/repository/community_repository_test.go` | test | CRUD | `services/auth/internal/repository/user_repository_test.go` | exact |
| `services/posts/internal/repository/post_repository.go` | repository | CRUD | `services/auth/internal/repository/user_repository.go` | role-match |
| `services/posts/internal/repository/post_repository_test.go` | test | CRUD | `services/auth/internal/repository/user_repository_test.go` | exact |
| `services/posts/internal/repository/vote_repository.go` | repository | CRUD | `services/auth/internal/repository/user_repository.go` | role-match |
| `services/posts/internal/repository/vote_repository_test.go` | test | CRUD | `services/auth/internal/repository/user_repository_test.go` | role-match |
| `services/posts/internal/service/communities_service.go` | service | request-response | `services/auth/internal/service/auth_service.go` | exact |
| `services/posts/internal/service/posts_service.go` | service | request-response | `services/auth/internal/service/auth_service.go` | exact |
| `services/posts/internal/service/votes_service.go` | service | request-response | `services/auth/internal/service/auth_service.go` | role-match |
| `services/posts/internal/events/producer.go` | utility | event-driven | none | no analog |
| `services/posts/Dockerfile` | config | — | `services/auth/Dockerfile` | exact |
| `services/posts/go.mod` | config | — | `services/auth/go.mod` | exact |
| `proto/communities/v1/communities.proto` | proto | request-response | `proto/auth/v1/auth.proto` | exact |
| `proto/posts/v1/posts.proto` | proto | request-response | `proto/auth/v1/auth.proto` | exact |
| `go.work` | config | — | `go.work` (modify) | exact |
| `docker-compose.yml` | config | — | `docker-compose.yml` auth-service block | exact |
| `Makefile` | config | — | `Makefile` auth targets | role-match |

---

## Pattern Assignments

### `services/posts/cmd/server/main.go` (entrypoint, request-response)

**Analog:** `services/auth/cmd/server/main.go`

**Imports pattern** (lines 1–29):
```go
package main

import (
    "context"
    "fmt"
    "log"
    "net"
    "net/http"
    "strings"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    "google.golang.org/grpc/reflection"

    "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

    // Replace authv1 imports with postsv1 + communitiesv1 — three services registered
    authv1 "github.com/dthoesen/reddit-clone/gen/go/auth/v1"
    "github.com/dthoesen/reddit-clone/services/auth/internal/config"
    "github.com/dthoesen/reddit-clone/services/auth/internal/migrate"
    "github.com/dthoesen/reddit-clone/services/auth/internal/repository"
    "github.com/dthoesen/reddit-clone/services/auth/internal/service"
)
```

**Startup sequence pattern** (lines 31–140) — copy this structure exactly, adapting for posts service:
1. `config.Load()` — fatal if required env vars missing
2. `zap.NewProduction()` + `defer logger.Sync()`
3. `migrate.RunMigrations(cfg.DBUrl)` — fatal on error
4. `pgxpool.New(ctx, poolDSN)` with `pgx5://` → `postgres://` conversion (line 55–56)
5. `pool.Ping(ctx)` — fatal on failure
6. `redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})` + `rdb.Ping(ctx).Err()` — fatal on failure
7. Wire repositories → services
8. `grpc.NewServer()` — register **all three** gRPC services: `communitiesv1`, `postsv1`, `votesv1`
9. `reflection.Register(grpcServer)` — enable grpcurl
10. `go grpcServer.Serve(grpcLis)` in goroutine
11. `time.Sleep(100 * time.Millisecond)` before gateway dial (Pitfall 4 mitigation, line 102)
12. `grpc.NewClient(gwAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))` — NOT `grpc.Dial`
13. `runtime.NewServeMux(runtime.WithIncomingHeaderMatcher(...))` — add header matcher for `x-user-id`
14. Register all three gateway handlers on same `gwmux`
15. `gwmux.HandlePath("GET", "/healthz", ...)` health endpoint
16. `httpServer.ListenAndServe()` — blocks main

**Critical difference from auth service — grpc-gateway ServeMux must include header matcher:**
```go
// services/posts/cmd/server/main.go — replace runtime.NewServeMux() call
gwmux := runtime.NewServeMux(
    runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
        if strings.ToLower(key) == "x-user-id" {
            return key, true
        }
        return runtime.DefaultHeaderMatcher(key)
    }),
)
```

**Multiple gRPC service registration pattern** (replaces single auth registration):
```go
// Register all three services on the same gRPC server
communitiesv1.RegisterCommunitiesServiceServer(grpcServer, communitySvc)
postsv1.RegisterPostsServiceServer(grpcServer, postsSvc)
postsv1.RegisterVotesServiceServer(grpcServer, votesSvc)

// Register all three gRPC-gateway handlers on the same gwmux
if err := communitiesv1.RegisterCommunitiesServiceHandler(ctx, gwmux, conn); err != nil {
    logger.Fatal("failed to register communities gateway handler", zap.Error(err))
}
if err := postsv1.RegisterPostsServiceHandler(ctx, gwmux, conn); err != nil {
    logger.Fatal("failed to register posts gateway handler", zap.Error(err))
}
if err := postsv1.RegisterVotesServiceHandler(ctx, gwmux, conn); err != nil {
    logger.Fatal("failed to register votes gateway handler", zap.Error(err))
}
```

**redactURL helper** (lines 143–152): copy verbatim — identical utility needed.

**Port differences from auth service:**
- gRPC: `:50052` (auth uses `:50051`)
- HTTP: `:8080` (same internal port; host maps to `8082`)

---

### `services/posts/internal/config/config.go` (config)

**Analog:** `services/auth/internal/config/config.go` (lines 1–36)

**Copy verbatim** with these changes:
- Remove `JWTSecret` field and its `os.Getenv("JWT_SECRET")` line
- Add three new fields: `RedisAddr` (already present), `KafkaBrokers string`, no JWT
- Change default `GRPCPort` from `"50051"` to `"50052"`

**Resulting Config struct:**
```go
type Config struct {
    DBUrl        string
    RedisAddr    string
    KafkaBrokers string // comma-separated: "kafka:19092"
    GRPCPort     string
    HTTPPort     string
}
```

**Load() pattern** (lines 18–36): same `os.Getenv` + default pattern. `KafkaBrokers` default: `"kafka:19092"`.

---

### `services/posts/internal/migrate/migrate.go` (utility)

**Analog:** `services/auth/internal/migrate/migrate.go` (lines 1–44)

**Copy verbatim** with two substitutions:
1. Import path: `"github.com/dthoesen/reddit-clone/services/auth/migrations"` → `"github.com/dthoesen/reddit-clone/services/posts/migrations"`
2. Package comment: update service name from "auth" to "posts"

Everything else is identical: `iofs.New(migrationsFS, ".")`, `migrate.NewWithSourceInstance`, `m.Up()` with `ErrNoChange` swallow.

---

### `services/posts/migrations/fs.go` (utility)

**Analog:** `services/auth/migrations/fs.go` (lines 1–11)

**Copy verbatim** — only the package declaration changes from `package migrations` to `package migrations` (same package name, different import path):
```go
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
```

No other changes needed. The `//go:embed *.sql` directive picks up all `.up.sql` and `.down.sql` files in the same directory.

---

### `services/posts/migrations/000001_create_communities.up.sql` (migration, CRUD)

**Analog:** `services/auth/migrations/000001_create_users.up.sql` (lines 1–13)

**Auth analog structure to copy:**
```sql
CREATE EXTENSION IF NOT EXISTS "pgcrypto";  -- line 1: always first

CREATE TABLE IF NOT EXISTS <name> (         -- IF NOT EXISTS pattern
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    <field>     TEXT        NOT NULL UNIQUE,
    -- ...
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_<table>_<col> ON <table> (<col>);  -- index naming convention
```

**Content from RESEARCH.md Pattern 1** — three tables in one migration:
- `communities` table with `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`, `name TEXT NOT NULL UNIQUE`, `slug TEXT NOT NULL UNIQUE`, `description TEXT NOT NULL DEFAULT ''`, `creator_id UUID NOT NULL`, `member_count INT NOT NULL DEFAULT 0`, timestamps
- `community_members` table with composite PK `(community_id, user_id)`, FK to communities
- `community_moderators` table with composite PK `(community_id, user_id)`, FK to communities
- Indexes: `idx_communities_slug ON communities (slug)`, `idx_community_members_user ON community_members (user_id)`

---

### `services/posts/migrations/000002_create_posts.up.sql` (migration, CRUD)

**Content from RESEARCH.md Pattern 1:**
- `CREATE TYPE post_type AS ENUM ('text', 'link', 'image')`
- `posts` table with all fields from Pattern 1 including `hot_score REAL NOT NULL DEFAULT 0.0`
- Four composite partial indexes for feed queries (RESEARCH.md lines 348–351)

---

### `services/posts/migrations/000003_create_votes.up.sql` (migration, CRUD)

**Content from RESEARCH.md Pattern 1:**
- `CREATE TYPE vote_direction AS ENUM ('up', 'down')`
- `votes` table with composite `PRIMARY KEY (user_id, post_id)` — idempotency constraint
- `idx_votes_post ON votes (post_id)`

---

### `services/posts/internal/repository/community_repository.go` (repository, CRUD)

**Analog:** `services/auth/internal/repository/user_repository.go` (lines 1–120)

**Interface + sentinel error pattern** (lines 1–49):
```go
package repository

import (
    "context"
    "errors"
    "time"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

// ErrCommunityNotFound mirrors ErrUserNotFound pattern
var ErrCommunityNotFound = errors.New("community not found")
var ErrAlreadyMember = errors.New("already a community member")
var ErrNotMember = errors.New("not a community member")

// Community represents a community record
type Community struct {
    ID          string
    Name        string
    Slug        string
    Description string
    CreatorID   string
    MemberCount int
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// CommunityRepository defines persistence operations
type CommunityRepository interface {
    CreateCommunity(ctx context.Context, name, slug, description, creatorID string) (*Community, error)
    GetCommunity(ctx context.Context, slug string) (*Community, error)
    JoinCommunity(ctx context.Context, communityID, userID string) error
    LeaveCommunity(ctx context.Context, communityID, userID string) error
    IsMember(ctx context.Context, communityID, userID string) (bool, error)
}
```

**PostgreSQL implementation pattern** (lines 42–49 analog):
```go
type postgresCommunityRepository struct {
    pool *pgxpool.Pool
}

func NewPostgresCommunityRepository(pool *pgxpool.Pool) CommunityRepository {
    return &postgresCommunityRepository{pool: pool}
}
```

**Query method pattern** (lines 53–65 analog) — `const query`, `pool.QueryRow`, `.Scan()`, `pgx.ErrNoRows` → sentinel error:
```go
func (r *postgresCommunityRepository) GetCommunity(ctx context.Context, slug string) (*Community, error) {
    const query = `
        SELECT id, name, slug, description, creator_id, member_count, created_at, updated_at
        FROM communities
        WHERE slug = $1`

    c := &Community{}
    err := r.pool.QueryRow(ctx, query, slug).Scan(
        &c.ID, &c.Name, &c.Slug, &c.Description,
        &c.CreatorID, &c.MemberCount, &c.CreatedAt, &c.UpdatedAt,
    )
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, ErrCommunityNotFound
        }
        return nil, err
    }
    return c, nil
}
```

**Transaction pattern for CreateCommunity** — use `pool.Begin(ctx)` + `tx.Exec()` + `tx.Commit()` for the three-table atomic insert (community + member + moderator). See RESEARCH.md Code Examples section for the full `CastVote` transaction as the exact Go idiom:
```go
tx, err := r.pool.Begin(ctx)
if err != nil {
    return nil, err
}
defer tx.Rollback(ctx) //nolint:errcheck

// INSERT communities, INSERT community_members, INSERT community_moderators
// UPDATE communities SET member_count = 1 WHERE id = communityID

return tx.Commit(ctx)
```

---

### `services/posts/internal/repository/post_repository.go` (repository, CRUD)

**Analog:** `services/auth/internal/repository/user_repository.go`

**Same interface + struct + constructor + query pattern** as community_repository.go.

**Key sentinel errors:**
```go
var ErrPostNotFound = errors.New("post not found")
var ErrNotAuthor = errors.New("only the author can modify this post")
```

**Post struct** — all fields from `posts` table including `HotScore float32`, `IsDeleted bool`, `EditedAt *time.Time`.

**ListPosts query** uses `pgxpool.Pool.Query()` (not `QueryRow`) returning `pgx.Rows`:
```go
rows, err := r.pool.Query(ctx, query, args...)
if err != nil {
    return nil, err
}
defer rows.Close()

var posts []*Post
for rows.Next() {
    p := &Post{}
    if err := rows.Scan(&p.ID, /* ... */); err != nil {
        return nil, err
    }
    posts = append(posts, p)
}
return posts, rows.Err()
```

---

### `services/posts/internal/repository/vote_repository.go` (repository, CRUD)

**Analog:** `services/auth/internal/repository/user_repository.go` for structure; **RESEARCH.md Code Example (lines 831–866)** for the transaction body.

**CastVote transaction** — exact Go code from RESEARCH.md:
```go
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

---

### `services/posts/internal/service/communities_service.go` (service, request-response)

**Analog:** `services/auth/internal/service/auth_service.go` (lines 1–253)

**Service struct pattern** (lines 38–63):
```go
type CommunitiesServer struct {
    communitiesv1.UnimplementedCommunitiesServiceServer  // embed Unimplemented
    repo     repository.CommunityRepository
    producer *events.EventProducer
    logger   *zap.Logger
    validate *validator.Validate
}

func NewCommunitiesServer(
    repo repository.CommunityRepository,
    producer *events.EventProducer,
    logger *zap.Logger,
) *CommunitiesServer {
    return &CommunitiesServer{
        repo:     repo,
        producer: producer,
        logger:   logger,
        validate: validator.New(),
    }
}
```

**Input validation struct pattern** (lines 65–76 analog):
```go
type createCommunityInput struct {
    Name        string `validate:"required,min=3,max=21,alphanum"`
    Description string `validate:"max=500"`
}
```

**RPC method pattern** (lines 80–116 analog) — validate → repo call → Kafka event → return:
```go
func (s *CommunitiesServer) CreateCommunity(ctx context.Context, req *communitiesv1.CreateCommunityRequest) (*communitiesv1.CreateCommunityResponse, error) {
    // 1. Extract user ID from metadata (see Shared Patterns: X-User-ID)
    userID, err := extractUserID(ctx)
    if err != nil {
        return nil, err
    }

    // 2. Validate input
    inp := createCommunityInput{Name: req.GetName(), Description: req.GetDescription()}
    if err := s.validate.Struct(inp); err != nil {
        s.logger.Warn("createCommunity validation failed", zap.Error(err))
        return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
    }

    // 3. Persist
    community, err := s.repo.CreateCommunity(ctx, inp.Name, slugify(inp.Name), inp.Description, userID)
    if err != nil {
        // map duplicate to AlreadyExists — same pattern as auth Register
        return nil, status.Error(codes.AlreadyExists, "community name already taken")
    }

    // 4. Fire-and-forget Kafka event (never block RPC on Kafka)
    go s.producer.Produce(ctx, "posts.events", community.ID, map[string]any{
        "type": "community.created",
        "id":   community.ID,
    })

    s.logger.Info("community created", zap.String("community_id", community.ID), zap.String("user_id", userID))
    return &communitiesv1.CreateCommunityResponse{Community: toProto(community)}, nil
}
```

**Error mapping convention** — mirror auth service exactly:
- Duplicate name → `codes.AlreadyExists`
- Not found → `codes.NotFound`
- Missing X-User-ID → `codes.Unauthenticated`
- Wrong owner → `codes.PermissionDenied`
- Internal → `codes.Internal`

---

### `services/posts/internal/service/posts_service.go` (service, request-response)

**Analog:** `services/auth/internal/service/auth_service.go`

**PostsServer struct** — same pattern as CommunitiesServer: embed `UnimplementedPostsServiceServer`, inject `postRepo repository.PostRepository`, `communityRepo repository.CommunityRepository`, `producer *events.EventProducer`, `logger *zap.Logger`, `validate *validator.Validate`.

**Image post guard** (RESEARCH.md Open Question 3 resolution):
```go
if req.GetPostType() == postsv1.PostType_IMAGE {
    return nil, status.Error(codes.Unimplemented, "image post upload is not available in this version")
}
```

**Author check pattern** for UpdatePost/DeletePost:
```go
if post.AuthorID != userID {
    return nil, status.Error(codes.PermissionDenied, "only the author can edit this post")
}
```

**Soft delete pattern** — set `is_deleted = true` in repo, do NOT physically delete the row.

---

### `services/posts/internal/service/votes_service.go` (service, request-response)

**Analog:** `services/auth/internal/service/auth_service.go`

**VotesServer struct** — embed `UnimplementedVotesServiceServer`, inject `postRepo`, `voteRepo`, `producer`, `logger`.

**Hot score computation** — call before repository (RESEARCH.md Pattern 2 Go implementation):
```go
func computeHotScore(score int, createdAt time.Time) float64 {
    epoch := createdAt.Unix() - 1134028003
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

---

### `services/posts/internal/repository/*_test.go` (test, CRUD)

**Analog:** `services/auth/internal/repository/user_repository_test.go` (lines 1–124)

**Build tag** (line 1): `//go:build integration` — all repository tests are integration tests.

**TestMain pattern** (lines 27–79) — copy verbatim with these substitutions:
- Container DB: `postgres.WithDatabase("posts_db")` (not `"auth_db"`)
- `migrationsDir` path: `filepath.Join(filepath.Dir(thisFile), "..", "..", "migrations")` — same relative path
- `testPool` variable: `var testPool *pgxpool.Pool` at package level

**Individual test pattern** (lines 81–88):
```go
func TestCreateCommunity(t *testing.T) {
    ctx := context.Background()
    repo := repository.NewPostgresCommunityRepository(testPool)

    community, err := repo.CreateCommunity(ctx, "golang", "golang", "Go programming", "user-uuid-123")
    require.NoError(t, err)
    assert.NotEmpty(t, community.ID)
}
```

---

### `services/posts/internal/service/*_test.go` (test, request-response)

**Analog:** `services/auth/internal/service/auth_service_test.go` (lines 1–400)

**Mock pattern** (lines 23–67) — define mock structs implementing each repository interface:
```go
type mockCommunityRepository struct {
    mock.Mock
}

func (m *mockCommunityRepository) CreateCommunity(ctx context.Context, name, slug, description, creatorID string) (*repository.Community, error) {
    args := m.Called(ctx, name, slug, description, creatorID)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*repository.Community), args.Error(1)
}
// ... implement remaining interface methods
```

**Test helper** (lines 73–76 analog):
```go
func newTestCommunitiesServer(repo repository.CommunityRepository, producer *events.MockProducer) *service.CommunitiesServer {
    logger, _ := zap.NewDevelopment()
    return service.NewCommunitiesServer(repo, producer, logger)
}
```

**Test assertion pattern** (lines 80–98): `repoMock.On(...)`, call method, `require.NoError`, assert response fields, `repoMock.AssertCalled`.

**gRPC status code assertion pattern** (lines 113–116):
```go
require.Error(t, err)
assert.Equal(t, codes.AlreadyExists, status.Code(err))
```

---

### `services/posts/internal/events/producer.go` (utility, event-driven)

**No codebase analog** — use RESEARCH.md Pattern 5 directly (lines 525–579).

This file is fully specified in RESEARCH.md. Key points:
- Package: `package events`
- Struct: `EventProducer` wrapping `*kafka.Writer` + `*zap.Logger`
- Constructor: `NewEventProducer(brokers []string, logger *zap.Logger) *EventProducer`
- `Produce(ctx, topic, key string, payload any)` — logs errors, never returns them
- `Close() error` — delegates to `writer.Close()`
- Kafka writer config: `kafka.TCP(brokers...)`, `&kafka.LeastBytes{}`, `kafka.RequireOne`, `MaxAttempts: 3`

---

### `proto/communities/v1/communities.proto` (proto, request-response)

**Analog:** `proto/auth/v1/auth.proto` (lines 1–94)

**File header pattern** (lines 1–7):
```protobuf
syntax = "proto3";

package communities.v1;

import "google/api/annotations.proto";

option go_package = "github.com/dthoesen/reddit-clone/gen/go/communities/v1;communitiesv1";
```

**Service + HTTP annotation pattern** (lines 63–94):
```protobuf
service CommunitiesService {
  rpc CreateCommunity(CreateCommunityRequest) returns (CreateCommunityResponse) {
    option (google.api.http) = {
      post: "/api/communities"
      body: "*"
    };
  }
  rpc GetCommunity(GetCommunityRequest) returns (GetCommunityResponse) {
    option (google.api.http) = { get: "/api/communities/{slug}" };
  }
  rpc JoinCommunity(JoinCommunityRequest) returns (JoinCommunityResponse) {
    option (google.api.http) = {
      post: "/api/communities/{community_id}/join"
      body: "*"
    };
  }
  rpc LeaveCommunity(LeaveCommunityRequest) returns (LeaveCommunityResponse) {
    option (google.api.http) = { delete: "/api/communities/{community_id}/leave" };
  }
}
```

---

### `proto/posts/v1/posts.proto` (proto, request-response)

**Analog:** `proto/auth/v1/auth.proto`

**File header** — same structure, different package/go_package:
```protobuf
syntax = "proto3";

package posts.v1;

import "google/api/annotations.proto";

option go_package = "github.com/dthoesen/reddit-clone/gen/go/posts/v1;postsv1";
```

**Enums before messages** (no analog in auth; use RESEARCH.md Pattern 8):
```protobuf
enum SortOrder    { HOT = 0; NEW = 1; TOP = 2; }
enum TimeFilter   { ALL = 0; DAY = 1; WEEK = 2; MONTH = 3; YEAR = 4; }
enum VoteDirection { NONE = 0; UP = 1; DOWN = 2; }
enum PostType     { TEXT = 0; LINK = 1; IMAGE = 2; }
```

**Two services in one proto file** — PostsService + VotesService — per RESEARCH.md Pattern 8 decision.

---

### `services/posts/Dockerfile` (config)

**Analog:** `services/auth/Dockerfile` (lines 1–38)

**Copy verbatim** with four substitutions:
1. Line 10: `COPY services/auth/go.mod services/auth/go.sum ./services/auth/` → `COPY services/posts/go.mod services/posts/go.sum ./services/posts/`
2. Line 16: `cd services/auth && go mod download` → `cd services/posts && go mod download`
3. Line 19: `COPY services/auth/ ./services/auth/` → `COPY services/posts/ ./services/posts/`
4. Lines 22–23: `cd services/auth && CGO_ENABLED=0 GOOS=linux go build -trimpath -o /auth-server ./cmd/server` → `cd services/posts && CGO_ENABLED=0 GOOS=linux go build -trimpath -o /posts-server ./cmd/server`
5. Line 34: `COPY --from=builder /auth-server /auth-server` → `COPY --from=builder /posts-server /posts-server`
6. Line 36: `EXPOSE 50051 8080` → `EXPOSE 50052 8080`
7. Line 38: `ENTRYPOINT ["/auth-server"]` → `ENTRYPOINT ["/posts-server"]`

Runtime stage (`debian:bookworm-slim` + `curl ca-certificates`) is identical — copy without change.

---

### `services/posts/go.mod` (config)

**Analog:** `services/auth/go.mod` (lines 1–78)

**Module declaration:**
```
module github.com/dthoesen/reddit-clone/services/posts

go 1.26.3
```

**New dependencies vs auth** — add `segmentio/kafka-go` to the require block; remove `golang-jwt/jwt/v5` (posts service must NOT import JWT per RESEARCH.md Forbidden Patterns):
```
github.com/segmentio/kafka-go v0.4.51
```

All other dependencies from auth `go.mod` carry forward (grpc, pgx/v5, migrate, redis, zap, validator, testify, testcontainers).

---

### `go.work` (config, modification)

**Analog:** `go.work` lines 1–6 — add one `use` directive:
```
go 1.26.3

use (
    .
    ./services/auth
    ./services/posts   // ADD THIS LINE
)
```

---

### `docker-compose.yml` (config, modification)

**Analog:** `docker-compose.yml` auth-service block (lines 203–232)

**Add `posts-service` block after the auth-service block:**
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

**Key differences from auth-service block:**
- No `JWT_SECRET` env var
- Adds `KAFKA_BROKERS: "kafka:19092"` (auth service has no Kafka)
- `depends_on` includes `kafka` (auth does not depend on Kafka)
- Ports: `50052:50052` and `8082:8080`
- Traefik rule covers three path prefixes

---

### `Makefile` (config, modification)

**Analog:** `Makefile` auth targets (lines 12–20)

**Add posts targets mirroring auth targets exactly:**
```makefile
build-posts: ## Build posts service Docker image
	docker compose build posts-service

test-posts: ## Run posts service tests (unit only, no Docker required)
	cd services/posts && go test ./internal/... -count=1

test-posts-integration: ## Run posts service integration tests (requires Docker)
	cd services/posts && go test ./internal/... -tags=integration -count=1
```

Also update `.PHONY` line to include `build-posts test-posts test-posts-integration`.

---

## Shared Patterns

### X-User-ID Header Extraction
**Source:** RESEARCH.md Pattern 6 (no codebase analog yet — first use in posts service)
**Apply to:** All service files that handle write RPCs (`communities_service.go`, `posts_service.go`, `votes_service.go`)
**Place in:** A shared `internal/service/auth.go` helper file or inline in each service file

```go
// extractUserID reads X-User-ID from incoming gRPC metadata.
// The grpc-gateway ServeMux must be configured with WithIncomingHeaderMatcher
// to forward this header — see main.go.
import (
    "context"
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
    if len(values) == 0 || values[0] == "" {
        return "", status.Error(codes.Unauthenticated, "x-user-id header is required")
    }
    return values[0], nil
}
```

**Public RPCs that must NOT call `extractUserID`:** `GetCommunity`, `GetPost`, `ListPosts` — these are guest-accessible.

### gRPC Error Codes
**Source:** `services/auth/internal/service/auth_service.go` (lines 87–116 and 130–144)
**Apply to:** All service files

```go
import (
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

// Pattern: return nil, status.Error(codes.X, "message")
// Not found:         codes.NotFound
// Auth failure:      codes.Unauthenticated
// Duplicate:         codes.AlreadyExists
// Bad input:         codes.InvalidArgument  (use status.Errorf for validator errors)
// Caller not owner:  codes.PermissionDenied
// Internal error:    codes.Internal
// Phase-deferred:    codes.Unimplemented
```

### Structured Logging
**Source:** `services/auth/internal/service/auth_service.go` (lines 87–88, 99–100, 111, 166)
**Apply to:** All service files

```go
// Pattern used throughout auth service:
s.logger.Warn("operation validation failed", zap.Error(err))  // validation failures
s.logger.Error("db operation failed", zap.Error(err))          // infrastructure errors
s.logger.Info("entity created",
    zap.String("entity_id", id),
    zap.String("user_id", userID))                              // success events
```

### Validation
**Source:** `services/auth/internal/service/auth_service.go` (lines 14, 44–47, 65–76, 81–89)
**Apply to:** All service files with write RPCs

```go
// Constructor: s.validate = validator.New()
// Input struct with validate tags:
type createPostInput struct {
    Title       string `validate:"required,max=300"`
    CommunityID string `validate:"required"`
}
// Usage:
if err := s.validate.Struct(inp); err != nil {
    s.logger.Warn("validation failed", zap.Error(err))
    return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
}
```

### pgxpool DSN Conversion
**Source:** `services/auth/cmd/server/main.go` (lines 55–56)
**Apply to:** `services/posts/cmd/server/main.go`

```go
// golang-migrate uses pgx5:// scheme; pgxpool.New requires postgres://
poolDSN := strings.Replace(cfg.DBUrl, "pgx5://", "postgres://", 1)
```

### TestMain testcontainers Pattern
**Source:** `services/auth/internal/repository/user_repository_test.go` (lines 27–79)
**Apply to:** All `*_repository_test.go` files in posts service

The pattern is identical. Only the database name changes (`"posts_db"` instead of `"auth_db"`). The migrations path `filepath.Join(filepath.Dir(thisFile), "..", "..", "migrations")` is the same relative structure.

---

## No Analog Found

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `services/posts/internal/events/producer.go` | utility | event-driven | No Kafka producer exists anywhere in the codebase yet. Use RESEARCH.md Pattern 5 (lines 525–579) directly — it is fully specified. |

---

## Metadata

**Analog search scope:** `services/auth/`, `proto/auth/`, `docker-compose.yml`, `go.work`, `Makefile`, `buf.yaml`, `buf.gen.yaml`
**Files scanned:** 15 source files read directly
**Pattern extraction date:** 2026-05-09

**Confidence notes:**
- All auth service analogs: verified from direct file reads — HIGH
- Docker Compose pattern: verified from direct file read — HIGH
- `WithIncomingHeaderMatcher` pattern: from RESEARCH.md (ASSUMED — no codebase analog yet); this is the first service that forwards custom headers through grpc-gateway — MEDIUM
- Kafka producer: RESEARCH.md Pattern 5 cites Context7 /segmentio/kafka-go — HIGH for the Writer API, MEDIUM for the exact config values
