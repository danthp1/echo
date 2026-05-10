# Phase 7: Moderation + Media - Pattern Map

**Mapped:** 2026-05-10
**Files analyzed:** 17 (new/modified files across service, repository, proto, migration, config, consumer layers)
**Analogs found:** 17 / 17

> **Migration numbering correction:** RESEARCH.md references migrations 000005–000007. The codebase already has `000005_create_comment_votes`. New migrations must be numbered 000006, 000007, 000008.

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `services/posts/internal/service/moderation_service.go` | service | request-response | `services/posts/internal/service/posts_service.go` | exact |
| `services/posts/internal/service/communities_service.go` | service (modify) | request-response | `services/posts/internal/service/communities_service.go` | self |
| `services/posts/internal/service/posts_service.go` | service (modify) | request-response | `services/posts/internal/service/posts_service.go` | self |
| `services/posts/internal/service/comments_service.go` | service (modify) | request-response | `services/posts/internal/service/posts_service.go` | exact |
| `services/posts/internal/repository/community_repository.go` | repository (modify) | CRUD | `services/posts/internal/repository/community_repository.go` | self |
| `services/posts/internal/repository/post_repository.go` | repository (modify) | CRUD | `services/posts/internal/repository/post_repository.go` | self |
| `services/posts/internal/repository/comment_repository.go` | repository (modify) | CRUD | `services/posts/internal/repository/comment_repository.go` | self |
| `services/posts/internal/ogp/consumer.go` | consumer | event-driven | `services/search/internal/consumer/consumer.go` | exact |
| `services/posts/internal/config/config.go` | config (modify) | — | `services/posts/internal/config/config.go` | self |
| `services/posts/cmd/server/main.go` | entrypoint (modify) | request-response | `services/posts/cmd/server/main.go` | self |
| `proto/posts/v1/posts.proto` | proto (modify) | — | `proto/posts/v1/posts.proto` | self |
| `proto/communities/v1/communities.proto` | proto (modify) | — | `proto/communities/v1/communities.proto` | self |
| `proto/comments/v1/comments.proto` | proto (modify) | — | `proto/comments/v1/comments.proto` | self |
| `services/posts/migrations/000006_add_sticky_and_removed_by.up.sql` | migration | — | `services/posts/migrations/000004_create_comments.up.sql` | role-match |
| `services/posts/migrations/000006_add_sticky_and_removed_by.down.sql` | migration | — | `services/posts/migrations/000004_create_comments.up.sql` | role-match |
| `services/posts/migrations/000007_create_community_bans.up.sql` | migration | — | `services/posts/migrations/000001_create_communities.up.sql` | role-match |
| `services/posts/migrations/000007_create_community_bans.down.sql` | migration | — | `services/posts/migrations/000001_create_communities.up.sql` | role-match |
| `services/posts/migrations/000008_add_ogp_and_image_url.up.sql` | migration | — | `services/posts/migrations/000002_create_posts.up.sql` | role-match |
| `services/posts/migrations/000008_add_ogp_and_image_url.down.sql` | migration | — | `services/posts/migrations/000002_create_posts.up.sql` | role-match |

---

## Pattern Assignments

### `services/posts/internal/service/moderation_service.go` (service, request-response)

**Analog:** `services/posts/internal/service/posts_service.go`

**Imports pattern** (lines 1–14):
```go
package service

import (
    "context"

    postsv1 "github.com/dthoesen/reddit-clone/gen/go/posts/v1"
    "github.com/dthoesen/reddit-clone/services/posts/internal/repository"
    "go.uber.org/zap"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)
```

**Struct + constructor pattern** (lines 17–35):
```go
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

**Auth check pattern** (lines 46–50) — used at the start of every authenticated RPC:
```go
userID, err := extractUserID(ctx)
if err != nil {
    return nil, err
}
```

**Author-check + fetch pattern** (lines 267–284) — the base for the mod-check pattern. Replace author check with IsModerator:
```go
// Fetch post to check authorship and deletion status
existing, err := s.postRepo.GetPost(ctx, req.GetPostId())
if err != nil {
    if err == repository.ErrPostNotFound {
        return nil, status.Error(codes.NotFound, "post not found")
    }
    s.logger.Error("get post for update failed", zap.String("post_id", req.GetPostId()), zap.Error(err))
    return nil, status.Error(codes.Internal, "failed to get post")
}

