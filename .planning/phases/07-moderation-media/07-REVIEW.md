---
phase: 07-moderation-media
reviewed: 2026-05-10T00:00:00Z
depth: standard
files_reviewed: 28
files_reviewed_list:
  - gen/go/comments/v1/comments.pb.go
  - gen/go/comments/v1/comments.pb.gw.go
  - gen/go/comments/v1/comments_grpc.pb.go
  - gen/go/communities/v1/communities.pb.go
  - gen/go/communities/v1/communities.pb.gw.go
  - gen/go/communities/v1/communities_grpc.pb.go
  - gen/go/posts/v1/posts.pb.go
  - gen/go/posts/v1/posts.pb.gw.go
  - gen/go/posts/v1/posts_grpc.pb.go
  - proto/comments/v1/comments.proto
  - proto/communities/v1/communities.proto
  - proto/posts/v1/posts.proto
  - services/posts/cmd/server/main.go
  - services/posts/go.mod
  - services/posts/internal/config/config.go
  - services/posts/internal/ogp/consumer.go
  - services/posts/internal/ogp/scraper.go
  - services/posts/internal/repository/comment_repository.go
  - services/posts/internal/repository/community_repository.go
  - services/posts/internal/repository/post_repository.go
  - services/posts/internal/service/comments_service.go
  - services/posts/internal/service/communities_service.go
  - services/posts/internal/service/image_upload.go
  - services/posts/internal/service/moderation_service.go
  - services/posts/internal/service/posts_service.go
  - services/posts/migrations/000006_add_sticky_and_removed_by.down.sql
  - services/posts/migrations/000006_add_sticky_and_removed_by.up.sql
  - services/posts/migrations/000007_create_community_bans.down.sql
  - services/posts/migrations/000007_create_community_bans.up.sql
  - services/posts/migrations/000008_add_ogp_and_image_url.down.sql
  - services/posts/migrations/000008_add_ogp_and_image_url.up.sql
findings:
  critical: 9
  warning: 7
  info: 3
  total: 19
status: issues_found
---

# Phase 07: Code Review Report

**Reviewed:** 2026-05-10T00:00:00Z
**Depth:** standard
**Files Reviewed:** 28
**Status:** issues_found

## Summary

This phase delivers moderation (remove post/comment, ban/unban, sticky), image upload via MinIO, and OGP scraping via Kafka. The implementation is structurally sound but contains a set of serious defects concentrated in four areas: (1) the moderation service implementation is entirely missing — `moderation_service.go` does not exist while all proto RPCs that need it are registered and exposed; (2) moderation-specific state (`is_removed`, `is_stickied`, `og_title`, `og_image`, `image_url`) is never mapped through `postToProto` or `commentToProto`, so clients receive stale zero-value data; (3) the image upload handler trusts the client-supplied `Content-Type` header for MIME validation instead of sniffing the actual bytes — a classic MIME bypass; and (4) the SSRF blocklist in the OGP scraper is vulnerable to DNS rebinding because the resolved IPs are checked before the HTTP connection is opened, not at connection time. Multiple authorization gaps exist for moderation endpoints. Several of these are ship-blocking.

---

## Critical Issues

### CR-01: moderation_service.go Does Not Exist — RemovePost, StickyPost, RemoveComment RPCs Have No Implementation

**File:** `services/posts/internal/service/moderation_service.go`
**Issue:** The file listed in the phase plan does not exist on disk. The proto contracts define `RemovePost`, `StickyPost`, `RemoveComment`, and the communities service defines `BanUser`, `UnbanUser`, `UpdateCommunity` — all require moderator authorization checks. The `PostsService` and `CommentsService` gRPC servers embed `UnimplementedPostsServiceServer` / `UnimplementedCommentsServiceServer`, so calls to `RemovePost`, `StickyPost`, and `RemoveComment` return `codes.Unimplemented` at runtime. The `moderation_service_test.go` file confirms these are in a "RED" state with every test body calling `t.Fatal("not implemented")`. All three test suites will fail on `go test ./...`. This is not an accepted-risk stub — it is a core deliverable of this phase that is entirely absent.
**Fix:** Implement `moderation_service.go` with the `RemovePost`, `StickyPost`, and `RemoveComment` RPC methods on the appropriate servers. Each method must call `communityRepo.IsModerator` before performing the action and return `codes.PermissionDenied` when the check fails.

---

### CR-02: BanUser and UnbanUser RPCs Have No Authorization Check — Any Authenticated User Can Ban

