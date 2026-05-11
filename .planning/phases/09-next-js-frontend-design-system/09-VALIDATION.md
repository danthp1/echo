---
phase: 9
slug: next-js-frontend-design-system
status: draft
nyquist_compliant: true
wave_0_complete: true
created: 2026-05-11
---

# Phase 9 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Vitest 4.1.5 + @testing-library/react 16.3.2 |
| **Config file** | `services/frontend/vitest.config.ts` — created in Plan 01 Task 1 |
| **Quick run command** | `cd services/frontend && npm run test -- --run` |
| **Full suite command** | `cd services/frontend && npm run test -- --run --reporter=verbose` |
| **Type check command** | `cd services/frontend && npx tsc --noEmit` |
| **Estimated runtime** | ~30 seconds |

---

## Sampling Rate

- **After every task commit:** Run `cd services/frontend && npx tsc --noEmit` (fast type check, ~10s)
- **After every plan wave:** Run `cd services/frontend && npm run test -- --run && npm run build 2>&1 | tail -5`
- **Before `/gsd-verify-work`:** Full suite must be green + build must pass
- **Max feedback latency:** ~10 seconds (type check), ~30 seconds (full suite)

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 09-design-tokens | 01 | 1 | DESIGN-01 | — | N/A | unit | `cd services/frontend && npm run test -- --run components/editorial/` | Plan 01 creates | ⬜ pending |
| 09-hero-card | 03 | 2 | DESIGN-02 | — | N/A | unit | `cd services/frontend && npm run test -- --run components/editorial/HeroCard.test.tsx` | Plan 01 creates stub | ⬜ pending |
| 09-comment-thread | 04 | 2 | DESIGN-03 | — | N/A | unit | `cd services/frontend && npm run test -- --run components/editorial/CommentThread.test.tsx` | Plan 01 creates stub | ⬜ pending |
| 09-feed-list | 03 | 2 | DESIGN-04 | — | N/A | unit | `cd services/frontend && npm run test -- --run components/editorial/FeedList.test.tsx` | Plan 01 creates stub | ⬜ pending |
| 09-markdown-body | 04 | 2 | DESIGN-05 | — | N/A | unit | `cd services/frontend && npm run test -- --run components/editorial/MarkdownBody.test.tsx` | Plan 01 creates stub | ⬜ pending |
| 09-bff-proxy | 02 | 2 | AUTH-04 | T-XSS, T-CSRF, T-SSRF | HttpOnly cookie; proxy validates `/api/` prefix | integration | `cd services/frontend && npm run test -- --run app/api/` | Plan 01 creates stub | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements (Satisfied by Plan 01 Task 1)

- [x] `services/frontend/vitest.config.ts` — configure jsdom environment + `@testing-library/jest-dom` matchers
- [x] `services/frontend/vitest.setup.ts` — import `@testing-library/jest-dom`
- [x] `services/frontend/package.json` — add `"test": "vitest"` script; add devDependencies: vitest@4.1.5, @testing-library/react@16.3.2, @testing-library/jest-dom, jsdom, msw
- [x] `services/frontend/components/editorial/__tests__/design-tokens.test.tsx` — stub for DESIGN-01
- [x] `services/frontend/components/editorial/__tests__/HeroCard.test.tsx` — stub for DESIGN-02
- [x] `services/frontend/components/editorial/__tests__/CommentThread.test.tsx` — stub for DESIGN-03
- [x] `services/frontend/components/editorial/__tests__/FeedList.test.tsx` — stub for DESIGN-04
- [x] `services/frontend/components/editorial/__tests__/MarkdownBody.test.tsx` — stub for DESIGN-05
- [x] `services/frontend/app/api/__tests__/proxy.test.ts` — stub for AUTH-04 proxy + auth route handlers

All Wave 0 test stubs are created in Plan 01 Task 1 as passing placeholder tests. They will be filled with real assertions as execution proceeds in Plans 03 and 04.

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Midcentury Editorial visual quality — fonts, column grid, whitespace match TIME/Life aesthetic | DESIGN-01 | Visual judgment required; automated tests verify class presence, not pixel fidelity | Open `http://localhost:3000` in a browser; verify Playfair Display renders, 2-column grid is visible, whitespace feels editorial |
| Hero card covers top post in community feed | DESIGN-02 | Requires populated DB with at least 2 posts | Navigate to `/r/testcommunity`; first post should render as full-width hero; remaining posts in 2-column grid |
| Spring animations feel editorial (not bouncy) | DESIGN-05 | Subjective animation quality | Click vote buttons, open modals, navigate between pages; motion should feel deliberate and magazine-paced |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency < 30s (type check ~10s)
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** signed off (revision 1)