// T-03-04: only the author can edit
if existing.AuthorID != userID {
    return nil, status.Error(codes.PermissionDenied, "only the author can edit this post")
}
```

**Moderator-check pattern** — copy IsMember check (posts_service.go lines 67–78), change table to `community_moderators` and error message:
```go
// For mod RPCs: replace IsMember with IsModerator
isMod, err := s.communityRepo.IsModerator(ctx, post.CommunityID, userID)
if err != nil {
    s.logger.Error("IsModerator check failed",
        zap.String("community_id", post.CommunityID),
        zap.String("user_id", userID),
        zap.Error(err),
    )
    return nil, status.Error(codes.Internal, "failed to check moderator status")
}
if !isMod {
    return nil, status.Error(codes.PermissionDenied, "must be a community moderator")
}
```

**Deleted-content replacement pattern** (posts_service.go lines 154–158):
```go
// T-03-06: replace deleted content with "[deleted]" placeholder
if post.IsDeleted {
    protoPost.Title = "[deleted]"
    protoPost.Body = "[deleted]"
    protoPost.Url = ""
}
// Apply same pattern for is_removed in Phase 7:
if post.IsRemoved {
    protoPost.Title = "[removed]"
    protoPost.Body = "[removed]"
    protoPost.Url = ""
}
```

**moderation_service.go is a new file** — the ModerationServer struct should embed `postsv1.UnimplementedPostsServiceServer`, hold `postRepo`, `communityRepo`, and `logger`. It implements `RemovePost`, `StickyPost` RPCs plus (via CommunitiesServer) `BanUser`, `UnbanUser`. In practice `RemovePost`/`StickyPost` can be added as methods on the existing `PostsServer` rather than a new struct — the planner must choose. The pattern for both approaches is in this file.

---

### `services/posts/internal/service/communities_service.go` (modify — add UpdateCommunity, BanUser, UnbanUser)

**Analog:** `services/posts/internal/service/communities_service.go`

**Existing RPC handler structure to copy** (lines 124–148) — JoinCommunity is the closest pattern for BanUser/UnbanUser (single repo call, return empty response):
```go
func (s *CommunitiesServer) JoinCommunity(ctx context.Context, req *communitiesv1.JoinCommunityRequest) (*communitiesv1.JoinCommunityResponse, error) {
    userID, err := extractUserID(ctx)
    if err != nil {
        return nil, err
    }

    if req.GetCommunityId() == "" {
        return nil, status.Error(codes.InvalidArgument, "community_id is required")
    }

    if err := s.repo.JoinCommunity(ctx, req.GetCommunityId(), userID); err != nil {
        if err == repository.ErrAlreadyMember {
            return nil, status.Error(codes.AlreadyExists, "already a member of this community")
        }
        s.logger.Error("join community failed",
            zap.String("community_id", req.GetCommunityId()),
            zap.String("user_id", userID),
            zap.Error(err),
        )
        return nil, status.Error(codes.Internal, "failed to join community")
    }

    return &communitiesv1.JoinCommunityResponse{}, nil
}
```

**communityToProto helper** (lines 179–188) — copy pattern for UpdateCommunity response:
```go
func communityToProto(c *repository.Community) *communitiesv1.Community {
    return &communitiesv1.Community{
        Id:          c.ID,
        Name:        c.Name,
        Slug:        c.Slug,
        Description: c.Description,
        CreatorId:   c.CreatorID,
        MemberCount: int32(c.MemberCount),
        CreatedAt:   timestamppb.New(c.CreatedAt),
    }
}
```

---

### `services/posts/internal/service/posts_service.go` (modify — ban check in CreatePost, post_type in Kafka event)

**Analog:** self

**IsMember check to extend** (lines 67–78) — add `IsBanned` check immediately after the `isMember` check:
```go
// T-03-05: only community members may post
isMember, err := s.communityRepo.IsMember(ctx, inp.CommunityID, userID)
if err != nil {
    s.logger.Error("IsMember check failed", ...)
    return nil, status.Error(codes.Internal, "failed to check community membership")
}
if !isMember {
    return nil, status.Error(codes.PermissionDenied, "must be a community member to post")
}
// Phase 7 addition: ban check follows membership check
```

**Kafka event payload to extend** (lines 114–122) — add `"post_type": postTypeStr` field:
```go
s.producer.Produce(ctx, "posts.events", post.ID, map[string]any{
    "type":         "post.created",
    "post_id":      post.ID,
    "community_id": post.CommunityID,
    "author_id":    post.AuthorID,
    "title":        post.Title,
    "body":         bodyStr,
    "url":          urlStr,
    // Phase 7 addition: "post_type": post.PostType
})
```

**postToProto to extend** (lines 358–395) — add new nullable fields after existing fields:
```go
func postToProto(p *repository.Post) *postsv1.Post {
    proto := &postsv1.Post{
        Id:          p.ID,
        // ... existing fields ...
        IsDeleted:   p.IsDeleted,
        CreatedAt:   timestamppb.New(p.CreatedAt),
        // Phase 7 additions:
        // IsRemoved:  p.IsRemoved,
        // IsStickied: p.IsStickied,
        // ImageUrl: deref(p.ImageURL),
        // OgTitle:  deref(p.OGTitle),
        // OgImage:  deref(p.OGImage),
    }
    // ... existing pointer field handling ...
}
```

---

### `services/posts/internal/service/comments_service.go` (modify — ban check in CreateComment)

**Analog:** `services/posts/internal/service/posts_service.go` (same IsMember + ban check pattern)

The `CreateComment` handler must look up `post.CommunityID` via `postRepo.GetPost`, then check `communityRepo.IsBanned`. The pattern is identical to the `CreatePost` IsBanned check — same service layer, same error codes.

---

### `services/posts/internal/repository/community_repository.go` (modify — add IsModerator, IsBanned, BanUser, UnbanUser, UpdateCommunity)

**Analog:** self (`services/posts/internal/repository/community_repository.go`)

**IsMember pattern** (lines 230–243) — direct copy template for `IsModerator` and `IsBanned`:
```go
func (r *postgresCommunityRepository) IsMember(ctx context.Context, communityID, userID string) (bool, error) {
    const query = `
        SELECT EXISTS(
            SELECT 1 FROM community_members
            WHERE community_id = $1 AND user_id = $2
        )`

    var exists bool
    err := r.pool.QueryRow(ctx, query, communityID, userID).Scan(&exists)
    if err != nil {
        return false, err
    }
    return exists, nil
}
```

Change `community_members` to `community_moderators` for `IsModerator`. Change to `community_bans` for `IsBanned`.

**JoinCommunity / LeaveCommunity delete pattern** (lines 203–226) — direct copy template for `UnbanUser`:
```go
const deleteMember = `DELETE FROM community_members WHERE community_id = $1 AND user_id = $2`
result, err := tx.Exec(ctx, deleteMember, communityID, userID)
if err != nil {
    return err
}
if result.RowsAffected() == 0 {
    return ErrNotMember
}
```

Change table and sentinel error for `UnbanUser`. `BanUser` is an INSERT (copy `insertMember` from `CreateCommunity`, lines 96–98):
```go
const insertMember = `INSERT INTO community_members (community_id, user_id) VALUES ($1, $2)`
if _, err := tx.Exec(ctx, insertMember, c.ID, creatorID); err != nil {
    return nil, err
}
```

**Interface additions — add to `CommunityRepository` interface** (lines 36–55):
```go
type CommunityRepository interface {
    // ... existing methods ...
    IsModerator(ctx context.Context, communityID, userID string) (bool, error)
    IsBanned(ctx context.Context, communityID, userID string) (bool, error)
    BanUser(ctx context.Context, communityID, userID, bannedBy, reason string) error
    UnbanUser(ctx context.Context, communityID, userID string) error
    UpdateCommunity(ctx context.Context, communityID, description string) (*Community, error)
}
```

---

### `services/posts/internal/repository/post_repository.go` (modify — add RemovePost, StickyPost, UpdateOGP, UpdateImageURL)

**Analog:** self (`services/posts/internal/repository/post_repository.go`)

**DeletePost pattern** (lines 170–173) — direct copy template for `RemovePost` (UPDATE instead of soft-delete):
```go
func (r *postgresPostRepository) DeletePost(ctx context.Context, postID string) error {
    const query = `UPDATE posts SET is_deleted = true, updated_at = now() WHERE id = $1`
    _, err := r.pool.Exec(ctx, query, postID)
    return err
}
```

For `RemovePost`: `UPDATE posts SET is_removed = true, removed_by = $2::uuid, updated_at = now() WHERE id = $1 AND NOT is_deleted`

**UpdatePost pattern** (lines 150–165) — template for `StickyPost` (UPDATE + RETURNING):
```go
func (r *postgresPostRepository) UpdatePost(ctx context.Context, postID, title string, body *string) (*Post, error) {
    const query = `
        UPDATE posts
        SET title = $2, body = $3, edited_at = now(), updated_at = now()
        WHERE id = $1 AND NOT is_deleted
        RETURNING ` + postColumns

    p, err := scanPost(r.pool.QueryRow(ctx, query, postID, title, body))
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return nil, ErrPostNotFound
        }
        return nil, err
    }
    return p, nil
}
```

**postColumns constant** (line 110–111) — must be extended when new columns are added to `Post` struct:
```go
const postColumns = `id, community_id, author_id, title, body, url, post_type,
    upvotes, downvotes, score, hot_score, is_deleted, edited_at, created_at, updated_at`
