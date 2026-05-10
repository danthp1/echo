---
phase: 07-moderation-media
reviewed: 2026-05-10T22:36:27Z
depth: standard
files_reviewed: 9
files_reviewed_list:
  - services/posts/cmd/server/main.go
  - services/posts/internal/ogp/consumer.go
  - services/posts/internal/ogp/ogp.go
  - services/posts/internal/ogp/scraper.go
  - services/posts/internal/service/comments_service.go
  - services/posts/internal/service/communities_service.go
  - services/posts/internal/service/image_upload.go
  - services/posts/internal/service/moderation_service.go
  - services/posts/internal/service/posts_service.go
findings:
  critical: 5
  warning: 6
  info: 4
  total: 15
status: fixed
fixed_at: 2026-05-11T00:36:00Z
---

# Phase 07: Code Review Report

**Reviewed:** 2026-05-10T22:36:27Z
**Depth:** standard
**Files Reviewed:** 9
**Status:** issues_found

## Summary

This review covers the nine source files delivered or modified in phase 07 (moderation handlers, OGP scraper, image upload). The implementation is structurally complete: `moderation_service.go` provides `RemovePost`, `StickyPost`, and `RemoveComment`; `postToProto` and `commentToProto` map the new fields; the OGP scraper includes an SSRF blocklist; and the image upload handler checks MIME types. Five critical defects remain: a DNS-rebinding bypass that undermines the SSRF mitigation entirely, a missing link-local range (`169.254.0.0/16`) in that blocklist, a MIME-type spoofing hole in the image upload handler, a SQL-injection-shaped pattern in the post repository, and a moderator self-ban gap. Six warnings cover additional logic errors, silent data loss, and a pagination over-count.

---

## Critical Issues

### CR-01: SSRF DNS Rebinding — IP Blocklist Check Is Racy Against Actual TCP Dial

**File:** `services/posts/internal/ogp/scraper.go:64-111`

**Issue:** The scraper resolves the target hostname to IP addresses (line 64), validates each resolved IP against the blocklist (lines 68-71), and then constructs an `http.Client` and dials the URL (line 102). These are two independent operations. An attacker who controls a DNS record can respond with a public IP to the first lookup (passing the blocklist) and then — after the OS DNS TTL expires — respond with a private IP to the second lookup that `http.Transport` performs internally when establishing the TCP connection. This is a classic DNS rebinding attack; the SSRF protection is bypassed entirely.

The `CheckRedirect` hook (lines 77-93) performs a second blocklist check for redirects, which is correct, but does not close the race on the initial connection.

**Fix:** Use a custom `DialContext` in `http.Transport` so that the IP validation and TCP dial are a single atomic operation. The OS resolver is bypassed — the validated IP is dialled directly:

```go
dialContext := func(ctx context.Context, network, addr string) (net.Conn, error) {
    host, port, err := net.SplitHostPort(addr)
    if err != nil {
        return nil, err
    }
    ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
    if err != nil || len(ips) == 0 {
        return nil, fmt.Errorf("dns lookup failed for %s", host)
    }
    for _, ip := range ips {
        if isBlockedIP(ip.IP) {
            return nil, fmt.Errorf("SSRF: blocked IP %s for host %s", ip.IP, host)
        }
    }
    // Dial the first resolved IP directly — no further DNS resolution.
    return (&net.Dialer{}).DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
}
client := &http.Client{
    Timeout:   10 * time.Second,
    Transport: &http.Transport{DialContext: dialContext},
    // CheckRedirect can be simplified — DialContext now guards each hop.
}
// Remove the pre-fetch DNS block (lines 64-71) — it is now redundant.
```

---

### CR-02: SSRF — Link-Local Range (169.254.0.0/16) Missing From Blocklist

**File:** `services/posts/internal/ogp/scraper.go:16-23`

**Issue:** The `blockedCIDRs` list covers RFC-1918 private ranges and IPv6 loopback/ULA but omits `169.254.0.0/16` (IPv4 link-local). The AWS EC2 instance metadata endpoint `169.254.169.254`, GCP metadata endpoint `169.254.169.254`, and Azure metadata endpoint `169.254.169.254` all fall in this range. Any deployment on AWS, GCP, or Azure is therefore reachable through the OGP scraper's SSRF vector despite the T-7-04 label. The `fe80::/10` IPv6 link-local range is also absent.

**Fix:** Add the missing ranges:

```go
var blockedCIDRs = []string{
    "127.0.0.0/8",
    "10.0.0.0/8",
    "172.16.0.0/12",
    "192.168.0.0/16",
    "169.254.0.0/16",  // link-local — AWS/GCP/Azure instance metadata
    "100.64.0.0/10",   // CGNAT shared address space (RFC 6598)
    "::1/128",
    "fc00::/7",
    "fe80::/10",       // IPv6 link-local
}
```

