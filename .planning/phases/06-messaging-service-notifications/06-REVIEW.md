---
phase: 06-messaging-service-notifications
reviewed: 2026-05-10T00:00:00Z
depth: standard
files_reviewed: 8
files_reviewed_list:
  - services/messaging/internal/service/messaging_service.go
  - services/messaging/internal/service/notifications_service.go
  - services/messaging/internal/consumer/consumer.go
  - services/messaging/internal/repository/message_repository.go
  - services/messaging/internal/repository/notification_repository.go
  - services/messaging/cmd/server/main.go
  - services/posts/internal/service/comments_service.go
  - proto/messaging/v1/messaging.proto
findings:
  critical: 3
  warning: 6
  info: 2
  total: 11
status: issues_found
---

# Phase 06: Code Review Report

**Reviewed:** 2026-05-10T00:00:00Z
**Depth:** standard
**Files Reviewed:** 8
**Status:** issues_found

## Summary

This phase delivers the messaging service (DM send/inbox/conversation/read) and notifications service (comment reply notifications via Kafka consumer), backed by PostgreSQL and a Redis unread-counter cache. The overall structure is sound: repository interfaces are clean, proto definitions are consistent with the service layer, Kafka at-least-once delivery is correctly handled with `FetchMessage`/`CommitMessages`, and the DB idempotency guard (`ON CONFLICT DO NOTHING`) is in place.

Three blockers were found. The most consequential is a partial-success failure mode in the Kafka consumer where NOTF-01 and NOTF-02 notifications can leave Redis counters permanently over-counted. A second blocker is that `GetUnreadNotificationCount` silently returns 0 when a Redis value is corrupt, giving users misleading badge counts with no log signal. Third, the gRPC-gateway dials `0.0.0.0` as the target address, which is semantically incorrect and will fail on stricter OS networking configurations.

Six warnings cover: a race-prone `time.Sleep` during startup, no graceful shutdown for the HTTP server, `MarkNotificationRead` returning `NotFound` for already-read notifications (surprising API contract), timestamp-only cursor pagination that breaks on duplicate timestamps, missing HTTP server timeouts, and the `X-User-ID` header not being validated as a UUID before use in SQL.

---

## Critical Issues

### CR-01: Silent data corruption — Redis counter over-counts when Kafka consumer partially succeeds

**File:** `services/messaging/internal/consumer/consumer.go:133-162`

**Issue:** `processCommentCreated` handles NOTF-01 and NOTF-02 independently in two sequential `if` blocks. If NOTF-01 succeeds (DB insert + Redis INCR), then NOTF-02's DB insert fails, the function returns the error. The Kafka offset is not committed, so the message is redelivered. On redelivery the DB insert is idempotent (`ON CONFLICT DO NOTHING`), so NOTF-01 is skipped in the DB — but `processCommentCreated` will reach and execute the Redis INCR for NOTF-01 again before attempting NOTF-02. The result is that the NOTF-01 recipient's `unread:notif:` counter is incremented a second time with no corresponding notification row, permanently over-counting until the user's session expires or they explicitly fetch the count from DB.

The Redis INCR happens unconditionally after the DB call succeeds, with no awareness of whether the DB insert actually created a row (it silently no-ops on conflict). The `ON CONFLICT DO NOTHING` returns `RowsAffected() == 0` — this is not checked.

```go
// Fix: check whether CreateNotification actually inserted a row.
// Expose the affected-row count from the interface, or use a separate
// "idempotent insert that reports whether it was new" query:

// In repository:
func (r *postgresNotificationsRepository) CreateNotification(...) (created bool, err error) {
    tag, err := r.pool.Exec(ctx, query, ...)
    if err != nil {
        return false, fmt.Errorf("create notification: %w", err)
    }
    return tag.RowsAffected() > 0, nil
}

// In consumer — only INCR Redis when a new row was actually inserted:
if created, err := c.notifRepo.CreateNotification(ctx, ...); err != nil {
    return err
} else if created {
    // Redis INCR
}
```

---

### CR-02: `GetUnreadNotificationCount` silently returns 0 on corrupt Redis value

**File:** `services/messaging/internal/service/notifications_service.go:150`

**Issue:** When Redis returns a value that cannot be parsed as an integer (e.g., a corrupted key), the blank identifier discards the error and the function returns `count = 0` to the caller with a `200 OK`. The user sees a zero badge count with no log entry, making the bug invisible. Compare this with `GetUnreadDMCount` (messaging_service.go:299-307) which logs a warning and falls back to the database. The notifications path has no such fallback.

