---
phase: 04-comments-service-user-profiles
plan: "03"
subsystem: posts-service
tags: [grpc, voting, wilson-score, controversial-score, comments]
dependency_graph:
  requires:
    - "04-01"  # comment_vote_repository.go and comment_repository.go created there
  provides:
    - CommentVotesServer (CastCommentVote, GetCommentVote)
    - Wilson score computation (computeBestScore)
    - Controversial score computation (computeControversialScore)
  affects:
    - services/posts/cmd/server/main.go
tech_stack:
  added: []
  patterns:
    - Wilson score lower bound (z=1.96) for best_score computation
    - controversial_score = total / (|diff| + 1) for controversy ranking
    - Transactional vote upsert with atomic score recount (same pattern as VotesServer)
    - export_test.go pattern for exposing private functions to service_test package
key_files:
  created:
    - services/posts/internal/service/comment_votes_service.go
    - services/posts/internal/service/comment_votes_service_test.go
    - services/posts/internal/service/export_test.go
  modified:
    - services/posts/cmd/server/main.go
decisions:
  - "Renamed test helper functions to fakeVoteComment/fakeVoteCommentWithVotes to avoid collision with existing fakeComment(id, postID, authorID, depth) in comments_service_test.go"
  - "Used export_test.go pattern to expose computeBestScore and computeControversialScore for service_test package testing"
  - "Kafka event producer called synchronously (not in goroutine) per plan spec, consistent with comments_service.go pattern"
metrics:
  duration: "3m30s"
  completed: "2026-05-09T16:08:28Z"
  tasks_completed: 1
  tasks_total: 1
  files_created: 3
  files_modified: 1
---

# Phase 04 Plan 03: Comment Votes Service Summary

**One-liner:** CommentVotesServer with Wilson score (best) and total/(|diff|+1) controversial score computation, registered on gRPC + HTTP gateway, with 11 unit tests.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | CommentVotesServer with Wilson + Controversial score | 6509e57 | comment_votes_service.go, comment_votes_service_test.go, export_test.go, main.go |

## What Was Built

### CommentVotesServer (`services/posts/internal/service/comment_votes_service.go`)

Implements the `commentsv1.CommentVotesServiceServer` gRPC interface with two handlers:

**CastCommentVote:**
- Authenticates via `extractUserID(ctx)` (X-User-ID header per T-04-01 accepted risk)
- Fetches comment, returns codes.NotFound for deleted or missing comments
- Direction UNSPECIFIED = remove vote (idempotent if no vote exists)
- For UP/DOWN: estimates new upvote/downvote counts, computes best_score and controversial_score, calls `commentVoteRepo.CastVote` which atomically recounts from DB in a transaction
- Re-fetches comment after write for accurate response
- Fires Kafka event to `votes.events` topic

**GetCommentVote:**
- Returns current vote direction for authenticated user
- Returns VOTE_DIRECTION_UNSPECIFIED (not an error) if no vote exists

### Score Computation Functions

**computeBestScore(upvotes, downvotes int) float64:**
- Wilson score lower bound formula with z=1.96 (95% CI)
- Returns 0.0 for zero-vote comments
- For (10, 0): returns > 0.5 (confident upvote majority)
- D-05 compliant

**computeControversialScore(upvotes, downvotes int) float64:**
- Formula: `total / (|diff| + 1)`
- Balanced votes (10/10) score higher than lopsided (10/1)
- D-07 compliant

### Server Registration (`services/posts/cmd/server/main.go`)

- Removed `_ = commentVoteRepo` placeholder
- Added `commentVotesSvc := service.NewCommentVotesServer(...)`
- Added `commentsv1.RegisterCommentVotesServiceServer(grpcServer, commentVotesSvc)`
- Added `commentsv1.RegisterCommentVotesServiceHandler(ctx, gwmux, conn)`
- Updated package doc comment: "Four" → "Five gRPC services"

## Test Coverage

All 11 unit tests pass:

| Test | Scenario |
|------|----------|
| TestCastCommentVoteUpSuccess | New upvote: CastVote called with "up", positive best_score |
| TestCastCommentVoteIdempotent | Same direction repeated: CastVote still called (DB handles idempotency) |
| TestCastCommentVoteDirectionChange | Up→Down: CastVote called with "down", adjusted scores |
| TestCastCommentVoteRemove | UNSPECIFIED: RemoveVote called |
| TestCastCommentVoteOnDeletedComment | Deleted comment → codes.NotFound |
| TestCastCommentVoteUnauthenticated | No X-User-ID → codes.Unauthenticated |
| TestGetCommentVoteExists | Vote exists → correct direction returned |
| TestGetCommentVoteNone | No vote → VOTE_DIRECTION_UNSPECIFIED |
| TestComputeBestScoreZeroVotes | computeBestScore(0,0) == 0.0 |
| TestComputeBestScoreAllUp | computeBestScore(10,0) > 0.5 |
| TestComputeControversialScoreBalanced | balanced(10,10) > lopsided(10,1) |

## Deviations from Plan

### Name Collisions (Rule 3 - Blocking Issue Auto-Fixed)

**Issue:** `fakeComment` was already declared in `comments_service_test.go` with a different signature `(id, postID, authorID string, depth int)`. Using the same name in `comment_votes_service_test.go` caused a compilation error.

**Fix:** Renamed helpers to `fakeVoteComment(id string)` and `fakeVoteCommentWithVotes(id string, upvotes, downvotes, score int)` — unique names that don't collide.

**export_test.go pattern:**
The plan called for testing `computeBestScore` and `computeControversialScore` from `package service_test`. Since these are unexported functions, the standard Go pattern of `export_test.go` (only compiled during tests) was used to expose them as `ComputeBestScoreExported` and `ComputeControversialScoreExported`.

## Threat Surface Scan

No new network endpoints, auth paths, file access patterns, or schema changes introduced beyond what was in the plan's threat model.

T-04-05 (vote inflation via double-click): Mitigated — ON CONFLICT DO UPDATE in CastVote repository, score estimated client-side but atomically recounted from DB in TX.
T-04-07 (score manipulation via race condition): Mitigated — score recount query inside transaction reads actual COUNT from comment_votes table.

## Known Stubs

None. All score computations are fully implemented with real formulas.

## Self-Check: PASSED

- `services/posts/internal/service/comment_votes_service.go` exists and contains `func computeBestScore`, `func computeControversialScore`, `const wilsonZ = 1.96`, `func (s *CommentVotesServer) CastCommentVote`
- `services/posts/internal/service/comment_votes_service_test.go` exists and contains `TestCastCommentVote*`
- `services/posts/internal/service/export_test.go` exists
- `services/posts/cmd/server/main.go` contains `RegisterCommentVotesServiceServer` and `RegisterCommentVotesServiceHandler`
- Commit `6509e57` exists
- `go build ./...` passes
- All 11 targeted tests pass