```

Phase 7 adds: `is_removed`, `removed_by`, `is_stickied`, `image_url`, `og_title`, `og_image`. All scans in `scanPost` and `ListPosts` must be updated to include these new columns. The `Post` struct also gains these fields.

**Transaction pattern for StickyPost** — `CreateCommunity` (lines 69–118) shows the transaction pattern to use:
```go
tx, err := r.pool.Begin(ctx)
if err != nil {
    return nil, err
}
defer tx.Rollback(ctx) //nolint:errcheck

// ... tx.Exec() calls ...

if err := tx.Commit(ctx); err != nil {
    return nil, err
}
```

**Interface additions — add to `PostRepository` interface** (lines 37–72):
```go
type PostRepository interface {
    // ... existing methods ...
    RemovePost(ctx context.Context, postID, removedBy string) error
    StickyPost(ctx context.Context, communityID, postID string, sticky bool) (*Post, error)
    UpdateOGP(ctx context.Context, postID, ogTitle, ogImage string) error
    UpdateImageURL(ctx context.Context, postID, imageURL string) error
    GetStickyPost(ctx context.Context, communityID string) (*Post, error)
}
```

---

### `services/posts/internal/repository/comment_repository.go` (modify — add RemoveComment)

**Analog:** self (`services/posts/internal/repository/comment_repository.go`)

**DeleteComment pattern** (lines 230–234) — direct copy template for `RemoveComment`:
```go
func (r *postgresCommentRepository) DeleteComment(ctx context.Context, commentID string) error {
    const query = `UPDATE comments SET is_deleted = true, updated_at = now() WHERE id = $1`
    _, err := r.pool.Exec(ctx, query, commentID)
    return err
}
```

For `RemoveComment`: `UPDATE comments SET is_removed = true, removed_by = $2::uuid, updated_at = now() WHERE id = $1`

`commentColumns` (line 76) already includes `is_removed` — no column list change needed:
```go
const commentColumns = `id, post_id, parent_comment_id, author_id, body, upvotes, downvotes, score, best_score, controversial_score, depth, is_deleted, is_removed, edited_at, created_at, updated_at`
```

Only add `removed_by` to `commentColumns` if it's needed for audit display; the `Comment` struct already has `IsRemoved bool`.

**Interface addition** (lines 37–64):
```go
type CommentsRepository interface {
    // ... existing methods ...
    RemoveComment(ctx context.Context, commentID, removedBy string) error
}
```

---

### `services/posts/internal/ogp/consumer.go` (new — Kafka consumer for OGP scraping)

**Analog:** `services/search/internal/consumer/consumer.go`

**Struct + constructor pattern** (lines 21–33):
```go
type Consumer struct {
    brokers []string
    indexer IndexerInterface
    logger  *zap.Logger
}

