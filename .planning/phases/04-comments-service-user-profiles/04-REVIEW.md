---
phase: 04-comments-service-user-profiles
reviewed: 2026-05-09T00:00:00Z
depth: standard
files_reviewed: 28
files_reviewed_list:
  - gen/go/auth/v1/auth.pb.go
  - gen/go/auth/v1/auth.pb.gw.go
  - gen/go/auth/v1/auth_grpc.pb.go
  - gen/go/comments/v1/comments.pb.go
  - gen/go/comments/v1/comments.pb.gw.go
  - gen/go/comments/v1/comments_grpc.pb.go
  - proto/auth/v1/auth.proto
  - proto/comments/v1/comments.proto
  - services/auth/internal/service/auth_service.go
  - services/auth/internal/service/auth_service_test.go
  - services/posts/cmd/server/main.go
  - services/posts/internal/config/config.go
  - services/posts/internal/repository/comment_repository.go
  - services/posts/internal/repository/comment_repository_test.go
  - services/posts/internal/repository/comment_vote_repository.go
  - services/posts/internal/repository/comment_vote_repository_test.go
  - services/posts/internal/repository/post_repository.go
  - services/posts/internal/service/comment_votes_service.go
  - services/posts/internal/service/comment_votes_service_test.go
  - services/posts/internal/service/comments_service.go
  - services/posts/internal/service/comments_service_test.go
  - services/posts/internal/service/export_test.go
  - services/posts/internal/service/posts_service_test.go
  - services/posts/internal/service/profiles_service.go
  - services/posts/internal/service/profiles_service_test.go
  - services/posts/migrations/000004_create_comments.down.sql
  - services/posts/migrations/000004_create_comments.up.sql
  - services/posts/migrations/000005_create_comment_votes.down.sql
  - services/posts/migrations/000005_create_comment_votes.up.sql
findings:
  critical: 4
  warning: 6
  info: 3
  total: 13
status: issues_found
---

# Phase 04: Code Review Report

**Reviewed:** 2026-05-09
**Depth:** standard
**Files Reviewed:** 28
**Status:** issues_found

## Summary

This phase delivers: the `GetUser` RPC on the auth service, a full `CommentsService` with threaded comment CRUD, a `CommentVotesService` with Wilson-score and controversial-score ranking, and a `ProfilesService` that aggregates karma from both posts and comments.

The overall structure is solid — parameterized queries throughout, correct auth-owner checks before mutations, proper soft-delete masking, and good test coverage of the happy paths. However, four correctness bugs were found that will produce wrong runtime behavior: a gateway address that makes the HTTP proxy dial a non-listening socket, silently swallowed errors after vote operations that leave clients with stale data, an error-handling gap that lets a TOCTOU race overwrite a non-existent comment with an empty body, and a SQL injection vector in `post_repository.go` that was already present before this phase but is directly used by the new profile pagination code.

---

## Critical Issues

### CR-01: grpc-gateway dials wrong address — HTTP proxy will fail all requests

**File:** `services/posts/cmd/server/main.go:141`
**Issue:** The gateway connection is built with `gwAddr := "0.0.0.0:" + cfg.GRPCPort`. The string `"0.0.0.0"` is a wildcard bind address, not a dialable address. `grpc.NewClient` may return without error (lazy dial), but the first RPC will fail with "connection refused" because nothing listens on `0.0.0.0:50052` as a peer address. The correct dial target is `"localhost:" + cfg.GRPCPort` (or `"127.0.0.1:" + cfg.GRPCPort`), which is what the gRPC listener bound to via `":"` resolves to locally.

**Fix:**
```go
// line 141
gwAddr := "localhost:" + cfg.GRPCPort
conn, err := grpc.NewClient(gwAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
```

---

### CR-02: Silently swallowed errors after CastVote / RemoveVote leave clients with nil comment

**File:** `services/posts/internal/service/comment_votes_service.go:108` and `:158`
**Issue:** After a successful `RemoveVote` or `CastVote`, the code fetches the updated comment to return to the client:
```go
updatedComment, _ := s.commentRepo.GetComment(ctx, commentID)
```
The error is discarded with `_`. If `GetComment` returns an error (e.g., transient DB failure), `updatedComment` is `nil`. The next line immediately passes `nil` to `commentToProto(updatedComment)`, which dereferences the pointer and **panics**, crashing the gRPC server goroutine. Even if the service recovers, the client receives an opaque Internal error rather than the correct response.