---

### CR-03: MIME Type Validation Trusts Client-Supplied Content-Type — Upload Bypass

**File:** `services/posts/internal/service/image_upload.go:99-103`

**Issue:** Line 99 reads `header.Header.Get("Content-Type")` to determine the MIME type of the uploaded file. This value is the HTTP multipart part header supplied by the client; it is entirely attacker-controlled. A client can upload a `.svg` file containing `<script>`, a PHP script, or any arbitrary binary with `Content-Type: image/jpeg` and the allowlist check passes. The file is then stored in a MinIO bucket configured with public-read access (`s3:GetObject` for `Principal: "*"` in `main.go:112`). An SVG with embedded JavaScript served from a public origin enables stored XSS.

**Fix:** Detect the real MIME type from the first 512 bytes of the uploaded file using `http.DetectContentType`, and validate the detected type against the allowlist:

```go
buf := make([]byte, 512)
n, _ := file.Read(buf)
detectedType := http.DetectContentType(buf[:n])
if !allowedImageMIME[detectedType] {
    http.Error(w, "only image/jpeg, image/png, image/gif, image/webp are allowed", http.StatusBadRequest)
    return
}
// Reconstruct a full reader that includes the already-read bytes.
fullReader := io.MultiReader(bytes.NewReader(buf[:n]), file)
// Pass fullReader (not file) to PutObject.
```

Note that `http.DetectContentType` does not detect WebP from magic bytes — supplement with a third-party sniff library or accept that WebP detection falls back to `application/octet-stream` and treat that as a rejection.

---

### CR-04: SQL Injection Pattern — timeFilterSQL Interpolated Directly Into Query String

**File:** `services/posts/internal/repository/post_repository.go:274,290,296`

**Issue:** In `ListPosts`, when `timeFilterSQL != ""`, the value is spliced directly into the SQL query by string concatenation:

```go
AND created_at > NOW() - INTERVAL '` + timeFilterSQL + `'
```

Today `timeFilterSQL` is produced by `timeFilterToSQL`, whose switch returns only hardcoded strings (`"1 day"`, `"7 days"`, etc.) with a safe default of `""`. The current call chain is safe. However, the repository function accepts `timeFilterSQL` as a general string with no contract preventing future callers from passing attacker-controlled input, and the pattern itself is a latent injection vector. If anyone ever adds a code path that derives `timeFilterSQL` from an HTTP query parameter (e.g., a free-text "custom interval" feature), injection results immediately.

**Fix:** Parameterise the time boundary. Compute the threshold timestamp in Go before building the query, then pass it as a typed `time.Time` parameter:

```go
// In the service layer, compute the threshold:
var timeThreshold *time.Time
if timeFilter != "all" {
    t := computeTimeThreshold(timeFilter) // returns time.Now().Add(-duration)
    timeThreshold = &t
}
// Pass timeThreshold to ListPosts as a *time.Time parameter.
// In the query, use: AND ($N::timestamptz IS NULL OR created_at > $N::timestamptz)
```

This eliminates string interpolation entirely.

---

### CR-05: Moderator Can Ban Themselves — No Self-Ban Guard

**File:** `services/posts/internal/service/communities_service.go:180-213`

**Issue:** `BanUser` (lines 180-213) verifies the caller is a moderator (`isMod` check at lines 190-200) and then calls `s.repo.BanUser(ctx, req.GetCommunityId(), req.GetUserId(), userID, req.GetReason())` at line 203 without checking `req.GetUserId() != userID`. A moderator can therefore ban their own account. After the ban row is inserted, subsequent `CreatePost` and `CreateComment` calls by that user will be rejected with `PermissionDenied`. This is both a usability footgun (accidental self-lock) and a potential griefing vector (a bad actor with temporary mod access permanently disables a community by banning all moderators including themselves).

**Fix:** Add an identity guard immediately after the moderator check:

```go
if req.GetUserId() == userID {
    return nil, status.Error(codes.InvalidArgument, "moderators cannot ban themselves")
}
```

---

## Warnings

### WR-01: UpdateComment Does Not Block Edits on Moderator-Removed Comments

**File:** `services/posts/internal/service/comments_service.go:283-290`

**Issue:** `UpdateComment` checks `existing.IsDeleted` at line 288 and blocks edits, but does not check `existing.IsRemoved`. A user whose comment was moderator-removed can call `UpdateComment` to replace the body with new content. The new body is persisted to the database. Since `applyDeleteMaskAndConvert` masks removed comments with `[removed]`, clients see the masking, but the underlying data in the database has been overwritten. If a moderator later inspects the raw record (e.g., via a future admin panel), the original removed content is gone.

**Fix:**

```go
if existing.IsDeleted || existing.IsRemoved {
    return nil, status.Error(codes.NotFound, "comment not found")
}
```

