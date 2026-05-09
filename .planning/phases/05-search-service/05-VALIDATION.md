---
phase: 5
slug: search-service
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-05-09
---

# Phase 5 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go testing + testify v1.11.1 |
| **Config file** | None — standard `go test` |
| **Quick run command** | `cd services/search && go test ./internal/... -count=1` |
| **Full suite command** | `cd services/search && go test ./internal/... -tags=integration -count=1` |
| **Estimated runtime** | ~30 seconds (unit) / ~90 seconds (integration with testcontainers ES) |

---

## Sampling Rate

- **After every task commit:** Run `cd services/search && go test ./internal/... -count=1`
- **After every plan wave:** Run `cd services/search && go test ./internal/... -count=1`
- **Before `/gsd-verify-work`:** Full suite must be green: `cd services/search && go test ./internal/... -tags=integration -count=1`
- **Max feedback latency:** 30 seconds (unit), 90 seconds (integration)

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 05-01-01 | 01 | 0 | SRCH-01 | — | N/A | unit | `cd services/search && go test ./internal/service/... -run TestSearchPosts -count=1` | ❌ W0 | ⬜ pending |
| 05-01-02 | 01 | 0 | SRCH-02 | — | N/A | unit | `cd services/search && go test ./internal/service/... -run TestSearchCommunities -count=1` | ❌ W0 | ⬜ pending |
| 05-01-03 | 01 | 0 | SRCH-03 | — | N/A | unit | `cd services/search && go test ./internal/service/... -run TestSearchPostsWithCommunityFilter -count=1` | ❌ W0 | ⬜ pending |
| 05-01-04 | 01 | 0 | SRCH-04 | — | N/A | unit | `cd services/search && go test ./internal/consumer/... -run TestConsumerRouting -count=1` | ❌ W0 | ⬜ pending |
| 05-01-05 | 01 | 0 | SRCH-05 | — | N/A | unit | `cd services/search && go test ./internal/service/... -run TestAutocomplete -count=1` | ❌ W0 | ⬜ pending |
| 05-02-01 | 02 | 1 | SRCH-04 | — | N/A | integration | `cd services/search && go test ./internal/indexer/... -tags=integration -count=1` | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `services/search/internal/service/search_service_test.go` — stubs for SRCH-01, SRCH-02, SRCH-03, SRCH-05 (unit tests with mock ES client)
- [ ] `services/search/internal/consumer/consumer_test.go` — stubs for SRCH-04 (unit tests for event routing)
- [ ] `services/search/internal/indexer/indexer_test.go` — stubs for ES upsert/delete operations (integration with testcontainers ES)
- [ ] Makefile targets `test-search` and `test-search-integration` added to root Makefile

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Search results ranked by relevance in live ES | SRCH-01 | Relevance scoring requires a live ES cluster | `docker compose up elasticsearch`, POST a few posts via Posts service, search via HTTP GET `/v1/search/posts?q=<term>`, verify top result is most relevant |
| Autocomplete in post-creation form UI | SRCH-05 | UI integration not built until Phase 8 frontend | Test via HTTP GET `/v1/search/autocomplete?q=<prefix>` directly against search service |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s (unit)
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