**Fix:**
```go
// lines 108-115
updatedComment, err := s.commentRepo.GetComment(ctx, commentID)
if err != nil {
    s.logger.Error("get updated comment after remove vote failed",
        zap.String("comment_id", commentID), zap.Error(err))
    return nil, status.Error(codes.Internal, "failed to fetch updated comment")
}

// lines 158-166 (same pattern)
updatedComment, err := s.commentRepo.GetComment(ctx, commentID)
if err != nil {
    s.logger.Error("get updated comment after cast vote failed",
        zap.String("comment_id", commentID), zap.Error(err))
    return nil, status.Error(codes.Internal, "failed to fetch updated comment")
}
```

---

### CR-03: UpdateComment passes empty body to DB without validation — allows empty comment overwrite

**File:** `services/posts/internal/service/comments_service.go:242`
**Issue:** `UpdateComment` validates that `comment_id` is non-empty but performs no validation on `req.GetBody()`. A client can send `body: ""` (or omit the field entirely) and the service will call `s.commentRepo.UpdateComment(ctx, req.GetCommentId(), "")`. The repository will write the empty string to the `body` column, bypassing the `NOT NULL CHECK (char_length(body) <= 10000)` constraint only at the application layer — the DB constraint allows empty text. Additionally there is no `max=10000` enforcement on update, so an update with a 50,000-character body will reach the DB and be rejected with an unhandled constraint violation that surfaces as an opaque Internal error rather than `InvalidArgument`. The contrast with `CreateComment`, which enforces `required,max=10000` via `createCommentInput`, shows this was an oversight.

**Fix:**
```go
// After the comment_id check (around line 219), add:
if req.GetBody() == "" {
    return nil, status.Error(codes.InvalidArgument, "body is required")
}
if len(req.GetBody()) > 10000 {
    return nil, status.Errorf(codes.InvalidArgument, "body must be at most 10000 characters")
}
```
Or, equivalently, add an `updateCommentInput` struct with `validate:"required,max=10000"` mirroring the create path.

---

### CR-04: SQL injection via string interpolation in `timeFilterToSQL` used in profile-adjacent post listing

**File:** `services/posts/internal/repository/post_repository.go:241,261`
**Issue:** The `ListPosts` method builds a SQL `INTERVAL` clause via string concatenation:
```go
AND created_at > NOW() - INTERVAL '` + timeFilterSQL + `'
```
`timeFilterToSQL` maps a fixed set of strings to known safe SQL values (`"1 day"`, `"7 days"`, etc.) and returns `""` for anything else, so the default path is benign. However, the caller receives `timeFilter` from a gRPC request field (via the posts service `ListPosts` RPC), and `timeFilterToSQL` has no explicit allowlist assertion — any unrecognized string simply returns `""` without raising an error. If the caller ever passes `timeFilter` without routing through the switch (e.g., a future code path, a direct repository call in a test), an attacker-controlled value would be interpolated literally into the SQL string. The `ListUserPosts` profile pagination path calls `ListPosts` indirectly through the service layer, pulling this same vulnerable query path into the new phase's code surface.

**Fix:** Change `timeFilterToSQL` to return `(string, error)` and make the service reject unrecognized values explicitly before calling the repository:
```go
func timeFilterToSQL(filter string) (string, error) {
    switch filter {
    case "day":   return "1 day", nil
    case "week":  return "7 days", nil
    case "month": return "30 days", nil
    case "year":  return "365 days", nil
    case "all", "": return "", nil
    default:
        return "", fmt.Errorf("unknown time filter: %q", filter)
    }
}
```
Alternatively, use a parameterized approach with `NOW() - $N::interval` and pass the interval string as a bound parameter.

---

## Warnings

### WR-01: Error condition order in UNSPECIFIED vote-removal path allows nil dereference

**File:** `services/posts/internal/service/comment_votes_service.go:70-77`
**Issue:** The error check order is:
```go
if errors.Is(err, repository.ErrCommentVoteNotFound) || currentVote == nil {
    return ...  // idempotent success
}
if err != nil {
    ...
}
```
When `GetVote` returns `(nil, ErrCommentVoteNotFound)` the first branch fires correctly. But when `GetVote` returns `(nil, someOtherError)`, the first condition `currentVote == nil` is also true, so the code silently treats a real DB error as "no vote to remove" and returns a success response. The non-found and the infrastructure-failure paths are merged by the `|| currentVote == nil` guard.