```go
// Current (broken):
count, _ := strconv.ParseInt(val, 10, 64)
return &messagingv1.GetUnreadNotificationCountResponse{Count: count}, nil

// Fix: mirror the GetUnreadDMCount pattern:
count, parseErr := strconv.ParseInt(val, 10, 64)
if parseErr != nil {
    s.logger.Warn("failed to parse Redis notification count, falling back to DB",
        zap.String("key", key),
        zap.String("value", val),
        zap.Error(parseErr),
    )
    // fall through to DB fallback (restructure to share the DB path)
} else {
    return &messagingv1.GetUnreadNotificationCountResponse{Count: count}, nil
}
```

---

### CR-03: gRPC-gateway dials `0.0.0.0` as the server address

**File:** `services/messaging/cmd/server/main.go:118`

**Issue:** `gwAddr` is set to `"0.0.0.0:" + cfg.GRPCPort`. `0.0.0.0` is the wildcard bind address — it is not a valid destination for an outgoing TCP connection. On Linux this often resolves to loopback by convention, but the behaviour is implementation-defined and will fail on some OS configurations (macOS, strict IPv6-only stacks, certain container networking setups). The gateway should dial the loopback address.

```go
// Current:
gwAddr := "0.0.0.0:" + cfg.GRPCPort
conn, err := grpc.NewClient(gwAddr, ...)

// Fix:
gwAddr := "127.0.0.1:" + cfg.GRPCPort
conn, err := grpc.NewClient(gwAddr, ...)
```

---

## Warnings

### WR-01: Race condition — `time.Sleep(100ms)` to wait for gRPC server to bind

**File:** `services/messaging/cmd/server/main.go:115`

**Issue:** A 100 ms hard sleep is used as a synchronization primitive between starting the gRPC server goroutine and dialing it from the gateway. Under CPU contention (CI runners, resource-constrained containers) the gRPC server may not have completed `net.Listen` + `Serve` within 100 ms, causing the gateway dial to fail at startup. The correct approach is to signal readiness explicitly.

```go
// Fix: use a channel to signal when Serve is accepting connections.
ready := make(chan struct{})
go func() {
    close(ready) // signal before blocking on Serve
    if err := grpcServer.Serve(grpcLis); err != nil {
        logger.Fatal("gRPC server failed", zap.Error(err))
    }
}()
<-ready // replace time.Sleep
```

Note: `net.Listen` already completed before the goroutine is launched (grpcLis is created on line 97), so closing `ready` immediately before `Serve` is sufficient — the listener is already bound.

---

### WR-02: No graceful HTTP server shutdown — in-flight requests dropped on SIGTERM

**File:** `services/messaging/cmd/server/main.go:154-166`

**Issue:** `httpServer.ListenAndServe()` is called as the final blocking call in `main()`. There is no OS signal handler and no call to `httpServer.Shutdown(ctx)`. When the process receives SIGTERM (from Kubernetes or `docker stop`), the process exits immediately, dropping all in-flight HTTP requests. The Kafka consumer context `cancelCtx` is cancelled via `defer cancel()`, which is correct, but the gRPC and HTTP servers are not drained.

```go
// Fix: install a signal handler and shut down all servers gracefully.
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

go func() {
    if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        logger.Fatal("HTTP server failed", zap.Error(err))
    }
}()

<-quit
logger.Info("shutting down")

shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
defer shutCancel()
httpServer.Shutdown(shutCtx)   //nolint:errcheck
grpcServer.GracefulStop()
cancel() // stop Kafka consumer
```

---

### WR-03: `MarkNotificationRead` returns `NotFound` for an already-read notification

**File:** `services/messaging/internal/repository/notification_repository.go:144-147`

**Issue:** The UPDATE query includes `AND read_at IS NULL`. If the notification exists but is already marked read, `RowsAffected() == 0`, and `ErrNotificationNotFound` is returned. The service layer (notifications_service.go:94-96) maps this to `codes.NotFound`. A client that calls `MarkNotificationRead` twice will receive a `404 Not Found` on the second call, which is misleading — the notification exists, it is simply already read. This will cause bugs in any client that retries on failure or calls mark-read optimistically.

The correct behaviour for an idempotent write operation is to return success (200/OK) when the precondition is already satisfied.

```go
// Fix: remove AND read_at IS NULL from the UPDATE query.
// Accept rows_affected == 0 only when id + user_id do not match (true not-found).
const query = `
    UPDATE notifications
    SET read_at = COALESCE(read_at, now())
    WHERE id = $1::uuid AND user_id = $2::uuid`

tag, err := r.pool.Exec(ctx, query, notificationID, userID)
if err != nil {
    return fmt.Errorf("mark notification read: %w", err)
}
if tag.RowsAffected() == 0 {
    return ErrNotificationNotFound // now only fires for wrong id or wrong user
}
return nil
```

