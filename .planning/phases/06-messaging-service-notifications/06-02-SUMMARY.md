---
phase: 06-messaging-service-notifications
plan: "02"
subsystem: messaging
tags: [repository, service, grpc, postgresql, redis, direct-messaging, notifications, wave-2]
dependency_graph:
  requires:
    - 06-05-SUMMARY.md  # messaging proto stubs, migrations, go module scaffold
    - 06-01-SUMMARY.md  # plan 01 dependency (not yet executed — Wave 2 parallel)
  provides:
    - services/messaging/internal/repository/message_repository.go
    - services/messaging/internal/repository/notification_repository.go
    - services/messaging/internal/service/messaging_service.go
  affects:
    - services/messaging/go.mod (added redis, zap, validator dependencies)
    - services/messaging/go.sum
tech_stack:
  added:
    - github.com/redis/go-redis/v9 v9.19.0 (unread counters INCR/DECRBY + Lua scripts)
    - go.uber.org/zap v1.28.0 (structured logging)
    - github.com/go-playground/validator/v10 v10.30.2 (input validation)
  patterns:
    - canonical participant ordering: LEAST/GREATEST on UUID ensures participant_a_id < participant_b_id
    - cursor-based pagination: RFC3339Nano timestamp cursor for all list operations
    - Redis cache with DB fallback: GetUnreadDMCount reads Redis, falls back to CountUnreadMessages on miss
    - Lua DECRBY clamp-to-zero: prevents Redis unread counter from going negative (T-06-05)
    - idempotent notification insert: ON CONFLICT (user_id, reference_id, type) DO NOTHING
    - inline DM notification: SendMessage creates notification row directly (NOTF-03, no Kafka needed for DMs)
    - fire-and-forget Redis updates: INCR/DECR errors logged as warnings, never block the RPC response
key_files:
  created:
    - services/messaging/internal/repository/message_repository.go
    - services/messaging/internal/repository/notification_repository.go
    - services/messaging/internal/service/messaging_service.go
  modified:
    - services/messaging/go.mod
    - services/messaging/go.sum
decisions:
  - "Inline DM notification in SendMessage (not via Kafka) — DMs are synchronous user-to-user events; posting to Kafka and consuming adds round-trip latency without benefit for DMs"
  - "Redis errors are logged as warnings and never returned to the caller — the DB fallback in GetUnreadDMCount is the source of truth; fire-and-forget INCR/DECR on send/read ensures availability over strict consistency"
  - "Lua DECRBY script used instead of simple DECR to handle edge cases where Redis counter drifts negative due to missed INCR calls"
  - "Empty conversation in GetConversation (ErrConversationNotFound) returns empty response, not 404 — caller should handle gracefully before the first message is sent"
  - "notif_type cast to $3::notif_type in notification INSERT to match PostgreSQL ENUM type from migration 001"
metrics:
  duration: "14 minutes"
  completed_date: "2026-05-10"
  tasks_completed: 2
  files_changed: 5
---

# Phase 6 Plan 02: Direct Messaging Vertical Slice Summary

**One-liner:** PostgreSQL repository layer and MessagingServer gRPC handlers for 6 DM RPCs with Redis unread counters (INCR/DECRBY+Lua), DB fallback, and inline DM notification creation (NOTF-03).

## Tasks Completed

| Task | Name | Commit | Key Files |
|------|------|--------|-----------|
| 1 | Implement MessagesRepository and NotificationsRepository | 1949b3a | message_repository.go, notification_repository.go, go.mod, go.sum |
| 2 | Implement MessagingServer with Redis unread counters and inline DM notification | 0bd8ada | messaging_service.go |

## What Was Built

### Repository Layer (Task 1)

**message_repository.go** — `MessagesRepository` interface + `postgresMessagesRepository`:

