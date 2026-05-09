# Phase 4: Comments Service + User Profiles - Pattern Map

**Mapped:** 2026-05-09
**Files analyzed:** 18 new/modified files
**Analogs found:** 18 / 18

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `services/posts/migrations/000004_create_comments.up.sql` | migration | CRUD | `services/posts/migrations/000002_create_posts.up.sql` | exact |
| `services/posts/migrations/000004_create_comments.down.sql` | migration | CRUD | `services/posts/migrations/000002_create_posts.up.sql` | exact |
| `services/posts/migrations/000005_create_comment_votes.up.sql` | migration | CRUD | `services/posts/migrations/000003_create_votes.up.sql` | exact |
| `services/posts/migrations/000005_create_comment_votes.down.sql` | migration | CRUD | `services/posts/migrations/000003_create_votes.up.sql` | exact |
| `proto/comments/v1/comments.proto` | proto contract | request-response | `proto/posts/v1/posts.proto` | role-match |
| `services/posts/internal/repository/comment_repository.go` | repository | CRUD | `services/posts/internal/repository/post_repository.go` | exact |
| `services/posts/internal/repository/comment_repository_test.go` | test | CRUD | `services/posts/internal/repository/vote_repository_test.go` | exact |
| `services/posts/internal/repository/comment_vote_repository.go` | repository | CRUD | `services/posts/internal/repository/vote_repository.go` | exact |
| `services/posts/internal/repository/comment_vote_repository_test.go` | test | CRUD | `services/posts/internal/repository/vote_repository_test.go` | exact |
| `services/posts/internal/service/comments_service.go` | service | request-response | `services/posts/internal/service/posts_service.go` | exact |
| `services/posts/internal/service/comments_service_test.go` | test | request-response | `services/posts/internal/service/votes_service_test.go` | exact |
| `services/posts/internal/service/comment_votes_service.go` | service | request-response | `services/posts/internal/service/votes_service.go` | exact |
| `services/posts/internal/service/comment_votes_service_test.go` | test | request-response | `services/posts/internal/service/votes_service_test.go` | exact |
| `services/posts/internal/service/profiles_service.go` | service | request-response | `services/posts/internal/service/posts_service.go` | role-match |
| `services/posts/internal/service/profiles_service_test.go` | test | request-response | `services/posts/internal/service/posts_service_test.go` | role-match |
| `services/posts/cmd/server/main.go` | config/entrypoint | request-response | `services/posts/cmd/server/main.go` (self — additive) | exact |
| `gen/go/comments/v1/` (generated) | generated code | request-response | `gen/go/posts/v1/` | exact |

---

## Pattern Assignments

### `services/posts/migrations/000004_create_comments.up.sql` (migration, CRUD)

**Analog:** `services/posts/migrations/000002_create_posts.up.sql`

**Schema pattern** (lines 1-27 of analog):
```sql
CREATE TYPE post_type AS ENUM ('text', 'link', 'image');

CREATE TABLE IF NOT EXISTS posts (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    community_id UUID        NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    author_id    UUID        NOT NULL,
    title        TEXT        NOT NULL CHECK (char_length(title) <= 300),
    body         TEXT,
    upvotes      INT         NOT NULL DEFAULT 0,
    downvotes    INT         NOT NULL DEFAULT 0,
    score        INT         NOT NULL DEFAULT 0,
    hot_score    REAL        NOT NULL DEFAULT 0.0,
    is_deleted   BOOLEAN     NOT NULL DEFAULT false,
    is_removed   BOOLEAN     NOT NULL DEFAULT false,
    edited_at    TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

**Index pattern** (lines 23-27 of analog) — partial indexes with `WHERE NOT is_deleted`:
```sql
CREATE INDEX idx_posts_community_hot  ON posts (community_id, hot_score DESC, id DESC)  WHERE NOT is_deleted;
CREATE INDEX idx_posts_community_new  ON posts (community_id, created_at DESC, id DESC) WHERE NOT is_deleted;
CREATE INDEX idx_posts_community_top  ON posts (community_id, score DESC, id DESC)       WHERE NOT is_deleted;
CREATE INDEX idx_posts_author         ON posts (author_id);
```

**Adaptation notes:**
- Replace `hot_score` with `best_score REAL NOT NULL DEFAULT 0.0` AND add `controversial_score REAL NOT NULL DEFAULT 0.0` (pre-computed per D-06).
- Add `parent_comment_id UUID REFERENCES comments(id) ON DELETE CASCADE` (nullable — NULL = top-level comment).
- Add `depth INT NOT NULL DEFAULT 0` — stored at insert time; depth guard `WHERE c.depth < 8` in CTE.
- Add `post_id UUID NOT NULL REFERENCES posts(id) ON DELETE CASCADE`.
- Body max length: `CHECK (char_length(body) <= 10000)`.
- Four sort indexes: `best_score DESC`, `created_at DESC`, `score DESC`, `controversial_score DESC` — all on `(post_id, parent_comment_id, sort_col, id DESC) WHERE NOT is_deleted`.
- One author index: `idx_comments_author ON comments (author_id)`.
- Do NOT redefine the `vote_direction` ENUM (already in migration 000003, same DB).

---

### `services/posts/migrations/000004_create_comments.down.sql` (migration, CRUD)

**Analog:** Any `*.down.sql` file in the migrations directory.

**Pattern:**
```sql
DROP TABLE IF EXISTS comments;
```
No type drops — `vote_direction` was not created in this migration.

---

### `services/posts/migrations/000005_create_comment_votes.up.sql` (migration, CRUD)

**Analog:** `services/posts/migrations/000003_create_votes.up.sql`

**Full analog** (lines 1-12):
```sql
CREATE TYPE vote_direction AS ENUM ('up', 'down');

