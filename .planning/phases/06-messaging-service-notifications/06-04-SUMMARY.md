---
phase: 06-messaging-service-notifications
plan: "04"
subsystem: messaging
tags: [grpc, grpc-gateway, kafka, postgresql, redis, testcontainers, messaging, notifications]

# Dependency graph
requires:
  - phase: 06-messaging-service-notifications
    provides: "Plan 02 (repository + service layer) and Plan 03 (migrations + config) built all internal layers"
provides:
  - "services/messaging/cmd/server/main.go — compilable entrypoint wiring gRPC + HTTP gateway + Kafka consumer goroutine"
  - "services/messaging/Dockerfile — workspace-aware multi-stage Docker build"
  - "docker-compose.yml messaging-service block — ports 50054/8084, depends on postgres-messages, redis, kafka"
  - "Unit tests: SendMessage, ListInbox, MarkConversationRead/GetUnreadDMCount with Redis, notification service, consumer routing, NOTF-05 non-blocking guarantee"
  - "Integration tests: message and notification CRUD against real PostgreSQL via testcontainers"
affects: [06-05, 08-api-gateway, docker-compose, testing]

# Tech tracking
tech-stack:
  added:
    - "testcontainers-go v0.42.0 (messaging service go.mod)"
    - "testcontainers-go/modules/postgres v0.42.0"
    - "testcontainers-go/modules/redis v0.42.0"
    - "stretchr/testify v1.11.1 (messaging service direct dependency)"
    - "grpc-gateway/v2 v2.29.0 promoted to direct dependency in messaging go.mod"
    - "pgx/v5 v5.9.2 promoted to direct dependency in messaging go.mod"
    - "redis/go-redis/v9 v9.19.0 promoted to direct dependency in messaging go.mod"
    - "segmentio/kafka-go v0.4.51 promoted to direct dependency in messaging go.mod"
  patterns:
    - "Three-component service startup: gRPC server goroutine + HTTP gateway + Kafka consumer goroutine (NOTF-05)"
    - "WithIncomingHeaderMatcher for X-User-ID forwarding from HTTP to gRPC metadata"
    - "Kafka consumer launched with go keyword — non-blocking, context-cancellable"
    - "testcontainers Redis for cache behavior assertions in service unit tests"
    - "Unreachable Redis (localhost:59999) for fire-and-forget operations in unit tests"
    - "Repository integration tests with //go:build integration tag + shared testPool via TestMain"
    - "Unique UUID-based test data per test function to avoid cross-test interference"

key-files:
  created:
    - "services/messaging/cmd/server/main.go"
    - "services/messaging/Dockerfile"
    - "services/messaging/internal/service/messaging_service_test.go"
    - "services/messaging/internal/service/notifications_service_test.go"
    - "services/messaging/internal/consumer/consumer_test.go"
    - "services/messaging/internal/repository/message_repository_test.go"
    - "services/messaging/internal/repository/notification_repository_test.go"
  modified:
    - "docker-compose.yml"
    - "Makefile"
    - "services/messaging/go.mod"
    - "services/messaging/go.sum"
    - "go.work"

key-decisions:
  - "Consumer goroutine uses inline form `go consumer.NewConsumer(...).Run(cancelCtx)` — NOTF-05 requirement for non-blocking startup"
  - "WithIncomingHeaderMatcher added for x-user-id (copy from posts service pattern, NOT search service which omits it)"
  - "Testcontainers Redis for unit tests that verify cache INCR/DECR behavior; unreachable Redis for fire-and-forget fire tests"
  - "Integration tests use //go:build integration tag consistent with posts service pattern"
  - "Repository tests use fixed-namespace UUIDs per test function to ensure test isolation without table truncation between tests"

patterns-established:
  - "messaging-service main.go: mirrors posts service but adds Kafka consumer goroutine from search service pattern"
  - "Unit test Redis: use real container for assertions, localhost:59999 for operations where failures are fire-and-forget"
  - "Consumer tests use package consumer (not consumer_test) to access unexported processMessage/processCommentCreated"

requirements-completed:
  - MSG-01
  - MSG-02
  - MSG-03
  - MSG-04
  - MSG-05
  - NOTF-01
  - NOTF-02
  - NOTF-03
  - NOTF-04
  - NOTF-05

# Metrics
duration: 35min
completed: 2026-05-10
---

# Phase 6 Plan 04: Messaging Service Wiring and Tests Summary

**Messaging service binary compiled and containerized: gRPC (50054) + HTTP gateway (8084) + non-blocking Kafka consumer goroutine, with full unit and PostgreSQL integration test coverage**

## Performance

- **Duration:** ~35 min
- **Started:** 2026-05-10T17:00:00Z
- **Completed:** 2026-05-10T17:07:30Z
- **Tasks:** 3
- **Files modified:** 11

## Accomplishments

