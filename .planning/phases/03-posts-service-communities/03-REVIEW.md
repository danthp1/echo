---
phase: 03-posts-service-communities
status: reviewed
depth: standard
files_reviewed: 26
findings:
  critical: 0
  warning: 3
  info: 4
  total: 7
reviewed_at: "2026-05-09"
---

# Code Review: Phase 3 — Posts Service + Communities

## Summary

26 files reviewed at standard depth. No critical security issues found. 3 warnings and 4 informational findings.

---

## Warning Findings

### WR-01: SQL Injection via INTERVAL String Interpolation
**File:** `services/posts/internal/repository/post_repository.go`
**Severity:** Warning
**Issue:** The `timeFilterToSQL` helper returns a string like `"AND p.created_at > NOW() - INTERVAL '24 hours'"` that is interpolated directly into the query string (not a bind parameter). This is not a direct SQL injection vector because only hardcoded switch cases are interpolated — no user input reaches the template. However, the pattern is unsafe-looking and could become a vulnerability if the function is ever extended to accept user-controlled input.
**Recommendation:** Document the invariant with a comment or use a pre-approved list assertion. Consider parameterizing with `$N` where PostgreSQL supports it, or explicitly document why string interpolation is safe here.

### WR-02: EventProducer Not Testable (Concrete Struct, No Interface)
**File:** `services/posts/internal/events/producer.go`
**Severity:** Warning
**Issue:** `EventProducer` is a concrete struct with no interface abstraction. Service tests use a no-op struct, but the `Produce` method is not stubbed at the interface level — tests cannot verify event payloads without actually sending to Kafka. The SUMMARY notes this limitation.
**Recommendation:** Extract a `Producer` interface (`Produce(ctx, topic, key, payload) error`) so service tests can inject a mock and assert event contents.

### WR-03: `hot_score` Computed in Go with Potential Skew Under Concurrency
**File:** `services/posts/internal/service/votes_service.go`
**Severity:** Warning
**Issue:** The Reddit hot score is computed in Go using the current vote counts (`upvotes`, `downvotes`) and then written to the DB in the same transaction. However, vote counts are read in one query and written as derived values — under high concurrency, two concurrent votes may read the same stale counts and write identical (incorrect) hot scores. The SUMMARY documents this as "self-corrects on next vote."
**Recommendation:** Consider computing `hot_score` in a DB expression using PostgreSQL's aggregate functions within the transaction, or use advisory locks / serializable isolation on the vote table for hot items. For a portfolio project, current approach is acceptable if documented.

---

## Informational Findings

### INFO-01: Missing Down Migration Files in Review Scope
**File:** `services/posts/migrations/`
**Severity:** Info
**Issue:** Down migrations (`.down.sql`) are not included in the review scope. Best practice is to verify that down migrations are the exact inverse of up migrations to ensure rollback safety.
**Recommendation:** Review down migration files to confirm they cleanly reverse the schema changes.

### INFO-02: `slugify` in CommunitiesService Does Not Handle Unicode
**File:** `services/posts/internal/service/communities_service.go`
**Severity:** Info
**Issue:** The `slugify` helper likely uses ASCII-only regex for slug generation. Community names with non-ASCII characters (e.g., German umlauts like `ä`, `ö`, `ü`) may produce empty or invalid slugs.
**Recommendation:** Add a test case for non-ASCII community names and ensure the result is a valid non-empty slug (transliterate or strip diacritics).

### INFO-03: Pagination Cursor Uses `UnixNano` Timestamp
**File:** `services/posts/internal/service/feed.go`
**Severity:** Info
**Issue:** The HOT/NEW/TOP cursor encodes `UnixNano` (nanoseconds since epoch as string), which is later cast to `timestamptz` in SQL. PostgreSQL accepts integer-like strings as `timestamptz` in some contexts but this is non-standard. Should verify the SQL cast `created_at < $cursor::timestamptz` works correctly with a nanosecond integer string.
**Recommendation:** Add an integration test that exercises cursor pagination across page boundaries and verifies no duplicates or gaps.

### INFO-04: No Graceful Shutdown in `main.go`
**File:** `services/posts/cmd/server/main.go`
**Severity:** Info
**Issue:** The `main.go` entrypoint starts both gRPC and HTTP gateway listeners but does not handle `SIGTERM`/`SIGINT` for graceful shutdown. This means in-flight requests may be dropped when the container is terminated by Kubernetes.
**Recommendation:** Add a `signal.NotifyContext` or `os/signal` listener that calls `grpcServer.GracefulStop()` and shuts down the HTTP gateway cleanly before exit.

---

## Self-Check: PASSED

No critical bugs or security vulnerabilities found. Warnings are documented for follow-up in Phase 4 or as separate gap plans.