**File:** `services/posts/internal/service/communities_service.go`
**Issue:** The `CommunitiesService` proto defines `BanUser` and `UnbanUser` RPCs. The `CommunitiesServer` struct embeds `UnimplementedCommunitiesServiceServer`, so the methods return `codes.Unimplemented` today, but when they are wired up there is no implementation in `communities_service.go`. More critically, neither `BanUser` nor `UnbanUser` nor `UpdateCommunity` are implemented in any service file. The `communityRepo` exposes `BanUser`, `UnbanUser`, and `UpdateCommunity` in its interface, but `communities_service.go` only implements `CreateCommunity`, `GetCommunity`, `JoinCommunity`, and `LeaveCommunity`. Any moderator-only operation on communities has no authorization gate in the service layer.
**Fix:** Add `BanUser`, `UnbanUser`, and `UpdateCommunity` handler methods to `CommunitiesServer`, each guarded by `s.repo.IsModerator(ctx, communityID, userID)` returning `codes.PermissionDenied` if the check fails.

---

### CR-03: SSRF — DNS Rebinding Bypasses IP Blocklist in OGP Scraper

**File:** `services/posts/internal/ogp/scraper.go:62-73`
**Issue:** The SSRF mitigation resolves the hostname to IPs at line 64 and checks them against the blocklist, then constructs an `http.Client` and makes the actual request at line 96. Between the DNS resolution and the TCP connection, a DNS rebinding attack can cause the hostname to resolve to a private IP (e.g., `169.254.169.254` for cloud IMDS, or any RFC-1918 address). The blocklist check passes on the first DNS lookup; the follow-up HTTP connection uses a fresh OS DNS resolution that can return a different IP. The `CheckRedirect` hook performs a second blocklist check on redirect targets, which is correct, but the initial request is still vulnerable.

Additionally, the blocklist is missing several critical ranges:
- `169.254.0.0/16` (link-local / AWS IMDS `169.254.169.254`)
- `100.64.0.0/10` (CGNAT / shared address space, RFC 6598)
- `0.0.0.0/8`

**Fix:** Use a custom `net.Dialer` with a `DialContext` function that re-validates the resolved IP at connection time rather than at DNS resolution time. Also add the missing CIDR ranges to `blockedCIDRs`:
```go
"169.254.0.0/16",  // link-local / AWS IMDS
"100.64.0.0/10",   // CGNAT shared space
"0.0.0.0/8",       // "this" network
```
The custom dialer approach eliminates the TOCTOU window entirely by checking the IP inside the `DialContext` function that the `http.Transport` calls at connection time.

---

### CR-04: MIME Type Validation Trusts Client-Supplied Content-Type Header — MIME Bypass

**File:** `services/posts/internal/service/image_upload.go:99-102`
**Issue:** The MIME type allowlist check at line 99 reads `header.Header.Get("Content-Type")`, which is the value the HTTP client included in the multipart part header. This value is entirely under the attacker's control. An attacker can upload a `.php`, `.html`, `.svg`, or executable file with `Content-Type: image/jpeg` and it will pass the allowlist check. The actual bytes of the file are never inspected. This allows malicious file upload to MinIO which is then made publicly readable (the bucket policy set in `main.go` is `s3:GetObject` for `Principal: "*"`).
**Fix:** Read the first 512 bytes of the file, detect the actual MIME type using `net/http.DetectContentType` or the already-imported `gabriel-vasile/mimetype` library (it is in go.mod as an indirect dependency), validate against the allowlist, then reset the reader before passing to `PutObject`:
```go
buf := make([]byte, 512)
n, _ := io.ReadFull(file, buf)
detectedType := http.DetectContentType(buf[:n])
if !allowedImageMIME[detectedType] {
    http.Error(w, "only image/jpeg, image/png, image/gif, image/webp are allowed", http.StatusBadRequest)
    return
}
// Reset so PutObject reads the full file
combinedReader := io.MultiReader(bytes.NewReader(buf[:n]), file)
```

---

### CR-05: Removed Posts Appear in All Feed Queries — is_removed Not Filtered

**File:** `services/posts/internal/repository/post_repository.go:238-321`
**Issue:** Every `ListPosts` query variant filters `NOT is_deleted` but does not filter `NOT is_removed`. This means moderator-removed posts remain visible in the Hot, New, and Top feeds. The `RemovePost` implementation description in the repository interface explicitly states "removed posts are hidden from feeds", but the SQL WHERE clauses do not enforce this. Only `GetStickyPost` (line 551) correctly adds `AND NOT is_removed`.

**Fix:** Add `AND NOT is_removed` to every WHERE clause in `ListPosts` and `ListUserPosts`:
```sql
WHERE community_id = $1 AND NOT is_deleted AND NOT is_removed
```