CREATE TABLE IF NOT EXISTS votes (
    user_id    UUID           NOT NULL,
    post_id    UUID           NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    direction  vote_direction NOT NULL,
    created_at TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ    NOT NULL DEFAULT now(),
    PRIMARY KEY  (user_id, post_id)
);

CREATE INDEX idx_votes_post ON votes (post_id);
```

**Adaptation notes:**
- Replace `post_id UUID REFERENCES posts(id)` with `comment_id UUID REFERENCES comments(id) ON DELETE CASCADE`.
- Do NOT include `CREATE TYPE vote_direction` — the ENUM already exists in the DB from migration 000003. Including it will error: `ERROR: type "vote_direction" already exists`.
- Keep `PRIMARY KEY (user_id, comment_id)` — composite PK provides DB-level vote idempotency.
- Keep `CREATE INDEX idx_comment_votes_comment ON comment_votes (comment_id)`.

---

### `services/posts/migrations/000005_create_comment_votes.down.sql` (migration, CRUD)

**Pattern:**
```sql
DROP TABLE IF EXISTS comment_votes;
```
Do NOT drop `vote_direction` — it is owned by migration 000003 and its down.sql.

---

### `proto/comments/v1/comments.proto` (proto contract, request-response)

**Analog:** `proto/posts/v1/posts.proto`

**Header pattern** (lines 1-8 of analog):
```protobuf
syntax = "proto3";

package posts.v1;

import "google/api/annotations.proto";
import "google/protobuf/timestamp.proto";

option go_package = "github.com/dthoesen/reddit-clone/gen/go/posts/v1;postsv1";
```

**Adaptation:** Use `package comments.v1` and `go_package = "github.com/dthoesen/reddit-clone/gen/go/comments/v1;commentsv1"`.

**Enum pattern** (lines 11-40 of analog) — prefix-named enums with UNSPECIFIED zero value:
```protobuf
enum SortOrder {
  SORT_ORDER_UNSPECIFIED = 0;
  SORT_ORDER_HOT         = 1;
  SORT_ORDER_NEW         = 2;
  SORT_ORDER_TOP         = 3;
}

enum VoteDirection {
  VOTE_DIRECTION_UNSPECIFIED = 0;
  VOTE_DIRECTION_UP          = 1;
  VOTE_DIRECTION_DOWN        = 2;
}
```

**Adaptation:** Define a `CommentSortOrder` enum with values `UNSPECIFIED/BEST/NEW/TOP/CONTROVERSIAL`. Redefine `VoteDirection` (do not import from posts.proto to avoid coupling — identical values, new local declaration).

**Message pattern** (lines 43-58 of analog) — scalar fields then optional Timestamp fields last:
```protobuf
message Post {
  string    id           = 1;
  string    community_id = 2;
  string    author_id    = 3;
  string    title        = 4;
  string    body         = 5;
  int32     upvotes      = 8;
  int32     downvotes    = 9;
  int32     score        = 10;
  float     hot_score    = 11;
  bool      is_deleted   = 12;
  google.protobuf.Timestamp edited_at  = 13;
  google.protobuf.Timestamp created_at = 14;
}
```

**Service + HTTP annotation pattern** (lines 129-161 of analog):
```protobuf
service PostsService {
  rpc CreatePost(CreatePostRequest) returns (CreatePostResponse) {
    option (google.api.http) = {
      post: "/api/posts"
      body: "*"
    };
  }

  rpc GetPost(GetPostRequest) returns (GetPostResponse) {
    option (google.api.http) = {
      get: "/api/posts/{post_id}"
    };
  }

  rpc DeletePost(DeletePostRequest) returns (DeletePostResponse) {
    option (google.api.http) = {
      delete: "/api/posts/{post_id}"
    };
  }
}
```

**Adaptation:** Three services in the file: `CommentsService`, `CommentVotesService`, `ProfilesService`. HTTP URL paths: `/api/posts/{post_id}/comments`, `/api/comments/{comment_id}`, `/api/comments/{comment_id}/vote`, `/api/users/{user_id}/profile`, etc.

---

### `services/posts/internal/repository/comment_repository.go` (repository, CRUD)

**Analog:** `services/posts/internal/repository/post_repository.go`

**Package header + imports** (lines 1-10 of analog):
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

**Sentinel error + domain struct pattern** (lines 13-32 of analog):
```go
var ErrPostNotFound = errors.New("post not found")