func NewConsumer(brokers []string, idx IndexerInterface, logger *zap.Logger) *Consumer {
    return &Consumer{
        brokers: brokers,
        indexer: idx,
        logger:  logger,
    }
}
```

For OGP: replace `IndexerInterface` with `PostRepoInterface` (just `UpdateOGP`).

**Run loop pattern** (lines 39–73) — exact template for the OGP consumer. Change `GroupID` to `"ogp-scraper-posts"`, `Topic` to `"posts.events"`:
```go
func (c *Consumer) Run(ctx context.Context) {
    r := kafka.NewReader(kafka.ReaderConfig{
        Brokers:  c.brokers,
        GroupID:  "search-service-posts",   // OGP: change to "ogp-scraper-posts"
        Topic:    "posts.events",
        MaxBytes: 10e6,
    })
    defer r.Close()

    c.logger.Info("kafka consumer started", zap.String("topic", "posts.events"), zap.String("group", "search-service-posts"))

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
            continue
        }

        if err := r.CommitMessages(ctx, msg); err != nil {
            c.logger.Error("failed to commit kafka offset", zap.Error(err))
        }
    }
}
```

**processMessage dispatch pattern** (lines 112–148) — copy the envelope + switch pattern. OGP only needs `"post.created"` case; all other types return `nil` (skip):
```go
func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) error {
    var env eventEnvelope
    if err := json.Unmarshal(msg.Value, &env); err != nil {
        c.logger.Warn("unrecognized event payload -- skipping", zap.Error(err))
        return nil
    }
    switch env.Type {
    case "post.created":
        var e postCreatedEvent
        if err := json.Unmarshal(msg.Value, &e); err != nil {
            return nil
        }
        // OGP: check e.PostType == "link" before scraping
        return c.processPostCreated(ctx, e)
    default:
        c.logger.Debug("unknown event type -- ignoring", zap.String("type", env.Type))
        return nil
    }
}
```

**postCreatedEvent struct** (lines 81–89) — same fields; add `PostType` field for the OGP filter:
```go
type postCreatedEvent struct {
    Type        string `json:"type"`
    PostID      string `json:"post_id"`
    CommunityID string `json:"community_id"`
    AuthorID    string `json:"author_id"`
    Title       string `json:"title"`
    Body        string `json:"body"`
    URL         string `json:"url"`
    // OGP: add PostType string `json:"post_type"`
}
```

---

### `services/posts/internal/config/config.go` (modify — add MinIO fields)

**Analog:** self (`services/posts/internal/config/config.go`)

**Config struct + Load pattern** (lines 8–34) — add four new fields using the same `getEnv` pattern:
```go
type Config struct {
    DBUrl        string
    RedisAddr    string
    KafkaBrokers string
    GRPCPort     string
    HTTPPort     string
    AuthGRPCAddr string
    // Phase 7 additions:
    // MinioEndpoint  string
    // MinioAccessKey string
    // MinioSecretKey string
    // MinioBucket    string
}

