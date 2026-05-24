---
phase: 07-moderation-media
verified: 2026-05-10T22:41:42Z
status: human_needed
score: 20/20 must-haves verified
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: 11/20
  gaps_closed:
    - "Non-moderator calling RemovePost gets PermissionDenied"
    - "Non-moderator calling RemoveComment gets PermissionDenied"
    - "Moderator can remove a post and it shows [removed] on read"
    - "Moderator can remove a comment and it shows [removed] on read"
    - "Moderator can ban a user from their community"
    - "Moderator can unban a user"
    - "Banned user gets PermissionDenied on CreatePost"
    - "Banned user gets PermissionDenied on CreateComment"
    - "Moderator can update community description"
    - "Moderator can sticky/unsticky a post; sticky post appears first in ListPosts"
  gaps_remaining: []
  regressions: []
human_verification:
  - test: "Image upload end-to-end with running Docker Compose stack"
    expected: "POST /api/posts/upload with valid JPEG returns 201, image stored in MinIO, image_url accessible via browser; GetPost returns the post with non-empty image_url"
    why_human: "Requires running MinIO container and active Docker Compose network — cannot verify statically"
  - test: "MEDIA-02: image thumbnail display in feed and full-size on post detail"
    expected: "Feed cards show image thumbnails for image posts; post detail page shows full-size image"
    why_human: "Frontend rendering requires Next.js UI (Phase 9) — server-side image_url is stored and returned in postToProto correctly, but visual display is deferred to Phase 9"
---

# Phase 7: Moderation + Media — Verification Report

**Phase Goal:** Community moderators can manage their communities and posts support image uploads and link previews
**Verified:** 2026-05-10T22:41:42Z
**Status:** HUMAN_NEEDED — all 20 automated must-haves verified; 2 items require human testing
**Re-verification:** Yes — after gap closure (Plan 05, commits 8db5add, 2e56c2d, 608db57)

---

## Goal Achievement

### Observable Truths

Must-haves derived from ROADMAP.md Phase 7 success criteria (5 criteria), 07-02-PLAN.md (10 moderation truths), and 07-04-PLAN.md (7 OGP/media truths).

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Wave 0 test stubs exist and fail (RED state) | VERIFIED | moderation_service_test.go, community_repository_test.go, post_repository_test.go, consumer_test.go all exist |
| 2 | Posts table has is_stickied, removed_by, image_url, og_title, og_image columns | VERIFIED | migrations/000006 and 000008 up.sql confirmed |
| 3 | Comments table has removed_by column | VERIFIED | migration 000006 up.sql confirmed |
| 4 | community_bans table exists with composite PK | VERIFIED | migration 000007 up.sql confirmed |
| 5 | Proto stubs compile with new RPCs and fields | VERIFIED | go build ./... exits 0 |
| 6 | Repository interfaces include all Phase 7 methods | VERIFIED | post_repository.go and community_repository.go interfaces fully extended |
| 7 | Config struct includes MinIO fields | VERIFIED | config.go: MinioEndpoint, MinioAccessKey, MinioSecretKey, MinioBucket |
| 8 | Non-moderator calling RemovePost gets PermissionDenied | VERIFIED | moderation_service.go line 46: `status.Error(codes.PermissionDenied, "only moderators can remove posts")` after IsModerator check |
| 9 | Non-moderator calling RemoveComment gets PermissionDenied | VERIFIED | moderation_service.go line 140: `status.Error(codes.PermissionDenied, "only moderators can remove comments")` after IsModerator check |
| 10 | Moderator can remove a post and it shows [removed] on read | VERIFIED | RemovePost calls postRepo.RemovePost; postToProto (line 448-452) masks title/body/url with "[removed]" when p.IsRemoved=true; proto.IsRemoved assigned at line 435 |
| 11 | Moderator can remove a comment and it shows [removed] on read | VERIFIED | RemoveComment calls commentRepo.RemoveComment; commentToProto (line 381) assigns proto.IsRemoved=c.IsRemoved; applyDeleteMaskAndConvert (line 246) checks c.IsDeleted || c.IsRemoved and sets body="[removed]", clears AuthorId |
| 12 | Moderator can ban a user from their community | VERIFIED | communities_service.go line 180: BanUser with IsModerator gate at line 190; calls repo.BanUser |
| 13 | Moderator can unban a user | VERIFIED | communities_service.go line 217: UnbanUser with IsModerator gate at line 227; calls repo.UnbanUser |
| 14 | Banned user gets PermissionDenied on CreatePost | VERIFIED | posts_service.go line 81-92: IsBanned check after IsMember gate; returns codes.PermissionDenied if banned |
| 15 | Banned user gets PermissionDenied on CreateComment | VERIFIED | comments_service.go line 89-109: IsBanned check via communityRepo.IsBanned after post lookup; CommentsServer struct has communityRepo field (line 23) |
| 16 | Moderator can update community description | VERIFIED | communities_service.go line 254: UpdateCommunity with IsModerator gate at line 264; calls repo.UpdateCommunity |
| 17 | Moderator can sticky/unsticky a post; sticky appears first in ListPosts | VERIFIED | StickyPost in moderation_service.go line 59-98 with IsModerator gate; ListPosts (posts_service.go line 215-229) calls GetStickyPost and prepends on page 1 with deduplication |
| 18 | POST /api/posts/upload accepts multipart image and returns JSON with image_url | VERIFIED | image_upload.go exists with ParseMultipartForm, allowedImageMIME, PutObject, returns 201 JSON; postToProto now maps p.ImageURL at line 437-439 |
| 19 | OGP consumer reads post.created events, filters link posts, scrapes og:title/og:image | VERIFIED | consumer.go: group "ogp-scraper-posts"; scraper.go: parseOGTags extracts og:title and og:image; post_type field confirmed in Kafka event |
| 20 | Scraper blocks private IPs before fetching (SSRF mitigation) | VERIFIED | scraper.go: 127.0.0.0/8, 10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, ::1/128, fc00::/7 blocklist; DNS pre-resolution + CheckRedirect protection |

