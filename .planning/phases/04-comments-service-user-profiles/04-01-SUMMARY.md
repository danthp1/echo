---
phase: 04-comments-service-user-profiles
plan: "01"
subsystem: comments
tags: [grpc, protobuf, postgresql, kafka, comments, depth-enforcement]
dependency_graph:
  requires: [03-01, 03-02, 03-03]
  provides: [comment-crud-api, comment-schema, comment-vote-schema]
  affects: [posts-service, search-service]
tech_stack:
  added: [commentsv1-proto, comment-recursive-cte]
  patterns: [adjacency-list-comments, soft-delete-tree-preservation, depth-enforced-replies, go-sort-comment-tree]
key_files:
  created:
    - proto/comments/v1/comments.proto
    - gen/go/comments/v1/comments.pb.go
    - gen/go/comments/v1/comments_grpc.pb.go
    - gen/go/comments/v1/comments.pb.gw.go
    - services/posts/migrations/000004_create_comments.up.sql
    - services/posts/migrations/000004_create_comments.down.sql
    - services/posts/migrations/000005_create_comment_votes.up.sql
    - services/posts/migrations/000005_create_comment_votes.down.sql
    - services/posts/internal/repository/comment_repository.go
    - services/posts/internal/repository/comment_vote_repository.go
    - services/posts/internal/service/comments_service.go
    - services/posts/internal/service/comments_service_test.go
  modified:
    - services/posts/cmd/server/main.go
decisions:
  - "VoteDirection redefined locally in comments.proto per D-06 (no cross-proto enum import from posts.proto)"
  - "GetCommentTree returns all rows including is_deleted=true from DB; service applies [deleted] mask in Go"
  - "Top-level comment sort implemented in Go (not SQL) since CTE returns flat list already sorted by created_at"
  - "commentVoteRepo instantiated in main.go with blank-identifier guard; full registration deferred to Plan 04-03"
metrics:
  duration_minutes: 25
  completed_date: "2026-05-09"
  tasks_completed: 2
  files_created: 12
  files_modified: 1
---

# Phase 04 Plan 01: Comment CRUD — Proto, Schema, Repository, Service Summary

JWT-less threaded comment CRUD with depth enforcement (max 8), soft-delete tree preservation, recursive CTE tree fetch, Go-side sort ordering, and Kafka events for comment.created/comment.deleted.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Proto contracts + migrations + buf generate | 603c59a | proto/comments/v1/comments.proto, gen/go/comments/v1/*.go, 4 migration files |
| 2 | Comment repository + service + CRUD handlers + server wiring | eba2ab8 | comment_repository.go, comment_vote_repository.go, comments_service.go, comments_service_test.go, main.go |

## What Was Built

### Proto Contracts
`proto/comments/v1/comments.proto` defines three services:
- **CommentsService**: CreateComment, GetCommentTree, UpdateComment, DeleteComment with HTTP annotations
- **CommentVotesService**: CastCommentVote, GetCommentVote (wired in Plan 04-03)
- **ProfilesService**: GetUserProfile, ListUserPosts, ListUserComments (wired in Plan 04-04)

The proto imports `posts/v1/posts.proto` for `ListUserPostsResponse.posts` reuse.

### Database Schema
- **comments** table: adjacency list with `parent_comment_id`, depth column, soft-delete (`is_deleted`), scoring columns (`best_score`, `controversial_score`) for Wilson/Reddit algorithms, partial indexes per sort order
- **comment_votes** table: composite PK `(user_id, comment_id)` with `ON CONFLICT DO UPDATE` for idempotency; reuses existing `vote_direction` enum from migration 000003

### Repository Layer
- `CommentsRepository`: `CreateComment`, `GetComment`, `GetCommentTree` (recursive CTE depth <= 8), `UpdateComment`, `DeleteComment`, `ListUserComments`, `GetCommentKarma`
- `CommentVoteRepository`: `CastVote`, `GetVote`, `RemoveVote` — all with transactional recount of upvotes/downvotes/score/best_score/controversial_score

### Service Layer
- `CommentsServer.CreateComment`: validates body (max 10000 chars), resolves parent depth, enforces depth < 8, inserts, emits `comment.created` Kafka event
- `CommentsServer.GetCommentTree`: fetches flat CTE result, sorts top-level in Go by requested `CommentSortOrder`, depth-first assembles replies, applies `[deleted]` masking
- `CommentsServer.UpdateComment`: author check + deletion check before update
- `CommentsServer.DeleteComment`: author check, soft-delete, emits `comment.deleted` Kafka event

### Server Wiring
`cmd/server/main.go` updated to instantiate `commentRepo`, `commentVoteRepo`, `commentsSvc`, register `CommentsService` on gRPC server and grpc-gateway mux.

## Test Results

All 9 unit tests pass:
- `TestCreateCommentTopLevel` — depth=0, no parent
- `TestCreateCommentReply` — parent depth=3 → child depth=4
- `TestCreateCommentDepthExceeded` — parent depth=8 → codes.InvalidArgument
- `TestCreateCommentUnauthenticated` — no x-user-id → codes.Unauthenticated
- `TestUpdateCommentSuccess` — author match, edited_at set
- `TestUpdateCommentNotAuthor` — different author → codes.PermissionDenied
- `TestDeleteCommentSuccess` — author match, DeleteComment called
- `TestDeleteCommentNotAuthor` — different author → codes.PermissionDenied
- `TestGetCommentTreeSortBest` — top-level sorted BestScore DESC

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None. All implemented functionality is fully wired. `commentVoteRepo` is instantiated and assigned to blank identifier (`_ = commentVoteRepo`) since `CommentVotesService` registration is in Plan 04-03. This is intentional scaffolding, not a data stub.

## Threat Flags

No new threat surface beyond what the plan's threat model documents. All T-04-xx mitigations are implemented:
- T-04-02: parameterized queries throughout repository layer
- T-04-03: author check before any mutation in service layer
- T-04-04: depth <= 8 enforcement at service layer (pre-INSERT) AND CTE filter
- T-04-05: `PRIMARY KEY (user_id, comment_id)` with `ON CONFLICT DO UPDATE` in vote table

## Self-Check: PASSED

All 10 key files verified present. Both task commits verified in git log.

| Check | Result |
|-------|--------|
| proto/comments/v1/comments.proto | FOUND |
| gen/go/comments/v1/comments.pb.go | FOUND |
| gen/go/comments/v1/comments_grpc.pb.go | FOUND |
| services/posts/migrations/000004_create_comments.up.sql | FOUND |
| services/posts/migrations/000005_create_comment_votes.up.sql | FOUND |
| services/posts/internal/repository/comment_repository.go | FOUND |
| services/posts/internal/repository/comment_vote_repository.go | FOUND |
| services/posts/internal/service/comments_service.go | FOUND |
| services/posts/internal/service/comments_service_test.go | FOUND |
| 603c59a (Task 1 commit) | FOUND |
| eba2ab8 (Task 2 commit) | FOUND |