func Load() *Config {
    return &Config{
        // ... existing fields ...
        // Phase 7:
        // MinioEndpoint:  getEnv("MINIO_ENDPOINT", "minio:9000"),
        // MinioAccessKey: getEnv("MINIO_ACCESS_KEY", "minioadmin"),
        // MinioSecretKey: getEnv("MINIO_SECRET_KEY", "minioadmin"),
        // MinioBucket:    getEnv("MINIO_BUCKET", "posts-images"),
    }
}
```

---

### `services/posts/cmd/server/main.go` (modify — add MinIO client init, OGP consumer goroutine, image upload HTTP handler)

**Analog:** self (`services/posts/cmd/server/main.go`)

**Startup initialization pattern** (lines 44–87) — copy the Redis client init block (lines 76–83) as the template for MinIO init:
```go
// ── Redis client ─────────────────────────────────────────────────────────────
rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
defer rdb.Close() //nolint:errcheck

if err := rdb.Ping(ctx).Err(); err != nil {
    logger.Fatal("failed to connect to Redis", zap.String("addr", cfg.RedisAddr), zap.Error(err))
}
logger.Info("Redis connection established", zap.String("addr", cfg.RedisAddr))
```

MinIO init follows the same Fatal-on-error pattern, placed after Redis init.

**gwmux handler registration pattern** (lines 180–184) — copy for image upload raw handler registration. The raw `http.Handler` wraps `gwmux` via `http.HandlerFunc`:
```go
// Existing: health check on gwmux
if err := gwmux.HandlePath("GET", "/healthz", func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
    w.WriteHeader(http.StatusOK)
    fmt.Fprint(w, "ok")
}); err != nil {
    logger.Fatal("failed to register /healthz handler", zap.Error(err))
}