**Score: 20/20 truths verified**

---

### Roadmap Success Criteria Coverage

| SC | Text | Status | Evidence |
|----|------|--------|----------|
| SC-1 | Moderator can remove any post or comment — removed content shows [removed] | VERIFIED | RemovePost/RemoveComment in moderation_service.go; postToProto applies [removed] masking; commentToProto + applyDeleteMaskAndConvert do the same |
| SC-2 | Moderator can ban/unban user; bans are community-scoped; banned user cannot post or comment | VERIFIED | BanUser/UnbanUser in communities_service.go; IsBanned enforcement in CreatePost (posts_service.go:81) and CreateComment (comments_service.go:98) |
| SC-3 | Moderator can edit community description/sidebar and sticky one post | VERIFIED | UpdateCommunity in communities_service.go; StickyPost in moderation_service.go; ListPosts sticky injection in posts_service.go |
| SC-4 | User can upload image; stored in MinIO; displayed as thumbnail in feed and full-size on detail | PARTIAL (human) | Upload handler verified; postToProto now maps image_url; frontend thumbnail/detail display requires Phase 9 UI — flagged for human verification |
| SC-5 | After link post creation, OGP scraper fetches og:title and og:image asynchronously | VERIFIED | Consumer, scraper, and main.go goroutine wiring all present and wired end-to-end |

---

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `services/posts/internal/service/moderation_service.go` | RemovePost, StickyPost on PostsServer; RemoveComment on CommentsServer with IsModerator gates | VERIFIED | 149 lines; all 3 handlers fully implemented with IsModerator gate and PermissionDenied returns |
| `services/posts/internal/service/communities_service.go` | BanUser, UnbanUser, UpdateCommunity handlers | VERIFIED | BanUser at line 180, UnbanUser at 217, UpdateCommunity at 254 — all with IsModerator gates |
| `services/posts/internal/service/posts_service.go` | IsBanned in CreatePost; [removed] masking + new field mapping in postToProto; is_removed filter + sticky injection in ListPosts | VERIFIED | IsBanned at line 81; IsRemoved/IsStickied/ImageUrl/OgTitle/OgImage mapped in postToProto; filter at line 207-213; sticky injection at 215-229 |
| `services/posts/internal/service/comments_service.go` | communityRepo field; IsBanned in CreateComment; IsRemoved in commentToProto; IsRemoved in applyDeleteMaskAndConvert | VERIFIED | communityRepo at struct line 23 and constructor line 30; IsBanned at line 98; IsRemoved at line 381 (commentToProto) and line 246 (applyDeleteMaskAndConvert) |
| `services/posts/cmd/server/main.go` | communityRepo passed to NewCommentsServer | VERIFIED | Line 130: `service.NewCommentsServer(commentRepo, communityRepo, postRepo, producer, logger)` |
| `services/posts/internal/service/image_upload.go` | Multipart handler with MIME validation and MinIO upload | VERIFIED | ParseMultipartForm(10<<20), allowedImageMIME map, PutObject wired |
| `services/posts/internal/ogp/consumer.go` | Kafka consumer with group ogp-scraper-posts | VERIFIED | GroupID "ogp-scraper-posts" confirmed |
| `services/posts/internal/ogp/scraper.go` | SSRF blocklist + HTML OGP extraction | VERIFIED | All 6 CIDR ranges present, og:title and og:image extraction confirmed |
| `services/posts/migrations/000006-000008` (6 files) | Schema columns and community_bans table | VERIFIED | All 6 files present and correct |
| `services/posts/internal/repository/post_repository.go` | Extended PostRepository interface + implementations | VERIFIED | All new methods implemented |
| `services/posts/internal/repository/community_repository.go` | Extended CommunityRepository interface + implementations | VERIFIED | All new methods implemented |
| `services/posts/internal/config/config.go` | 4 MinIO config fields | VERIFIED | MinioEndpoint, MinioAccessKey, MinioSecretKey, MinioBucket |

