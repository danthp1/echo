# Phase 7: Moderation + Media - Research

**Researched:** 2026-05-10
**Domain:** Go microservice extension (posts-service), MinIO S3-compatible object storage, OGP scraping, Kafka event consumer
**Confidence:** HIGH

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| MOD-01 | Community moderator can remove (soft-delete) any post in their community — shows `[removed]` | `is_removed` column already exists in `posts` table; needs `IsModerator` repository method + new proto RPCs in communities.proto |
| MOD-02 | Community moderator can remove (soft-delete) any comment in their community — shows `[removed]` | `is_removed` column already exists in `comments` table; moderator check requires post→community_id lookup then `community_moderators` query |
| MOD-03 | Community moderator can ban a user from their community (community-scoped ban) | New `community_bans` table needed (migration 000006); new `BanUser` repo method; ban check must gate CreatePost and CreateComment |
| MOD-04 | Community moderator can unban a user from their community | `UnbanUser` repo method: DELETE from community_bans |
| MOD-05 | Community moderator can edit the community description and sidebar | New `UpdateCommunity` RPC + repo method — UPDATE communities SET description = $2, updated_at = now() |
| MOD-06 | Community moderator can sticky/pin one post to the top of the community feed | New `is_stickied` column on posts (migration 000005); sticky post returned first in ListPosts before cursor logic |
| MEDIA-01 | Image posts support static image upload (single image) stored in MinIO | CreatePost needs multipart HTTP flow — grpc-gateway cannot carry multipart; needs a dedicated `/api/posts/image` HTTP route in main.go using `net/http` to receive multipart, upload to MinIO, then call internal CreatePost; or use pre-signed URL approach |
| MEDIA-02 | Images displayed as thumbnails in feed cards and full-size on post detail | `image_url` (public MinIO URL) stored on post; post proto needs `image_url` field; MinIO bucket must be public-read or pre-signed URLs generated at read time |
| MEDIA-03 | Link posts trigger async OGP scraping on creation — `og:title` and `og:image` stored | New Kafka consumer goroutine in posts-service (or standalone) that reads `post.created` where `post_type=link`, fetches URL, extracts OG tags, updates post record with `og_title`/`og_image` columns |
</phase_requirements>

---

## Summary

Phase 7 extends the posts-service with three capabilities: moderation enforcement, image upload storage, and OGP link preview scraping. All work lands in the existing `posts-service` Go module — no new top-level service binary is needed.

**Moderation** is a pure database + authorization concern. The schema already has `is_removed` on posts and comments, and `community_moderators` is already populated by Phase 3. What is missing is: (1) a `community_bans` table, (2) `IsModerator`/`IsBanned` repository methods, (3) new proto RPCs for remove/ban/unban/sticky/edit-community, and (4) enforcement hooks in CreatePost and CreateComment. The moderator check pattern is: load the post/comment to get its community_id, then query `community_moderators` to verify caller is a mod.

**Image upload** requires the most careful design decision. The grpc-gateway HTTP mux forwards JSON bodies, not multipart form-data. The standard approach is to add a raw `net/http` handler alongside the grpc-gateway mux in `main.go` that accepts `multipart/form-data`, streams the file to MinIO, then writes the MinIO object key back to the posts table. The alternative — pre-signed upload URLs — would require the frontend to make a second HTTP call directly to MinIO, which works but adds complexity. For a backend-controls-everything architecture (consistent with this project), the posts-service HTTP handler approach is preferred.

**OGP scraping** is a goroutine consumer inside the posts-service that reads `post.created` events from Kafka, fetches the `url` field, parses `<meta property="og:...">` tags using `golang.org/x/net/html`, and updates the post record. No external scraping library is needed — the HTML tokenizer in `x/net/html` handles the parsing. The consumer uses `FetchMessage`/`CommitMessages` (same pattern as search-service and messaging-service). Updates to `og_title`/`og_image` require a new migration and repo method.

**Primary recommendation:** Extend the posts-service in three focused waves: (1) moderation proto + schema + repo + service layer, (2) MinIO client + image upload HTTP handler + image_url in proto, (3) OGP Kafka consumer goroutine + og_title/og_image columns.

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Moderator authorization check | API / Backend (posts-service) | — | Posts-service owns communities, posts, and comments data; all moderation writes happen here |
| Community ban enforcement | API / Backend (posts-service) | — | Ban check at CreatePost/CreateComment time; same service has the community_bans table |
| Community description edit | API / Backend (posts-service) | — | Communities table lives in posts-service DB (posts_db) |
| Sticky post | API / Backend (posts-service) | — | is_stickied flag on posts table; ListPosts query returns sticky first |
| Image file upload | API / Backend (posts-service) | MinIO (Object Storage) | posts-service receives multipart, streams to MinIO, stores object key in posts_db |
| Image URL generation | API / Backend (posts-service) | CDN / Static (MinIO) | posts-service stores the public URL; MinIO serves the object |
| OGP scraping | API / Backend (posts-service consumer) | Kafka (trigger) | Goroutine consumer in posts-service reads post.created events and updates posts_db |
| OGP data storage | Database / Storage (posts_db) | — | og_title and og_image columns on posts table |

---

## Standard Stack

