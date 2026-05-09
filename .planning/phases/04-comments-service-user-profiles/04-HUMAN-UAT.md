---
status: partial
phase: 04-comments-service-user-profiles
source: [04-VERIFICATION.md]
started: 2026-05-09T00:00:00Z
updated: 2026-05-09T00:00:00Z
---

## Current Test

[awaiting human testing]

## Tests

### 1. Integration test suite — comment repository + vote repository
expected: All 15 integration tests pass when run with Docker daemon available
result: [pending]

```bash
cd services/posts
go test -tags=integration ./internal/repository/... -v -timeout 120s
```

Tests cover:
- `comment_repository_test.go` (9 tests): recursive CTE correctness, soft-delete preservation, depth limit enforcement
- `comment_vote_repository_test.go` (6 tests): vote idempotency, direction change, score recount atomicity, vote removal

## Summary

total: 1
passed: 0
issues: 0
pending: 1
skipped: 0
blocked: 0

## Gaps