---

### CR-06: postToProto Silently Drops is_removed, is_stickied, image_url, og_title, og_image

**File:** `services/posts/internal/service/posts_service.go:359-396`
**Issue:** The `postToProto` converter builds a `postsv1.Post` proto but never assigns the following fields that exist in both the repository struct and the proto definition:
- `IsRemoved` → `is_removed` (bool, field 15 in proto)
- `IsStickied` → `is_stickied` (bool, field 16 in proto)
- `ImageURL` → `image_url` (string, field 17 in proto)
- `OGTitle` → `og_title` (string, field 18 in proto)
- `OGImage` → `og_image` (string, field 19 in proto)

Clients therefore always see `is_removed=false`, `is_stickied=false`, empty `image_url`, empty `og_title`, and empty `og_image` regardless of actual database state. This means: (1) the entire image upload feature (CR-04 aside) produces posts with no visible `image_url` in API responses; (2) OGP scraping stores data in the DB but clients never see it; (3) stickied posts cannot be identified by clients; (4) removed posts look identical to normal posts to clients.

**Fix:**
```go
proto.IsRemoved  = p.IsRemoved
proto.IsStickied = p.IsStickied
if p.ImageURL != nil {
    proto.ImageUrl = *p.ImageURL
}
if p.OGTitle != nil {
    proto.OgTitle = *p.OGTitle
}
if p.OGImage != nil {
    proto.OgImage = *p.OGImage
}
```

---

### CR-07: commentToProto Silently Drops is_removed — Removed Comments Shown as Normal

**File:** `services/posts/internal/service/comments_service.go:328-352`
**Issue:** The `commentToProto` function does not map `c.IsRemoved` to the proto `is_removed` field (field 15 in the Comment message). The `applyDeleteMaskAndConvert` function only masks `IsDeleted` comments; removed comments (moderated by a moderator) are served to clients with their full body and author visible, indistinguishable from normal comments.

**Fix:**
```go
// After setting IsDeleted in commentToProto:
proto.IsRemoved = c.IsRemoved
```
And `applyDeleteMaskAndConvert` should also apply masking when `c.IsRemoved`:
```go
if c.IsDeleted || c.IsRemoved {
    proto.Body     = "[removed]"
    proto.AuthorId = ""
}
```

---

### CR-08: GetCommentTree Does Not Filter Removed Comments — Moderator-Removed Content Served Verbatim

**File:** `services/posts/internal/service/comments_service.go:219-226`
**Issue:** `applyDeleteMaskAndConvert` checks only `c.IsDeleted` before masking. When a moderator removes a comment (`is_removed=true`), it is returned with its full body and `author_id` to every client. This is a content moderation bypass — moderator actions have no visible effect on the API response. This compounds CR-07.
**Fix:** See CR-07 fix — the mask in `applyDeleteMaskAndConvert` must check `c.IsDeleted || c.IsRemoved`.

---

### CR-09: Unauthenticated MinIO Connection — Plaintext Credentials in Docker and No TLS

**File:** `services/posts/cmd/server/main.go:93-99`, `services/posts/internal/config/config.go:32-33`
**Issue:** The MinIO client is constructed with `Secure: false` (line 95 of main.go), meaning all MinIO API calls (including `PutObject` with file data) transit over plain HTTP. The `MINIO_ACCESS_KEY` and `MINIO_SECRET_KEY` default to `minioadmin`/`minioadmin` in config.go. These defaults are acceptable for local Docker Compose development only if the service is explicitly documented as requiring credential override for any deployment. However, the bucket policy set at startup (lines 111-116 of main.go) grants public read access (`s3:GetObject` for `Principal: "*"`) using string concatenation to build the JSON policy document. If `cfg.MinioBucket` ever contains special JSON characters (e.g., a name set via environment variable with a `"` in it), the policy JSON becomes malformed or injectable.

**Fix:** Sanitize or validate `cfg.MinioBucket` against a strict allowlist (alphanumeric, hyphens only) before using it in string concatenation, or use `json.Marshal` to build the policy struct:
```go
type s3Statement struct {
    Effect    string   `json:"Effect"`
    Principal struct{ AWS []string } `json:"Principal"`
    Action   []string `json:"Action"`
    Resource []string `json:"Resource"`
}
// ... build via struct, marshal to JSON
```

---

## Warnings

### WR-01: OGP Scraper Does Not Validate og:image URL Before Storing It

