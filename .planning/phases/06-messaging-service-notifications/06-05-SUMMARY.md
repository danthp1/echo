---
phase: 06-messaging-service-notifications
plan: "05"
subsystem: messaging
tags: [proto, grpc, grpc-gateway, postgresql, migrations, go-module, workspace, wave-0, test-stubs]
dependency_graph:
  requires:
    - 05-04-SUMMARY.md  # search service foundation (go.work pattern)
  provides:
    - proto/messaging/v1/messaging.proto
    - gen/go/messaging/v1/ (generated stubs)
    - services/messaging Go module
    - SQL migrations for messaging_db
    - Wave 0 test stubs for Plans 02/03/04
  affects:
    - go.work (adds ./services/messaging)
tech_stack:
  added:
    - buf generate → messaging proto stubs
    - grpc-gateway HTTP annotations for messaging + notifications RPCs
    - golang-migrate iofs source pattern for embedded SQL
  patterns:
    - database-per-service: messaging_db on port 5435
    - canonical participant ordering (participant_a_id < participant_b_id) for UNIQUE conversation constraint
    - idempotency: uq_notification UNIQUE (user_id, reference_id, type) prevents duplicate notifications
    - Wave 0 test stubs: package consumer (not consumer_test) enables access to unexported methods in future plans
key_files:
  created:
    - proto/messaging/v1/messaging.proto
    - gen/go/messaging/v1/messaging.pb.go
    - gen/go/messaging/v1/messaging_grpc.pb.go
    - gen/go/messaging/v1/messaging.pb.gw.go
    - services/messaging/go.mod
    - services/messaging/go.sum
    - services/messaging/migrations/fs.go
    - services/messaging/migrations/000001_create_conversations.up.sql
    - services/messaging/migrations/000001_create_conversations.down.sql
    - services/messaging/migrations/000002_create_messages.up.sql
    - services/messaging/migrations/000002_create_messages.down.sql
    - services/messaging/migrations/000003_create_notifications.up.sql
    - services/messaging/migrations/000003_create_notifications.down.sql
    - services/messaging/internal/config/config.go
    - services/messaging/internal/migrate/migrate.go
    - services/messaging/internal/service/auth.go
    - services/messaging/internal/service/messaging_service_test.go
    - services/messaging/internal/service/notifications_service_test.go
    - services/messaging/internal/consumer/consumer_test.go
  modified:
    - go.work
decisions:
  - "Go module dependencies stripped to only what is currently imported by go mod tidy; full dependency set (redis, kafka-go, validator, testcontainers) will be re-added when Plans 02/03 add implementations"
  - "notifications_service_test.go omits TestMain (lives in messaging_service_test.go) since both files are package service_test — only one TestMain allowed per package"
  - "consumer_test.go uses package consumer (not consumer_test) so Plans 06-02/06-04 can test unexported handler functions"
  - "notif_type ENUM defined in migration 001 (conversations) since it is required by notifications table in migration 003"
metrics:
  duration: "3 minutes"
  completed_date: "2026-05-10"
  tasks_completed: 2
  files_changed: 20
---

# Phase 6 Plan 05: Messaging Service Foundation Summary

**One-liner:** Messaging + Notifications proto contract, Go module scaffold, SQL migrations with participant ordering and notification idempotency constraints, and Wave 0 test stubs enabling Plans 02/03/04.

## Tasks Completed