- Created `services/messaging/cmd/server/main.go` wiring all three concurrent components: gRPC server on :50054, HTTP gateway on :8084, and Kafka consumer goroutine launched non-blocking (NOTF-05 requirement)
- Wrote comprehensive unit tests covering all business logic: SendMessage (success, self-message rejection, auth failure, validation), ListInbox, MarkConversationRead with real Redis DECR verification, GetUnreadDMCount cache miss, notification service (count cache miss, mark read with DECR, not-found, list), consumer routing (post-reply, comment-reply, self-notification prevention x2, BothNotifications, unknown events, malformed JSON), TestConsumerRunIsNonBlocking
- Wrote PostgreSQL integration tests against real postgres:17-bookworm via testcontainers: conversation deduplication (upsert, LEAST/GREATEST canonical ordering), inbox unread count accuracy, paginated GetConversation with cursor, MarkConversationRead returning row count, CountUnreadMessages across conversations, and notification CRUD with idempotency (ON CONFLICT DO NOTHING), pagination, mark-read, and CountUnreadNotifications

## Task Commits

1. **Task 1: Create main.go entrypoint + Dockerfile + Docker Compose integration** - `3548867` (feat)
2. **Task 2: Unit tests for messaging service, notification service, and notification consumer** - `21e7fbb` (test)
3. **Task 3: Repository integration tests with testcontainers-go PostgreSQL** - `c594080` (test)

## Files Created/Modified

- `services/messaging/cmd/server/main.go` - Three-component entrypoint (gRPC + HTTP gateway + Kafka goroutine)
- `services/messaging/Dockerfile` - Workspace-aware multi-stage build (golang:1.26.3-bookworm + debian:bookworm-slim)
- `docker-compose.yml` - Added messaging-service block with ports 50054/8084, depends_on postgres-messages/redis/kafka
- `Makefile` - Added build-messaging, test-messaging, test-messaging-integration targets + .PHONY entry
- `services/messaging/go.mod` - Promoted 5 direct deps, added testcontainers + testify
- `services/messaging/go.sum` - Updated checksums
- `go.work` - Updated by go work sync
- `services/messaging/internal/service/messaging_service_test.go` - Full unit tests (replaces Wave 0 stub)
- `services/messaging/internal/service/notifications_service_test.go` - Notification service unit tests
- `services/messaging/internal/consumer/consumer_test.go` - Consumer routing unit tests (replaces Wave 0 stub)
- `services/messaging/internal/repository/message_repository_test.go` - Integration tests (new file)
- `services/messaging/internal/repository/notification_repository_test.go` - Integration tests (new file)

## Decisions Made

- Consumer goroutine uses the inline `go consumer.NewConsumer(...).Run(cancelCtx)` form as specified in plan — makes the non-blocking intent explicit at the call site
- Unit tests for cache behavior use a real testcontainers Redis rather than a mock, since the Lua scripts and INCR/DECR semantics need to be verified against a real Redis engine
- Integration tests use fixed-namespace UUID test data (e.g., "a0000000-0000-0000-0000-000000000001") per test function to ensure isolation without requiring table truncation between tests — tests share a single container lifecycle for efficiency
- `//go:build integration` tag used consistently with the posts service pattern

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Added testcontainers, testify, and grpc-gateway as direct dependencies**
- **Found during:** Task 1 (creating main.go and test files)
- **Issue:** The messaging service go.mod only had grpc and golang-migrate as direct deps; grpc-gateway, pgx/v5, redis, kafka-go, zap, testcontainers, and testify were all indirect or missing
- **Fix:** Ran `go work sync` to pick up workspace-resolved transitive deps, then `GOWORK=off go get` for testcontainers modules and testify to add them as direct deps with correct go.sum entries
- **Files modified:** services/messaging/go.mod, services/messaging/go.sum
- **Verification:** `go build ./services/messaging/cmd/server/` exits 0; all tests pass
- **Committed in:** 3548867 (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Necessary to make main.go compile and tests run. No scope creep.

## Issues Encountered

- `go mod tidy` failed in the messaging service directory because it tried to fetch `github.com/dthoesen/reddit-clone/gen/go/messaging/v1` from GitHub (module doesn't exist remotely — it's a workspace-local pseudo-module). Resolved by running `go work sync` from the workspace root instead, which resolves workspace members locally.

## Known Stubs

None. All created files are fully implemented.

## Threat Flags

None. The docker-compose.yml additions are documented in the plan's threat model (T-06-12: dev-only credentials in env vars, T-06-13: /healthz DoS risk accepted).

## Self-Check

Files created:
- `services/messaging/cmd/server/main.go` — present
- `services/messaging/Dockerfile` — present
- `services/messaging/internal/service/messaging_service_test.go` — present
- `services/messaging/internal/service/notifications_service_test.go` — present
- `services/messaging/internal/consumer/consumer_test.go` — present
- `services/messaging/internal/repository/message_repository_test.go` — present
- `services/messaging/internal/repository/notification_repository_test.go` — present

Commits:
- 3548867: feat(06-04): wire messaging service entrypoint...
- 21e7fbb: test(06-04): add unit tests for messaging/notifications services and consumer
- c594080: test(06-04): add repository integration tests against real PostgreSQL (testcontainers)

## Next Phase Readiness

- Messaging service is fully containerized and ready for `docker compose up`
- All business logic validated via unit tests; repository SQL validated via integration tests
- Health endpoint at /healthz ready for Docker healthcheck
- Kafka consumer goroutine starts on service boot, processes comment.created events for NOTF-01/NOTF-02

## Self-Check: PASSED

All 7 files created and 4 files modified are present. All 3 commits confirmed in git log.

---
*Phase: 06-messaging-service-notifications*
*Completed: 2026-05-10*
