---
phase: 04-comments-service-user-profiles
plan: "04"
subsystem: profiles
tags: [profiles, user-profiles, karma, auth-grpc-client, pagination, cursor]
dependency_graph:
  requires: ["04-01", "04-03"]
  provides: ["PROF-01", "PROF-02", "PROF-03"]
  affects: ["services/posts", "services/auth", "gen/go/auth/v1"]
tech_stack:
  added: []
  patterns:
    - "gRPC cross-service client call (posts -> auth) with graceful degradation"
    - "Keyset cursor pagination for user activity tabs"
    - "GetUser RPC returning only non-sensitive public fields (T-04-12)"
key_files:
  created:
    - services/posts/internal/service/profiles_service.go
    - services/posts/internal/service/profiles_service_test.go
  modified:
    - proto/auth/v1/auth.proto
    - gen/go/auth/v1/auth.pb.go
    - gen/go/auth/v1/auth.pb.gw.go
    - gen/go/auth/v1/auth_grpc.pb.go
    - services/posts/internal/repository/post_repository.go
    - services/posts/internal/service/posts_service_test.go
    - services/posts/cmd/server/main.go
    - services/posts/internal/config/config.go
    - services/auth/internal/service/auth_service.go
    - services/auth/internal/service/auth_service_test.go
    - docker-compose.yml
decisions:
  - "ProfilesService registered in comments/v1 proto namespace (not posts/v1) — consistent with plan 04-01 where the proto was defined alongside comments"
  - "Auth service graceful degradation: auth client GetUser failure logs warning but does not fail profile endpoint (T-04-11)"
  - "GetUser returns only user_id, username, created_at — no email or password_hash (T-04-12 information disclosure mitigation)"
  - "ListUserPosts cursor uses UnixNano timestamp (same as ListUserComments) for consistent pagination encoding via EncodeNewCursor"
  - "Traefik routing rule updated to include PathPrefix('/api/users') for profile endpoints"
metrics:
  duration_minutes: 6
  completed_date: "2026-05-09"
  tasks_completed: 3
  tasks_total: 3
  files_created: 2
  files_modified: 11
---

# Phase 4 Plan 04: User Profiles Summary

## One-liner

Complete user profile vertical slice with karma aggregation via PostRepository/CommentsRepository, cross-service gRPC call to auth service for username/created_at enrichment, and cursor-paginated activity tabs for posts and comments.

## Tasks Completed

| Task | Name | Commit | Status |
|------|------|--------|--------|
| 1 | Add GetUser RPC to auth proto + ListUserPosts to PostRepository | 482a483 | Done |
| 2 | ProfilesServer + tests + server wiring | f1a63dd | Done |
| 3 | Implement GetUser RPC in auth service | c681be0 | Done |

## What Was Built

### Task 1: Proto + Repository Foundation

Added `GetUser` RPC to `proto/auth/v1/auth.proto` with:
- `GetUserRequest` (user_id field)
- `GetUserResponse` (user_id, username, google.protobuf.Timestamp created_at)
- HTTP annotation: `GET /api/users/{user_id}`
- Import for `google/protobuf/timestamp.proto`

Regenerated all auth stubs via `make proto` (with `PATH` including `$(go env GOPATH)/bin`).

Added to `PostRepository` interface and implementation:
- `ListUserPosts` — keyset pagination by created_at DESC using UnixNano cursor value
- `GetPostKarma` — `COALESCE(SUM(score), 0)` from non-deleted posts

Updated `mockPostRepository` in `posts_service_test.go` to implement the new interface methods (Rule 2 auto-fix: existing tests would break without mock update).

### Task 2: ProfilesServer Implementation

Created `services/posts/internal/service/profiles_service.go` implementing `commentsv1.ProfilesServiceServer`:

- `GetUserProfile`: Aggregates post karma + comment karma from repositories, then calls `authClient.GetUser` for username and created_at. If auth call fails, logs warning and returns karma-only response with empty username (graceful degradation T-04-11).
- `ListUserPosts`: Cursor-paginated (created_at DESC), limit 25 default / 50 max (T-04-10 DoS mitigation).
- `ListUserComments`: Cursor-paginated (created_at DESC), same limit policy.

Created `profiles_service_test.go` with 9 unit tests:
- `TestGetUserProfileSuccess`, `TestGetUserProfileAuthUnavailable`, `TestGetUserProfileMissingUserID`
- `TestListUserPostsSuccess`, `TestListUserPostsPagination`, `TestListUserPostsMissingUserID`
- `TestListUserCommentsSuccess`, `TestListUserCommentsPagination`, `TestListUserCommentsMissingUserID`