| Task | Name | Commit | Key Files |
|------|------|--------|-----------|
| 1 | Create messaging proto + Go module + migrations + workspace registration | 445d504 | proto/messaging/v1/messaging.proto, gen/go/messaging/v1/*, services/messaging/go.mod, 6 migration files, go.work |
| 2 | Create Wave 0 test stubs for service and consumer packages | e4da136 | messaging_service_test.go, notifications_service_test.go, consumer_test.go |

## What Was Built

### Proto Contract

`proto/messaging/v1/messaging.proto` defines:
- `MessagingService` with 6 RPCs: SendMessage, ListInbox, GetConversation, ListSentMessages, MarkConversationRead, GetUnreadDMCount — all with HTTP/JSON annotations for grpc-gateway
- `NotificationsService` with 3 RPCs: ListNotifications, MarkNotificationRead, GetUnreadNotificationCount — all with HTTP/JSON annotations
- Complete message types including `Message`, `ConversationSummary`, `Notification` with `google.protobuf.Timestamp` fields

buf generate produced:
- `gen/go/messaging/v1/messaging.pb.go` — protobuf structs
- `gen/go/messaging/v1/messaging_grpc.pb.go` — gRPC service interfaces
- `gen/go/messaging/v1/messaging.pb.gw.go` — grpc-gateway HTTP mux

### SQL Schema

Three migration pairs (up/down) for `messaging_db`:

1. **conversations**: UUID primary key, `participant_a_id < participant_b_id` ordering constraint ensures canonical form, `CONSTRAINT uq_participants UNIQUE` prevents duplicate conversations, two composite indexes for inbox queries. Defines `notif_type` ENUM here since notifications migration depends on it.

2. **messages**: Foreign key to conversations with `ON DELETE CASCADE`, `CHECK (char_length(body) <= 5000)` constraint for body length, partial index on `read_at IS NULL` for unread count queries.

3. **notifications**: `CONSTRAINT uq_notification UNIQUE (user_id, reference_id, type)` provides idempotency for Kafka event deduplication, partial index for unread notification counts.

### Go Module

`services/messaging/go.mod` with `module github.com/dthoesen/reddit-clone/services/messaging` at go 1.26.3. After `go mod tidy`, only currently-imported dependencies are in go.sum (golang-migrate + grpc). Full dependency set (redis, kafka-go, validator, testcontainers) will be added in Plans 02/03 when implementations are created.

### Shared Utilities

- `internal/config/config.go`: Loads DB_URL (default port 5435/messaging_db), REDIS_ADDR, KAFKA_BROKERS, GRPC_PORT (50054), HTTP_PORT (8080) from environment
- `internal/migrate/migrate.go`: RunMigrations using iofs embedded source + pgx/v5 driver (same pattern as posts service)
- `internal/service/auth.go`: extractUserID from gRPC metadata x-user-id header

### Wave 0 Test Stubs

- `messaging_service_test.go`: TestMain + authCtx helper in `package service_test` — Plans 02/03 add real test cases
- `notifications_service_test.go`: Notification-specific placeholder tests in `package service_test` (shares TestMain)
- `consumer_test.go`: TestMain in `package consumer` (not `_test`) so Plans 06-04 can test unexported event handler functions

## Deviations from Plan

None — plan executed exactly as written.

## Verification Results

- `buf generate`: exits 0 (proto compiles cleanly)
- `go build ./services/messaging/...`: exits 0
- `go build ./...`: exits 0 (full workspace with 5 modules)
- go.work contains 5 entries: `.`, `./services/auth`, `./services/posts`, `./services/search`, `./services/messaging`
- `services/messaging/migrations/`: 6 files (3 up + 3 down)
- `go test ./internal/service/... -count=1`: PASS (3 tests)
- `go test ./internal/consumer/... -count=1`: PASS (1 test)

## Known Stubs

None. This plan is pure scaffolding — no UI or data flow is connected. Plans 02 and 03 implement the service logic.

## Self-Check: PASSED

Files verified to exist:
- proto/messaging/v1/messaging.proto: FOUND
- gen/go/messaging/v1/messaging.pb.go: FOUND
- gen/go/messaging/v1/messaging_grpc.pb.go: FOUND
- gen/go/messaging/v1/messaging.pb.gw.go: FOUND
- services/messaging/go.mod: FOUND
- services/messaging/migrations/000001_create_conversations.up.sql: FOUND
- services/messaging/migrations/000003_create_notifications.up.sql: FOUND
- services/messaging/internal/service/messaging_service_test.go: FOUND
- services/messaging/internal/consumer/consumer_test.go: FOUND

Commits verified:
- 445d504: FOUND (Task 1)
- e4da136: FOUND (Task 2)