- `UpsertConversationAndInsertMessage`: Transaction-based upsert of conversation using `LEAST($1::uuid, $2::uuid), GREATEST($1::uuid, $2::uuid)` to satisfy the `chk_ordering` CHECK constraint in migration 001. Inserts message via RETURNING. Follows the `defer tx.Rollback` pattern from vote_repository.go.
- `ListInbox`: Lateral subquery to fetch the last message per conversation in a single query. Includes `unread_count` via correlated subquery. Cursor on `last_message_at`. All queries filtered to the authenticated `userID` (T-06-04).
- `ListSentMessages`: Simple `WHERE sender_id = $1` with created_at cursor pagination.
- `GetConversation`: Looks up conversation ID via LEAST/GREATEST then paginates messages.
- `MarkConversationRead`: `UPDATE WHERE sender_id != $userID AND read_at IS NULL` — only the recipient can mark messages as read (T-06-05). Returns `RowsAffected()` for Redis DECRBY.
- `CountUnreadMessages`: JOIN across conversations and messages, filtered to messages the user did not send and have not been read. Used as Redis cache fallback.

**notification_repository.go** — `NotificationsRepository` interface + `postgresNotificationsRepository`:

- `CreateNotification`: `ON CONFLICT (user_id, reference_id, type) DO NOTHING` ensures idempotency — Kafka consumer redelivery cannot create duplicate notifications.
- `ListNotifications`, `MarkNotificationRead`, `CountUnreadNotifications`: Standard CRUD with cursor pagination.

### Service Layer (Task 2)

**messaging_service.go** — `MessagingServer` implementing all 6 `MessagingServiceServer` RPCs:

- `SendMessage` (MSG-01 + NOTF-03): Validates input (body `max=5000`, T-06-06), rejects self-messages (T-06-07), calls `UpsertConversationAndInsertMessage`, then fire-and-forget Redis INCR for `unread:dm:{recipientID}` and `unread:notif:{recipientID}`, and calls `notifRepo.CreateNotification` for the inline DM notification.
- `ListInbox` (MSG-02): Delegates to repository, maps to proto `ConversationSummary` list with RFC3339Nano next_cursor.
- `GetConversation`: Returns paginated messages; `ErrConversationNotFound` returns empty response (not 404).
- `ListSentMessages` (MSG-03): Delegates to repository, maps to proto `Message` list.
- `MarkConversationRead` (MSG-04): Marks DB rows, then uses Lua `DECRBY` script to atomically clamp `unread:dm:{userID}` to 0.
- `GetUnreadDMCount` (MSG-05): `GET unread:dm:{userID}` from Redis → on `redis.Nil` fallback to `CountUnreadMessages` → SET Redis key → return count.

Conversion helpers `messageToProto` and `conversationToProto` handle nil-safe `read_at` Timestamp mapping.

## Deviations from Plan

### Auto-fixed Issues

None — implementation matched the plan specification exactly.

**Note on `ON CONFLICT (participant_a_id, participant_b_id) DO UPDATE` check:** The SQL statement spans two lines in the source (ON CONFLICT on one line, DO UPDATE on the next). The acceptance criteria grep checked for both on one line, but the SQL is functionally correct and matches the DB constraint name `uq_participants`.

## Known Stubs

None. All 6 DM RPCs are fully implemented. The `NotificationsService` (ListNotifications, MarkNotificationRead, GetUnreadNotificationCount) is handled by Plan 06-03.

## Threat Surface Scan

No new network endpoints or auth paths introduced beyond what the plan's `<threat_model>` covers:
- T-06-04: ListInbox/GetConversation scoped to authenticated userID — implemented
- T-06-05: MarkConversationRead UPDATE WHERE sender_id != $userID — implemented
- T-06-06: body max=5000 validation in SendMessage — implemented
- T-06-07: self-message rejection in SendMessage — implemented

## Self-Check: PASSED

Files verified to exist:
- services/messaging/internal/repository/message_repository.go: FOUND
- services/messaging/internal/repository/notification_repository.go: FOUND
- services/messaging/internal/service/messaging_service.go: FOUND

Commits verified:
- 1949b3a: Task 1 (MessagesRepository + NotificationsRepository)
- 0bd8ada: Task 2 (MessagingServer)

Build: `go build ./services/messaging/...` exits 0.
Tests: `go test ./internal/service/... -run TestSendMessage -count=1` PASS.
