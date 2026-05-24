---
phase: 07-moderation-media
fixed_at: 2026-05-11T00:00:00Z
review_path: .planning/phases/07-moderation-media/07-REVIEW.md
iteration: 1
findings_in_scope: 11
fixed: 11
skipped: 0
status: all_fixed
---

# Phase 07: Code Review Fix Report

**Fixed at:** 2026-05-11T00:00:00Z
**Source review:** `.planning/phases/07-moderation-media/07-REVIEW.md`
**Iteration:** 1

**Summary:**
- Findings in scope: 11 (CR-01 through CR-05, WR-01 through WR-06)
- Fixed: 11
- Skipped: 0

## Fixed Issues

### CR-01: SSRF DNS Rebinding — IP Blocklist Check Is Racy Against Actual TCP Dial

**Files modified:** `services/posts/internal/ogp/scraper.go`
**Commit:** `1b2fc91`
**Applied fix:** Replaced the racy pre-fetch DNS check with a custom `DialContext` in `http.Transport`. The custom `DialContext` resolves DNS, validates all resolved IPs against `isBlockedIP`, and then dials the first IP directly — bypassing any further OS DNS resolution inside `http.Transport`. This makes IP validation and TCP dial a single atomic operation, eliminating the DNS rebinding attack surface. The pre-fetch DNS block (lines 62-72 in the original) was removed as it is now redundant. The `CheckRedirect` hook was simplified to only check redirect count.

---

### CR-02: SSRF — Link-Local Range (169.254.0.0/16) Missing From Blocklist

**Files modified:** `services/posts/internal/ogp/scraper.go`
**Commit:** `1b2fc91` (same commit as CR-01)
**Applied fix:** Added three missing CIDR ranges to `blockedCIDRs`: `169.254.0.0/16` (IPv4 link-local covering AWS/GCP/Azure instance metadata endpoint), `100.64.0.0/10` (CGNAT shared address space, RFC 6598), and `fe80::/10` (IPv6 link-local). Updated the comment from "RFC1918 + localhost" to "RFC1918 + localhost + link-local".

---

### CR-03: MIME Type Validation Trusts Client-Supplied Content-Type — Upload Bypass

**Files modified:** `services/posts/internal/service/image_upload.go`
**Commit:** `43e8f24`
**Applied fix:** Replaced `header.Header.Get("Content-Type")` (attacker-controlled) with `http.DetectContentType` on the first 512 bytes of the actual file content. Added `bytes` and `io` imports. After reading 512 bytes for detection, an `io.MultiReader` is constructed from the already-read buffer and the remaining file so no bytes are lost when uploading to MinIO. The `PutObject` call now uses `-1` as size (unknown size, let MinIO handle it) and `detectedType` as the `ContentType` option.

---

### CR-04: SQL Injection Pattern — timeFilterSQL Interpolated Directly Into Query String

**Files modified:** `services/posts/internal/repository/post_repository.go`
**Commit:** `eeec859`
**Applied fix:** Replaced `timeFilterToSQL` (which returned a string for interpolation) with `timeFilterToThreshold` (which returns `*time.Time` computed in Go via `time.Now().Add(-duration)`). The "top" sort queries now use `($2::timestamptz IS NULL OR created_at > $2::timestamptz)` — a typed parameter — instead of `INTERVAL '` + string + `'`. This eliminates the string interpolation pattern entirely. The `PostRepository` interface signature is unchanged; the filter string is still accepted and the Go-side conversion happens inside the repository.

---

### CR-05: Moderator Can Ban Themselves — No Self-Ban Guard

**Files modified:** `services/posts/internal/service/communities_service.go`
**Commit:** `9089456`
**Applied fix:** Added an identity guard immediately after the `isMod` check in `BanUser`: `if req.GetUserId() == userID { return nil, status.Error(codes.InvalidArgument, "moderators cannot ban themselves") }`. Prevents both accidental self-lock and griefing attacks where a bad actor permanently disables a community by banning all moderators.

---

### WR-01: UpdateComment Does Not Block Edits on Moderator-Removed Comments

**Files modified:** `services/posts/internal/service/comments_service.go`
**Commit:** `9e46fb2`
**Applied fix:** Changed `if existing.IsDeleted` to `if existing.IsDeleted || existing.IsRemoved` in the `UpdateComment` guard. Moderator-removed comments now return `codes.NotFound` when a user attempts to edit them, preventing the original removed content from being overwritten in the database.

---

### WR-02: RemovePost Silently Succeeds on Already-Removed Posts — removed_by Overwritten

**Files modified:** `services/posts/internal/repository/post_repository.go`
**Commit:** `eeec859` (same commit as CR-04)
**Applied fix:** Added `AND NOT is_removed` to the `RemovePost` UPDATE WHERE clause and replaced `_, err := r.pool.Exec(...)` with checking `result.RowsAffected() == 0`. When zero rows are affected (post already removed, post deleted, or post not found), `ErrPostNotFound` is returned. This prevents silent `removed_by` reassignment and gives the service layer a meaningful error to surface.

---

### WR-03: Sticky Post Prepended After Limit Arithmetic — Response Exceeds Requested Page Size

**Files modified:** `services/posts/internal/service/posts_service.go`
**Commit:** `f453e23`
**Applied fix:** Separated the sticky logic into two phases: (1) deduplication from the paginated slice — done before `hasMore`/limit truncation; (2) prepend of the sticky post — done after `posts[:limit]` truncation. A `var stickyPost *repository.Post` is set during dedup and used for the post-truncation prepend. This ensures the response never contains more than `limit+1` items (the +1 being the sticky, which is always position 0 on first-page requests only).

---

### WR-04: CreateComment Calls GetPost Twice for the Same Post in One Request

**Files modified:** `services/posts/internal/service/comments_service.go`
**Commit:** `9e46fb2` (same commit as WR-01)
**Applied fix:** Removed the second `s.postRepo.GetPost(ctx, comment.PostID)` call. The `postForBan` record (already fetched earlier in `CreateComment` for the ban check) is now reused: `postAuthorID := postForBan.AuthorID`. This eliminates one DB round-trip per comment creation and removes the silent `err == nil` guard that was discarding errors and potentially leaving `postAuthorID` empty.

---

### WR-05: gRPC Listener Binds to 0.0.0.0 — Raw gRPC Port Reachable Externally

**Files modified:** `services/posts/cmd/server/main.go`
**Commit:** `c2202f6`
**Applied fix:** Changed `grpcAddr := ":" + cfg.GRPCPort` to `grpcAddr := "127.0.0.1:" + cfg.GRPCPort` and `gwAddr := "0.0.0.0:" + cfg.GRPCPort` to `gwAddr := "127.0.0.1:" + cfg.GRPCPort`. The gRPC server now only binds to the loopback interface, preventing direct external access that would allow callers to bypass Traefik's JWT middleware by setting arbitrary `x-user-id` metadata.

---

### WR-06: OGP Commit Uses Cancellable Context — Offset Lost on Graceful Shutdown

**Files modified:** `services/posts/internal/ogp/consumer.go`
**Commit:** `a1ce249`
**Applied fix:** Replaced `r.CommitMessages(ctx, msg)` with a `context.WithTimeout(context.Background(), 5*time.Second)` context for the commit. Added `"time"` to the import block. The `cancel()` is called immediately after `CommitMessages` returns. This ensures that a SIGTERM-triggered cancellation of the `Run` context does not abort an in-flight offset commit after `processMessage` and `UpdateOGP` have already succeeded.

## Skipped Issues

None — all 11 in-scope findings were successfully fixed.

---

_Fixed: 2026-05-11T00:00:00Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 1_