type Post struct {
    ID          string
    CommunityID string
    AuthorID    string
    Title       string
    Body        *string
    Upvotes     int
    Downvotes   int
    Score       int
    HotScore    float64
    IsDeleted   bool
    EditedAt    *time.Time
    CreatedAt   time.Time
    UpdatedAt   time.Time
}
```

**Interface pattern** (lines 35-60 of analog):
```go
type PostRepository interface {
    CreatePost(ctx context.Context, communityID, authorID, title string, body, url *string, postType string) (*Post, error)
    GetPost(ctx context.Context, postID string) (*Post, error)
    UpdatePost(ctx context.Context, postID, title string, body *string) (*Post, error)
    DeletePost(ctx context.Context, postID string) error
    ListPosts(ctx context.Context, communityID string, sort string, timeFilter string, cursorValue string, cursorID string, limit int) ([]*Post, error)
}
```

**Concrete struct + constructor pattern** (lines 62-70 of analog):
```go
type postgresPostRepository struct {
    pool *pgxpool.Pool
}

func NewPostgresPostRepository(pool *pgxpool.Pool) PostRepository {
    return &postgresPostRepository{pool: pool}
}
```

**Column constant + scanRow helper pattern** (lines 72-96 of analog):
```go
func scanPost(row pgx.Row) (*Post, error) {
    p := &Post{}
    err := row.Scan(
        &p.ID,
        &p.CommunityID,
        // ... all fields
    )
    if err != nil {
        return nil, err
    }
    return p, nil
}

const postColumns = `id, community_id, author_id, title, body, url, post_type,
    upvotes, downvotes, score, hot_score, is_deleted, edited_at, created_at, updated_at`
```

**RETURNING pattern for Insert** (lines 103-113 of analog):
```go
const query = `
    INSERT INTO posts (community_id, author_id, title, body, url, post_type)
    VALUES ($1, $2, $3, $4, $5, $6)
    RETURNING ` + postColumns

p, err := scanPost(r.pool.QueryRow(ctx, query, communityID, authorID, title, body, url, postType))
```

**ErrNoRows → sentinel pattern** (lines 119-133 of analog):
```go
err := r.pool.QueryRow(ctx, query, postID).Scan(...)
if err != nil {
    if errors.Is(err, pgx.ErrNoRows) {
        return nil, ErrPostNotFound
    }
    return nil, err
}
```

**Soft-delete pattern** (lines 158-162 of analog):
```go
const query = `UPDATE posts SET is_deleted = true, updated_at = now() WHERE id = $1`
_, err := r.pool.Exec(ctx, query, postID)
return err
```

**rows.Next scan loop pattern** (lines 280-312 of analog):
```go
rows, err := r.pool.Query(ctx, query, args...)
if err != nil {
    return nil, err
}
defer rows.Close()

var posts []*Post
for rows.Next() {
    p := &Post{}
    if err := rows.Scan(&p.ID, &p.CommunityID /* ... */); err != nil {
        return nil, err
    }
    posts = append(posts, p)
}
if err := rows.Err(); err != nil {
    return nil, err
}
return posts, nil
```

**Adaptation notes for CommentsRepository:**
- `Comment` struct includes: `ID, PostID, ParentCommentID *string, AuthorID, Body string, Upvotes, Downvotes, Score int, BestScore, ControversialScore float64, Depth int, IsDeleted, IsRemoved bool, EditedAt *time.Time, CreatedAt, UpdatedAt time.Time`.
- `GetCommentTree` uses `WITH RECURSIVE` CTE — returns `[]*Comment` (flat list, no tree assembly in Go).
- `CreateComment` fetches parent depth first, then inserts with `depth = parent.depth + 1`; service validates depth <= 8 before calling.
- `ListUserComments` uses keyset cursor pagination identical to `ListPosts` (created_at DESC, id DESC).

---

### `services/posts/internal/repository/comment_vote_repository.go` (repository, CRUD)

**Analog:** `services/posts/internal/repository/vote_repository.go`

**Full analog** (lines 1-123):

**Sentinel error + domain struct** (lines 12-18 of analog):
```go
var ErrVoteNotFound = errors.New("vote not found")

