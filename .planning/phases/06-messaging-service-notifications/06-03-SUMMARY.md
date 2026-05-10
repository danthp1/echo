---
phase: 06-messaging-service-notifications
plan: "03"
subsystem: messaging
tags: [kafka, consumer, notifications, grpc, redis, wave-2, at-least-once, self-notification-guard]
dependency_graph:
  requires:
    - 06-05-SUMMARY.md  # messaging proto + Go module scaffold
    - 06-01-SUMMARY.md  # enriched comment.created event with notification fields
  provides:
    - services/messaging/internal/consumer/consumer.go
    - services/messaging/internal/repository/notification_repository.go
    - services/messaging/internal/service/notifications_service.go
  affects:
    - services/messaging/go.mod (added kafka-go, go-redis, zap)
tech_stack:
  added:
    - github.com/segmentio/kafka-go v0.4.51 (Kafka consumer)
    - github.com/redis/go-redis/v9 v9.19.0 (unread counter)
    - go.uber.org/zap v1.28.0 (structured logging)
  patterns:
    - FetchMessage/CommitMessages (not ReadMessage) for at-least-once offset management
    - NotifRepoInterface in consumer package for decoupling from concrete repository
    - Redis INCR on notification insert; Lua DECR with clamp-to-zero on mark-read
    - Redis GET with DB fallback on cache miss for GetUnreadNotificationCount
    - Self-notification guards: PostAuthorID != AuthorID, ParentCommentAuthorID != AuthorID
key_files:
  created:
    - services/messaging/internal/consumer/consumer.go
    - services/messaging/internal/repository/notification_repository.go
    - services/messaging/internal/service/notifications_service.go
  modified:
    - services/messaging/go.mod
    - services/messaging/go.sum
decisions:
  - "notification_repository.go created in this plan (Plan 03) because notifications_service.go requires repository.NotificationsRepository interface at compile time; Plan 02 creates the concrete PostgreSQL implementation in the same package"
  - "NotifRepoInterface defined inline in consumer package (not imported from repository package) to allow independent compilation and testing of the consumer without a concrete DB implementation"
  - "Redis INCR failure is non-fatal (Warn log only) because DB is the authoritative unread count source; counter is rebuilt from DB on cache miss"
  - "Lua DECR script with clamp-to-zero prevents Redis counter going negative when notifications are marked read on a cold cache or after a restart"
metrics:
  duration: "5 minutes"
  completed_date: "2026-05-10"
  tasks_completed: 2
  files_changed: 5
---

# Phase 6 Plan 03: Notification Consumer + NotificationsServer Summary

**One-liner:** Kafka consumer routing comment.created events to notification rows with self-notification guards, plus NotificationsServer gRPC handlers with Redis unread counter and DB fallback.

## Tasks Completed

| Task | Name | Commit | Key Files |
|------|------|--------|-----------|
| 1 | Implement Kafka consumer for comment.created notification routing | 290a299 | consumer.go, notification_repository.go, go.mod |
| 2 | Implement NotificationsServer gRPC handlers | 3f47e8e | notifications_service.go |

## What Was Built

### Kafka Consumer (`consumer.go`)

The `Consumer` struct reads from the `comment.created` Kafka topic using consumer group `"messaging-service-comments"`. It uses the `FetchMessage`/`CommitMessages` pattern (not `ReadMessage`) for explicit offset management — failed `CreateNotification` calls do not commit the offset so Kafka redelivers the message.

**NOTF-01 — post author notification:**
When a top-level comment (no `parent_comment_id`) is posted on another user's post, a `post_reply` notification is created for the post author. Guard: `PostAuthorID != AuthorID`.

**NOTF-02 — comment reply notification:**
When a reply targets another user's comment, a `comment_reply` notification is created for the parent comment's author. Guard: `ParentCommentAuthorID != AuthorID`.

Both cases increment `unread:notif:{user_id}` in Redis via `INCR`. Redis failure is non-fatal (logged as Warn).

