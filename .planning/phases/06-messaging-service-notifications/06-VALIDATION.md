---
phase: 6
slug: messaging-service-notifications
status: draft
nyquist_compliant: true
wave_0_complete: true
created: 2026-05-10
---

# Phase 6 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test |
| **Config file** | none — standard Go test runner |
| **Quick run command** | `cd services/messaging && go test ./... -short -count=1` |
| **Full suite command** | `cd services/messaging && go test ./... -count=1 -race` |
| **Estimated runtime** | ~30–60 seconds (unit); ~90 seconds (integration with testcontainers) |

---

## Sampling Rate

- **After every task commit:** Run `cd services/messaging && go test ./... -short -count=1`
- **After every plan wave:** Run `cd services/messaging && go test ./... -count=1 -race`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 60 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 06-01-01 | 01 | 1 | MSG-01–05 | — | Proto defines SendMessage, GetInbox, MarkRead | unit | `buf generate && go build ./...` | ❌ W0 | ⬜ pending |
| 06-01-02 | 01 | 1 | MSG-01–05 | — | Go module scaffolded, go.work updated | unit | `go build ./services/messaging/...` | ❌ W0 | ⬜ pending |
| 06-01-03 | 01 | 1 | NOTF-01–05 | — | Notification proto defined | unit | `buf generate && go vet ./...` | ❌ W0 | ⬜ pending |
| 06-01-04 | 01 | 1 | MSG-01–05 | — | DB migrations exist and apply cleanly | unit | `migrate -source file://services/messaging/migrations -database postgres://... up` | ❌ W0 | ⬜ pending |
| 06-02-01 | 02 | 2 | MSG-01 | — | SendMessage writes to DB, increments Redis counter | integration | `cd services/messaging && go test ./internal/service/... -run TestSendMessage_Success` | ❌ W0 | ⬜ pending |
| 06-02-02 | 02 | 2 | MSG-02 | — | GetInbox returns conversations grouped by participant | integration | `cd services/messaging && go test ./internal/service/... -run TestListInbox_Success` | ❌ W0 | ⬜ pending |
| 06-02-03 | 02 | 2 | MSG-03 | — | GetSentMessages returns sender's messages | integration | `cd services/messaging && go test ./internal/service/... -run TestGetSentMessages` | ❌ W0 | ⬜ pending |
| 06-02-04 | 02 | 2 | MSG-04 | — | MarkMessageRead decrements Redis unread counter | integration | `cd services/messaging && go test ./internal/service/... -run TestMarkConversationRead_Success` | ❌ W0 | ⬜ pending |
| 06-02-05 | 02 | 2 | MSG-05 | — | GetUnreadCount returns Redis INCR-tracked count | integration | `cd services/messaging && go test ./internal/service/... -run TestGetUnreadDMCount_CacheMiss` | ❌ W0 | ⬜ pending |
| 06-03-01 | 03 | 3 | NOTF-01–02 | — | Kafka consumer handles comment.created, creates notifications | integration | `cd services/messaging && go test ./internal/consumer/... -run TestProcessCommentCreated_PostReply` | ❌ W0 | ⬜ pending |
| 06-03-02 | 03 | 3 | NOTF-03 | — | SendMessage creates DM notification inline | integration | `cd services/messaging && go test ./internal/service/... -run TestDMNotification` | ❌ W0 | ⬜ pending |
| 06-03-03 | 03 | 3 | NOTF-04–05 | — | GetUnreadNotifCount returns correct count | integration | `cd services/messaging && go test ./internal/service/... -run TestGetUnreadNotificationCount_CacheMiss` | ❌ W0 | ⬜ pending |
| 06-03-04 | 03 | 3 | NOTF-04 | — | MarkNotificationRead decrements Redis counter | integration | `cd services/messaging && go test ./internal/service/... -run TestMarkNotificationRead_Success` | ❌ W0 | ⬜ pending |
| 06-03-05 | 03/04 | 3/4 | NOTF-05 | — | Consumer goroutine returns promptly on context cancel (non-blocking) | unit | `cd services/messaging && go test ./internal/consumer/... -run TestConsumerRunIsNonBlocking` | ❌ W0 | ⬜ pending |
| 06-04-01 | 04 | 4 | MSG-01–05 | — | Docker build succeeds, service starts | unit | `docker build -f services/messaging/Dockerfile .` | ❌ W0 | ⬜ pending |
| 06-04-02 | 04 | 4 | NOTF-01–05 | — | E2E: send DM, verify notification created | manual | curl sequence against running Docker Compose | ❌ W0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] `services/messaging/internal/service/messaging_service_test.go` — stubs for MSG-01–05
- [x] `services/messaging/internal/service/notification_service_test.go` — stubs for NOTF-01–05
- [x] `services/messaging/internal/consumer/consumer_test.go` — stubs for Kafka consumer tests
- [x] `services/messaging/internal/repository/messaging_repo_test.go` — DB integration test stubs

*Existing go test infrastructure is used; no additional install required.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Unread DM badge updates in navigation bar | MSG-05 | UI component not built until Phase 9 | Verify API response `unread_count` field via curl against running service |
| Notification badge count reflects actual unread | NOTF-04 | UI component not built until Phase 9 | Verify `GetUnreadNotifCount` gRPC/REST response via curl |
| Kafka consumer does not block Comments write path | NOTF-05 | Cross-service async behavior | Verify Comments service write latency is unaffected by messaging consumer restart; automated goroutine non-blocking test provided by `TestConsumerRunIsNonBlocking` |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 60s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** approved 2026-05-10