### Core (all already in posts-service go.mod)
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/jackc/pgx/v5` | v5.9.2 | PostgreSQL driver | Already in use; pgxpool for connection pooling [VERIFIED: posts go.mod] |
| `github.com/segmentio/kafka-go` | v0.4.51 | Kafka consumer for OGP scraper | Already in use for event producer; consumer pattern identical to search-service and messaging-service [VERIFIED: posts go.mod] |
| `google.golang.org/grpc` | v1.81.0 | gRPC server | Already in use [VERIFIED: posts go.mod] |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | v2.29.0 | HTTP/JSON gateway | Already in use [VERIFIED: posts go.mod] |
| `golang.org/x/net` | v0.54.0 | HTML tokenizer for OGP scraping | Already an indirect dependency via grpc-gateway; `x/net/html` tokenizer handles `<meta>` tag extraction without an external library [VERIFIED: Go proxy 2026-05-08] |
| `go.uber.org/zap` | v1.28.0 | Structured logging | Already in use [VERIFIED: posts go.mod] |
| `github.com/go-playground/validator/v10` | v10.30.2 | Input validation | Already in use [VERIFIED: posts go.mod] |

### New Addition: MinIO Client
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/minio/minio-go/v7` | v7.1.0 | MinIO object storage client | CLAUDE.md notes both minio-go and aws-sdk-go-v2 work against MinIO. minio-go/v7 is the dedicated MinIO client with simpler configuration — no custom EndpointResolver required. Provides `PutObject`, `MakeBucket`, `PresignedGetObject`. [VERIFIED: Go proxy 2026-04-26] |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `minio-go/v7` | `aws-sdk-go-v2/service/s3 v1.101.0` | aws-sdk-go-v2 requires custom `EndpointResolverV2` to override the AWS endpoint; minio-go/v7 accepts a `New("minio:9000", ...)` endpoint directly. Both work per CLAUDE.md. minio-go is simpler for this case. |
| `golang.org/x/net/html` | `github.com/otiai10/opengraph/v2 v2.2.0` | otiai10/opengraph is a convenience wrapper around x/net/html that adds zero features not already available in the stdlib tokenizer for simple meta-tag extraction. Adding a dependency for 20 lines of parsing code is not justified. |
| multipart HTTP handler in posts-service | Pre-signed URL approach | Pre-signed URL requires frontend to call MinIO directly (exposes MinIO to the internet in dev, requires CORS setup). The backend handler approach keeps all upload logic server-side and consistent with the service-owns-its-data pattern. |

**Installation (new dependency only):**
```bash
cd services/posts && go get github.com/minio/minio-go/v7@v7.1.0
```

---

## Architecture Patterns

### System Architecture Diagram

```
[Client / Frontend]
        |
        | POST /api/posts (JSON — text/link posts)
        | POST /api/posts/upload (multipart/form-data — image posts)
        | PATCH /api/posts/{id}/remove (mod action)
        | POST /api/communities/{id}/ban (mod action)
        v
[posts-service HTTP listener :8080]
        |
        |--[grpc-gateway mux]---> gRPC handlers (mod RPCs, community edit, sticky)
        |                               |
        |                               v
        |                         [posts-service gRPC handlers]
        |                               |
        |                               v
        |                         [PostgreSQL posts_db]
        |                         (communities, posts, comments,
        |                          community_bans, community_moderators)
        |
        |--[raw net/http handler: /api/posts/upload]
                |
                +--> MinIO client (minio:9000)
                |         [stores image, returns object key]
                |
                +--> PostRepository.CreateImagePost(communityID, authorID, title, imageKey)
                         [inserts post row with image_key + image_url]

[Kafka: posts.events topic]
        ^                           |
        |                           v
[posts-service producer]    [OGP Consumer goroutine — inside posts-service]
(post.created events)               |
                                    | reads post.created where post_type=link
                                    v
                              HTTP GET url (net/http)
                                    |
                                    v
                              x/net/html tokenizer
                              (extract og:title, og:image)
                                    |
                                    v
                              PostRepository.UpdateOGP(postID, ogTitle, ogImage)
                                    |
                                    v
                              [PostgreSQL posts_db — posts.og_title, posts.og_image]
```

### Recommended Project Structure Changes

All changes land in the existing `services/posts/` module:

```
services/posts/
├── cmd/server/main.go          # Add MinIO client init + image upload HTTP handler registration
├── internal/
│   ├── config/config.go        # Add MINIO_ENDPOINT, MINIO_ACCESS_KEY, MINIO_SECRET_KEY, MINIO_BUCKET
│   ├── repository/
│   │   ├── community_repository.go     # Add IsModerator, IsBanned, BanUser, UnbanUser, UpdateCommunity
│   │   ├── post_repository.go          # Add RemovePost, StickyPost, UpdateOGP, UpdateImageKey
│   │   └── comment_repository.go       # Add RemoveComment
│   ├── service/
│   │   ├── moderation_service.go       # New: RemovePost, RemoveComment, BanUser, UnbanUser, StickyPost
│   │   ├── communities_service.go      # Add UpdateCommunity handler
│   │   ├── posts_service.go            # Add ban check in CreatePost; image post type handling
│   │   └── comments_service.go         # Add ban check in CreateComment
│   └── ogp/
│       └── consumer.go                 # New: Kafka consumer goroutine for OGP scraping
├── migrations/
│   ├── 000005_add_sticky_and_moderation.up.sql    # is_stickied on posts, removed_by on posts+comments
│   ├── 000005_add_sticky_and_moderation.down.sql
│   ├── 000006_create_community_bans.up.sql         # community_bans table
│   ├── 000006_create_community_bans.down.sql
│   └── 000007_add_ogp_and_image_url.up.sql         # og_title, og_image, image_url on posts
│   └── 000007_add_ogp_and_image_url.down.sql
└── proto/                               # (in workspace root proto/)
    ├── communities/v1/communities.proto  # Add UpdateCommunity RPC + BanUser + UnbanUser
    └── posts/v1/posts.proto              # Add RemovePost, StickyPost RPCs + image_url, og_title, og_image fields
```

### Pattern 1: Moderator Authorization Check

**What:** Before any moderator action, verify caller is in `community_moderators` for the target community.
**When to use:** All mod RPCs (remove post, remove comment, ban, unban, sticky, edit community)

```go
// Source: inferred from existing IsMember pattern in community_repository.go
func (r *postgresCommunityRepository) IsModerator(ctx context.Context, communityID, userID string) (bool, error) {
    const query = `
        SELECT EXISTS(
            SELECT 1 FROM community_moderators
            WHERE community_id = $1 AND user_id = $2
        )`
    var exists bool
    err := r.pool.QueryRow(ctx, query, communityID, userID).Scan(&exists)
    return exists, err
}
```