// Phase 7: image upload needs a raw http.ServeMux wrapper:
// mux := http.NewServeMux()
// mux.Handle("/api/posts/upload", uploadImageHandler(...))
// mux.Handle("/", gwmux)
// httpServer.Handler = mux  (replaces gwmux directly)
```

**HTTP server block** (lines 188–200) — the `httpServer.Handler` field needs to change from `gwmux` to the wrapping mux for the upload handler. The rest is unchanged:
```go
httpServer := &http.Server{
    Addr:    httpAddr,
    Handler: gwmux,  // Phase 7: replace with http.ServeMux wrapping gwmux
}
```

**Consumer goroutine startup pattern** — `grpcServer.Serve` goroutine (lines 129–134) shows the pattern to launch the OGP consumer:
```go
go func() {
    logger.Info("gRPC server starting", zap.String("addr", grpcAddr))
    if err := grpcServer.Serve(grpcLis); err != nil {
        logger.Fatal("gRPC server failed", zap.Error(err))
    }
}()
// OGP consumer: go ogpConsumer.Run(ctx)  — same pattern
```

---

### `proto/posts/v1/posts.proto` (modify — add fields + RPCs)

**Analog:** self (`proto/posts/v1/posts.proto`)

**Proto header + package + go_package** (lines 1–8) — unchanged:
```protobuf
syntax = "proto3";
package posts.v1;
import "google/api/annotations.proto";
import "google/protobuf/timestamp.proto";
option go_package = "github.com/dthoesen/reddit-clone/gen/go/posts/v1;postsv1";
```

**Existing Post message** (lines 43–58) — add new fields after field 14 (`created_at`):
```protobuf
message Post {
  string    id           = 1;
  // ... existing fields through = 14 ...
  // Phase 7 new fields:
  bool      is_removed   = 15;
  bool      is_stickied  = 16;
  string    image_url    = 17;
  string    og_title     = 18;
  string    og_image     = 19;
}
```

**Existing RPC pattern** (lines 130–161) — copy `UpdatePost` RPC block as template for `RemovePost` and `StickyPost`:
```protobuf
rpc UpdatePost(UpdatePostRequest) returns (UpdatePostResponse) {
    option (google.api.http) = {
        patch: "/api/posts/{post_id}"
        body:  "*"
    };
}
```

---

### `proto/communities/v1/communities.proto` (modify — add UpdateCommunity, BanUser, UnbanUser)

**Analog:** self (`proto/communities/v1/communities.proto`)

**Existing message + RPC pattern** (lines 36–76) — `JoinCommunityRequest/Response` is the template for ban messages:
```protobuf
message JoinCommunityRequest {
  string community_id = 1;
}
message JoinCommunityResponse {}