---

### WR-02: RemovePost Silently Succeeds on Already-Removed Posts — removed_by Overwritten

**File:** `services/posts/internal/repository/post_repository.go:471-478`

**Issue:** The `RemovePost` SQL is `WHERE id = $1 AND NOT is_deleted`. It does not check `NOT is_removed`. When called on a post that is already removed, the UPDATE still executes, silently overwriting `removed_by` with the new moderator's UUID. This is silent `removed_by` reassignment with no error returned to the service layer. Calling `RemovePost` on a post that is already deleted (`is_deleted = true`) returns `nil` even though zero rows were affected — the service layer cannot distinguish between "post not found" and "post already deleted".

**Fix:** Add `AND NOT is_removed` to the WHERE clause and check `RowsAffected()`:

```go
const query = `
    UPDATE posts
    SET is_removed = true, removed_by = $2::uuid, updated_at = now()
    WHERE id = $1 AND NOT is_deleted AND NOT is_removed`
result, err := r.pool.Exec(ctx, query, postID, removedBy)
if err != nil {
    return err
}
if result.RowsAffected() == 0 {
    return ErrPostNotFound
}
return nil
```

---

### WR-03: Sticky Post Prepended After Limit Arithmetic — Response Exceeds Requested Page Size

**File:** `services/posts/internal/service/posts_service.go:216-235`

**Issue:** The sticky injection at lines 216-229 runs *after* removed posts are filtered (lines 207-213) but *before* `hasMore` and the limit truncation at lines 231-234. The sequence is:

1. Removed posts are filtered — the slice may have shrunk below `limit+1`.
2. Sticky is prepended: slice length becomes `len(filtered) + 1`.
3. `hasMore = len(posts) > limit` is evaluated **after** sticky injection.
4. `posts = posts[:limit]` truncates to `limit` items — but the sticky is item 0, so items 1 through `limit` are the paginated posts.
5. The response contains `1 (sticky) + limit (paginated)` = `limit+1` items when `hasMore` is false and there is a sticky post.

This exceeds the requested page size on the first page whenever there is a stickied post.

**Fix:** Move the sticky injection inside the `cursorValue == ""` block and apply it after the final `posts[:limit]` truncation, or account for it in the limit arithmetic:

```go
// After filtering removed posts and before hasMore check:
var stickyPost *repository.Post
if cursorValue == "" {
    if sp, err := s.postRepo.GetStickyPost(ctx, req.GetCommunityId()); err == nil && sp != nil {
        stickyPost = sp
        deduped := make([]*repository.Post, 0, len(posts))
        for _, p := range posts {
            if p.ID != sp.ID {
                deduped = append(deduped, p)
            }
        }
        posts = deduped
    }
}

hasMore := len(posts) > limit
if hasMore {
    posts = posts[:limit]
}

if stickyPost != nil {
    posts = append([]*repository.Post{stickyPost}, posts...)
}
```

---

### WR-04: CreateComment Calls GetPost Twice for the Same Post in One Request

**File:** `services/posts/internal/service/comments_service.go:90-125`

**Issue:** `CreateComment` calls `s.postRepo.GetPost(ctx, inp.PostID)` at line 90 (to get `CommunityID` for the ban check) and again at line 123 (to get `AuthorID` for the Kafka event). These are two separate round-trips to the database on the same post ID within a single RPC call. The second call is inside an `if err == nil` guard that silently discards the error and leaves `postAuthorID` empty, meaning notification events may be published without a recipient author ID.

**Fix:** Retrieve the post once before the ban check and reuse it for both purposes:

```go
postRecord, err := s.postRepo.GetPost(ctx, inp.PostID)
if err != nil {
    if errors.Is(err, repository.ErrPostNotFound) {
        return nil, status.Error(codes.NotFound, "post not found")
    }
    return nil, status.Error(codes.Internal, "failed to get post")
}
banned, err := s.communityRepo.IsBanned(ctx, postRecord.CommunityID, userID)
// ... after comment creation:
postAuthorID = postRecord.AuthorID
```

---

### WR-05: gRPC Listener Binds to 0.0.0.0 — Raw gRPC Port Reachable Externally, Bypassing Traefik JWT

**File:** `services/posts/cmd/server/main.go:152,179`

**Issue:** Line 152 constructs `grpcAddr := ":" + cfg.GRPCPort`, which binds the gRPC server to all interfaces (`0.0.0.0`). In Docker Compose, if the gRPC port is mapped in `ports:`, or in Kubernetes if the Pod port is exposed via a NodePort/LoadBalancer service, the raw gRPC endpoint is directly reachable. Callers can set arbitrary `x-user-id` metadata values and invoke any RPC without going through Traefik's JWT middleware. This is documented as a Phase 8 concern, but the active use of `0.0.0.0` makes the bypass exploitable in both dev and staging environments that port-forward the gRPC port.