Service layer pattern for mod RPCs:
```go
// Source: modeled on UpdatePost author-check in posts_service.go
post, err := s.postRepo.GetPost(ctx, postID)
// ... error handling ...

isMod, err := s.communityRepo.IsModerator(ctx, post.CommunityID, callerUserID)
if err != nil { return nil, status.Error(codes.Internal, "moderator check failed") }
if !isMod { return nil, status.Error(codes.PermissionDenied, "not a moderator") }

if err := s.postRepo.RemovePost(ctx, postID, callerUserID); err != nil { ... }
```

### Pattern 2: Soft-Remove (is_removed flag)

**What:** Set `is_removed = true` and `removed_by = $caller_id` on the target row. Service layer replaces content with `[removed]` on read.
**When to use:** MOD-01 (RemovePost), MOD-02 (RemoveComment)

```sql
-- Migration 000005: add removed_by to posts (is_removed already exists)
ALTER TABLE posts    ADD COLUMN IF NOT EXISTS removed_by UUID;
ALTER TABLE comments ADD COLUMN IF NOT EXISTS removed_by UUID;
ALTER TABLE posts    ADD COLUMN IF NOT EXISTS is_stickied BOOLEAN NOT NULL DEFAULT false;
```

```go
// Source: inferred from existing DeletePost pattern in post_repository.go
func (r *postgresPostRepository) RemovePost(ctx context.Context, postID, removedBy string) error {
    const query = `
        UPDATE posts
        SET is_removed = true, removed_by = $2::uuid, updated_at = now()
        WHERE id = $1`
    _, err := r.pool.Exec(ctx, query, postID, removedBy)
    return err
}
```

Read-side replacement in GetPost and ListPosts:
```go
// In postToProto or GetPost service method:
if p.IsRemoved {
    proto.Title = "[removed]"
    proto.Body  = "[removed]"
    proto.Url   = ""
}
```

Note: `is_removed` content should be replaced with `[removed]` for all users except moderators. Since Phase 7 has no moderator-only view requirement, always replace on read.

### Pattern 3: Community Ban Table

**What:** `community_bans` table with `(community_id, user_id)` primary key. Ban check at write operations.
**When to use:** MOD-03 (BanUser), MOD-04 (UnbanUser), gated at CreatePost and CreateComment

```sql
-- Migration 000006
CREATE TABLE IF NOT EXISTS community_bans (
    community_id UUID NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    user_id      UUID NOT NULL,
    banned_by    UUID NOT NULL,
    reason       TEXT,
    banned_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY  (community_id, user_id)
);
CREATE INDEX idx_community_bans_user ON community_bans (user_id);
```

Ban check in CreatePost (extend existing IsMember pattern):
```go
// Added after IsMember check in posts_service.go CreatePost
isBanned, err := s.communityRepo.IsBanned(ctx, inp.CommunityID, userID)
if err != nil { return nil, status.Error(codes.Internal, "ban check failed") }
if isBanned  { return nil, status.Error(codes.PermissionDenied, "you are banned from this community") }
```

### Pattern 4: Sticky Post

**What:** Set `is_stickied = true` on a post; clear previous sticky in same community atomically.
**When to use:** MOD-06

```sql
-- In StickyPost repository method (single transaction):
BEGIN;
UPDATE posts SET is_stickied = false, updated_at = now()
WHERE community_id = $1 AND is_stickied = true AND id != $2;
UPDATE posts SET is_stickied = true, updated_at = now()
WHERE id = $2;
COMMIT;
```

Feed ordering in ListPosts — sticky post floats to top regardless of sort:
```sql
-- Prepend sticky query before cursor-paginated results:
-- 1. Query: SELECT ... FROM posts WHERE community_id=$1 AND is_stickied=true AND NOT is_removed AND NOT is_deleted LIMIT 1
-- 2. Then run normal ListPosts with cursor, filtering out the sticky post_id from results
```

**Important:** The sticky post must be excluded from the normal paginated results to avoid duplication. Use `AND id != $sticky_id` in the ListPosts WHERE clause when a sticky exists.

### Pattern 5: Image Upload HTTP Handler

**What:** A raw `net/http` handler (not grpc-gateway) registered on `/api/posts/upload` that accepts `multipart/form-data`, streams the file to MinIO, and returns the created post JSON.
**When to use:** MEDIA-01 — image post creation

```go
// Source: [ASSUMED] — standard net/http multipart pattern + minio-go PutObject API
// minio-go v7 documentation: https://github.com/minio/minio-go

// MinIO client initialization in main.go:
minioClient, err := minio.New("minio:9000", &minio.Options{
    Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
    Secure: false, // HTTP in dev (Docker Compose)
})

// Upload handler:
func uploadImageHandler(minioClient *minio.Client, postRepo repository.PostRepository, ...) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        r.ParseMultipartForm(10 << 20) // 10 MB max
        file, header, _ := r.FormFile("image")
        defer file.Close()

        objectKey := uuid.NewString() + filepath.Ext(header.Filename)
        _, err := minioClient.PutObject(r.Context(),
            "posts-images",         // bucket name
            objectKey,
            file,
            header.Size,
            minio.PutObjectOptions{ContentType: header.Header.Get("Content-Type")},
        )
        // ... create post with image_key, return JSON response
    }
}
```