Updated infrastructure:
- `config.go`: Added `AuthGRPCAddr` field with `AUTH_GRPC_ADDR` env var (default `auth-service:50051`)
- `main.go`: Creates auth gRPC client, instantiates `ProfilesServer`, registers `ProfilesServiceServer` on gRPC server, registers `ProfilesServiceHandler` on HTTP gateway
- `docker-compose.yml`: Added `AUTH_GRPC_ADDR: auth-service:50051` to posts-service; updated Traefik routing rule to include `PathPrefix('/api/users')`

### Task 3: GetUser RPC in Auth Service

Added `GetUser` handler to `services/auth/internal/service/auth_service.go`:
- Validates `user_id` required → `codes.InvalidArgument`
- Calls `s.repo.GetUserByID` → maps `ErrUserNotFound` to `codes.NotFound`
- Returns `GetUserResponse{user_id, username, created_at}` — no email, no password_hash (T-04-12)
- Added `timestamppb` import for Timestamp conversion

Added 4 unit tests to `auth_service_test.go`:
- `TestGetUserSuccess`, `TestGetUserNotFound`, `TestGetUserMissingID`, `TestGetUserInternalError`

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing mock methods] mockPostRepository interface mismatch**
- **Found during:** Task 1 (when running existing tests after adding new interface methods)
- **Issue:** Adding `ListUserPosts` and `GetPostKarma` to `PostRepository` interface caused existing mock in `posts_service_test.go` to fail compilation
- **Fix:** Added `ListUserPosts` and `GetPostKarma` methods to `mockPostRepository`
- **Files modified:** `services/posts/internal/service/posts_service_test.go`
- **Commit:** 482a483

**2. [Rule 1 - Bug] fakeComment redeclaration in test package**
- **Found during:** Task 2 (when first running profile tests)
- **Issue:** `fakeComment` helper added in `profiles_service_test.go` conflicted with existing `fakeComment` in `comments_service_test.go` (different signature: `depth int` vs `body string`)
- **Fix:** Renamed helper to `fakeProfileComment` in profiles test file
- **Files modified:** `services/posts/internal/service/profiles_service_test.go`
- **Commit:** f1a63dd

**3. [Rule 2 - Missing routing] Traefik routing for /api/users**
- **Found during:** Task 2 (reviewing docker-compose.yml)
- **Issue:** Traefik routing rule for posts-service only covered `/api/posts`, `/api/communities`, `/api/votes` — would not route profile endpoints (`/api/users/{user_id}/...`) to posts-service
- **Fix:** Extended Traefik routing rule to include `PathPrefix('/api/users')`
- **Files modified:** `docker-compose.yml`
- **Commit:** f1a63dd

**4. [Rule 3 - Blocking] protoc plugins not in PATH**
- **Found during:** Task 1 (running `make proto`)
- **Issue:** `buf generate` failed because `protoc-gen-go`, `protoc-gen-go-grpc`, `protoc-gen-grpc-gateway` were installed in `$(go env GOPATH)/bin` but not in `$PATH`
- **Fix:** Ran `PATH="$PATH:$(go env GOPATH)/bin" make proto` — no source file change needed
- **Commit:** N/A (environment fix)

## Known Stubs

None. All profile endpoints are fully implemented with real database queries and auth service integration.

## Threat Flags

None. All new surface was accounted for in the plan's threat model:
- T-04-09: GetUserProfile karma data is public — accepted
- T-04-10: Limit capping implemented (max 50)
- T-04-11: Graceful degradation on auth unavailability — implemented
- T-04-12: GetUser response excludes email/password_hash — verified

## Self-Check: PASSED

**Files created:**
- FOUND: services/posts/internal/service/profiles_service.go
- FOUND: services/posts/internal/service/profiles_service_test.go

**Files modified:**
- FOUND: proto/auth/v1/auth.proto (contains `rpc GetUser`)
- FOUND: gen/go/auth/v1/auth_grpc.pb.go (contains `GetUser` method)
- FOUND: services/posts/internal/repository/post_repository.go (contains `ListUserPosts`, `GetPostKarma`)
- FOUND: services/auth/internal/service/auth_service.go (contains `func (s *AuthServer) GetUser`)
- FOUND: services/posts/cmd/server/main.go (contains `RegisterProfilesServiceServer`)
- FOUND: services/posts/internal/config/config.go (contains `AuthGRPCAddr`)
- FOUND: docker-compose.yml (contains `AUTH_GRPC_ADDR`)

**Commits:**
- FOUND: 482a483 (Task 1)
- FOUND: f1a63dd (Task 2)
- FOUND: c681be0 (Task 3)