**Fix:** Bind the gRPC listener to loopback so it is only reachable from the gateway process within the same container:

```go
grpcAddr := "127.0.0.1:" + cfg.GRPCPort
// ...
gwAddr := "127.0.0.1:" + cfg.GRPCPort
```

---

### WR-06: OGP Commit Uses Cancellable Context — Offset Lost on Graceful Shutdown

**File:** `services/posts/internal/ogp/consumer.go:80-82`

**Issue:** `r.CommitMessages(ctx, msg)` at line 80 uses the `ctx` passed to `Run`. When the context is cancelled (e.g., by a `SIGTERM` during graceful shutdown), the commit may fail mid-flight after `processMessage` has already updated the database. This causes the message to be re-delivered on next startup, triggering a duplicate `UpdateOGP` call. The `UpdateOGP` call is idempotent (no data corruption), but the extra scrape is wasteful. More importantly, the OGP scrape in `processMessage` at line 115 also uses the same cancellable `ctx` — if the context is cancelled during the HTTP fetch, the fetch aborts cleanly. However, if the fetch completes and the DB write also completes, then the commit path `r.CommitMessages(ctx, msg)` should use a fresh, non-cancellable context so the offset advances atomically with the DB update.

**Fix:**

```go
commitCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
if err := r.CommitMessages(commitCtx, msg); err != nil {
    c.logger.Error("OGP kafka commit failed", zap.Error(err))
}
```

---

## Info

### IN-01: communities_service.go Uses == Instead of errors.Is for Sentinel Error Comparisons

**File:** `services/posts/internal/service/communities_service.go:112,279`

**Issue:** Lines 112 and 279 compare errors with `==` (`if err == repository.ErrCommunityNotFound`). The rest of the codebase (e.g., `comments_service.go:73`, `moderation_service.go:29`) consistently uses `errors.Is`. If the error is ever wrapped with `fmt.Errorf("...: %w", err)` in the repository layer, the `==` comparison will not match and the service will incorrectly return `codes.Internal` instead of `codes.NotFound`.

**Fix:**
```go
if errors.Is(err, repository.ErrCommunityNotFound) {
```
Add `"errors"` to the import block if not already present.

---

### IN-02: postToProto Removes [removed] Masking for OGImage and ImageURL Fields

**File:** `services/posts/internal/service/posts_service.go:447-454`

**Issue:** The `IsRemoved` masking block at lines 447-454 clears `proto.Title`, `proto.Body`, and `proto.Url`, but does not clear `proto.ImageUrl` or `proto.OgImage`. Clients receiving a removed post can still see the image URL and OG image metadata, partially leaking the original content. The `OgTitle` field is also not cleared.

**Fix:**
```go
if p.IsRemoved {
    proto.Title   = "[removed]"
    proto.Body    = ""
    proto.Url     = ""
    proto.ImageUrl = ""
    proto.OgImage  = ""
    proto.OgTitle  = ""
}
```

---

### IN-03: ImageUploadHandler Constructs Public URL with Hardcoded http:// Scheme

**File:** `services/posts/internal/service/image_upload.go:122`

**Issue:** The image URL is always `http://` (line 122). In a Kubernetes deployment where MinIO is behind a TLS ingress, the stored URL will be `http://` while the actual endpoint serves `https://`, causing mixed-content browser errors or broken images. Additionally, if `minioEndpoint` ever contains a scheme prefix (e.g., `https://minio.example.com`), the result is `http://https://minio.example.com/...` — a malformed URL.

**Fix:** Accept a `secure bool` parameter derived from config, or parse `minioEndpoint` carefully:
```go
scheme := "http"
if cfg.MinioSecure {
    scheme = "https"
}
imageURL := fmt.Sprintf("%s://%s/%s/%s", scheme, minioEndpoint, bucket, objectKey)
```

---

### IN-04: main.go Uses time.Sleep to Sequence gRPC Server Bind Before Gateway Dial

**File:** `services/posts/cmd/server/main.go:176`

**Issue:** `time.Sleep(100 * time.Millisecond)` is used to give the gRPC server time to bind before the gateway dials it. This heuristic fails under high system load (bind not complete in 100 ms) and adds unnecessary startup latency in normal conditions.

**Fix:** Implement a retry loop with backoff, or — more simply — call `net.Listen` before starting the goroutine so the port is already bound and reserved:

```go
grpcLis, err := net.Listen("tcp", grpcAddr) // bind before goroutine
// ...
go func() {
    if err := grpcServer.Serve(grpcLis); err != nil { ... }
}()
// No sleep needed — the listener is already bound; gateway dial succeeds immediately.
```

---

_Reviewed: 2026-05-10T22:36:27Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