**Bucket setup:** MinIO bucket `posts-images` must be created at service startup if it does not exist:
```go
// In main.go startup sequence, after minioClient is initialized:
exists, err := minioClient.BucketExists(ctx, "posts-images")
if err != nil { logger.Fatal("bucket check failed", zap.Error(err)) }
if !exists {
    if err := minioClient.MakeBucket(ctx, "posts-images", minio.MakeBucketOptions{}); err != nil {
        logger.Fatal("bucket creation failed", zap.Error(err))
    }
    // Set public-read policy so image URLs are directly accessible
    policy := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::posts-images/*"]}]}`
    minioClient.SetBucketPolicy(ctx, "posts-images", policy)
}
```

### Pattern 6: OGP Consumer Goroutine

**What:** A Kafka consumer that reads `posts.events`, filters for `post.created` where `post_type == "link"`, fetches the URL, extracts `og:title` and `og:image` using `x/net/html`, and writes results to `posts.og_title` / `posts.og_image`.
**When to use:** MEDIA-03

Consumer group ID must be distinct from the search-service consumer: `"ogp-scraper-posts"`.

```go
// Source: modeled on messaging-service consumer pattern (services/messaging/internal/consumer/consumer.go)
// and search-service consumer pattern (services/search/internal/consumer/consumer.go)

package ogp

import (
    "context"
    "io"
    "net/http"
    "strings"
    "golang.org/x/net/html"
    kafka "github.com/segmentio/kafka-go"
)

// Scrape fetches ogTitle and ogImage from a URL's Open Graph meta tags.
// Returns empty strings if the URL is unreachable or tags are absent.
func Scrape(ctx context.Context, rawURL string) (ogTitle, ogImage string) {
    req, _ := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
    req.Header.Set("User-Agent", "reddit-clone-ogp-scraper/1.0")
    resp, err := http.DefaultClient.Do(req)
    if err != nil || resp.StatusCode >= 400 { return }
    defer resp.Body.Close()

    limited := io.LimitReader(resp.Body, 512*1024) // 512 KB max
    z := html.NewTokenizer(limited)
    for {
        tt := z.Next()
        if tt == html.ErrorToken { return }
        if tt != html.StartTagToken && tt != html.SelfClosingTagToken { continue }
        t := z.Token()
        if t.Data != "meta" { continue }
        var prop, content string
        for _, a := range t.Attr {
            switch strings.ToLower(a.Key) {
            case "property": prop = a.Val
            case "content":  content = a.Val
            }
        }
        switch prop {
        case "og:title": ogTitle = content
        case "og:image": ogImage = content
        }
        if ogTitle != "" && ogImage != "" { return }
    }
}
```

OGP migration additions:
```sql
-- Migration 000007
ALTER TABLE posts ADD COLUMN IF NOT EXISTS image_url TEXT;
ALTER TABLE posts ADD COLUMN IF NOT EXISTS og_title  TEXT;
ALTER TABLE posts ADD COLUMN IF NOT EXISTS og_image  TEXT;
```

### Pattern 7: proto Extensions

The following proto changes are required. All new RPCs follow the existing grpc-gateway HTTP annotation pattern.

**communities.proto additions:**
```protobuf
// New message for community moderation actions
message UpdateCommunityRequest {
  string community_id = 1;
  string description  = 2;
}
message UpdateCommunityResponse {
  Community community = 1;
}

message BanUserRequest {
  string community_id = 1;
  string user_id      = 2;
  string reason       = 3;
}
message BanUserResponse {}

message UnbanUserRequest {
  string community_id = 1;
  string user_id      = 2;
}
message UnbanUserResponse {}

// New RPCs in CommunitiesService:
rpc UpdateCommunity(UpdateCommunityRequest) returns (UpdateCommunityResponse) {
  option (google.api.http) = { patch: "/api/communities/{community_id}" body: "*" };
}
rpc BanUser(BanUserRequest) returns (BanUserResponse) {
  option (google.api.http) = { post: "/api/communities/{community_id}/bans" body: "*" };
}
rpc UnbanUser(UnbanUserRequest) returns (UnbanUserResponse) {
  option (google.api.http) = { delete: "/api/communities/{community_id}/bans/{user_id}" };
}
```

**posts.proto additions:**
```protobuf
// New fields in Post message:
bool   is_removed = 15;
bool   is_stickied = 16;
string image_url = 17;
string og_title  = 18;
string og_image  = 19;

// New messages:
message RemovePostRequest  { string post_id    = 1; }
message RemovePostResponse {}
message StickyPostRequest  { string post_id    = 1; bool sticky = 2; }
message StickyPostResponse { Post post = 1; }

// New RPCs in PostsService:
rpc RemovePost(RemovePostRequest) returns (RemovePostResponse) {
  option (google.api.http) = { patch: "/api/posts/{post_id}/remove" body: "*" };
}
rpc StickyPost(StickyPostRequest) returns (StickyPostResponse) {
  option (google.api.http) = { patch: "/api/posts/{post_id}/sticky" body: "*" };
}
```

**comments.proto additions (in the existing proto/comments/v1/comments.proto):**
```protobuf
// New field in Comment message:
bool is_removed = 15;

// New messages:
message RemoveCommentRequest  { string comment_id = 1; }
message RemoveCommentResponse {}

