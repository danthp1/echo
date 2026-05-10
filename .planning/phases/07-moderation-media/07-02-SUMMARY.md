---
phase: 07-moderation-media
plan: 02
subsystem: service
tags: [grpc, moderation, authorization, ban, sticky, isdmoderator, isbanned]

# Dependency graph
requires:
  - phase: 07-01
    provides: Extended repository interfaces (IsModerator, IsBanned, RemovePost, StickyPost, BanUser, UnbanUser, RemoveComment, UpdateCommunity), generated proto stubs
provides:
  - RemovePost handler on PostsServer with IsModerator gate (T-7-01)
  - StickyPost handler on PostsServer with IsModerator gate (T-7-01)
  - RemoveComment handler on CommentsServer with IsModerator gate (T-7-01)
  - UpdateCommunity handler on CommunitiesServer with IsModerator gate (T-7-01)
  - BanUser handler on CommunitiesServer with IsModerator gate (T-7-01)
  - UnbanUser handler on CommunitiesServer with IsModerator gate (T-7-01)
  - IsBanned enforcement in CreatePost (T-7-02)
  - IsBanned enforcement in CreateComment (T-7-02)
  - [removed] replacement in postToProto and commentToProto
  - Sticky post prepended on ListPosts page 1
  - communityRepo added to CommentsServer constructor signature
affects:
  - 07-03-image-upload (main.go already updated with new CommentsServer arity)
  - 07-04-ogp-consumer (main.go sequential dependency resolved)

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Moderation handlers live in moderation_service.go using existing server receivers — same package, separate file for organization"
    - "IsModerator gate pattern: extractUserID -> GetPost/GetComment for community_id -> IsModerator check -> execute action"
    - "IsBanned check inserted between IsMember check and CreatePost/CreateComment execution"
    - "Soft-moderation display: [removed] replacement applied in postToProto/commentToProto, not in GetPost/GetCommentTree separately"
    - "ListPosts sticky injection: GetStickyPost on page 1, filter sticky ID from paginated results, prepend"
    - "communityRepo passed to CommentsServer for ban checks and mod ops on comments"

key-files:
  created:
    - services/posts/internal/service/moderation_service.go
  modified:
    - services/posts/internal/service/posts_service.go
    - services/posts/internal/service/communities_service.go
    - services/posts/internal/service/comments_service.go
    - services/posts/cmd/server/main.go
    - services/posts/internal/service/comments_service_test.go
    - services/posts/internal/service/posts_service_test.go

key-decisions:
  - "RemoveComment placed in moderation_service.go (not comments_service.go) since it is a moderation operation; it uses CommentsServer receiver, which is in the same package"
  - "targetPost fetched early in CreateComment for IsBanned check; reused as postAuthorID source to avoid second GetPost call"
  - "GetStickyPost errors silently ignored in ListPosts — missing sticky is non-fatal, feed still renders"

requirements-completed: [MOD-01, MOD-02, MOD-03, MOD-04, MOD-05, MOD-06]

# Metrics
duration: 22min
completed: 2026-05-10
---

# Phase 7 Plan 02: Moderation Service Handlers Summary

**Complete moderation vertical slice: 6 RPCs with IsModerator authorization gate, IsBanned enforcement in CreatePost and CreateComment, [removed] content replacement, and sticky post injection in ListPosts**

## Performance

- **Duration:** ~22 min
- **Started:** 2026-05-10T18:00:00Z
- **Completed:** 2026-05-10T18:22:00Z
- **Tasks:** 2
- **Files modified:** 7 (1 new + 6 modified)

## Accomplishments

- Created `moderation_service.go` with `RemovePost`, `StickyPost` (on PostsServer), and `RemoveComment` (on CommentsServer) — all with `IsModerator` authorization gate (T-7-01)
- Added `UpdateCommunity`, `BanUser`, `UnbanUser` to `CommunitiesServer` — all with `IsModerator` gate
- Added `IsBanned` enforcement in `CreatePost` (T-7-02) — banned users get `codes.PermissionDenied`
- Added `IsBanned` enforcement in `CreateComment` (T-7-02) — banned users get `codes.PermissionDenied`
- Updated `postToProto` to: set `[removed]` title/body/url when `IsRemoved`, populate `IsRemoved`, `IsStickied`, `ImageUrl`, `OgTitle`, `OgImage` fields
- Updated `commentToProto` to: set `[removed]` body when `IsRemoved`, populate `IsRemoved` field
- Updated `ListPosts` to prepend the stickied post on page 1 (filtered from paginated results to avoid duplication)
- Added `communityRepo` to `CommentsServer` struct and updated constructor signature
- Updated `main.go` to pass `communityRepo` to `NewCommentsServer`
- Fixed 4 existing tests to mock new IsBanned and GetStickyPost calls (Rule 1 auto-fix)