**File:** `services/posts/internal/ogp/scraper.go:140-143`
**Issue:** The `og:image` value extracted from a page's meta tags is stored verbatim in `postRepo.UpdateOGP` without validation. A malicious page can set `og:image` to a `javascript:`, `data:`, or relative URL. When the client renders `og_image`, a `javascript:` URI in an `<img src>` will not execute in modern browsers, but a `data:` URI pointing to a script and served from a trusted origin could. More practically, a relative path stored in the database will produce a broken image URL that confuses clients. The `og:title` has no length limit enforced — a page can return a 512 KB title that gets stored in a TEXT column, which is valid but wasteful.

**Fix:** After extracting the OGP result in `parseOGTags`, validate that `result.Image` is an absolute HTTP/HTTPS URL:
```go
if result.Image != "" {
    u, err := url.Parse(result.Image)
    if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
        result.Image = ""
    }
}
```
Cap `result.Title` at a reasonable length (e.g., 1000 characters).

---

### WR-02: ListPosts Does Not Filter is_removed in ListUserPosts Either

**File:** `services/posts/internal/repository/post_repository.go:386-413`
**Issue:** `ListUserPosts` only filters `NOT is_deleted`, not `NOT is_removed`. A user visiting their own profile page will see their moderator-removed posts in the list, as will anyone viewing that user's public post history. This leaks moderated content through the user profile endpoint.
**Fix:** Add `AND NOT is_removed` to both query variants in `ListUserPosts`.

---

### WR-03: GetCommentTree Recursive CTE Depth Guard Is Off-by-One

**File:** `services/posts/internal/repository/comment_repository.go:189`
**Issue:** The recursive CTE uses `WHERE c.depth <= 8` in the recursive member, but the service layer enforces `parent.Depth >= 8` as the rejection condition (i.e., depth 8 is allowed at insert time). This means a comment at depth 8 is inserted successfully by the service and then retrieved by the CTE. However, a depth-8 comment's children would have depth 9, which fails `depth <= 8` and is correctly excluded. The service check and CTE guard are consistent in practice. However, the check direction is semantically surprising: the CTE filter should read `c.depth <= 8` meaning "include rows at depth ≤ 8", which is exactly what is written. The issue is that the service allows depth 8 (`parent.Depth >= 8` → reject only parent at depth ≥ 8, so max child depth is 8). The CTE then includes depth-8 rows. This is consistent but the comment at line 175 says "depth <= 8 filter prevents unbounded recursion", which gives the impression depth 8 is the maximum — it is, but this should be a named constant rather than a magic number in two separate locations.
**Fix:** Define a shared constant `const maxCommentDepth = 8` and use it in both the service check and the CTE parameter to prevent the two locations from drifting independently.

---

### WR-04: image_upload.go Constructs imageURL with http:// Scheme Hardcoded

**File:** `services/posts/internal/service/image_upload.go:122`
**Issue:** The public image URL is built as `fmt.Sprintf("http://%s/%s/%s", minioEndpoint, bucket, objectKey)`. This hardcodes the `http://` scheme. In a Kubernetes production environment where MinIO is behind a TLS ingress, the stored URL would be wrong. More critically, if the `minioEndpoint` value ever contains a path segment or a scheme prefix (e.g., `https://minio.example.com`), the resulting URL will be malformed (e.g., `http://https://minio.example.com/...`).

**Fix:** Validate `minioEndpoint` does not contain a scheme in the config loader, or construct the URL using `url.URL`:
```go
imageURL := (&url.URL{
    Scheme: "http",
    Host:   minioEndpoint,
    Path:   "/" + bucket + "/" + objectKey,
}).String()
```

---

### WR-05: SQL Injection via timeFilterSQL String Interpolation in ListPosts

