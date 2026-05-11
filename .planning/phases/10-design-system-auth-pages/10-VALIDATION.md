# Phase 10: Validation Architecture

**Phase:** 10-design-system-auth-pages
**Framework:** Vitest 4.1.5
**Source:** Synthesized from 10-RESEARCH.md § Validation Architecture

---

## Test Framework

| Property | Value |
|----------|-------|
| Framework | Vitest 4.1.5 |
| Config file | `services/frontend/vitest.config.ts` |
| Setup file | `services/frontend/vitest.setup.ts` |
| Quick run | `cd services/frontend && npm test -- --run` |
| Full suite | `cd services/frontend && npm test -- --run --reporter=verbose` |

---

## Requirements → Test Map

| Req ID | Behavior | Test Strategy | Automated Command | Test File |
|--------|----------|---------------|-------------------|-----------|
| DS-01 | Soft Precision palette in globals.css | grep | `grep "#0024c1" services/frontend/app/globals.css` | none needed |
| DS-02 | Hanken Grotesk loaded in layout.tsx | grep | `grep "Hanken_Grotesk" services/frontend/app/layout.tsx` | none needed |
| DS-03 | 16px radius token set | grep | `grep "radius: 1rem" services/frontend/app/globals.css` | none needed |
| DS-04 | Primary button renders Electric Blue | visual inspection | — | none (visual only) |
| DS-05 | Input focus shows Electric Blue ring | visual inspection | — | none (visual only) |
| DS-06 | Cards show hairline border, flat depth | visual inspection | — | none (visual only) |
| DS-07 | Sidebar renders on non-auth pages | Vitest unit (render) | `cd services/frontend && npm test -- --run sidebar` | `components/layout/__tests__/sidebar.test.tsx` |
| DS-08 | "Editorial Echo" in metadata title | grep | `grep "Editorial Echo" services/frontend/app/layout.tsx` | none needed |
| UI-AUTH-01 | Login page renders correct structure | Vitest unit (render) | `cd services/frontend && npm test -- --run login` | `app/(auth)/login/__tests__/login.test.tsx` |
| UI-AUTH-02 | Register page renders correct structure | Vitest unit (render) | `cd services/frontend && npm test -- --run register` | `app/(auth)/register/__tests__/register.test.tsx` |

---

## Wave 0 Gaps — Test Stubs Required Before Implementation

Three test files do not yet exist and must be created as stubs before the implementation waves run (Nyquist compliance).

### Gap 1: DS-07 — Sidebar render test

**File:** `services/frontend/components/layout/__tests__/sidebar.test.tsx`

**Minimum behaviors to cover:**
- Sidebar renders all nav links: Home, Popular, All, Create Post, Settings, Help
- Active state class is applied to the link matching the current pathname
- Guest state: Sign In and Register links visible when no authenticated user
- Sidebar does not render on auth routes (`/login`, `/register`)

### Gap 2: UI-AUTH-01 — Login page render test

**File:** `services/frontend/app/(auth)/login/__tests__/login.test.tsx`

**Minimum behaviors to cover:**
- Email input field is present
- Password input field is present
- "Sign In" button is present
- "Remember me" checkbox is NOT present (per D-11)
- "Forgot password?" link is NOT present (per D-11)
- "Editorial Echo" brand text is present

### Gap 3: UI-AUTH-02 — Register page render test

**File:** `services/frontend/app/(auth)/register/__tests__/register.test.tsx`

**Minimum behaviors to cover:**
- "Join the Echo" heading is present
- Username field is present
- Email field is present
- Password field is present
- "Create Account" button is present
- First name / last name fields are NOT present (per D-12)
- Password visibility toggle is NOT present (per D-12)

---

## Sampling Gates

| Gate | Command | Requirement |
|------|---------|-------------|
| Per task commit | `cd services/frontend && npm test -- --run` | Existing proxy tests must stay green |
| Per wave merge | `cd services/frontend && npm test -- --run --reporter=verbose` | Full suite output reviewed |
| Phase gate (before /gsd-verify-work) | `cd services/frontend && npm test -- --run` | All three new test files green |

---

## Automated Grep Checks (non-Vitest)

These are run as part of Plan 10-04 Task 1 build verification:

```bash
# Must return matches (tokens present)
grep "#0024c1" services/frontend/app/globals.css
grep "#fbf9f8" services/frontend/app/globals.css
grep "#303031" services/frontend/app/globals.css
grep "radius: 1rem" services/frontend/app/globals.css
grep "Hanken_Grotesk" services/frontend/app/layout.tsx
grep "Editorial Echo" services/frontend/app/layout.tsx

# Must return zero results (legacy tokens absent)
# Note: filter comment lines to avoid false positives
grep -v '^[[:space:]]*//' services/frontend/app/globals.css | grep -c "oklch"
grep -v '^[[:space:]]*//' services/frontend/app/globals.css | grep -c "font-inter"
grep -r "The Daily Discourse" services/frontend/app/ services/frontend/components/ --include="*.tsx" --include="*.ts"
grep -r "Reddit Clone" services/frontend/app/ --include="*.tsx" --include="*.ts"
grep "NavBar" services/frontend/app/layout.tsx
```