// New RPC in CommentsService:
rpc RemoveComment(RemoveCommentRequest) returns (RemoveCommentResponse) {
  option (google.api.http) = { patch: "/api/comments/{comment_id}/remove" body: "*" };
}
```

### Anti-Patterns to Avoid

- **Moderator check in a separate gRPC call:** Do NOT call a separate `CheckModerator` gRPC endpoint per request. Query `community_moderators` directly in the posts-service repository — the table lives in the same DB (posts_db). Cross-service calls for authorization are an anti-pattern here.
- **Streaming the entire image through grpc-gateway:** grpc-gateway JSON transcoding is not designed for binary file uploads. Attempting to base64-encode the image in the proto body will hit request size limits and lose streaming benefits. Always use the raw `net/http` handler for file uploads.
- **Using the same Kafka consumer group ID as search-service:** The OGP scraper must use its own consumer group (`"ogp-scraper-posts"`) so it gets independent offset tracking from the search-service group (`"search-service-posts"`).
- **Blocking CreatePost on OGP scraping:** OGP scraping is async — triggered by a Kafka consumer, not inline in the HTTP handler. CreatePost should return immediately after writing the post row.
- **Hardcoding MinIO credentials:** Add `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_ENDPOINT`, and `MINIO_BUCKET` to the config struct and docker-compose environment. Never hardcode.
- **Running `pg_isready` / health checks on MinIO at startup:** MinIO's health check URL is `http://minio:9000/minio/health/live` — the docker-compose already has this. The service should wait for the MinIO container via Docker Compose `depends_on: condition: service_healthy`.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| S3-compatible object storage client | Custom HTTP client for MinIO API | `minio-go/v7` | S3 API has presigned URL signing, multipart uploads, error retries, MD5 verification — all non-trivial to re-implement |
| HTML parsing for OGP | Custom `strings.Index` scanner | `golang.org/x/net/html` tokenizer | HTML is not regular; attributes can appear in any order, entities need decoding, truncated responses need graceful handling |
| Duplicate sticky post logic | Application-layer dedup | PostgreSQL transaction (UPDATE + UPDATE) | Atomicity: two updates in one transaction is the only way to ensure only one sticky post per community without a race condition |
| Image MIME type validation | Extension-based check | `header.Header.Get("Content-Type")` + allowlist | Extensions can be spoofed; browsers set the MIME type correctly on `Content-Type` in multipart headers |

**Key insight:** The MinIO and HTML parsing problems each have subtle edge cases (retry on 503, broken HTML, UTF-8 encoding in meta tags, multipart boundary parsing) that are solved correctly in the standard libraries. The value of Phase 7 is the integration, not reimplementing these algorithms.

---

## Runtime State Inventory

Not applicable. This is an extension phase adding new tables to the existing `posts_db` and a new object storage bucket to the existing MinIO container. No renames or data migrations of existing data are required.

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| Stored data | posts_db schema (communities, posts, comments tables exist) | New migrations 000005–000007 add columns and a new table; existing rows gain NULL/default values |
| Live service config | MinIO container running with `posts-images` bucket NOT yet created | Bucket creation at service startup via `MakeBucket` (idempotent check via `BucketExists`) |
| OS-registered state | None | None |
| Secrets/env vars | `MINIO_ROOT_USER=minioadmin`, `MINIO_ROOT_PASSWORD=minioadmin` in docker-compose | Add `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_ENDPOINT`, `MINIO_BUCKET` env vars to posts-service in docker-compose |
| Build artifacts | None — posts-service binary rebuilt from source | None beyond normal `docker compose build` |

---

## Common Pitfalls

### Pitfall 1: grpc-gateway Cannot Forward Multipart File Uploads
**What goes wrong:** Developer adds a `CreateImagePost` proto RPC and attempts to submit an image via the grpc-gateway HTTP handler. The gateway expects a JSON body; sending `multipart/form-data` results in a 400 or the binary being silently dropped.
**Why it happens:** grpc-gateway translates HTTP/JSON to gRPC protobuf. Protobuf `bytes` fields would require base64 encoding the entire image in the JSON body — inefficient and limited by message size.
**How to avoid:** Register a separate raw `net/http.HandleFunc` for `/api/posts/upload` on the same HTTP mux before starting the gateway. This handler calls MinIO directly and then inserts the post row via the repository.
**Warning signs:** `"unexpected end of JSON input"` errors, or the image field arriving as empty bytes.

### Pitfall 2: OGP Consumer Group Collision with Search Service
**What goes wrong:** Both the search-service consumer and the new OGP consumer read from `posts.events`. If they share a consumer group ID (`"search-service-posts"`), only one instance receives each message — the OGP scraper never processes `post.created` events.
**Why it happens:** Kafka partitions a topic's messages across all consumers in a group. Two services sharing a group compete for the same messages.
**How to avoid:** Use `GroupID: "ogp-scraper-posts"` in the OGP consumer's `kafka.ReaderConfig`.
**Warning signs:** OGP fields remain NULL after link post creation.

### Pitfall 3: Race Condition in Ban Check After Member Check
**What goes wrong:** A user passes the `IsMember` check and the `IsBanned` check, but between the two queries, a moderator bans them. The user submits the post. The ban takes effect only for future requests.
**Why it happens:** Two sequential database queries are not atomic.
**How to avoid:** This is an acceptable eventual-consistency trade-off. The window is milliseconds. A simultaneous `SELECT EXISTS(... community_bans ...)` wrapped in the same CHECK or via a single SQL query combining both conditions is the optimal fix, but the risk is low enough that two sequential checks are acceptable for this portfolio project.
**Warning signs:** Not a bug in practice; architectural note only.

### Pitfall 4: Sticky Post Appearing Twice in Feed
**What goes wrong:** The sticky post is returned as the first result AND again in its natural sort position in the cursor-paginated results.
**Why it happens:** The ListPosts implementation does not exclude the sticky post from the paginated query.
**How to avoid:** After fetching the sticky post separately, pass its ID as an exclusion parameter to the paginated query: `AND id != $sticky_id`. This requires a small change to the `ListPosts` repository method signature.
**Warning signs:** Frontend shows the same post at position 1 and position N.

### Pitfall 5: MinIO Bucket Policy Not Set (Images Return 403)
**What goes wrong:** Images are uploaded successfully but the frontend receives 403 Forbidden when trying to display them via the stored URL.
**Why it happens:** MinIO buckets default to private-read. The stored `image_url` is a direct MinIO URL (e.g., `http://minio:9000/posts-images/abc.jpg`) that requires authentication.
**How to avoid:** Set the `posts-images` bucket policy to public-read at startup (see Pattern 5 code), or generate pre-signed URLs at read time in `GetPost`/`ListPosts` and store the object key (not the full URL) in the posts table.
**Recommendation:** For simplicity, set public-read bucket policy at startup. Store `http://localhost:9000/posts-images/{key}` as the `image_url`. Pre-signed URLs add expiration complexity that is not needed in this portfolio context.
**Warning signs:** `<Error><Code>AccessDenied</Code>` in browser network tab when loading images.

