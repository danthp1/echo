---
phase: 7
slug: moderation-media
status: draft
nyquist_compliant: true
wave_0_complete: true
created: 2026-05-10
---

# Phase 7 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go testing + testify v1.11.1 + testcontainers-go v0.42.0 |
| **Config file** | Build tag `//go:build integration` (see `services/posts/internal/repository/*_test.go`) |
| **Quick run command** | `cd services/posts && go test ./internal/service/... -v -run "TestRemovePost\|TestBanUser\|TestStickyPost"` |
| **Full suite command** | `cd services/posts && go test ./... -tags=integration -v` |
| **Estimated runtime** | ~30 seconds (unit), ~120 seconds (integration) |

---

## Sampling Rate

- **After every task commit:** Run `cd services/posts && go test ./internal/service/... -v -run "TestRemovePost\|TestBanUser\|TestStickyPost"`
- **After every plan wave:** Run `cd services/posts && go test ./... -tags=integration -v`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 120 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 07-01-00 | 01 | 1 | ALL | — | Wave 0 test stubs created (RED state) | unit stubs | `go test ./internal/service/... -run "TestRemovePost\|TestBanUser" -v` | Wave 0 task creates them | ⬜ pending |
| 07-01-01 | 01 | 1 | MOD-01 | T-7-01 | RemovePost requires IsModerator=true; non-moderator gets PermissionDenied | unit | `go test ./internal/service/... -run TestRemovePost` | Created by Wave 0 task | ⬜ pending |
| 07-01-02 | 01 | 1 | MOD-02 | T-7-01 | RemoveComment requires IsModerator=true | unit | `go test ./internal/service/... -run TestRemoveComment` | Created by Wave 0 task | ⬜ pending |
| 07-01-03 | 01 | 1 | MOD-03 | T-7-02 | BanUser creates community_bans row; banned user gets PermissionDenied on CreatePost | unit + integration | `go test ./internal/service/... -run TestBanUser` | Created by Wave 0 task | ⬜ pending |
| 07-01-04 | 01 | 1 | MOD-04 | — | UnbanUser removes community_bans row | unit | `go test ./internal/service/... -run TestUnbanUser` | Created by Wave 0 task | ⬜ pending |
| 07-01-05 | 01 | 1 | MOD-05 | — | UpdateCommunity persists new description; GetCommunity returns it | unit + integration | `go test ./internal/service/... -run TestUpdateCommunity` | Created by Wave 0 task | ⬜ pending |
| 07-01-06 | 01 | 1 | MOD-06 | — | StickyPost sets is_stickied=true; ListPosts returns sticky post first | unit + integration | `go test ./internal/service/... -run TestStickyPost` | Created by Wave 0 task | ⬜ pending |
| 07-02-01 | 02 | 2 | MEDIA-01 | T-7-03 | Image upload rejects non-image MIME types; file size capped at 10 MB | integration | `go test ./internal/service/... -tags=integration -run TestImageUpload` | Created by Wave 0 task | ⬜ pending |
| 07-02-02 | 02 | 2 | MEDIA-02 | — | GetPost returns image_url for image posts | unit | `go test ./internal/service/... -run TestGetImagePost` | Created by Wave 0 task | ⬜ pending |
| 07-03-01 | 03 | 2 | MEDIA-03 | T-7-04 | OGP scraper blocks private IP ranges; does not follow redirects to RFC1918 | unit (consumer) | `go test ./internal/ogp/... -run "TestOGPConsumer\|TestOGPScraper"` | Created by Wave 0 task | ⬜ pending |

*Status: pending · green · red · flaky*

---

## Wave 0 Requirements

- [x] `services/posts/internal/service/moderation_service_test.go` — stubs for MOD-01, MOD-02, MOD-03, MOD-04, MOD-05, MOD-06 (Task 0 in 07-01-PLAN.md)
- [x] `services/posts/internal/repository/community_repository_test.go` — extend with TestIsModerator, TestBanUser, TestUnbanUser, TestUpdateCommunity (Task 0 in 07-01-PLAN.md)
- [x] `services/posts/internal/repository/post_repository_test.go` — extend with TestRemovePost, TestStickyPost, TestUpdateOGP (Task 0 in 07-01-PLAN.md)
- [x] `services/posts/internal/ogp/consumer_test.go` — covers MEDIA-03 (unit test with mock HTTP server and mock post repo) (Task 0 in 07-01-PLAN.md)

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Image thumbnail shown in feed card | MEDIA-01 | Requires frontend rendering + browser | Upload image post via API; open feed in browser; verify thumbnail visible |
| OGP preview shown in link post card | MEDIA-03 | Requires real OGP fetch + frontend | Create link post; wait 5s; refresh post card; verify og:title and thumbnail shown |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 120s
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** approved (Wave 0 task added to 07-01-PLAN.md Task 0)