type Vote struct {
    UserID    string
    PostID    string
    Direction string // "up" or "down"
}
```

**Interface** (lines 22-32 of analog):
```go
type VoteRepository interface {
    CastVote(ctx context.Context, userID, postID, direction string, hotScore float64) error
    GetVote(ctx context.Context, userID, postID string) (*Vote, error)
    RemoveVote(ctx context.Context, userID, postID string, hotScore float64) error
}
```

**recountQuery constant** (lines 47-56 of analog) — atomically updates score columns from vote counts:
```go
const recountQuery = `
    UPDATE posts SET
        upvotes   = (SELECT COUNT(*) FROM votes WHERE post_id = $1 AND direction = 'up'),
        downvotes = (SELECT COUNT(*) FROM votes WHERE post_id = $1 AND direction = 'down'),
        score     = (SELECT COUNT(*) FILTER (WHERE direction = 'up') -
                             COUNT(*) FILTER (WHERE direction = 'down')
                     FROM votes WHERE post_id = $1),
        hot_score  = $2,
        updated_at = now()
    WHERE id = $1`
```

**Transaction pattern for CastVote** (lines 61-85 of analog):
```go
func (r *postgresVoteRepository) CastVote(ctx context.Context, userID, postID, direction string, hotScore float64) error {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return err
    }
    defer tx.Rollback(ctx) //nolint:errcheck

    const upsertQuery = `
        INSERT INTO votes (user_id, post_id, direction, updated_at)
        VALUES ($1, $2, $3, now())
        ON CONFLICT (user_id, post_id)
        DO UPDATE SET direction = EXCLUDED.direction, updated_at = now()`

    if _, err := tx.Exec(ctx, upsertQuery, userID, postID, direction); err != nil {
        return err
    }

    if _, err := tx.Exec(ctx, recountQuery, postID, hotScore); err != nil {
        return err
    }

    return tx.Commit(ctx)
}
```

**Adaptation notes for CommentVoteRepository:**
- Replace `postID` with `commentID` throughout.
- Replace table names `votes` → `comment_votes`, `post_id` → `comment_id`.
- Replace `hotScore float64` parameter with `bestScore, controversialScore float64` — the recount query sets both `best_score` and `controversial_score` columns.
- The recount constant follows the exact same pattern but targets the `comments` table, updating `upvotes`, `downvotes`, `score`, `best_score`, `controversial_score`, `updated_at`.
- `ErrCommentVoteNotFound` replaces `ErrVoteNotFound`.
- `CommentVote` struct has `UserID, CommentID, Direction string`.

---

### `services/posts/internal/service/comments_service.go` (service, request-response)

**Analog:** `services/posts/internal/service/posts_service.go`

**Imports + struct pattern** (lines 1-35 of analog):
```go
package service

import (
    "context"

    postsv1 "github.com/dthoesen/reddit-clone/gen/go/posts/v1"
    "github.com/dthoesen/reddit-clone/services/posts/internal/events"
    "github.com/dthoesen/reddit-clone/services/posts/internal/repository"
    "github.com/go-playground/validator/v10"
    "go.uber.org/zap"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
    "google.golang.org/protobuf/types/known/timestamppb"
)

type PostsServer struct {
    postsv1.UnimplementedPostsServiceServer
    postRepo      repository.PostRepository
    communityRepo repository.CommunityRepository
    producer      *events.EventProducer
    logger        *zap.Logger
    validate      *validator.Validate
}

func NewPostsServer(postRepo repository.PostRepository, communityRepo repository.CommunityRepository, producer *events.EventProducer, logger *zap.Logger) *PostsServer {
    return &PostsServer{
        postRepo:      postRepo,
        communityRepo: communityRepo,
        producer:      producer,
        logger:        logger,
        validate:      validator.New(),
    }
}
```

**Validation input struct pattern** (lines 37-40 of analog):
```go
type createPostInput struct {
    Title       string `validate:"required,max=300"`
    CommunityID string `validate:"required"`
}
```

**Author check + PermissionDenied pattern** (lines 263-270 of analog):
```go
if existing.AuthorID != userID {
    return nil, status.Error(codes.PermissionDenied, "only the author can edit this post")
}
```

**Kafka produce pattern** (lines 106-112 of analog):
```go
s.producer.Produce(ctx, "posts.events", post.ID, map[string]any{
    "type":         "post.created",
    "post_id":      post.ID,
    "community_id": post.CommunityID,
    "author_id":    post.AuthorID,
    "title":        post.Title,
})
```

**Soft-delete masking pattern** (lines 143-147 of analog):
```go
if post.IsDeleted {
    protoPost.Title = "[deleted]"
    protoPost.Body = "[deleted]"
    protoPost.Url = ""
}
```

**postToProto pattern** (lines 343-380 of analog) — struct build with nil-pointer optional fields:
```go
func postToProto(p *repository.Post) *postsv1.Post {
    proto := &postsv1.Post{
        Id:        p.ID,
        AuthorId:  p.AuthorID,
        Upvotes:   int32(p.Upvotes),
        HotScore:  float32(p.HotScore),
        IsDeleted: p.IsDeleted,
        CreatedAt: timestamppb.New(p.CreatedAt),
    }
    if p.Body != nil {
        proto.Body = *p.Body
    }
    if p.EditedAt != nil {
        proto.EditedAt = timestamppb.New(*p.EditedAt)
    }
    return proto
}
```

**Adaptation notes for CommentsServer:**
- Import `commentsv1 "github.com/dthoesen/reddit-clone/gen/go/comments/v1"`.
- Embed `commentsv1.UnimplementedCommentsServiceServer`.
- Fields: `commentRepo repository.CommentsRepository`, `producer *events.EventProducer`, `logger *zap.Logger`, `validate *validator.Validate`.
- `CreateComment` validates `body` (required, max=10000), `post_id` (required); depth check `parent.Depth + 1 <= 8`.
- `DeleteComment` uses soft-delete (sets `is_deleted = true`); do NOT prune children.
- Kafka topics for comment events: `"comment.created"` and `"comment.deleted"` (synchronous `s.producer.Produce(...)`, no goroutine — per RESEARCH.md anti-pattern note).
- `commentToProto` uses `timestamppb.New()` for `EditedAt` (nullable) and `CreatedAt`.
- Deleted comment masking: replace `Body = "[deleted]"` and `AuthorId = ""` — but include in flat list response (do NOT omit).

---

### `services/posts/internal/service/comment_votes_service.go` (service, request-response)

**Analog:** `services/posts/internal/service/votes_service.go`

**Struct + constructor pattern** (lines 17-33 of analog):
```go
type VotesServer struct {
    postsv1.UnimplementedVotesServiceServer
    voteRepo repository.VoteRepository
    postRepo repository.PostRepository
    producer *events.EventProducer
    logger   *zap.Logger
}