### Pitfall 6: OGP Scraper Consuming Non-Link Post Events
**What goes wrong:** The OGP consumer processes `post.created` events for text and image posts, fails to find a URL, logs an error, and wastes cycles.
**Why it happens:** The `post.created` event payload includes `post_type` but the consumer does not check it before fetching the URL.
**How to avoid:** In `processMessage`, after unmarshalling the `postCreatedEvent`, check `e.PostType == "link"` before calling `ogp.Scrape`. Skip non-link types with a debug log.
**Warning signs:** OGP scraper logs showing fetches to empty URLs or `http://` errors.

---

## Code Examples

### MinIO Client Initialization (main.go)
```go
// Source: minio-go v7 README [ASSUMED from minio-go v7 API, verified module exists at v7.1.0]
import (
    "github.com/minio/minio-go/v7"
    "github.com/minio/minio-go/v7/pkg/credentials"
)

minioClient, err := minio.New(cfg.MinioEndpoint, &minio.Options{
    Creds:  credentials.NewStaticV4(cfg.MinioAccessKey, cfg.MinioSecretKey, ""),
    Secure: false,
})
if err != nil {
    logger.Fatal("failed to create minio client", zap.Error(err))
}
```

### Image Upload Handler
```go
// Source: [ASSUMED] — standard net/http multipart + minio-go PutObject
func registerImageUploadHandler(mux *http.ServeMux, minioClient *minio.Client, postRepo repository.PostRepository, communityRepo repository.CommunityRepository, bucket string, logger *zap.Logger) {
    mux.HandleFunc("/api/posts/upload", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
            return
        }

        userID := r.Header.Get("X-User-Id") // Traefik sets this
        if userID == "" {
            http.Error(w, "unauthenticated", http.StatusUnauthorized)
            return
        }

        if err := r.ParseMultipartForm(10 << 20); err != nil { // 10 MB limit
            http.Error(w, "file too large", http.StatusBadRequest)
            return
        }
        file, header, err := r.FormFile("image")
        if err != nil {
            http.Error(w, "image field required", http.StatusBadRequest)
            return
        }
        defer file.Close()

        // Validate MIME type
        contentType := header.Header.Get("Content-Type")
        if !strings.HasPrefix(contentType, "image/") {
            http.Error(w, "only image uploads are allowed", http.StatusBadRequest)
            return
        }

        objectKey := uuid.NewString() + filepath.Ext(header.Filename)
        _, err = minioClient.PutObject(r.Context(), bucket, objectKey, file, header.Size,
            minio.PutObjectOptions{ContentType: contentType})
        if err != nil {
            logger.Error("minio put object failed", zap.Error(err))
            http.Error(w, "upload failed", http.StatusInternalServerError)
            return
        }

        imageURL := fmt.Sprintf("http://%s/%s/%s", cfg.MinioEndpoint, bucket, objectKey)
        communityID := r.FormValue("community_id")
        title := r.FormValue("title")

        post, err := postRepo.CreatePost(r.Context(), communityID, userID, title, nil, nil, "image")
        // ... update image_key + image_url, return JSON
    })
}
```

### OGP Consumer Run Loop
```go
// Source: modeled on services/messaging/internal/consumer/consumer.go [VERIFIED: codebase]
func (c *OGPConsumer) Run(ctx context.Context) {
    r := kafka.NewReader(kafka.ReaderConfig{
        Brokers:  c.brokers,
        GroupID:  "ogp-scraper-posts",   // MUST differ from "search-service-posts"
        Topic:    "posts.events",
        MaxBytes: 10e6,
    })
    defer r.Close()

    for {
        msg, err := r.FetchMessage(ctx)
        if err != nil {
            if ctx.Err() != nil { return }
            c.logger.Error("ogp kafka fetch error", zap.Error(err))
            continue
        }
        if err := c.processMessage(ctx, msg); err != nil {
            c.logger.Error("ogp process failed -- not committing", zap.Error(err))
            continue
        }
        r.CommitMessages(ctx, msg)
    }
}
```

### Moderator Check Repository Method
```go
// Source: modeled on IsMember in services/posts/internal/repository/community_repository.go [VERIFIED: codebase]
func (r *postgresCommunityRepository) IsModerator(ctx context.Context, communityID, userID string) (bool, error) {
    const query = `
        SELECT EXISTS(
            SELECT 1 FROM community_moderators
            WHERE community_id = $1 AND user_id = $2
        )`
    var exists bool
    err := r.pool.QueryRow(ctx, query, communityID, userID).Scan(&exists)
    if err != nil {
        return false, fmt.Errorf("is moderator: %w", err)
    }
    return exists, nil
}
```