**Fix:** Remove the redundant `|| currentVote == nil` and rely solely on the sentinel error:
```go
if errors.Is(err, repository.ErrCommentVoteNotFound) {
    return &commentsv1.CastCommentVoteResponse{Comment: commentToProto(comment)}, nil
}
if err != nil {
    s.logger.Error("get comment vote for removal failed", zap.Error(err))
    return nil, status.Error(codes.Internal, "failed to get current vote")
}
```

---

### WR-02: `scoreAdj` variable computed but mostly unused in UNSPECIFIED removal path

**File:** `services/posts/internal/service/comment_votes_service.go:81-93`
**Issue:** `scoreAdj` is set to `-1` (upvote removal) or `+1` (downvote removal), then only used in the `"up"` branch (`comment.Upvotes + scoreAdj`). In the `else` branch (downvote removal), `scoreAdj` is ignored and `comment.Downvotes - 1` is written directly. This inconsistency makes the logic harder to follow and is a latent bug: if a third direction value were ever introduced, the `else` branch would handle it incorrectly. More importantly, the `scoreAdj` variable for the `"up"` case is `-1`, so `comment.Upvotes + (-1)` is equivalent to `comment.Upvotes - 1`, which matches the `else` branch — but the dead variable adds confusion and a future maintainer is likely to introduce a bug when extending this code.

**Fix:** Remove the `scoreAdj` variable and unify the two branches:
```go
newUpvotes := comment.Upvotes
newDownvotes := comment.Downvotes
if currentVote.Direction == "up" {
    newUpvotes--
} else {
    newDownvotes--
}
```

---

### WR-03: `auth_service.go` maps all `CreateUser` errors to `AlreadyExists` — hides internal errors

**File:** `services/auth/internal/service/auth_service.go:100-103`
**Issue:**
```go
if err != nil {
    // Map any persistence error to AlreadyExists (duplicate email/username)
    return nil, status.Error(codes.AlreadyExists, "email or username already registered")
}
```
Any error from `repo.CreateUser` — including connection failures, timeouts, or schema violations unrelated to uniqueness — is returned to the client as `codes.AlreadyExists`. A DB connection timeout during registration will tell the user "email or username already registered", which is factually wrong and could cause them to abandon a valid registration attempt. The repository should distinguish constraint violations (pgx error code `23505`) from other errors, or the service should check the error type.

**Fix:** The repository's `CreateUser` should return `repository.ErrUserAlreadyExists` on unique constraint violations (pgx error code `23505`) and propagate other errors unchanged. The service then checks:
```go
if err != nil {
    if errors.Is(err, repository.ErrUserAlreadyExists) {
        return nil, status.Error(codes.AlreadyExists, "email or username already registered")
    }
    s.logger.Error("create user failed", zap.Error(err))
    return nil, status.Error(codes.Internal, "registration failed")
}
```

---

### WR-04: `http.Server` has no read/write timeouts — potential for slow-client resource exhaustion

**File:** `services/posts/cmd/server/main.go:189-192`
**Issue:**
```go
httpServer := &http.Server{
    Addr:    httpAddr,
    Handler: gwmux,
}
```
No `ReadTimeout`, `WriteTimeout`, or `ReadHeaderTimeout` is configured. A client that opens a connection and trickles bytes (slow-loris) or holds a response stream open indefinitely will consume a goroutine and connection slot for as long as the server tolerates it. For a service that is behind Traefik in production this is partially mitigated, but local dev traffic (and integration tests that hit the HTTP listener directly) has no protection.

**Fix:**
```go
httpServer := &http.Server{
    Addr:         httpAddr,
    Handler:      gwmux,
    ReadTimeout:  15 * time.Second,
    WriteTimeout: 30 * time.Second,
    IdleTimeout:  60 * time.Second,
}
```

---

### WR-05: Down migration for `comments` will silently succeed even when `comment_votes` table still exists — FK constraint violated on re-up