func NewVotesServer(voteRepo repository.VoteRepository, postRepo repository.PostRepository, producer *events.EventProducer, logger *zap.Logger) *VotesServer {
    return &VotesServer{
        voteRepo: voteRepo,
        postRepo: postRepo,
        producer: producer,
        logger:   logger,
    }
}
```

**CastVote handler full pattern** (lines 39-137 of analog) — extractUserID, fetch entity, direction-NONE removes vote, estimate score for precomputed sort column, upsert vote, fire Kafka:
```go
func (s *VotesServer) CastVote(ctx context.Context, req *postsv1.CastVoteRequest) (*postsv1.CastVoteResponse, error) {
    userID, err := extractUserID(ctx)
    if err != nil {
        return nil, err
    }
    if req.GetPostId() == "" {
        return nil, status.Error(codes.InvalidArgument, "post_id is required")
    }
    post, err := s.postRepo.GetPost(ctx, req.GetPostId())
    if err != nil {
        if errors.Is(err, repository.ErrPostNotFound) {
            return nil, status.Error(codes.NotFound, "post not found")
        }
        s.logger.Error("get post for vote failed", ...)
        return nil, status.Error(codes.Internal, "failed to get post")
    }
    if post.IsDeleted {
        return nil, status.Error(codes.NotFound, "post not found")
    }
    // ... direction NONE path, direction cast path
    // score recompute via computeHotScore()
    // voteRepo.CastVote(ctx, userID, postID, direction, hotScore)
    // go s.producer.Produce(ctx, "votes.events", ...)
}
```

**computeHotScore / computeBestScore location** (lines 164-187 of analog) — standalone function in same file:
```go
func computeHotScore(score int, createdAt interface{ Unix() int64 }) float64 {
    // ... Reddit hot algorithm
    return math.Round(raw*1e7) / 1e7
}
```

**voteDirectionToString / voteDirectionFromString helpers** (lines 190-207 of analog):
```go
func voteDirectionToString(d postsv1.VoteDirection) string {
    if d == postsv1.VoteDirection_VOTE_DIRECTION_UP {
        return "up"
    }
    return "down"
}

