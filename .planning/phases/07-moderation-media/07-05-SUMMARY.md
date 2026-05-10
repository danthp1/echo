---
phase: 07-moderation-media
plan: "05"
subsystem: posts-service/moderation
tags: [moderation, ban, sticky, remove, permission-denied, gap-closure]
dependency_graph:
  requires: [07-01, 07-02, 07-03, 07-04]
  provides: [RemovePost, RemoveComment, StickyPost, BanUser, UnbanUser, UpdateCommunity, IsBanned-enforcement, removed-masking, sticky-injection]
  affects: [services/posts]
tech_stack:
  added: []
  patterns: [IsModerator-gate, IsBanned-gate, content-masking, sticky-injection, cursor-pagination-filter]
key_files:
  created:
    - services/posts/internal/service/moderation_service.go
  modified:
    - services/posts/internal/service/communities_service.go
    - services/posts/internal/service/posts_service.go
    - services/posts/internal/service/comments_service.go
    - services/posts/cmd/server/main.go
decisions:
  - "CommentsServer.RemoveComment resolves communityID via post lookup (comment has PostID, not CommunityID)"
  - "IsBanned check in CreateComment uses a GetPost call separate from the post_author_id lookup to keep the ban gate early in the handler"
  - "GetStickyPost errors are silently ignored in ListPosts (no sticky is a valid state, not an error)"
  - "applyDeleteMaskAndConvert checks IsDeleted || IsRemoved — deleted posts by user show [deleted], moderator-removed show [removed]"
metrics:
  duration: "174s"
  completed: "2026-05-10"
  tasks_completed: 3
  files_modified: 5
---

# Phase 07 Plan 05: Moderation Gap-Closure Summary

**One-liner:** Full moderation RPC handlers (RemovePost, RemoveComment, StickyPost, BanUser, UnbanUser, UpdateCommunity) with IsModerator gates, IsBanned enforcement in CreatePost/CreateComment, [removed] masking, and sticky injection in ListPosts.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Create moderation_service.go | 8db5add | services/posts/internal/service/moderation_service.go |
| 2 | BanUser/UnbanUser/UpdateCommunity + posts_service fixes | 2e56c2d | communities_service.go, posts_service.go |
| 3 | communityRepo in CommentsServer + IsBanned + IsRemoved + main.go | 608db57 | comments_service.go, cmd/server/main.go |

## What Was Built

### Task 1 — moderation_service.go (new file)

Three moderation RPC handlers implementing the T-07-01 threat mitigation:

- **`PostsServer.RemovePost`**: Fetches post to get CommunityID, calls `IsModerator`, returns `codes.PermissionDenied` for non-moderators, calls `postRepo.RemovePost`.
- **`PostsServer.StickyPost`**: Same IsModerator gate, calls `postRepo.StickyPost` and returns updated post via `postToProto`.
- **`CommentsServer.RemoveComment`**: Fetches comment (for PostID), fetches post (for CommunityID), IsModerator gate, calls `commentRepo.RemoveComment`.

All three handlers return `codes.PermissionDenied` with clear error messages for non-moderators.

### Task 2 — communities_service.go + posts_service.go

**communities_service.go** (3 new methods):
- `BanUser`: IsModerator gate + `repo.BanUser(communityID, targetUserID, moderatorID, reason)`
- `UnbanUser`: IsModerator gate + `repo.UnbanUser(communityID, targetUserID)`
- `UpdateCommunity`: IsModerator gate + `repo.UpdateCommunity(communityID, description)`, returns `codes.NotFound` for missing community

**posts_service.go** (4 changes):
- `CreatePost`: IsBanned check after IsMember — banned users get `codes.PermissionDenied` (MOD-03, T-07-02)
- `postToProto`: Maps `IsRemoved`, `IsStickied`, `ImageUrl`, `OgTitle`, `OgImage` from repository Post to proto; applies [removed] masking when `IsRemoved=true` (T-07-04)
- `ListPosts`: Filters out `IsRemoved` posts from feed; injects sticky post at head of first page (when cursor is empty)
- `GetPost`: Inherits [removed] masking via `postToProto` (no separate masking block needed — `postToProto` handles it)

### Task 3 — comments_service.go + main.go

**comments_service.go** (4 changes):
- `CommentsServer` struct: Added `communityRepo repository.CommunityRepository` field
- `NewCommentsServer`: New signature `(commentRepo, communityRepo, postRepo, producer, logger)` — communityRepo inserted as second argument
- `CreateComment`: IsBanned check (fetches post for CommunityID, calls `communityRepo.IsBanned`) before `commentRepo.CreateComment` (MOD-03, T-07-03)
- `commentToProto`: Maps `proto.IsRemoved = c.IsRemoved` (T-07-05)
- `applyDeleteMaskAndConvert`: Handles `IsDeleted || IsRemoved` — `[deleted]` for user deletions, `[removed]` for moderator removals, both clear `AuthorId` (T-07-05)

**cmd/server/main.go**: Updated `NewCommentsServer` call to include `communityRepo` as second argument.

## Verification Results

All checks pass:

```
go build ./...  → EXIT 0
IsModerator calls in moderation_service.go → 3 (functional calls only)
BanUser in communities_service.go → 1
IsBanned in posts_service.go → 2
communityRepo in comments_service.go → 4
GetStickyPost in posts_service.go → 2
IsRemoved in posts_service.go → 3
NewCommentsServer with communityRepo in main.go → 1
```

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None — all moderation paths are fully wired to existing repository implementations.

## Threat Surface Scan

No new network endpoints introduced. All new RPC methods were pre-declared in the proto-generated service interface (`UnimplementedPostsServiceServer`, `UnimplementedCommentsServiceServer`, `UnimplementedCommunitiesServiceServer`). Threat mitigations T-07-01 through T-07-05 are all implemented as planned.

## Self-Check: PASSED

Files exist:
- services/posts/internal/service/moderation_service.go: FOUND
- services/posts/internal/service/communities_service.go: FOUND (modified)
- services/posts/internal/service/posts_service.go: FOUND (modified)
- services/posts/internal/service/comments_service.go: FOUND (modified)
- services/posts/cmd/server/main.go: FOUND (modified)

Commits exist:
- 8db5add: FOUND
- 2e56c2d: FOUND
- 608db57: FOUND