rpc JoinCommunity(JoinCommunityRequest) returns (JoinCommunityResponse) {
  option (google.api.http) = {
    post: "/api/communities/{community_id}/join"
    body: "*"
  };
}
```

`LeaveCommunity` (DELETE method, lines 46–76) is the template for `UnbanUser`.

---

### `proto/comments/v1/comments.proto` (modify — add is_removed field + RemoveComment RPC)

**Analog:** self (`proto/comments/v1/comments.proto`)

**Comment message** (lines 29–44) — `is_deleted` at field 12 is the template for `is_removed` at field 15:
```protobuf
bool is_deleted = 12;
// Phase 7: add bool is_removed = 15;
```

**DeleteComment RPC** (lines 156–163) — template for `RemoveComment` (change `delete:` to `patch:` + `/remove` suffix):
```protobuf
rpc DeleteComment(DeleteCommentRequest) returns (DeleteCommentResponse) {
    option (google.api.http) = {
        delete: "/api/comments/{comment_id}"
    };
}
```

---

### `services/posts/migrations/000006_add_sticky_and_removed_by.up.sql` (new migration)

**Analog:** `services/posts/migrations/000002_create_posts.up.sql`

**ALTER TABLE pattern** — existing migration adds columns with `NOT NULL DEFAULT`:
```sql
-- From 000002: column definitions show the type + constraint pattern
is_removed  BOOLEAN  NOT NULL DEFAULT false,
```

New migration uses `ALTER TABLE ... ADD COLUMN IF NOT EXISTS`:
```sql
-- 000006 up: adds removed_by and is_stickied
ALTER TABLE posts    ADD COLUMN IF NOT EXISTS removed_by  UUID;
ALTER TABLE posts    ADD COLUMN IF NOT EXISTS is_stickied BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE comments ADD COLUMN IF NOT EXISTS removed_by  UUID;
```

---

### `services/posts/migrations/000007_create_community_bans.up.sql` (new migration)

**Analog:** `services/posts/migrations/000001_create_communities.up.sql` (CREATE TABLE + FK + INDEX pattern)

**Table creation pattern** from 000004:
```sql
CREATE TABLE IF NOT EXISTS comments (
    id         UUID  PRIMARY KEY DEFAULT gen_random_uuid(),
    post_id    UUID  NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    -- ...
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_comments_author ON comments (author_id, created_at DESC);
```

community_bans uses a composite PK instead of UUID PK — no `gen_random_uuid()`. Same REFERENCES + ON DELETE CASCADE pattern.

---

### `services/posts/migrations/000008_add_ogp_and_image_url.up.sql` (new migration)

**Analog:** `services/posts/migrations/000002_create_posts.up.sql`

Follows the same `ALTER TABLE posts ADD COLUMN IF NOT EXISTS` pattern as 000006. Three nullable TEXT columns — no index needed.

---

## Shared Patterns

### X-User-ID Header Extraction
**Source:** `services/posts/internal/service/posts_service.go` lines 46–50
**Apply to:** All new authenticated RPC handlers in `moderation_service.go`
```go
userID, err := extractUserID(ctx)
if err != nil {
    return nil, err
}
```
`extractUserID` is defined in `services/posts/internal/service/` (a shared helper in the same package). All new service files in the `service` package inherit it automatically.

### gRPC Error Codes
**Source:** `services/posts/internal/service/posts_service.go` (lines 68–78, 277–284)
**Apply to:** All new RPC handlers
```go
// NotFound:
return nil, status.Error(codes.NotFound, "post not found")
// PermissionDenied:
return nil, status.Error(codes.PermissionDenied, "must be a community moderator")
// Internal:
return nil, status.Error(codes.Internal, "failed to check moderator status")
// InvalidArgument:
return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
```

### Structured Logging
**Source:** `services/posts/internal/service/posts_service.go` lines 69–74, 97–102
**Apply to:** All new service and consumer files
```go
s.logger.Error("IsMember check failed",
    zap.String("community_id", inp.CommunityID),
    zap.String("user_id", userID),
    zap.Error(err),
)
```

### Kafka FetchMessage/CommitMessages
**Source:** `services/search/internal/consumer/consumer.go` lines 39–73
**Apply to:** `services/posts/internal/ogp/consumer.go`

At-least-once semantics: commit only after successful `processMessage`. Do NOT commit on error — Kafka redelivers. Malformed messages return `nil` (skip) to unblock the offset.

### pgxpool Query Patterns
**Source:** `services/posts/internal/repository/post_repository.go` lines 84–108, 170–173
**Apply to:** All new repository methods

- Simple UPDATE (no return): `r.pool.Exec(ctx, query, args...)` — return `error` only.
- UPDATE + RETURNING: `scanPost(r.pool.QueryRow(ctx, query, args...))` — return `(*Post, error)`.
- EXISTS check: `r.pool.QueryRow(ctx, query, args...).Scan(&exists)` — return `(bool, error)`.
- Transaction: `r.pool.Begin(ctx)` + `defer tx.Rollback(ctx)` + `tx.Commit(ctx)`.

### Config Environment Variables
**Source:** `services/posts/internal/config/config.go` lines 18–34
**Apply to:** MinIO fields addition
```go
func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return fallback
}
```
All new env vars follow `getEnv("MINIO_ENDPOINT", "minio:9000")` — key name in SCREAMING_SNAKE, default is the docker-compose service name.

---

## No Analog Found

All Phase 7 files have analogs. The two patterns without a direct codebase analog use RESEARCH.md patterns instead:

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| Image upload `net/http` handler (in `main.go`) | handler | file-I/O | No existing raw `net/http` multipart handler in the codebase — grpc-gateway handles all current HTTP. Use Pattern 5 from RESEARCH.md + minio-go v7 PutObject API. |
| `services/posts/internal/ogp/` HTML tokenizer | utility | transform | No existing HTML parsing in codebase. Use `golang.org/x/net/html` tokenizer as documented in RESEARCH.md Pattern 6 — already an indirect dependency. |

---

## Key Observations for Planner

1. **Migration numbering conflict:** RESEARCH.md says 000005–000007 but the codebase already has `000005_create_comment_votes`. Plans must use 000006, 000007, 000008.

2. **`is_removed` already exists on both tables:** `posts.is_removed` exists (migration 000002, line 13). `comments.is_removed` exists (migration 000004, line 13). Migration 000006 only needs to add `removed_by` (UUID nullable) and `is_stickied` (BOOLEAN, posts only).

3. **`postColumns` must be updated:** Any new column added to posts requires updating the `postColumns` constant (post_repository.go line 110) AND all `rows.Scan` calls in `ListPosts` (lines 300–316), `ListUserPosts` (lines 381–399). The `scanPost` function (lines 85–108) must gain new scan targets. Forgetting any scan target causes a runtime panic.

4. **`image_key` already exists on posts:** migration 000002 line 9 shows `image_key TEXT`. Phase 7 adds `image_url TEXT` separately. The planner must not create `image_key` again.

5. **`post_type` missing from Kafka event:** posts_service.go lines 114–122 confirm the Kafka payload does NOT include `post_type`. Adding `"post_type": post.PostType` to the event payload is required for the OGP consumer to filter link posts.

6. **`gwmux.HandlePath` vs raw mux wrapping:** For image upload, `gwmux.HandlePath` does not support multipart. The HTTP server Handler must be replaced with an `http.ServeMux` that routes `/api/posts/upload` to a raw handler and delegates everything else to `gwmux`. See main.go lines 188–200.

7. **ModerationServer vs methods on PostsServer:** The moderation RPCs (`RemovePost`, `StickyPost`) are part of `PostsService` in posts.proto. They should be added as methods on the existing `PostsServer` struct — not a new struct — unless the planner chooses a separate `moderation_service.go` file with the same struct receiver for organization. Both approaches are valid; the latter keeps `posts_service.go` smaller.

---

## Metadata

**Analog search scope:** `services/posts/`, `services/search/`, `services/messaging/`, `proto/`
**Files scanned:** 14 source files read in full
**Pattern extraction date:** 2026-05-10