func voteDirectionFromString(d string) postsv1.VoteDirection {
    switch d {
    case "up":
        return postsv1.VoteDirection_VOTE_DIRECTION_UP
    // ...
    }
}
```

**Adaptation notes for CommentVotesServer:**
- Embed `commentsv1.UnimplementedCommentVotesServiceServer`.
- Fields: `commentRepo repository.CommentsRepository`, `commentVoteRepo repository.CommentVoteRepository`, `producer *events.EventProducer`, `logger *zap.Logger`.
- `CastCommentVote` handler: fetch comment (not post), check `comment.IsDeleted`, then compute `bestScore = computeBestScore(upvotes, downvotes)` and `controversialScore = computeControversialScore(upvotes, downvotes)` in Go, pass both to `commentVoteRepo.CastVote(ctx, userID, commentID, direction, bestScore, controversialScore)`.
- Place `computeBestScore` and `computeControversialScore` functions in this file (same placement as `computeHotScore` in analog).
- Wilson score formula: `z=1.96`, guard `if n == 0 { return 0.0 }`.
- Use synchronous `s.producer.Produce(...)` (no `go` prefix) for comment vote events.
- Import `"math"` for `math.Sqrt`, `math.Round`, `math.Abs`.

---

### `services/posts/internal/service/profiles_service.go` (service, request-response)

**Analog:** `services/posts/internal/service/posts_service.go`

**Struct + constructor pattern** (lines 17-35 of analog) — copy directly, adapting field names:
```go
type PostsServer struct {
    postsv1.UnimplementedPostsServiceServer
    postRepo      repository.PostRepository
    communityRepo repository.CommunityRepository
    producer      *events.EventProducer
    logger        *zap.Logger
    validate      *validator.Validate
}
```

**Cursor pagination pattern** (lines 169-197 of analog) — `limit+1` probe, `hasMore` bool, `EncodeCursor`:
```go
limit := int(req.GetLimit())
if limit <= 0 || limit > 50 {
    limit = 25
}
cursorValue, cursorID, err := DecodeCursor(req.GetCursor())
// ...
posts, err := s.postRepo.ListPosts(ctx, ..., limit+1)
// ...
hasMore := len(posts) > limit
if hasMore {
    posts = posts[:limit]
}
var nextCursor string
if hasMore && len(posts) > 0 {
    last := posts[len(posts)-1]
    nextCursor = EncodeNewCursor(last.CreatedAt, last.ID)
}
```

**Feed cursor helpers** (from `services/posts/internal/service/feed.go` lines 38-50):
```go
func EncodeNewCursor(createdAt time.Time, id string) string {
    return EncodeCursor(strconv.FormatInt(createdAt.UnixNano(), 10), id)
}
```

**Adaptation notes for ProfilesServer:**
- Embed `commentsv1.UnimplementedProfilesServiceServer`.
- Fields: `postRepo repository.PostRepository`, `commentRepo repository.CommentsRepository`, `logger *zap.Logger`.
- No `producer` needed — profile reads are read-only, no events.
- No `validate` needed — input is just `user_id`.
- `GetUserProfile` executes two SQL aggregation queries (post karma from `posts` table, comment karma from `comments` table) using the shared `pgxpool.Pool` accessed through repository methods, OR direct SQL in a new `ProfileRepository` (latter avoids coupling if post/comment repos don't expose karma methods).
- `ListUserPosts` reuses `postRepo.ListPosts` with a `userID` filter (add `ListUserPosts` to `PostRepository` interface, or create `ProfileRepository`).
- `ListUserComments` uses `commentRepo.ListUserComments` with cursor pagination — same `DecodeCursor` / `EncodeNewCursor` pattern.

---

### `services/posts/cmd/server/main.go` (config/entrypoint, additive modification)

**Analog:** `services/posts/cmd/server/main.go` (self — three additive sections)

**Repository instantiation pattern** (lines 85-87 of analog):
```go
communityRepo := repository.NewPostgresCommunityRepository(pool)
postRepo := repository.NewPostgresPostRepository(pool)
voteRepo := repository.NewPostgresVoteRepository(pool)
```

**Service instantiation pattern** (lines 90-92 of analog):
```go
communitySvc := service.NewCommunitiesServer(communityRepo, producer, logger)
postsSvc := service.NewPostsServer(postRepo, communityRepo, producer, logger)
votesSvc := service.NewVotesServer(voteRepo, postRepo, producer, logger)
```

**gRPC registration pattern** (lines 102-104 of analog):
```go
communitiesv1.RegisterCommunitiesServiceServer(grpcServer, communitySvc)
postsv1.RegisterPostsServiceServer(grpcServer, postsSvc)
postsv1.RegisterVotesServiceServer(grpcServer, votesSvc)
```

**Gateway registration pattern** (lines 138-146 of analog):
```go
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

**Import block pattern** (lines 11-36 of analog):
```go
import (
    // standard library
    "context"
    "fmt"
    "log"
    "net"
    "net/http"
    "strings"
    "time"

    // infrastructure
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    "google.golang.org/grpc/reflection"
    "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

    // generated proto packages
    communitiesv1 "github.com/dthoesen/reddit-clone/gen/go/communities/v1"
    postsv1 "github.com/dthoesen/reddit-clone/gen/go/posts/v1"
    // internal packages
    "github.com/dthoesen/reddit-clone/services/posts/internal/config"
    "github.com/dthoesen/reddit-clone/services/posts/internal/events"
    "github.com/dthoesen/reddit-clone/services/posts/internal/migrate"
    "github.com/dthoesen/reddit-clone/services/posts/internal/repository"
    "github.com/dthoesen/reddit-clone/services/posts/internal/service"
)
```

**Adaptation notes:**
- Add `commentsv1 "github.com/dthoesen/reddit-clone/gen/go/comments/v1"` to import block.
- Add three new repository instantiations: `commentRepo`, `commentVoteRepo` (and optionally `profileRepo`).
- Add three new service instantiations: `commentsSvc`, `commentVotesSvc`, `profilesSvc`.
- Add three `RegisterXxxServiceServer` calls after the existing three.
- Add three `RegisterXxxServiceHandler` calls with `logger.Fatal` guard after the existing three.
- Package comment at top of file lists all registered services — update to mention CommentsService, CommentVotesService, ProfilesService.

---