**File:** `services/posts/internal/repository/post_repository.go:274, 293`
**Issue:** The `timeFilterSQL` value is interpolated directly into the SQL query string at lines 274 and 293:
```go
AND created_at > NOW() - INTERVAL '` + timeFilterSQL + `'
```
The `timeFilterToSQL` function returns only fixed strings (`"1 day"`, `"7 days"`, `"30 days"`, `"365 days"`, `""`), so in the current implementation the values are safe. However, the function is not marked as producing trusted output, and the pattern establishes an unsafe precedent. If `timeFilterSQL` ever propagates a caller-controlled value (e.g., if the switch's default branch is changed to return the raw input), this becomes a SQL injection vector. The value passed to `timeFilterToSQL` originates from a proto enum converted by `timeFilterToString`, which returns one of `"day"`, `"week"`, `"month"`, `"year"`, `"all"` — currently safe, but fragile.

**Fix:** Use a parameterized interval approach. PostgreSQL supports `created_at > NOW() - ($N * INTERVAL '1 second')::interval` with a numeric parameter, or define the mapping at the DB side with a `CASE` expression. At minimum, the `timeFilterSQL` function should be renamed `trustedTimeFilterToSQL` and its return type documented as internal-only, or replaced with parameterized queries.

---

### WR-06: OGP Consumer Commits Kafka Offset Even When Context Is Cancelled Mid-Process

**File:** `services/posts/internal/ogp/consumer.go:80-82`
**Issue:** The `CommitMessages` call at line 80 uses the same `ctx` that was passed to `Run`. If the context is cancelled (e.g., during graceful shutdown) after `processMessage` completes but before the commit executes, the commit will fail with a context-cancelled error, the offset will not be committed, and the message will be re-processed on next startup. This is a known accepted design trade-off per the comment, but the concrete failure mode is: if shutdown happens between lines 72 and 80, the OGP scrape succeeds and the DB is updated, but the offset is not committed — causing a duplicate `UpdateOGP` call on the next startup. `UpdateOGP` is idempotent so there is no data corruption, but the scrape is repeated unnecessarily. The real problem is that `CommitMessages` is called with a cancellable context. Commit should use a short-lived background context with a timeout:

**Fix:**
```go
commitCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
if err := r.CommitMessages(commitCtx, msg); err != nil {
    c.logger.Error("OGP kafka commit failed", zap.Error(err))
}
```

---

### WR-07: StickyPost Transaction Does Not Verify the Post Belongs to the Given communityID

**File:** `services/posts/internal/repository/post_repository.go:501-506`
**Issue:** The `setSticky` query at line 501 uses `WHERE id = $2` (the post ID) but does not include `AND community_id = $1` (the community ID). The `communityID` parameter is bound to `$1` in the query but is only used in `clearSticky` (line 492, `WHERE community_id = $1`). The sticky update itself does not enforce that the target post belongs to the stated community. A moderator who supplies a `postID` from a different community can sticky that foreign post. The `StickyPost` service method does not exist yet (it's part of the missing `moderation_service.go`), but when implemented it will call this repository method.

**Fix:** Add `AND community_id = $1` to the `setSticky` query:
```sql
UPDATE posts
SET is_stickied = $3, updated_at = now()
WHERE id = $2 AND community_id = $1
RETURNING ...
```

---

## Info

### IN-01: Migration 000006 Adds removed_by Columns but is_removed Already Exists in 000002

**File:** `services/posts/migrations/000006_add_sticky_and_removed_by.up.sql`
**Issue:** Migration 000006 adds `removed_by` (the moderator's UUID) to both `posts` and `comments`. The `is_removed` column already exists in migrations 000002 and 000004 respectively. The migration names say "add sticky and removed_by" — this is correct. However, `is_removed` is not mentioned in the migration name, and someone reading 000006 might not realize `is_removed` was added earlier. This is a documentation issue; the schema is correct.
**Fix:** No code change needed. Consider adding an inline comment in 000006 cross-referencing that `is_removed` was added in 000002/000004.

---

### IN-02: config.go Default MinIO Credentials Are Hardcoded Strings

**File:** `services/posts/internal/config/config.go:32-33`
**Issue:** The hardcoded defaults `"minioadmin"` / `"minioadmin"` in the config fallback values are appropriate for local dev but will silently work in any environment where `MINIO_ACCESS_KEY` / `MINIO_SECRET_KEY` are not set. There is no startup warning or validation that these are not the defaults in a non-local environment.
**Fix:** Add an `isDev` or environment-tier check, or log a warning at startup if the credential values match the default:
```go
if cfg.MinioAccessKey == "minioadmin" {
    logger.Warn("MinIO access key is using insecure default — set MINIO_ACCESS_KEY in production")
}
```

---

### IN-03: grpc.NewServer() Has No Interceptors — No Auth, Logging, or Recovery

**File:** `services/posts/cmd/server/main.go:158`
**Issue:** The gRPC server is created with `grpc.NewServer()` and no interceptors. There is no recovery interceptor, so an unhandled panic in any RPC handler will crash the entire process. There is no per-RPC request ID or logging interceptor. This is acknowledged as a Phase 8 concern in code comments, but is worth noting explicitly.
**Fix:** Add at minimum a recovery interceptor:
```go
grpc.NewServer(
    grpc.ChainUnaryInterceptor(
        recovery.UnaryServerInterceptor(),
    ),
)
```
Using `github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery`.

---

_Reviewed: 2026-05-10T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
