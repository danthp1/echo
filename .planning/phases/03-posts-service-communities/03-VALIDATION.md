---
phase: 3
slug: posts-service-communities
status: draft
nyquist_compliant: true
wave_0_complete: true
created: 2026-05-09
---

# Phase 3 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | `go test` |
| **Config file** | `services/posts/go.mod` |
| **Quick run command** | `cd services/posts && go test ./... -short -count=1` |
| **Full suite command** | `cd services/posts && go test ./... -count=1 -timeout 120s` |
| **Estimated runtime** | ~30 seconds (unit), ~90 seconds (integration with testcontainers) |

---

## Sampling Rate

- **After every task commit:** Run `cd services/posts && go test ./... -short -count=1`
- **After every plan wave:** Run `cd services/posts && go test ./... -count=1 -timeout 120s`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 90 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 03-01-01 | 01 | 0 | COMM-01–05 | — | N/A | unit stub | `go test ./... -short -run TestCommunity` | ❌ W0 | ⬜ pending |
| 03-01-02 | 01 | 0 | POST-01–07 | — | N/A | unit stub | `go test ./... -short -run TestPost` | ❌ W0 | ⬜ pending |
| 03-01-03 | 01 | 0 | VOTE-01,03–06 | — | N/A | unit stub | `go test ./... -short -run TestVote` | ❌ W0 | ⬜ pending |
| 03-02-01 | 02 | 1 | COMM-01 | — | X-User-ID header required; anonymous create rejected | integration | `go test ./internal/... -run TestCreateCommunity` | ❌ W0 | ⬜ pending |
| 03-02-02 | 02 | 1 | COMM-02,03 | — | Duplicate join is idempotent | integration | `go test ./internal/... -run TestJoinLeaveCommunity` | ❌ W0 | ⬜ pending |
| 03-02-03 | 02 | 1 | COMM-04 | — | Guest can view community (no auth required) | integration | `go test ./internal/... -run TestGetCommunity` | ❌ W0 | ⬜ pending |
| 03-02-04 | 02 | 1 | COMM-05 | — | Creator assigned as moderator in same TX | integration | `go test ./internal/... -run TestCommunityModerator` | ❌ W0 | ⬜ pending |
| 03-02-05 | 02 | 1 | POST-01,02 | — | Membership enforced before CreatePost | integration | `go test ./internal/... -run TestCreatePost` | ❌ W0 | ⬜ pending |
| 03-02-06 | 02 | 1 | POST-04 | — | Deleted posts return [deleted] body | integration | `go test ./internal/... -run TestGetPost` | ❌ W0 | ⬜ pending |
| 03-02-07 | 02 | 1 | POST-05,06 | — | Only author can edit/delete own post | integration | `go test ./internal/... -run TestEditDeletePost` | ❌ W0 | ⬜ pending |
| 03-03-01 | 03 | 1 | VOTE-01 | — | Double-vote does not inflate score (ON CONFLICT DO UPDATE) | integration | `go test ./internal/... -run TestCastVote` | ❌ W0 | ⬜ pending |
| 03-03-02 | 03 | 1 | VOTE-03 | — | hot_score updated in same TX as vote write | integration | `go test ./internal/... -run TestHotScore` | ❌ W0 | ⬜ pending |
| 03-03-03 | 03 | 1 | VOTE-04,05 | — | New/Top sorts return deterministic order | integration | `go test ./internal/... -run TestFeedSort` | ❌ W0 | ⬜ pending |
| 03-03-04 | 03 | 1 | POST-07 | — | Cursor pagination does not repeat or skip posts | integration | `go test ./internal/... -run TestPagination` | ❌ W0 | ⬜ pending |
| 03-04-01 | 04 | 2 | POST-01–07 | — | Kafka events produced for all post/vote mutations | integration | `go test ./internal/... -run TestKafkaEvents` | ❌ W0 | ⬜ pending |
| 03-04-02 | 04 | 2 | COMM-01–05 | — | Docker Compose posts service passes healthcheck | e2e | `docker compose ps posts | grep healthy` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `services/posts/internal/testutil/containers.go` — shared PostgreSQL testcontainer fixture (mirrors auth service pattern)
- [ ] `services/posts/internal/repository/community_repository_test.go` — stubs for COMM-01–05
- [ ] `services/posts/internal/repository/post_repository_test.go` — stubs for POST-01–07
- [ ] `services/posts/internal/repository/vote_repository_test.go` — stubs for VOTE-01, VOTE-03–06
- [ ] `services/posts/internal/service/communities_service_test.go` — service unit test stub
- [ ] `services/posts/internal/service/posts_service_test.go` — service unit test stub
- [ ] `services/posts/internal/service/votes_service_test.go` — service unit test stub

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Image post stub returns Unimplemented | POST-03 | gRPC status code check; not testable without frontend | `grpcurl -plaintext localhost:50052 posts.v1.PostsService/CreatePost` with image type |
| Hot feed visual ranking order | VOTE-03 | Subjective ordering; requires seeded data + manual inspection | Seed 10 posts with varying votes and ages; verify hot sort order matches Reddit algorithm |

---

## Validation Architecture

> Required section for Nyquist gate

The validation strategy for Phase 3 uses `go test` with testcontainers-go for integration tests. Wave 0 creates test stubs for all three functional domains (communities, posts, votes) before any implementation code is written. Integration tests use real PostgreSQL and Kafka containers (matching production versions) to validate correctness under real database constraints.

**Key validation decisions:**
1. Unit tests cover pure business logic (hot score calculation, cursor encoding/decoding)
2. Integration tests cover all repository-layer operations against real PostgreSQL
3. Kafka event production is tested with a real Kafka container (not mocked)
4. The auth integration (X-User-ID header trust) is tested via handler-layer tests with a mock header injector

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 90s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