`NotifRepoInterface` is defined locally in the consumer package — decouples the consumer from the concrete PostgreSQL repository for independent testability.

### NotificationsRepository Interface (`notification_repository.go`)

Created in this plan to enable `notifications_service.go` to compile. Defines:
- `Notification` domain struct (ID, UserID, ActorID, Type, ReferenceID, ReferenceType, ReadAt, CreatedAt)
- `ErrNotificationNotFound` sentinel error
- `NotificationsRepository` interface with 4 methods: CreateNotification, ListNotifications, MarkNotificationRead, CountUnreadNotifications

Plan 02 adds the concrete PostgreSQL implementation in the same package.

### NotificationsServer gRPC Handlers (`notifications_service.go`)

**ListNotifications** — paginated, scoped to `extractUserID(ctx)`. Default page size 20, max 50. Cursor is a timestamp string for page-forward navigation. T-06-10: repository query always filters by authenticated user_id.

**MarkNotificationRead** — scoped UPDATE prevents users marking other users' notifications read (T-06-09). On success, runs a Lua DECR script against `unread:notif:{user_id}` with clamp-to-zero to prevent the counter going negative.

**GetUnreadNotificationCount** — reads `unread:notif:{user_id}` from Redis. On `redis.Nil` (cache miss), queries `CountUnreadNotifications` from the DB and seeds the cache (NOTF-04). No TTL — the counter is maintained by INCR/DECR throughout the session.

## Deviations from Plan

### Auto-added: notification_repository.go interface

**[Rule 3 - Blocking Issue] Created repository interface file to unblock notifications_service.go compilation**
- **Found during:** Task 2 planning
- **Issue:** `notifications_service.go` imports `repository.NotificationsRepository` and `repository.ErrNotificationNotFound`, but `services/messaging/internal/repository/` directory did not exist (Plan 02 creates the concrete implementation in parallel Wave 2)
- **Fix:** Created `notification_repository.go` with the interface, domain struct, and sentinel error in the same package that Plan 02's concrete implementation will inhabit
- **Files modified:** `services/messaging/internal/repository/notification_repository.go` (created)
- **Commit:** 290a299

## Verification Results

- `go build ./services/messaging/...`: exits 0
- `go build ./services/messaging/internal/consumer/...`: exits 0
- `go build ./services/messaging/internal/service/...`: exits 0
- Consumer uses `FetchMessage` + `CommitMessages` (not `ReadMessage`): PASS
- Consumer GroupID is `"messaging-service-comments"` (distinct from search service): PASS
- Self-notification guard `e.PostAuthorID != e.AuthorID` (NOTF-01): PASS
- Self-notification guard `e.ParentCommentAuthorID != e.AuthorID` (NOTF-02): PASS
- `CreateNotification` called twice in `processCommentCreated` (post_reply + comment_reply): PASS
- Redis INCR called with `unread:notif:{user_id}` key: PASS
- ListNotifications scopes query to authenticated user_id: PASS
- Redis DECR uses Lua script with clamp-to-zero: PASS
- `redis.Nil` handled as cache miss with DB fallback: PASS
- All tests pass: `go test ./... -count=1` → consumer: PASS, service: PASS

## Known Stubs

None. This plan is implementation — no placeholder data or hardcoded values.

## Threat Surface Scan

No new network endpoints introduced. The consumer reads from an internal-only Kafka topic. The gRPC handlers are already covered by the plan's threat model:
- T-06-08 (Tampering): self-notification guards implemented
- T-06-09 (Repudiation): MarkNotificationRead scoped to user_id
- T-06-10 (Information Disclosure): ListNotifications filters by user_id
- T-06-11 (Tampering/Redis inflation): accepted — Kafka topic is internal-only

## Self-Check: PASSED

Files verified to exist:
- services/messaging/internal/consumer/consumer.go: FOUND
- services/messaging/internal/repository/notification_repository.go: FOUND
- services/messaging/internal/service/notifications_service.go: FOUND

Commits verified:
- 290a299: FOUND (Task 1)
- 3f47e8e: FOUND (Task 2)
