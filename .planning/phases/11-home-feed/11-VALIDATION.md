---
phase: 11
slug: home-feed
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-05-13
---

# Phase 11 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Vitest 4.1.5 + React Testing Library (jsdom) |
| **Config file** | `services/frontend/vitest.config.ts` |
| **Quick run command** | `cd services/frontend && npm test -- --run` |
| **Full suite command** | `cd services/frontend && npm test -- --run` |
| **Estimated runtime** | ~15 seconds |

---

## Sampling Rate

- **After every task commit:** Run `cd services/frontend && npm test -- --run`
- **After every plan wave:** Run `cd services/frontend && npm test -- --run`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** ~15 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 11-01-01 | 01 | 1 | UI-FEED-01, UI-FEED-02, UI-FEED-03 | — | N/A | unit | `cd services/frontend && npm test -- --run components/feed/__tests__/home-hero-card.test.tsx components/feed/__tests__/trending-discussion-card.test.tsx components/feed/__tests__/home-bento-grid.test.tsx` | ❌ W0 | ⬜ pending |
| 11-01-02 | 01 | 1 | UI-FEED-01, UI-FEED-02, UI-FEED-03 | — | N/A | build | `cd services/frontend && npx tsc --noEmit` | ✅ | ⬜ pending |
| 11-02-01 | 02 | 2 | UI-FEED-01, UI-FEED-02, UI-FEED-03, UI-FEED-04 | — | N/A | unit | `cd services/frontend && npm test -- --run components/feed/__tests__/post-card.test.tsx` | ❌ W0 | ⬜ pending |
| 11-02-02 | 02 | 2 | UI-FEED-01, UI-FEED-02, UI-FEED-03, UI-FEED-04 | — | N/A | build | `cd services/frontend && npx tsc --noEmit` | ✅ | ⬜ pending |
| 11-03-01 | 03 | 3 | UI-FEED-01, UI-FEED-02, UI-FEED-03, UI-FEED-04 | — | N/A | build | `cd services/frontend && npx tsc --noEmit && npm run build 2>&1 \| tail -20` | ✅ | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `services/frontend/components/feed/__tests__/home-hero-card.test.tsx` — stubs for UI-FEED-01 *(Wave 0 task in 11-01-PLAN.md)*
- [ ] `services/frontend/components/feed/__tests__/trending-discussion-card.test.tsx` — stubs for UI-FEED-02 *(Wave 0 task in 11-01-PLAN.md)*
- [ ] `services/frontend/components/feed/__tests__/home-bento-grid.test.tsx` — stubs for UI-FEED-03 *(Wave 0 task in 11-01-PLAN.md)*
- [ ] `services/frontend/components/feed/__tests__/post-card.test.tsx` — stubs for UI-FEED-04 *(Wave 0 task in 11-01-PLAN.md)*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Hero card image loads correctly from OGP URL | UI-FEED-01 | Requires live backend + posts with link previews | Create a link post, visit home page, verify image renders without Next.js Image optimization errors |
| Framer Motion entrance animations play | UI-FEED-01, UI-FEED-02, UI-FEED-03 | Requires browser rendering | Visit home page in browser, verify bento grid cards animate in with stagger |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
