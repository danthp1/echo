---
phase: 4
slug: comments-service-user-profiles
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-05-09
---

# Phase 4 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go testing + testify v1.11.1 |
| **Config file** | None — standard `go test` |
| **Quick run command** | `cd services/posts && go test ./internal/... -count=1` |
| **Full suite command** | `cd services/posts && go test ./internal/... -tags=integration -count=1` |
| **Estimated runtime** | ~30 seconds (unit), ~90 seconds (integration) |

---

## Sampling Rate

- **After every task commit:** Run `cd services/posts && go test ./internal/service/... -count=1`
- **After every plan wave:** Run `cd services/posts && go test ./internal/... -count=1`
- **Before `/gsd-verify-work`:** Full suite must be green: `cd services/posts && go test ./internal/... -tags=integration -count=1`
- **Max feedback latency:** ~30 seconds (unit suite)

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 04-01-01 | 01 | 1 | COMM-C-01 | — | Author verified via x-user-id before write | unit | `cd services/posts && go test ./internal/service/... -run TestCreateComment -count=1` | ❌ W0 | ⬜ pending |
| 04-01-02 | 01 | 1 | COMM-C-02 | — | Depth 9 reply rejected with InvalidArgument | unit | `cd services/posts && go test ./internal/service/... -run TestCreateCommentDepth -count=1` | ❌ W0 | ⬜ pending |
| 04-01-03 | 01 | 1 | COMM-C-03 | — | Non-author edit rejected with PermissionDenied | unit | `cd services/posts && go test ./internal/service/... -run TestUpdateComment -count=1` | ❌ W0 | ⬜ pending |
| 04-01-04 | 01 | 1 | COMM-C-04 | — | Deleted body masked to [deleted]; children preserved | unit | `cd services/posts && go test ./internal/service/... -run TestDeleteComment -count=1` | ❌ W0 | ⬜ pending |
| 04-02-01 | 02 | 1 | COMM-C-06 | — | CTE depth guard enforces max 8 | integration | `cd services/posts && go test ./internal/repository/... -tags=integration -run TestGetCommentTree -count=1` | ❌ W0 | ⬜ pending |
| 04-02-02 | 02 | 1 | COMM-C-05 | — | Sort enum applied to top-level; replies always New | unit | `cd services/posts && go test ./internal/service/... -run TestGetCommentTreeSort -count=1` | ❌ W0 | ⬜ pending |
| 04-03-01 | 03 | 2 | VOTE-02 | — | Double-vote idempotent; direction change allowed | unit | `cd services/posts && go test ./internal/service/... -run TestCastCommentVote -count=1` | ❌ W0 | ⬜ pending |
| 04-03-02 | 03 | 2 | VOTE-02 | — | best_score updated synchronously in same transaction | integration | `cd services/posts && go test ./internal/repository/... -tags=integration -run TestCommentVoteScore -count=1` | ❌ W0 | ⬜ pending |
| 04-04-01 | 04 | 2 | PROF-01 | — | Karma aggregation correct; no cross-service calls | unit | `cd services/posts && go test ./internal/service/... -run TestGetUserProfile -count=1` | ❌ W0 | ⬜ pending |
| 04-04-02 | 04 | 2 | PROF-02 | — | ListUserPosts returns paginated posts for user | unit | `cd services/posts && go test ./internal/service/... -run TestListUserPosts -count=1` | ❌ W0 | ⬜ pending |
| 04-04-03 | 04 | 2 | PROF-03 | — | ListUserComments returns paginated comments for user | unit | `cd services/posts && go test ./internal/service/... -run TestListUserComments -count=1` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `services/posts/internal/service/comments_service_test.go` — stubs for COMM-C-01, COMM-C-02, COMM-C-03, COMM-C-04, COMM-C-05
- [ ] `services/posts/internal/service/comment_votes_service_test.go` — stubs for VOTE-02
- [ ] `services/posts/internal/service/profiles_service_test.go` — stubs for PROF-01, PROF-02, PROF-03
- [ ] `services/posts/internal/repository/comments_repository_integration_test.go` — integration stubs for COMM-C-06

*Existing infrastructure (`go test`, testify mocks) covers all phase requirements — no new framework install needed.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Full comment tree rendered correctly in browser | COMM-C-06 | Requires frontend (Phase 9) | `curl /api/comments/{post_id}` and verify flat list structure |
| Kafka comment.created event consumed by Search | Phase 5 dependency | Requires Search service | Phase 5 integration test |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