---

### WR-04: Timestamp-only cursor is not stable when rows share the same `created_at`

**File:** `services/messaging/internal/repository/message_repository.go:259-268`, `services/messaging/internal/repository/notification_repository.go:103-107`

**Issue:** All paginated queries use `created_at < $cursor` as the sole filter. If two rows have identical `created_at` timestamps (entirely possible since `now()` has microsecond resolution and batch inserts are common), a page boundary that falls in the middle of a timestamp "cluster" will either skip rows or return duplicates depending on which side of the cursor they land. This affects `ListSentMessages`, `GetConversation`, `ListNotifications`, and `ListInbox`.

The standard fix is a composite cursor `(created_at, id)` using a row-value comparison, or alternatively a UUID-based keyset cursor.

```sql
-- Fix: use composite cursor (created_at, id) with row-value comparison:
AND (created_at, id) < ($2::timestamptz, $3::uuid)
ORDER BY created_at DESC, id DESC
LIMIT $4
```

The next_cursor string should then encode both values (e.g., `<rfc3339>/<uuid>`).

---

### WR-05: `X-User-ID` header not validated as a UUID before use in SQL

**File:** `services/messaging/internal/service/auth.go:17-27`

**Issue:** `extractUserID` only checks that the header is non-empty after trimming whitespace. The returned value is used directly as `$1::uuid` in all PostgreSQL queries. If the value is not a valid UUID (e.g., a SQL injection attempt, a numeric user ID from a misconfigured proxy, or a truncated string), PostgreSQL will return an error at the driver level, which surfaces as `codes.Internal` to the caller rather than `codes.InvalidArgument`. This also means a misconfigured upstream that sends a non-UUID ID will produce confusing Internal errors in every endpoint.

```go
// Fix: add UUID format validation in extractUserID.
import "github.com/google/uuid"

func extractUserID(ctx context.Context) (string, error) {
    // ... existing metadata extraction ...
    userID := values[0]
    if _, err := uuid.Parse(userID); err != nil {
        return "", status.Error(codes.Unauthenticated, "x-user-id must be a valid UUID")
    }
    return userID, nil
}
```

Alternatively, validate in each handler's input struct using `validate:"uuid"`.

---

### WR-06: HTTP server has no read or write timeouts

**File:** `services/messaging/cmd/server/main.go:154-157`

**Issue:** The `http.Server` is created with no `ReadTimeout`, `WriteTimeout`, or `IdleTimeout`. Without timeouts, a slow or malicious client can hold a connection open indefinitely, exhausting the connection pool and eventually causing the service to stop accepting new requests.

```go
// Fix:
httpServer := &http.Server{
    Addr:         httpAddr,
    Handler:      gwmux,
    ReadTimeout:  10 * time.Second,
    WriteTimeout: 30 * time.Second,
    IdleTimeout:  120 * time.Second,
}
```

---

## Info

### IN-01: Variable named `proto` shadows the package-level `proto` identifier in `notificationToProto`

**File:** `services/messaging/internal/service/notifications_service.go:156`

**Issue:** The local variable `proto` in `notificationToProto` shadows the imported package `google.golang.org/protobuf/types/known/timestamppb` alias, which is used on the same function's subsequent lines. While this compiles because `timestamppb` is referenced by its full import alias and not through a `proto` alias here, the naming is confusing and will conflict if the import alias is ever changed to `proto`. Consistent with the sibling `messageToProto` function which uses `pm` as its local variable name.

```go
// Fix: rename the local variable to avoid shadowing.
func notificationToProto(n *repository.Notification) *messagingv1.Notification {
    pn := &messagingv1.Notification{
        // ...
    }
    if n.ReadAt != nil {
        pn.ReadAt = timestamppb.New(*n.ReadAt)
    }
    return pn
}
```

---

### IN-02: `Notification` proto message is missing the `user_id` field

**File:** `proto/messaging/v1/messaging.proto:140-148`

**Issue:** The `Notification` message does not include a `user_id` field, even though the repository `Notification` struct carries `UserID`. While the gRPC response is always scoped to the authenticated user, omitting `user_id` from the wire format means clients cannot perform client-side assertions that the notification belongs to them, and it makes the proto message less self-describing. The `notificationToProto` converter in `notifications_service.go:156-168` simply drops the field. This is a minor design gap rather than a bug, but worth capturing for the next proto revision.

```proto
// Suggested addition:
message Notification {
  string id = 1;
  string user_id = 8;   // add at next available field number
  string actor_id = 2;
  // ...
}
```

---

_Reviewed: 2026-05-10T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