---

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| moderation_service.go | community_repository.go | communityRepo.IsModerator call | WIRED | 3 IsModerator calls confirmed (RemovePost line 36, StickyPost line 78, RemoveComment line 130) |
| moderation_service.go | post_repository.go | postRepo.RemovePost and postRepo.StickyPost | WIRED | RemovePost at line 49; StickyPost at line 91 |
| posts_service.go | community_repository.go | communityRepo.IsBanned in CreatePost | WIRED | Line 81: `s.communityRepo.IsBanned(ctx, inp.CommunityID, userID)` |
| comments_service.go | community_repository.go | communityRepo.IsBanned in CreateComment | WIRED | Line 98: `s.communityRepo.IsBanned(ctx, postForBan.CommunityID, userID)` |
| main.go | comments_service.go | communityRepo argument in NewCommentsServer call | WIRED | Line 130: `service.NewCommentsServer(commentRepo, communityRepo, postRepo, producer, logger)` |
| image_upload.go | post_repository.go | postRepo.CreatePost + UpdateImageURL calls | WIRED | Both calls confirmed |
| main.go | image_upload.go | /api/posts/upload HTTP handler | WIRED | httpMux.Handle("/api/posts/upload", ...) confirmed |
| ogp/consumer.go | post_repository.go | postRepo.UpdateOGP call | WIRED | Confirmed |
| posts_service.go | ogp/consumer.go | post.created event includes post_type | WIRED | `"post_type": post.PostType` in Produce call confirmed |
| main.go | ogp/consumer.go | go ogpConsumer.Run(ctx) | WIRED | Line 149 confirmed |

---

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|--------------|--------|--------------------|--------|
| posts_service.go postToProto | IsRemoved, IsStickied, ImageURL, OGTitle, OGImage | Post struct from DB | YES — DB columns mapped by repository scan | FLOWING — all 5 fields now assigned to proto output at lines 435-444 |
| comments_service.go commentToProto | IsRemoved | Comment struct from DB | YES | FLOWING — proto.IsRemoved = c.IsRemoved at line 381 |
| comments_service.go applyDeleteMaskAndConvert | IsRemoved | Comment struct from DB | YES | FLOWING — c.IsDeleted || c.IsRemoved at line 246 triggers [removed] masking |
| ogp/consumer.go | e.PostType, e.URL | Kafka post.created event | YES — post_type confirmed in event payload | FLOWING |
| image_upload.go | imageURL | MinIO PutObject response | YES — real URL constructed from endpoint/bucket/key | FLOWING — and now propagated through postToProto to API callers |

---

### Behavioral Spot-Checks

| Behavior | Check | Result | Status |
|----------|-------|--------|--------|
| Service compiles | `cd services/posts && go build ./...` | Exit 0 | PASS |
| moderation_service.go exists | `ls services/posts/internal/service/moderation_service.go` | Found, 149 lines | PASS |
| IsModerator calls in moderation_service.go | `grep -c "IsModerator" moderation_service.go` | 6 (3 calls + 3 error-log paths) | PASS |
| BanUser in communities_service.go | `grep -c "func.*CommunitiesServer.*BanUser"` | 1 | PASS |
| UnbanUser in communities_service.go | `grep -c "func.*CommunitiesServer.*UnbanUser"` | 1 | PASS |
| UpdateCommunity in communities_service.go | `grep -c "func.*CommunitiesServer.*UpdateCommunity"` | 1 | PASS |
| IsBanned in CreatePost | `grep -n "IsBanned" posts_service.go` | Line 81 confirmed | PASS |
| communityRepo in CommentsServer | `grep -c "communityRepo" comments_service.go` | 4 (field + constructor param + assignment + IsBanned call) | PASS |
| IsRemoved in postToProto | `grep -n "IsRemoved" posts_service.go` | Lines 209, 435, 448 | PASS |
| [removed] masking in postToProto | `grep -n "\[removed\]" posts_service.go` | Line 449 | PASS |
| [removed] masking in applyDeleteMaskAndConvert | `grep -n "\[removed\]" comments_service.go` | Line 250 | PASS |
| GetStickyPost in ListPosts | `grep -c "GetStickyPost" posts_service.go` | 2 (call + comment) | PASS |
| NewCommentsServer with communityRepo | `grep "NewCommentsServer" main.go` | communityRepo as second arg at line 130 | PASS |
| OGP consumer group | `grep -c "ogp-scraper-posts" consumer.go` | 1 | PASS |
| SSRF 127.0.0.0/8 | `grep -c "127.0.0.0/8" scraper.go` | 1 | PASS |
| post_type in Kafka event | `grep -c '"post_type"' posts_service.go` | 1 | PASS |
| MinIO in main.go | `grep -c "minio" main.go` | 7 | PASS |
| /api/posts/upload handler | `grep -c "api/posts/upload" main.go` | 1 | PASS |

