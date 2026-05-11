---
phase: 10-design-system-auth-pages
plan: "03"
subsystem: frontend/auth-pages
tags: [auth, login, register, layout, soft-precision, logo, framer-motion]
dependency_graph:
  requires:
    - services/frontend/components/ui/logo.tsx (Plan 01 — Logo component)
    - services/frontend/app/globals.css (Plan 01 — CSS tokens, --radius, --primary)
    - services/frontend/components/layout/sidebar.tsx (Plan 02 — sidebar at z-40)
    - services/frontend/lib/springs.ts (springs.modal transition)
  provides:
    - services/frontend/app/(auth)/layout.tsx (Full-screen z-50 overlay hiding sidebar)
    - services/frontend/app/(auth)/login/page.tsx (Soft Precision login card)
    - services/frontend/app/(auth)/register/page.tsx (Soft Precision register card)
  affects:
    - /login and /register routes (visual redesign)
    - Wave 0 test stubs in login.test.tsx and register.test.tsx (now resolved)
tech_stack:
  added: []
  patterns:
    - "Next.js layout nesting: z-50 overlay in (auth)/layout.tsx covers z-40 sidebar in root layout"
    - "Logo component above form (brand anchor pattern) — register page"
    - "Logo component inside card (integrated header) — login page"
    - "Framer Motion spring entry animation on card (springs.modal)"
    - "Precision blue shadow: shadow-[0px_10px_30px_rgba(0,51,255,0.04)]"
key_files:
  created:
    - services/frontend/app/(auth)/layout.tsx
  modified:
    - services/frontend/app/(auth)/login/page.tsx
    - services/frontend/app/(auth)/register/page.tsx
decisions:
  - "Auth layout is a Server Component (no 'use client') — no interactivity needed for a static overlay wrapper."
  - "Login card uses Logo inside card (integrated header pattern per UI-SPEC) vs. register page uses Logo above card (brand anchor pattern). Different layouts match the respective mocks."
  - "Register card width is max-w-[480px] (wider than login's max-w-md) to accommodate the three-field form per UI-SPEC."
metrics:
  duration: "4m"
  completed: "2026-05-11T17:18:14Z"
  tasks_completed: 3
  files_changed: 3
---

# Phase 10 Plan 03: Auth Layout + Login/Register Page Rebuild Summary

Full-screen z-50 auth overlay created to hide the sidebar on auth routes; login and register pages rebuilt with Soft Precision card styling ("Editorial Echo" / "Join the Echo" branding, Logo component, precision blue shadow) while preserving all existing form logic verbatim.

## Tasks Completed

| # | Task | Commit | Files |
|---|------|--------|-------|
| 1 | Create auth layout (z-50 sidebar-free overlay) | 3b97664 | app/(auth)/layout.tsx |
| 2 | Rebuild login page JSX (preserve form logic) | 533514f | app/(auth)/login/page.tsx |
| 3 | Rebuild register page JSX (preserve form logic) | 595e937 | app/(auth)/register/page.tsx |

## What Was Built

### Auth Layout (`app/(auth)/layout.tsx`)

Server Component (no `'use client'`). Creates a `fixed inset-0 z-50 bg-background overflow-y-auto` overlay that:
- Covers the entire viewport including the sidebar at `z-40`
- Prevents the sidebar from showing through via `bg-background`
- Allows scrolling on small screens via `overflow-y-auto`
- Delegates centering to each child page's `min-h-screen flex items-center justify-center`

### Login Page (`app/(auth)/login/page.tsx`)