**File:** `services/posts/migrations/000004_create_comments.down.sql:1`
**Issue:** `000004_create_comments.down.sql` contains only `DROP TABLE IF EXISTS comments;`. The `comment_votes` table created in migration `000005` has a `REFERENCES comments(id) ON DELETE CASCADE` foreign key. Running `migrate down` one step (to roll back only migration 4 while leaving 5 in place) will fail because the FK constraint on `comment_votes` prevents dropping `comments`. More importantly, if migrations are applied in reverse order (5-down, then 4-down) the `IF EXISTS` makes it silently succeed even if the table is missing — hiding a broken migration sequence. The 5-down migration `DROP TABLE IF EXISTS comment_votes;` must run before 4-down, which is the standard `golang-migrate` ordering; however this only works if both migrations are rolled back together.

**Fix:** Add a `CASCADE` to the down migration to make explicit the dependency order:
```sql
DROP TABLE IF EXISTS comments CASCADE;
```
This also protects against a scenario where a user manually drops migration 4 without first rolling back 5.

---

### WR-06: `ListUserComments` in `ProfilesService` does not filter deleted comments — deleted content visible in profile

**File:** `services/posts/internal/service/profiles_service.go:179-183`
**Issue:** `ListUserComments` converts comments with `commentToProto(c)` directly — it does not call `applyDeleteMaskAndConvert`. So a user's profile listing will show soft-deleted comments with their original body and author ID intact, rather than masking them as `[deleted]`. The masking function `applyDeleteMaskAndConvert` is only used in `GetCommentTree`. Both listings should apply the same redaction rule for consistency with the design decision D-09.

**Fix:**
```go
for i, c := range comments {
    protoComments[i] = applyDeleteMaskAndConvert(c)
}
```

---

## Info

### IN-01: `export_test.go` is in the `service` package, not a `_test` package — compiled into production binary

**File:** `services/posts/internal/service/export_test.go:1`
**Issue:** The file declares `package service` (not `package service_test`) and assigns unexported functions to exported variables. The Go build system does include `_test.go` files only during `go test`, so this is not a production binary issue — but the package declaration comment `// This file is compiled only during testing (build tag: _test)` is misleading. There is no `//go:build` constraint on the file; its exclusion from production builds relies entirely on the `_test.go` filename suffix, which is a Go convention rather than an explicit build tag. The comment should be corrected to avoid confusion.

**Fix:** Update the comment:
```go
// export_test.go — compiled only during `go test` (excluded by Go toolchain
// because the filename ends in _test.go). No build tag is needed.
```

---

### IN-02: `config.go` default `DB_URL` uses `pgx5://` scheme that is rewritten at startup — misleading default for developers

**File:** `services/posts/internal/config/config.go:21`
**Issue:** The default value `"pgx5://postgres:postgres@localhost:5433/posts_db?sslmode=disable"` uses the `pgx5://` scheme, which `pgxpool.New` does not recognise. `main.go` silently rewrites it to `postgres://` before calling `pgxpool.New`. This means the value stored in `cfg.DBUrl` is not usable directly (e.g., in `migrate.RunMigrations`) without the same rewrite. If a developer copies the default value from `config.go` into a `.env` file expecting it to work, the migrations runner (which receives the raw `cfg.DBUrl`) will also need the rewrite — the migration code at `migrate.RunMigrations(cfg.DBUrl)` passes the unrewritten URL and will fail if the migrations runner also does not understand `pgx5://`.

**Fix:** Either change the default to use `postgres://` (the standard scheme), or apply the rewrite once immediately after `config.Load()` and store the clean value back into the config before passing it anywhere.

---

### IN-03: `time.Sleep(100 * time.Millisecond)` between gRPC bind and gateway dial is a timing hack

**File:** `services/posts/cmd/server/main.go:138`
**Issue:** A 100ms sleep is used to "give the gRPC server a moment to bind before the gateway dials it". This is a race condition suppressor, not a fix. Under load (e.g., CI environment with a slow scheduler), 100ms may not be sufficient. `grpc.NewClient` performs lazy dial anyway, so the sleep is unnecessary — the first actual RPC from the gateway will trigger the dial, and if the gRPC server is not yet ready, `grpc.NewClient`'s built-in retry/backoff will handle it.

**Fix:** Remove the `time.Sleep(100 * time.Millisecond)` call entirely. If a health-check before serving HTTP is required, implement a proper readiness loop with `pool.Ping` / gRPC dial retry rather than a fixed sleep.

---

_Reviewed: 2026-05-09_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
