---
phase: 06-messaging-service-notifications
plan: 01
subsystem: api
tags: [kafka, go, grpc, events, notifications]

# Dependency graph
requires:
  - phase: 04-comments-service-user-profiles
    provides: CommentsServer, CommentsRepository, PostRepository interfaces
provides:
  - Enriched comment.created Kafka events with post_author_id, parent_comment_id, parent_comment_author_id
  - safeDeref helper for *string dereferencing
  - CommentsServer.postRepo field for cross-repository lookups at event time
affects:
  - 06-messaging-service-notifications (plans 02, 03, 04, 05)

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Event enrichment pattern: resolve foreign-key author IDs at produce time so consumers are self-contained"
    - "Graceful enrichment: GetPost/GetComment errors are non-fatal — event is produced with empty string fields rather than failing the RPC"

key-files:
  created: []
  modified:
    - services/posts/internal/service/comments_service.go
    - services/posts/cmd/server/main.go
    - services/posts/internal/service/comments_service_test.go

key-decisions:
  - "Non-fatal enrichment: if GetPost or GetComment fails during enrichment, post_author_id/parent_comment_author_id are empty strings rather than blocking the CreateComment RPC"
  - "safeDeref added as package-private helper to safely dereference *string fields in event maps"
  - "mockPostRepository added to test file to support CommentsServer unit tests without requiring DB"

patterns-established:
  - "Event enrichment pattern: resolve cross-service IDs at produce time in the originating service handler"

requirements-completed:
  - NOTF-01
  - NOTF-02
  - NOTF-05

# Metrics
duration: 2min
completed: 2026-05-10
---

# Phase 6 Plan 01: Enrich comment.created Kafka Event Summary

**comment.created Kafka events now carry post_author_id, parent_comment_id, and parent_comment_author_id so the downstream notification consumer (Plan 06-03) can determine whom to notify without additional DB lookups**

## Performance

- **Duration:** 2 min
- **Started:** 2026-05-10T00:55:32Z
- **Completed:** 2026-05-10T00:57:11Z
- **Tasks:** 1
- **Files modified:** 3

## Accomplishments
- Added `postRepo repository.PostRepository` field to `CommentsServer` struct
- Updated `NewCommentsServer` constructor signature to accept `PostRepository` as second argument
- Enriched `comment.created` Produce call with `post_author_id`, `parent_comment_id`, and `parent_comment_author_id` fields
- Added `safeDeref(*string) string` helper function for nil-safe pointer dereferencing in event map
- Updated `main.go` to pass the already-instantiated `postRepo` to the new constructor
- Added `mockPostRepository` struct to test file implementing the full `PostRepository` interface
- Updated `newCommentsServer` test helper to inject a stub `PostRepository` that returns a stable dummy post

## Task Commits

Each task was committed atomically:

1. **Task 1: Enrich comment.created Kafka event payload in posts service** - `4ff1636` (feat)

**Plan metadata:** *(docs commit follows)*

## Files Created/Modified
- `services/posts/internal/service/comments_service.go` - Added postRepo field, updated constructor, enriched Produce call, added safeDeref helper
- `services/posts/cmd/server/main.go` - Updated NewCommentsServer call to pass postRepo as second argument
- `services/posts/internal/service/comments_service_test.go` - Added mockPostRepository, updated newCommentsServer helper to inject stub PostRepository

## Decisions Made
- Non-fatal enrichment: GetPost and GetComment errors during event enrichment are silently ignored (empty string fields produced) rather than failing the CreateComment RPC. This matches the plan's guidance and avoids coupling comment creation success to post-lookup availability.
- safeDeref is a package-private helper — not exported since it's only used within the service package for event map construction.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- comment.created events now include all fields needed by the notification Kafka consumer (Plan 06-03)
- Plans 06-02 (messaging DB schema), 06-03 (notification consumer), 06-04 (notification gRPC service), and 06-05 (Docker Compose integration) can proceed using these enriched events
- Posts service compiles cleanly and all existing tests pass

## Threat Surface Scan

No new network endpoints, auth paths, file access patterns, or schema changes introduced. The enrichment fields (post_author_id, parent_comment_author_id) are UUIDs and not PII — covered by T-06-03 (accepted, Kafka internal-only).

## Self-Check: PASSED

- `services/posts/internal/service/comments_service.go` — present
- `services/posts/cmd/server/main.go` — present
- `services/posts/internal/service/comments_service_test.go` — present
- Commit `4ff1636` — verified in git log

---
*Phase: 06-messaging-service-notifications*
*Completed: 2026-05-10*