Rebuilt `LoginPage` default export with Soft Precision card design:
- **Card**: `max-w-md`, `rounded-[var(--radius)]` (16px), `p-8 md:p-12`, `shadow-[0px_10px_30px_rgba(0,51,255,0.04)]`
- **Header inside card**: `<Logo>` SVG + "Editorial Echo" (`text-headline font-display text-primary`) + "Soft Precision News" subtext (`text-label-caps`)
- **Separator** between header and form
- **Form** wrapped in `<Suspense>` (required for `useSearchParams` in `LoginForm`)
- **Footer**: "Create Account" link (`text-primary hover:underline font-medium`) pointing to `/register`
- **Removed**: "The Daily Discourse" masthead, outer `bg-background` (layout provides it), `rounded-[var(--radius-lg)]`
- **All form logic preserved verbatim**: `loginSchema`, `useForm`, `onSubmit` with BFF `fetch('/api/auth/login')`, open-redirect validation (`rawFrom.startsWith('/') && !rawFrom.includes('://')`), `router.push()`, `register('email')`, `register('password')`, error display, `isPending`, `aria-invalid`, `aria-busy`

### Register Page (`app/(auth)/register/page.tsx`)

Rebuilt `RegisterPage` return statement with Soft Precision card design:
- **Brand anchor above card**: `<Logo>` + "Soft Precision News" (`text-label-caps`, `mb-10`)
- **Card**: `max-w-[480px]`, `rounded-[var(--radius)]` (16px), `p-8 md:p-12`, precision blue shadow
- **Card header**: "Join the Echo" (`text-headline font-display`) + "Create an account to start curating your news." (`text-body text-muted-foreground`)
- **Fields**: Username, Email Address, Password — labels as `text-label-caps`, password hint "Must be at least 8 characters long."
- **Footer**: Separator `my-8`, "Sign in" link (`text-primary hover:underline font-medium`) pointing to `/login`
- **Removed**: "The Daily Discourse" masthead, "Create Your Account" masthead heading, outer `bg-background`, `rounded-[var(--radius-lg)]`
- **All form logic preserved verbatim**: `registerSchema`, `useForm`, `onSubmit` with BFF `fetch('/api/auth/register')`, all `register()` bindings, `isPending`, `serverError`, `aria-invalid`, `aria-busy`

## Verification Results

All plan verification checks passed:

1. `test -f app/(auth)/layout.tsx` — PASS
2. `grep -q "fixed inset-0 z-50" app/(auth)/layout.tsx` — PASS
3. `grep -q "Editorial Echo" app/(auth)/login/page.tsx` — PASS
4. `grep -q "Join the Echo" app/(auth)/register/page.tsx` — PASS
5. `grep -q "loginSchema" app/(auth)/login/page.tsx` — PASS (form logic preserved)
6. `grep -q "registerSchema" app/(auth)/register/page.tsx` — PASS (form logic preserved)
7. TypeScript check via `tsc --noEmit` (main repo node_modules) — PASS (no errors)

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None. All `placeholder` attributes are standard HTML input hint text (intentional UX). No hardcoded empty data sources, no TODO/FIXME, no components wired to nothing.

## Threat Flags

No new threat surface introduced. The auth pages continue to call the same pre-existing `/api/auth/login` and `/api/auth/register` BFF endpoints. The open-redirect mitigation (T-10-05) in `LoginForm`'s `rawFrom` validation is preserved verbatim.

## Self-Check: PASSED

Files verified:
- `/Users/I570118/Downloads/Reddit Clone/.claude/worktrees/agent-a866836e/services/frontend/app/(auth)/layout.tsx` — FOUND
- `/Users/I570118/Downloads/Reddit Clone/.claude/worktrees/agent-a866836e/services/frontend/app/(auth)/login/page.tsx` — FOUND
- `/Users/I570118/Downloads/Reddit Clone/.claude/worktrees/agent-a866836e/services/frontend/app/(auth)/register/page.tsx` — FOUND

Commits verified:
- `3b97664` — feat(10-03): create auth layout overlay (z-50 covers sidebar)
- `533514f` — feat(10-03): rebuild login page with Soft Precision card and Editorial Echo branding
- `595e937` — feat(10-03): rebuild register page with brand anchor and Join the Echo heading