## Task Commits

1. **Task 1: moderation_service.go + posts/comments ban enforcement** - `ab3c141` (feat)
2. **Task 2: communities UpdateCommunity/BanUser/UnbanUser + test mock fixes** - `adb9ed8` (feat)

## Files Created/Modified

- `services/posts/internal/service/moderation_service.go` — NEW: RemovePost, StickyPost, RemoveComment with IsModerator gate
- `services/posts/internal/service/posts_service.go` — IsBanned in CreatePost; [removed]/IsRemoved/IsStickied/ImageUrl/OgTitle/OgImage in postToProto; sticky prepend in ListPosts
- `services/posts/internal/service/communities_service.go` — UpdateCommunity, BanUser, UnbanUser with IsModerator gate
- `services/posts/internal/service/comments_service.go` — communityRepo field/constructor; IsBanned in CreateComment; [removed] in commentToProto
- `services/posts/cmd/server/main.go` — pass communityRepo to NewCommentsServer
- `services/posts/internal/service/comments_service_test.go` — newCommentsServer updated to pass communityRepo and IsBanned stub
- `services/posts/internal/service/posts_service_test.go` — IsBanned and GetStickyPost mock expectations added to 3 tests

## Decisions Made

- `RemoveComment` placed in `moderation_service.go` (not `comments_service.go`) since it's a moderation operation — same package, receiver is `*CommentsServer`
- `targetPost` fetched early in `CreateComment` for IsBanned check, then reused as `postAuthorID` source (eliminates a second `GetPost` call that existed previously)
- `GetStickyPost` errors silently ignored in `ListPosts` — sticky is an enhancement, not required for feed correctness

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Updated 3 existing tests to mock new IsBanned and GetStickyPost calls**
- **Found during:** Task 2 verification (`go test ./internal/service/...`)
- **Issue:** `TestCreateTextPostSuccess`, `TestCreateLinkPostSuccess`, `TestKafkaEventProduced` — all called CreatePost and hit the new `IsBanned` check without a mock expectation, causing panic. `TestListPostsDefaultLimit` hit `GetStickyPost` without mock.
- **Fix:** Added `commMock.On("IsBanned", ...).Return(false, nil)` to the 3 CreatePost tests; added `postMock.On("GetStickyPost", ...).Return(nil, nil)` to the ListPosts test
- **Files modified:** `posts_service_test.go`, `comments_service_test.go`
- **Committed in:** `ab3c141` (comments_service_test.go), `adb9ed8` (posts_service_test.go)

---

**Total deviations:** 1 auto-fixed (test mocks for new interface calls)
**Impact on plan:** No scope creep. Pre-existing tests now correctly exercise the new enforcement paths.

## Known Stubs

The 7 Wave 0 test stubs in `moderation_service_test.go` still call `t.Fatal("not implemented")` — this is by design (Nyquist compliance). These stubs document the behavioral contracts but await replacement with proper test bodies in a future task. The production code is fully implemented.

## Threat Flags

None beyond what was already declared in the plan's threat register. T-7-01 and T-7-02 mitigations are now fully implemented:
- T-7-01: Every mod RPC calls `IsModerator(ctx, communityID, userID)` before executing; non-mods get `codes.PermissionDenied`
- T-7-02: `IsBanned(ctx, communityID, userID)` check returns `codes.PermissionDenied` for banned users in both CreatePost and CreateComment

## Self-Check: PASSED

Verified:
- `services/posts/internal/service/moderation_service.go` exists
- `services/posts/internal/service/communities_service.go` modified (UpdateCommunity/BanUser/UnbanUser)
- `services/posts/internal/service/posts_service.go` modified (IsBanned, [removed], sticky)
- `services/posts/internal/service/comments_service.go` modified (communityRepo, IsBanned, [removed])
- `services/posts/cmd/server/main.go` modified (NewCommentsServer arity)
- Commits `ab3c141`, `adb9ed8` verified in git log
- `go build ./...` passes in services/posts
- All 59 pre-existing tests pass; 7 Wave 0 RED-state stubs fail (expected, by design)

---
*Phase: 07-moderation-media*
*Completed: 2026-05-10*