### RemovePost Repository Method
```go
// Source: modeled on DeletePost in services/posts/internal/repository/post_repository.go [VERIFIED: codebase]
func (r *postgresPostRepository) RemovePost(ctx context.Context, postID, removedBy string) error {
    const query = `
        UPDATE posts
        SET is_removed = true, removed_by = $2::uuid, updated_at = now()
        WHERE id = $1 AND NOT is_deleted`
    _, err := r.pool.Exec(ctx, query, postID, removedBy)
    return err
}
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Zookeeper + Kafka | KRaft-native Kafka 4.0 | Kafka 4.0 (2025) | Already adopted in Phase 1 — no impact for Phase 7 |
| `lib/pq` PostgreSQL driver | `pgx/v5` | Go ecosystem shift ~2022 | Already adopted — `pgx` is used throughout |
| aws-sdk-go v1 for S3 | `aws-sdk-go-v2` | 2021 | CLAUDE.md already specifies v2; but minio-go/v7 is simpler for MinIO-specific use |
| protoc + protoc-gen-* directly | `buf generate` | buf CLI 2021 | Already adopted — `buf generate` produces stubs |

**Deprecated/outdated:**
- `github.com/golang/protobuf`: Old v1 API — not used in this project (correct: using `google.golang.org/protobuf`)
- `docker-compose` v1 (Python): Not used — project uses `docker compose` v2 plugin throughout

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | minio-go v7 `minio.New(endpoint, options)` API accepts a plain `host:port` string (no scheme required) | Standard Stack + Code Examples | If the API changed in v7.1.0, the initialization code pattern would need updating; unlikely given module is current |
| A2 | The grpc-gateway HTTP mux (`runtime.NewServeMux()`) and a raw `net/http` mux can coexist on the same port via a `http.Handler` that routes by path prefix | Pattern 5: Image Upload | If grpc-gateway's mux does not compose cleanly with raw handlers, a separate port would be needed |
| A3 | `golang.org/x/net/html` tokenizer is already an indirect dependency via grpc-gateway and does not require an explicit `go get` | Standard Stack | If x/net is not available as an indirect dep, an explicit `go get` is required — low risk |
| A4 | MinIO's default bucket policy blocks public reads and requires either a policy change or pre-signed URLs to serve images to browsers | Pattern 5 + Pitfall 5 | If MinIO allows public read by default on some image types, the policy step is unnecessary but harmless |
| A5 | The `post.created` Kafka event payload from posts_service.go already includes `post_type` in the JSON body | Pattern 6: OGP Consumer | Reviewing posts_service.go CreatePost: the event payload does NOT currently include `post_type` — this is a gap that the plan must address (add `post_type` to the Kafka event payload) |

**A5 is a critical finding:** Looking at `posts_service.go` line 114-122, the `post.created` event does NOT include `post_type`. The planner must add `post_type` to the Kafka event payload in `CreatePost` as part of this phase.

---

## Open Questions (RESOLVED)

1. **RESOLVED: Public URL vs pre-signed URL for image access** (implemented in 07-03-PLAN.md Task 2)
   - What we know: MinIO supports both. Public bucket policy gives a permanent URL; pre-signed URLs expire.
   - What's unclear: Whether the portfolio demo needs image links to be shareable long-term (permanent URL is better) or secure (pre-signed is better).
   - Resolution: Use public bucket policy + permanent URL for portfolio simplicity. Implemented in Plan 03 Task 2 — `SetBucketPolicy` with public-read at startup, `image_url` stores permanent `http://minio:9000/posts-images/{key}` URL.

2. **RESOLVED: OGP scraper timeout and failure handling** (implemented in 07-04-PLAN.md Task 1)
   - What we know: Some URLs will timeout, return 404, or have no OG tags.
   - What's unclear: Should a scrape failure retry from Kafka (retry = do not commit offset) or accept failure (commit offset and leave og fields NULL)?
   - Resolution: Accept failure — commit the offset and leave og fields NULL. Implemented in Plan 04 consumer.go: on processMessage error, offset is committed to avoid blocking the consumer.

3. **RESOLVED: Image size and type limits** (implemented in 07-03-PLAN.md Task 1)
   - What we know: The upload handler should reject non-image MIME types.
   - What's unclear: Whether a maximum file size (10 MB? 5 MB?) should be enforced at the HTTP layer or the MinIO layer.
   - Resolution: 10 MB limit in `ParseMultipartForm(10 << 20)` at the HTTP layer. Implemented in Plan 03 image_upload.go with MIME allowlist (`image/jpeg`, `image/png`, `image/gif`, `image/webp`).

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | Backend builds | ✓ | 1.26.3 | — |
| Docker | docker compose up | ✓ | 28.3.2 | — |
| MinIO container | MEDIA-01, MEDIA-02 | ✓ (in docker-compose) | minio/minio:latest | — |
| Kafka container | MEDIA-03 (OGP consumer) | ✓ (in docker-compose, Phase 1) | apache/kafka:4.0.2 | — |
| PostgreSQL posts_db | MOD-01 to MOD-06 | ✓ (postgres-posts in docker-compose) | 17-bookworm | — |
| `minio-go/v7` | MEDIA-01 | New dependency — not in go.mod yet | v7.1.0 available | — |
| `golang.org/x/net/html` | MEDIA-03 | ✓ (indirect dep via grpc-gateway) | v0.54.0 | — |
| buf CLI | Proto regeneration | [ASSUMED from Phase 1 setup] | v1.69.0 | `make proto` fails — install buf |

**Missing dependencies with no fallback:** None blocking.

**Missing dependencies requiring action:**
- `minio-go/v7 v7.1.0` — must be added: `cd services/posts && go get github.com/minio/minio-go/v7@v7.1.0`
- `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET` env vars must be added to docker-compose `posts-service` stanza

