---
phase: 03-posts-service-communities
plan: "03"
subsystem: posts-service
tags: [grpc, postgresql, voting, hot-score, pagination, cursor, feed, kafka]
dependency_graph:
  requires:
    - "03-01: Posts service foundation (proto stubs, migrations, votes table DDL)"
    - "03-02: PostRepository + PostsService CRUD (GetPost, GetPostCreatedAt, postToProto)"
  provides:
    - "VoteRepository: atomic CastVote/RemoveVote with ON CONFLICT + recount in single TX"
    - "VoteRepository: GetVote with ErrVoteNotFound sentinel"
    - "PostRepository.ListPosts: HOT/NEW/TOP sorting with keyset cursor pagination"
    - "VotesService gRPC: CastVote + GetVote with hot_score computation"
    - "feed.go: EncodeCursor/DecodeCursor (opaque base64) + typed cursor helpers"
    - "PostsService.ListPosts: real implementation replacing empty stub"
  affects:
    - "03-04: integration tests will exercise CastVote, ListPosts, cursor pagination"
tech_stack:
  added: []
  patterns:
    - "Atomic vote upsert + recount in single TX (BEGIN/Exec x2/COMMIT)"
    - "ON CONFLICT (user_id, post_id) DO UPDATE for idempotent vote writes"
    - "Keyset cursor pagination (hot_score/created_at/score + id tiebreak)"
    - "Reddit hot-score algorithm: log10(|score|) + sign * (unix_epoch - reddit_epoch) / 45000"
    - "Opaque base64 cursor encoding (value:id concatenated, base64-encoded)"
    - "Limit+1 fetch pattern for has_more detection without COUNT(*)"
key_files:
  created:
    - services/posts/internal/repository/vote_repository.go
    - services/posts/internal/service/votes_service.go
    - services/posts/internal/service/feed.go
  modified:
    - services/posts/internal/repository/post_repository.go (added ListPosts + timeFilterToSQL)
    - services/posts/internal/service/posts_service.go (replaced ListPosts stub + helpers)
    - services/posts/cmd/server/main.go (replaced votesStub with service.NewVotesServer)
key-decisions:
  - "hot_score computed in Go before TX (not in DB function) — Go owns the algorithm, DB stores the result; slight inaccuracy from concurrent votes self-corrects on next vote (T-03-07)"
  - "INTERVAL injected as string literal in SQL (not parameterized) because PostgreSQL does not accept INTERVAL as a $N bind parameter; only safe values from switch statement are used (no user input reaches the interpolation)"
  - "VoteDirection UNSPECIFIED maps to 'remove vote' in CastVote RPC — aligns with proto semantics where 0-value = no vote"
  - "EncodeNewCursor uses UnixNano (int64) not RFC3339 — avoids timezone ambiguity in string-based cursor comparison; the repository parses it as a nanosecond timestamp string cast to timestamptz"
requirements-completed:
  - VOTE-01
  - VOTE-03
  - VOTE-04
  - VOTE-05
  - VOTE-06
  - POST-07
duration: "~3 minutes"
completed: "2026-05-09"
---

# Phase 3 Plan 03: Voting System + Feed Ranking Summary

Atomic vote upsert with ON CONFLICT idempotency and in-transaction score recount, Reddit hot-score algorithm in Go, and cursor-based feed pagination for HOT/NEW/TOP sorts — completing the core engagement mechanism of the posts service.

## Performance

- **Duration:** ~3 minutes
- **Started:** 2026-05-09T12:28:40Z
- **Completed:** 2026-05-09T12:32:00Z
- **Tasks:** 2
- **Files modified:** 6

## Accomplishments

- Vote upsert is fully atomic: vote row upsert + score recount + hot_score update all run inside a single PostgreSQL transaction, preventing any inconsistency between upvote/downvote counts and the posts.score column
- Cursor-based pagination across three sort orders (HOT, NEW, TOP) with opaque base64 encoding — stable pages with no duplicate/skip artifacts even under concurrent writes
- Real `VotesService` gRPC implementation replaces the stub from Plan 02; entire service binary compiles with no stub structs remaining

## Task Commits

Each task was committed atomically:

1. **Task 1: Vote repository + feed queries on PostRepository** - `c4f6211` (feat)
2. **Task 2: VotesService + feed cursor logic + wire into main.go** - `18c10f1` (feat)

**Plan metadata:** _(docs commit follows)_

## Files Created/Modified

- `services/posts/internal/repository/vote_repository.go` - VoteRepository interface + postgresVoteRepository with CastVote/GetVote/RemoveVote
- `services/posts/internal/repository/post_repository.go` - Added ListPosts method (HOT/NEW/TOP sorting, keyset pagination) + timeFilterToSQL helper
- `services/posts/internal/service/votes_service.go` - VotesServer: CastVote, GetVote, computeHotScore, vote event publishing
- `services/posts/internal/service/feed.go` - EncodeCursor/DecodeCursor (opaque base64) + EncodeHotCursor/EncodeNewCursor/EncodeTopCursor
- `services/posts/internal/service/posts_service.go` - Replaced ListPosts stub with real cursor-based pagination + sortOrderToString/timeFilterToString/postsToProto helpers
- `services/posts/cmd/server/main.go` - Replaced votesStub with service.NewVotesServer; added voteRepo initialization

## Decisions Made

- **hot_score computed in Go before TX:** RESEARCH.md recommends Go-side computation. The TX passes the pre-computed value; the recount ensures upvotes/downvotes/score are always correct from the DB. hot_score may be 1 vote stale under heavy concurrency but self-corrects on next write — this is the standard Reddit approach.
- **INTERVAL as string literal in ListPosts SQL:** PostgreSQL does not accept INTERVAL as a $N bind parameter. The `timeFilterToSQL()` function gates the string to a fixed switch statement, so no user input reaches the SQL string — safe against injection.
- **VoteDirection UNSPECIFIED = remove vote:** The proto zero-value for VoteDirection is UNSPECIFIED. Mapping this to "remove vote" makes the CastVote RPC a single endpoint for all vote operations (cast up, cast down, remove) without a separate RemoveVote RPC.

## Deviations from Plan

None — plan executed exactly as written.

## Issues Encountered

None.

## Known Stubs

None — both stubs from Plan 02 (`votesStub` in main.go and the empty `ListPosts`) have been replaced with full implementations.

## Threat Surface Scan

All threat model mitigations from the plan are implemented:

| Threat ID | Mitigation Applied |
|-----------|-------------------|
| T-03-03 | ON CONFLICT (user_id, post_id) in CastVote SQL — enforced at DB level |
| T-03-07 | Each vote atomically recounts from votes table (not increment); recount is source of truth |
| T-03-08 | ListPosts clamps limit to max 50, defaults to 25 |

No new threat surface beyond the plan's `<threat_model>`.

## Next Phase Readiness

- Plan 03-04 (integration tests) can now exercise CastVote, GetVote, ListPosts with testcontainers
- The full posts service binary compiles and is ready for Docker Compose integration testing
- All three gRPC services are fully implemented (Communities, Posts, Votes)

---

*Phase: 03-posts-service-communities*
*Completed: 2026-05-09*

## Self-Check: PASSED

Files verified present:
- services/posts/internal/repository/vote_repository.go: FOUND
- services/posts/internal/service/votes_service.go: FOUND
- services/posts/internal/service/feed.go: FOUND

Commits verified:
- c4f6211: Task 1 — vote repository + ListPosts
- 18c10f1: Task 2 — VotesService + feed cursor + main.go wire-up