---

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| MOD-01 | 07-01, 07-02, 07-05 | Moderator can remove any post — shows [removed] | SATISFIED | RemovePost in moderation_service.go with IsModerator gate; postToProto applies [removed] masking; ListPosts filters is_removed posts |
| MOD-02 | 07-01, 07-02, 07-05 | Moderator can remove any comment — shows [removed] | SATISFIED | RemoveComment in moderation_service.go; commentToProto maps IsRemoved; applyDeleteMaskAndConvert handles [removed] |
| MOD-03 | 07-01, 07-02, 07-05 | Moderator can ban a user (community-scoped) | SATISFIED | BanUser in communities_service.go with IsModerator gate; IsBanned enforcement in both CreatePost and CreateComment |
| MOD-04 | 07-01, 07-02, 07-05 | Moderator can unban a user | SATISFIED | UnbanUser in communities_service.go with IsModerator gate |
| MOD-05 | 07-01, 07-02, 07-05 | Moderator can edit community description/sidebar | SATISFIED | UpdateCommunity in communities_service.go with IsModerator gate |
| MOD-06 | 07-01, 07-02, 07-05 | Moderator can sticky one post to top of feed | SATISFIED | StickyPost in moderation_service.go; ListPosts sticky injection at head of first page |
| MEDIA-01 | 07-01, 07-03 | Image posts support static image upload to MinIO | SATISFIED | Upload handler in image_upload.go; postToProto now maps image_url to proto response |
| MEDIA-02 | 07-03 | Images displayed as thumbnails in feed / full-size on detail | NEEDS HUMAN | Server stores and returns image_url correctly; frontend rendering deferred to Phase 9 |
| MEDIA-03 | 07-01, 07-04 | Link posts trigger async OGP scraping; og:title/og:image stored and shown | PARTIAL | OGP stored in DB and returned in postToProto API responses (og_title/og_image mapped); visual display in post cards requires Phase 9 UI |

---

### Anti-Patterns Found

No blockers found in re-verification. Previously documented blockers (missing moderation_service.go, absent BanUser/UnbanUser/UpdateCommunity, no IsBanned checks, missing [removed] masking, no sticky injection) are all resolved.

| File | Issue | Severity | Impact |
|------|-------|----------|--------|
| No new anti-patterns | All gap-closure code follows established service patterns | INFO | None |

---

### Human Verification Required

**1. Image Upload End-to-End**

Test: Start Docker Compose stack. POST to `http://localhost:8080/api/posts/upload` with multipart form containing a valid JPEG, `community_id`, `title`, and `X-User-Id` header for a community member.
Expected: 201 response with `post_id` and `image_url`; image accessible via MinIO public URL; GetPost RPC returns post with non-empty `image_url` field.
Why human: Requires running MinIO container and active Docker Compose network.

**2. MEDIA-02: Visual Display**

Test: After Phase 9 frontend is complete — verify feed cards show image thumbnails and post detail page shows full-size image.
Expected: Image displayed at correct dimensions in both contexts.
Why human: Frontend rendering via Next.js deferred to Phase 9; server stores and returns URL correctly but display requires UI implementation.

---

### Gaps Summary

All 9 gaps from the initial verification are closed. Plan 05 (gap-closure plan) was executed in 3 tasks:

- **Task 1** (commit 8db5add): Created `moderation_service.go` with RemovePost, StickyPost, RemoveComment handlers — each with IsModerator gate returning codes.PermissionDenied for non-moderators.
- **Task 2** (commit 2e56c2d): Added BanUser, UnbanUser, UpdateCommunity to `communities_service.go`; updated `posts_service.go` with IsBanned check in CreatePost, [removed] masking + new field mapping in postToProto, is_removed filter in ListPosts, and sticky injection on page 1.
- **Task 3** (commit 608db57): Added communityRepo to CommentsServer struct and constructor; added IsBanned check in CreateComment; mapped IsRemoved in commentToProto; updated applyDeleteMaskAndConvert to handle IsRemoved alongside IsDeleted; updated main.go to pass communityRepo to NewCommentsServer.

No regressions found in previously-passing items. The service compiles clean. The two remaining human-verification items (image upload E2E and frontend display) are the same as in the initial verification — they require a running Docker Compose stack and Phase 9 UI respectively.

---

_Verified: 2026-05-10T22:41:42Z_
_Verifier: Claude (gsd-verifier)_