## Test File Patterns

### Service unit tests (`comments_service_test.go`, `comment_votes_service_test.go`, `profiles_service_test.go`)

**Analog:** `services/posts/internal/service/votes_service_test.go` and `services/posts/internal/service/communities_service_test.go`

**Package declaration** (line 1 of analog):
```go
package service_test
```

**Mock repository pattern** (lines 20-41 of `votes_service_test.go`):
```go
type mockVoteRepository struct {
    mock.Mock
}

func (m *mockVoteRepository) CastVote(ctx context.Context, userID, postID, direction string, hotScore float64) error {
    args := m.Called(ctx, userID, postID, direction, hotScore)
    return args.Error(0)
}

func (m *mockVoteRepository) GetVote(ctx context.Context, userID, postID string) (*repository.Vote, error) {
    args := m.Called(ctx, userID, postID)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*repository.Vote), args.Error(1)
}
```

**`newNoopProducer` + `authCtx` helpers** (lines 68-79 of `communities_service_test.go`):
```go
func newNoopProducer() *events.EventProducer {
    return events.NewEventProducer([]string{"localhost:9999"}, zap.NewNop())
}

func authCtx(userID string) context.Context {
    return metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-user-id", userID))
}
```

**Server constructor helper** (lines 45-47 of `votes_service_test.go`):
```go
func newVotesServer(voteRepo repository.VoteRepository, postRepo repository.PostRepository) *service.VotesServer {
    return service.NewVotesServer(voteRepo, postRepo, newNoopProducer(), zap.NewNop())
}
```

**Test function structure** (lines 86-113 of `votes_service_test.go`):
```go
func TestCastVoteUpSuccess(t *testing.T) {
    voteMock := new(mockVoteRepository)
    postMock := new(mockPostRepository)
    srv := newVotesServer(voteMock, postMock)

    // set up mock expectations
    postMock.On("GetPost", mock.Anything, postID).Return(initial, nil).Once()
    voteMock.On("GetVote", ...).Return(nil, repository.ErrVoteNotFound)
    voteMock.On("CastVote", ...).Return(nil)
    postMock.On("GetPost", mock.Anything, postID).Return(upvoted, nil)

    resp, err := srv.CastVote(authCtx(userID), &postsv1.CastVoteRequest{ ... })

    require.NoError(t, err)
    assert.Equal(t, int32(1), resp.GetPost().GetScore())
}
```

**Adaptation notes:**
- `newNoopProducer` and `authCtx` are already declared in `communities_service_test.go` (same `package service_test`) — do NOT redeclare them. They are accessible across all files in the same test package.
- `mockPostRepository` is declared in `posts_service_test.go` — accessible to all test files in the package.
- Create `mockCommentsRepository` and `mockCommentVoteRepository` following the exact same `mock.Mock` embedding pattern.
- Test names follow format `TestCreateComment*`, `TestUpdateComment*`, `TestDeleteComment*`, `TestGetCommentTree*`, `TestCastCommentVote*`, `TestGetUserProfile*`, `TestListUserPosts*`, `TestListUserComments*`.

---

### Repository integration tests (`comment_repository_test.go`, `comment_vote_repository_test.go`)

**Analog:** `services/posts/internal/repository/vote_repository_test.go`

**Build tag** (line 1 of analog):
```go
//go:build integration
```

**Package declaration** (line 3 of analog):
```go
package repository_test
```

**TestMain + testPool** (lines 31-83 of `community_repository_test.go`):
```go
var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
    ctx := context.Background()
    pgContainer, err := postgres.Run(ctx,
        "postgres:17-bookworm",
        postgres.WithDatabase("posts_db"),
        postgres.WithUsername("postgres"),
        postgres.WithPassword("postgres"),
        postgres.BasicWaitStrategies(),
    )
    // ...
    // run migrations via iofs
    d, err := iofs.New(migrationsFS.(fs.ReadDirFS), ".")
    // pgx5 scheme for migrate driver
    pgx5ConnStr := "pgx5" + connStr[len("postgres"):]
    migrator, err := migrate.NewWithSourceInstance("iofs", d, pgx5ConnStr)
    migrator.Up()
    // create testPool with postgres:// scheme
    testPool, err = pgxpool.New(ctx, connStr)
    os.Exit(m.Run())
}
```

**Helper + test function pattern** (lines 17-59 of `vote_repository_test.go`):
```go
func newVoteTestPost(t *testing.T, prefix string) (*repository.Community, *repository.Post) {
    t.Helper()
    // create community + post for test fixtures
}

func TestCastVoteIdempotent(t *testing.T) {
    ctx := context.Background()
    voteRepo := repository.NewPostgresVoteRepository(testPool)
    postRepo := repository.NewPostgresPostRepository(testPool)
    _, post := newVoteTestPost(t, "idem")
    // ...
    require.NoError(t, err)
    assert.Equal(t, 1, updated.Upvotes, ...)
}
```

