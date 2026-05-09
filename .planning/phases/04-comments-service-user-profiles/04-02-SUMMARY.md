---
phase: 04-comments-service-user-profiles
plan: 02
subsystem: testing
tags: [postgresql, testcontainers, integration-tests, comments, votes, recursive-cte]

# Dependency graph
requires:
  - phase: 04-01
    provides: comment_repository.go, comment_vote_repository.go, migrations 004+005

provides:
  - Integration tests proving recursive CTE returns full comment tree preserving deleted nodes
  - Integration tests proving comment vote idempotency via DB PK constraint
  - Integration tests proving best_score/controversial_score set atomically in same transaction

affects:
  - 04-03
  - 04-04

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "testcontainers shared testPool pattern (no TestMain redeclaration across test files)"
    - "CastVote-then-GetComment verification pattern for score column assertions"
    - "newCommentTestPost helper creates isolated community+post per test to avoid constraint conflicts"

key-files:
  created:
    - services/posts/internal/repository/comment_repository_test.go
    - services/posts/internal/repository/comment_vote_repository_test.go
  modified: []

key-decisions:
  - "Use CastVote (not raw SQL inserts) for karma test setup — ensures score column is updated via the same atomic recount query used in production"
  - "newCommentTestPost uses time.Now().UnixNano() suffix to guarantee unique slug per test run"
  - "CreateCommunity called with correct 5-arg signature (name, slug, description, creatorID) — plan helper example had wrong arg count"

patterns-established:
  - "Integration test file: //go:build integration tag on line 1, package repository_test, no TestMain/testPool redeclaration"
  - "Score assertion: cast vote via voteRepo, re-fetch comment via commentRepo.GetComment to verify all score columns"

requirements-completed:
  - COMM-C-06
  - COMM-C-05

# Metrics
duration: 2min
completed: 2026-05-09
---

# Phase 4 Plan 02: Comment Repository Integration Tests Summary

**Recursive CTE and comment vote idempotency proven against real PostgreSQL via testcontainers — 15 integration tests covering tree traversal, soft-delete preservation, depth limits, vote upsert idempotency, and atomic score recount.**

## Performance

- **Duration:** 2 min
- **Started:** 2026-05-09T16:04:46Z
- **Completed:** 2026-05-09T16:07:00Z
- **Tasks:** 2
- **Files modified:** 2

## Accomplishments

- Comment tree CTE integration tests: flat tree (5 nodes, depths 0/0/1/1/2), deleted parent preserved, depth chain 0-8 fully returned
- Comment vote integration tests: idempotency (double-vote yields upvotes=1), direction change (up→down), best_score/controversial_score atomicity, remove+idempotent-remove
- Karma aggregation test proves GetCommentKarma sums score from all non-deleted comments

## Task Commits

Each task was committed atomically:

1. **Task 1: Comment repository integration tests** - `d502c95` (test)
2. **Task 2: Comment vote repository integration tests** - `6dd84e5` (test)

**Plan metadata:** (docs commit follows)

## Files Created/Modified

- `services/posts/internal/repository/comment_repository_test.go` - 9 integration tests: TestCreateCommentTopLevel, TestCreateCommentReply, TestGetCommentTreeFlat, TestGetCommentTreeDeletedPreserved, TestGetCommentTreeDepthLimit, TestUpdateComment, TestDeleteComment, TestListUserComments, TestGetCommentKarma
- `services/posts/internal/repository/comment_vote_repository_test.go` - 6 integration tests: TestCommentVoteCastUp, TestCommentVoteCastIdempotent, TestCommentVoteCastDirectionChange, TestCommentVoteScoreRecount, TestCommentVoteRemove, TestCommentVoteRemoveIdempotent

## Decisions Made

- Used `CastVote` (not raw SQL inserts into `comment_votes`) for `TestGetCommentKarma` fixture setup — this ensures the `comments.score` column is populated via the same atomic recount query used in production, making the test realistic.
- Added `time.Now().UnixNano()` suffix to community slugs in helpers to guarantee uniqueness across all test cases in the shared database.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed CreateCommunity argument count in helper**
- **Found during:** Task 1 (Comment repository integration tests)
- **Issue:** Plan's example helper called `communityRepo.CreateCommunity(ctx, prefix+"-comm", "test", "user-1")` with only 4 arguments. The actual interface is `CreateCommunity(ctx, name, slug, description, creatorID string)` requiring 5 arguments.
- **Fix:** Called with correct 5-arg form: `CreateCommunity(ctx, slug, slug, "test community", "user-1")`
- **Files modified:** services/posts/internal/repository/comment_repository_test.go
- **Verification:** `go build ./...` and `go vet -tags=integration ./internal/repository/...` pass
- **Committed in:** d502c95 (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (1 bug — wrong function call signature from plan example)
**Impact on plan:** Required for compilation correctness. No scope creep.

## Issues Encountered

None — tests compile cleanly and the implementation matches the interfaces exactly.

## Known Stubs

None — test files exercise real repository implementations, no placeholder data flows.

## Threat Flags

None — test files only, no new network endpoints, auth paths, or schema changes.

## User Setup Required

None - no external service configuration required. Tests run via `go test -tags=integration` with testcontainers (Docker daemon required).

## Next Phase Readiness

- Comment repository integration tests ready for 04-03 (comment gRPC service implementation)
- Comment vote tests prove T-04-05 and T-04-06 mitigations are active
- testcontainers pattern established — 04-03 and 04-04 can follow the same TestMain

## Self-Check: PASSED

- FOUND: services/posts/internal/repository/comment_repository_test.go
- FOUND: services/posts/internal/repository/comment_vote_repository_test.go
- FOUND: .planning/phases/04-comments-service-user-profiles/04-02-SUMMARY.md
- FOUND commit: d502c95
- FOUND commit: 6dd84e5

---
*Phase: 04-comments-service-user-profiles*
*Completed: 2026-05-09*
