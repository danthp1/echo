---
phase: 03-posts-service-communities
plan: "02"
subsystem: posts-service
tags: [grpc, postgresql, kafka, communities, posts, crud, repository-pattern, grpc-gateway]
dependency_graph:
  requires:
    - "03-01: Posts service foundation (proto stubs, migrations, config, events)"
  provides:
    - "CommunityRepository: PostgreSQL CRUD with transactional moderator auto-assignment"
    - "PostRepository: PostgreSQL CRUD with soft-delete"
    - "CommunitiesService gRPC impl: CreateCommunity, GetCommunity, JoinCommunity, LeaveCommunity"
    - "PostsService gRPC impl: CreatePost, GetPost, ListPosts stub, UpdatePost, DeletePost"
    - "VotesService stub: registered on gRPC server, full impl in Plan 03"
    - "Two-listener entrypoint: gRPC :50052 + HTTP/JSON grpc-gateway :8080"
  affects:
    - services/posts/go.mod (adds grpc, grpc-gateway, validator, go-redis)
    - go.work.sum (updated)
tech_stack:
  added:
    - "google.golang.org/grpc@v1.81.0 (upgraded from indirect)"
    - "github.com/grpc-ecosystem/grpc-gateway/v2@v2.29.0"
    - "github.com/go-playground/validator/v10@v10.30.2"
    - "github.com/redis/go-redis/v9@v9.19.0"
  patterns:
    - "Repository interface + postgres struct (mirrors auth service pattern)"
    - "Transaction-per-mutation (pool.Begin / tx.Commit) for atomic counter updates"
    - "Service layer ownership checks (AuthorID == UserID) before DB writes"
    - "slugify() function for community name → URL slug conversion"
    - "RETURNING clause on all INSERT/UPDATE for full row hydration"
    - "Soft-delete via is_deleted=true, [deleted] placeholder in GetPost"
    - "grpc-gateway WithIncomingHeaderMatcher for X-User-ID forwarding"
key_files:
  created:
    - services/posts/internal/repository/community_repository.go
    - services/posts/internal/repository/post_repository.go
    - services/posts/internal/service/auth.go
    - services/posts/internal/service/communities_service.go
    - services/posts/internal/service/posts_service.go
    - services/posts/cmd/server/main.go
  modified:
    - services/posts/go.mod (added grpc, grpc-gateway, validator, go-redis)
    - services/posts/go.sum (updated)
    - go.work.sum (updated)
decisions:
  - "Retained errors.Is(err, repository.ErrX) style for sentinel error checks instead of comparing directly — consistent with auth service and idiomatic Go"
  - "VotesService registered as minimal stub (UnimplementedVotesServiceServer embed) to allow gateway registration without full implementation in this plan"
  - "ListPosts returns empty list stub as planned — cursor-based pagination implemented in Plan 03"
  - "DeletePost does not error on already-deleted posts — idempotent soft delete is correct for retry safety"
metrics:
  duration: "~3 minutes"
  completed_date: "2026-05-09"
  tasks_completed: 2
  files_created: 6
  files_modified: 3
---

# Phase 3 Plan 02: Communities + Posts CRUD Summary

Full repository and service layer implementing Communities CRUD with transactional moderator auto-assignment, Posts CRUD with membership gate, author ownership checks, soft-delete with [deleted] masking, and a two-listener gRPC+HTTP entrypoint registering all three services.

## Tasks Completed

| Task | Name | Commit | Key Files |
|------|------|--------|-----------|
| 1 | Repository layer — community + post CRUD | 71bee61 | community_repository.go, post_repository.go, go.mod (deps added) |
| 2 | Service layer + auth helper + entrypoint | 9c8f531 | auth.go, communities_service.go, posts_service.go, cmd/server/main.go |

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Added missing Go module dependencies before implementation**
- **Found during:** Task 1 setup
- **Issue:** go.mod was missing grpc, grpc-gateway, validator, and go-redis — required by the service layer and main.go, but not yet in go.mod from Plan 01 (Plan 01 only added testcontainers and kafka-go)
- **Fix:** `go get google.golang.org/grpc@v1.81.0`, `go get github.com/grpc-ecosystem/grpc-gateway/v2@v2.29.0`, `go get github.com/go-playground/validator/v10@v10.30.2`, `go get github.com/redis/go-redis/v9@v9.19.0`
- **Files modified:** services/posts/go.mod, services/posts/go.sum, go.work.sum
- **Commit:** 71bee61

## Verification Results

1. `go build ./...` exits 0 — entire service including cmd/server compiles
2. `go test ./... -short -count=1` exits 0 — service stub tests pass (skipped as planned)
3. CreateCommunity: transactional — INSERT community + INSERT member + INSERT moderator + UPDATE count in one TX
4. JoinCommunity: atomic member_count increment; duplicate constraint → ErrAlreadyMember
5. LeaveCommunity: RowsAffected() == 0 → ErrNotMember; atomic member_count decrement
6. CreatePost: IMAGE type returns codes.Unimplemented; IsMember gate; text/link type string mapping
7. GetPost: is_deleted=true → title+body replaced with "[deleted]", url cleared (T-03-06)
8. UpdatePost/DeletePost: GetPost → authorship check → codes.PermissionDenied if mismatch (T-03-04)
9. Two-listener entrypoint: three services registered, WithIncomingHeaderMatcher for X-User-ID

## Known Stubs

| File | Stub | Reason |
|------|------|--------|
| services/posts/internal/service/posts_service.go (ListPosts) | Returns empty list | Cursor-based pagination implemented in Plan 03 |
| services/posts/cmd/server/main.go (votesStub) | Embeds UnimplementedVotesServiceServer | Full CastVote/GetVote implementation in Plan 03 |

Note: stubs do not prevent the plan's goal — ListPosts is registered and callable (returns empty), VotesService is registered (returns Unimplemented per default). These are intentional placeholders documented for Plan 03.

## Threat Surface Scan

All threats from the plan's `<threat_model>` are mitigated:

| Threat ID | Mitigation Applied |
|-----------|-------------------|
| T-03-04 | UpdatePost/DeletePost: GetPost + AuthorID != userID → codes.PermissionDenied |
| T-03-05 | CreatePost: IsMember check → codes.PermissionDenied if not member |
| T-03-06 | GetPost: is_deleted=true → title/body = "[deleted]", url cleared |
| T-03-01 | X-User-ID trusted as-is (accepted risk, locked in Phase 8) |

No new threat surface introduced beyond plan scope.

## Self-Check: PASSED

Files verified present:
- services/posts/internal/repository/community_repository.go: FOUND
- services/posts/internal/repository/post_repository.go: FOUND
- services/posts/internal/service/auth.go: FOUND
- services/posts/internal/service/communities_service.go: FOUND
- services/posts/internal/service/posts_service.go: FOUND
- services/posts/cmd/server/main.go: FOUND

Commits verified:
- 71bee61: Repository layer
- 9c8f531: Service layer + entrypoint