---

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go testing + testify v1.11.1 + testcontainers-go v0.42.0 |
| Config file | Build tag `//go:build integration` (see `services/posts/internal/repository/*_test.go`) |
| Quick run command | `cd services/posts && go test ./internal/service/... -v -run TestRemovePost` |
| Full suite command | `cd services/posts && go test ./... -tags=integration -v` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| MOD-01 | RemovePost sets is_removed=true; GetPost returns `[removed]` | unit (service) + integration (repository) | `go test ./internal/service/... -run TestRemovePost` | ❌ Wave 0 |
| MOD-02 | RemoveComment sets is_removed=true on comment | unit + integration | `go test ./internal/service/... -run TestRemoveComment` | ❌ Wave 0 |
| MOD-03 | BanUser creates row in community_bans; CreatePost returns PermissionDenied for banned user | unit + integration | `go test ./internal/service/... -run TestBanUser` | ❌ Wave 0 |
| MOD-04 | UnbanUser removes row; banned user can post again | unit | `go test ./internal/service/... -run TestUnbanUser` | ❌ Wave 0 |
| MOD-05 | UpdateCommunity sets new description; GetCommunity returns updated description | unit + integration | `go test ./internal/service/... -run TestUpdateCommunity` | ❌ Wave 0 |
| MOD-06 | StickyPost sets is_stickied=true; ListPosts returns sticky post first | unit + integration | `go test ./internal/service/... -run TestStickyPost` | ❌ Wave 0 |
| MEDIA-01 | Image upload handler returns 200 with post_id; MinIO object exists | integration (HTTP handler) | `go test ./internal/service/... -tags=integration -run TestImageUpload` | ❌ Wave 0 |
| MEDIA-02 | GetPost returns image_url for image posts | unit | `go test ./internal/service/... -run TestGetImagePost` | ❌ Wave 0 |
| MEDIA-03 | OGP consumer reads post.created, scrapes og:title+og:image, updates post | unit (consumer) | `go test ./internal/ogp/... -run TestOGPConsumer` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `cd services/posts && go test ./internal/service/... -v -run TestRemovePost -run TestBanUser -run TestStickyPost`
- **Per wave merge:** `cd services/posts && go test ./... -tags=integration -v`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps
- [ ] `services/posts/internal/service/moderation_service_test.go` — covers MOD-01, MOD-02, MOD-03, MOD-04, MOD-05, MOD-06
- [ ] `services/posts/internal/repository/community_repository_test.go` — extend with TestIsModerator, TestBanUser, TestUnbanUser, TestUpdateCommunity
- [ ] `services/posts/internal/repository/post_repository_test.go` — extend with TestRemovePost, TestStickyPost, TestUpdateOGP
- [ ] `services/posts/internal/ogp/consumer_test.go` — covers MEDIA-03 (unit test with mock HTTP server and mock post repo)

---

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | Auth handled by Traefik JWT middleware (Phase 8) + X-User-ID header |
| V3 Session Management | no | Session management in auth-service (Phase 2) |
| V4 Access Control | yes | IsModerator check before all mod RPCs; IsBanned check before CreatePost/CreateComment |
| V5 Input Validation | yes | `validator/v10` struct tags; MIME type check on image upload; URL length/format check before OGP fetch |
| V6 Cryptography | no | No new encryption; MinIO credentials passed as env vars |

### Known Threat Patterns for this Stack

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| IDOR: user removes another user's content by guessing post_id | Tampering | IsModerator check — only mods of the post's community can remove it |
| Ban bypass: user creates second account to evade ban | Spoofing | Out of scope for v1 — user_id-based bans only |
| SSRF via OGP scraper: link post URL points to internal service | Tampering | Add URL blocklist in OGP scraper: reject `localhost`, `127.0.0.1`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16` before fetching |
| Image upload polyglot attack (disguised executable) | Tampering | MIME type allowlist (`image/jpeg`, `image/png`, `image/gif`, `image/webp`) + reject if Content-Type missing |
| Moderator action on cross-community content | Elevation of Privilege | GetPost → use post.CommunityID to check moderator table, not client-supplied community_id |
| SQL injection in removed_by column | Tampering | Parameterized query (`$2::uuid` cast) — already the pattern throughout this codebase |

**SSRF mitigation for OGP scraper** is the most important new security requirement. Without it, a user could create a link post pointing to `http://postgres-auth:5432/` or `http://redis:6379/` and the scraper would attempt to connect.

---

## Sources

### Primary (HIGH confidence)
- `services/posts/migrations/000002_create_posts.up.sql` — confirms `is_removed`, `image_key` columns already exist in posts table [VERIFIED: codebase]
- `services/posts/migrations/000004_create_comments.up.sql` — confirms `is_removed` column already exists in comments table [VERIFIED: codebase]
- `services/posts/migrations/000001_create_communities.up.sql` — confirms `community_moderators` table already exists [VERIFIED: codebase]
- `services/posts/internal/repository/community_repository.go` — confirms `IsMember` pattern for authorization checks [VERIFIED: codebase]
- `services/posts/internal/service/posts_service.go` — confirms membership gate pattern in CreatePost [VERIFIED: codebase]
- `services/search/internal/consumer/consumer.go` — confirms FetchMessage/CommitMessages Kafka consumer pattern [VERIFIED: codebase]
- `services/messaging/internal/consumer/consumer.go` — confirms same Kafka consumer pattern for notification service [VERIFIED: codebase]
- `services/posts/internal/events/producer.go` — confirms event producer pattern and fire-and-forget model [VERIFIED: codebase]
- `docker-compose.yml` — confirms MinIO container `minio:9000` already running with `minioadmin/minioadmin` credentials [VERIFIED: codebase]
- Go proxy `proxy.golang.org` — `github.com/minio/minio-go/v7@v7.1.0` (2026-04-26) [VERIFIED: Go proxy]
- Go proxy `proxy.golang.org` — `golang.org/x/net@v0.54.0` (2026-05-08) [VERIFIED: Go proxy]

### Secondary (MEDIUM confidence)
- CLAUDE.md — "The AWS Go SDK (github.com/aws/aws-sdk-go-v2) works against MinIO without changes" [CITED: CLAUDE.md]
- CLAUDE.md — `minio/minio:latest` recommended for Docker Compose, `RELEASE.2025-09-07T16-13-09Z` for K8s [CITED: CLAUDE.md]

### Tertiary (LOW confidence — assumptions only)
- minio-go v7 `minio.New(endpoint, options)` initialization API [ASSUMED: A1 — based on training knowledge of minio-go v7 API, not verified against v7.1.0 source in this session]
- grpc-gateway mux + raw net/http handler coexistence pattern [ASSUMED: A2 — standard Go http.Handler composition]

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — all libraries verified via Go module proxy or already in go.mod
- Architecture (moderation + Kafka consumer): HIGH — patterns directly derived from existing codebase (IsMember, producer, search consumer, messaging consumer)
- Architecture (MinIO upload handler): MEDIUM — minio-go v7 API assumed from training knowledge (module version verified)
- Pitfalls: HIGH — derived from careful analysis of existing code patterns and known grpc-gateway limitations

**Research date:** 2026-05-10
**Valid until:** 2026-06-10 (minio-go v7 and AWS SDK stable; x/net stable)