**Adaptation notes:**
- `TestMain` is already declared in `community_repository_test.go` (same `package repository_test`). Do NOT redeclare it in the new test files.
- `testPool` variable is also declared there — accessible to all files in the package.
- New integration tests use `repository.NewPostgresCommentRepository(testPool)` and `repository.NewPostgresCommentVoteRepository(testPool)`.
- CTE test (`TestGetCommentTree`) creates post + comments + replies at various depths, calls `GetCommentTree`, asserts flat list structure and depth field values.
- Vote idempotency test mirrors `TestCastVoteIdempotent` but targets `comment_votes` table.

---

## Shared Patterns

### Authentication (extractUserID)
**Source:** `services/posts/internal/service/auth.go` (lines 17-27)
**Apply to:** All service handler methods in `comments_service.go`, `comment_votes_service.go`, `profiles_service.go` (for write operations; profile reads are public)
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
This function is already declared in `services/posts/internal/service/auth.go` and is accessible to all files in the `service` package. Do NOT redeclare it.

### Error Handling (gRPC status codes)
**Source:** `services/posts/internal/service/posts_service.go` (lines 133-138, 263-270)
**Apply to:** All service files
```go
// Not found
if err == repository.ErrPostNotFound {
    return nil, status.Error(codes.NotFound, "post not found")
}
// Internal error
s.logger.Error("operation failed", zap.String("id", id), zap.Error(err))
return nil, status.Error(codes.Internal, "failed to perform operation")
// Author check
if existing.AuthorID != userID {
    return nil, status.Error(codes.PermissionDenied, "only the author can edit this post")
}
// Input validation
return nil, status.Error(codes.InvalidArgument, "field is required")
```

### Kafka Event Production
**Source:** `services/posts/internal/events/producer.go` (lines 36-55)
**Apply to:** `comments_service.go` for `comment.created` and `comment.deleted` events
```go
// Synchronous produce (no goroutine) for comment events — errors logged before return
s.producer.Produce(ctx, "comment.created", comment.ID, map[string]any{
    "type":       "comment.created",
    "comment_id": comment.ID,
    "post_id":    comment.PostID,
    "author_id":  comment.AuthorID,
    "body":       comment.Body,
})
// EventProducer.Produce signature (line 36 of producer.go):
func (p *EventProducer) Produce(ctx context.Context, topic, key string, payload any)
```

### Cursor Pagination
**Source:** `services/posts/internal/service/feed.go` (lines 15-50)
**Apply to:** `profiles_service.go` for `ListUserPosts` and `ListUserComments`
```go
// Encode (line 15-18 of feed.go)
func EncodeCursor(value string, id string) string {
    raw := fmt.Sprintf("%s:%s", value, id)
    return base64.StdEncoding.EncodeToString([]byte(raw))
}

// Decode (line 22-35 of feed.go)
func DecodeCursor(cursor string) (value string, id string, err error) {
    if cursor == "" {
        return "", "", nil
    }
    // base64 decode, split on ":"
}

// New cursor for created_at sort (line 43-45 of feed.go)
func EncodeNewCursor(createdAt time.Time, id string) string {
    return EncodeCursor(strconv.FormatInt(createdAt.UnixNano(), 10), id)
}
```

### Transaction Pattern (Begin + defer Rollback + Commit)
**Source:** `services/posts/internal/repository/vote_repository.go` (lines 62-84)
**Apply to:** `comment_vote_repository.go` for `CastCommentVote` and `RemoveCommentVote`
```go
tx, err := r.pool.Begin(ctx)
if err != nil {
    return err
}
defer tx.Rollback(ctx) //nolint:errcheck

// ... upsert + recount queries via tx.Exec ...

return tx.Commit(ctx)
```

### Proto-to-Go Conversion Helpers
**Source:** `services/posts/internal/service/posts_service.go` (lines 343-380)
**Apply to:** All new service files
```go
// timestamppb for optional timestamps
if p.EditedAt != nil {
    proto.EditedAt = timestamppb.New(*p.EditedAt)
}
proto.CreatedAt = timestamppb.New(p.CreatedAt)

// int → int32 cast for proto fields
Upvotes: int32(p.Upvotes),

// float64 → float32 cast for pre-computed score columns
HotScore: float32(p.HotScore),
```

---

## No Analog Found

No files in Phase 4 are without an analog. All patterns have direct matches in the existing codebase.

| File | Role | Data Flow | Closest Analog | Note |
|------|------|-----------|----------------|------|
| — | — | — | — | All files have exact or role-match analogs |

The only truly novel logic (Wilson score formula, recursive CTE, controversial score formula) exists as standalone functions/SQL with no codebase analog, but the *files* containing them mirror existing analogs exactly in structure. The formulas are provided in RESEARCH.md Patterns 3–5.

---

## Metadata

**Analog search scope:** `services/posts/`, `proto/`, `gen/go/`
**Files scanned:** 14 source files read in full
**Pattern extraction date:** 2026-05-09
