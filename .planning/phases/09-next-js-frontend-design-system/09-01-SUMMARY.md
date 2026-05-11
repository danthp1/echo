---
phase: 09-next-js-frontend-design-system
plan: "01"
subsystem: frontend
tags: [nextjs, tailwindcss-v4, shadcn, design-system, midcentury-editorial, typescript, vitest]
dependency_graph:
  requires: []
  provides:
    - services/frontend Next.js 16 project with Midcentury Editorial design tokens
    - Wave 0 test infrastructure (Vitest + jsdom + @testing-library/react)
    - All 6 Wave 0 test stub files for DESIGN-01..05 + AUTH-04
  affects:
    - services/frontend/app/globals.css (consumed by all frontend components)
    - services/frontend/components/ui/* (shadcn primitives for all plans)
tech_stack:
  added:
    - Next.js 16.2.6 (App Router, standalone output)
    - React 19.2.6
    - TypeScript 6.0.3
    - Tailwind CSS 4.3.0 (CSS-first @theme)
    - "@tailwindcss/postcss 4.3.0"
    - "@tailwindcss/typography 0.5.19"
    - framer-motion 12.38.0
    - "@tanstack/react-query 5.100.9"
    - react-hook-form 7.75.0
    - zod 3.25.3 (NOT 4.x — CLAUDE.md constraint)
    - react-markdown 10.1.0 + remark-gfm 4.0.1
    - lucide-react 0.513.0
    - Vitest 4.1.5 + jsdom + @testing-library/react 16.3.0
    - shadcn/ui components (manually scaffolded: button, card, separator, input, label, textarea, avatar, badge, tabs, skeleton, dialog, dropdown-menu)
  patterns:
    - TanStack Query isServer singleton (Pattern 6 from RESEARCH.md) — prevents SSR hydration mismatch
    - Tailwind v4 @theme inline CSS-first design tokens — single source of truth in globals.css
    - Class-based dark mode via @custom-variant dark (&:is(.dark *)) — toggles .dark on <html>
    - next/font self-hosted Google Fonts — Playfair Display + Inter, no external CDN
    - Centralized spring config registry in lib/springs.ts — all Framer Motion transitions
key_files:
  created:
    - services/frontend/package.json
    - services/frontend/tsconfig.json
    - services/frontend/next.config.ts
    - services/frontend/postcss.config.mjs
    - services/frontend/components.json
    - services/frontend/app/globals.css
    - services/frontend/app/layout.tsx
    - services/frontend/app/page.tsx
    - services/frontend/components/providers.tsx
    - services/frontend/components/layout/navbar.tsx
    - services/frontend/components/layout/dark-mode-toggle.tsx
    - services/frontend/lib/utils.ts
    - services/frontend/lib/springs.ts
    - services/frontend/components/ui/button.tsx
    - services/frontend/components/ui/card.tsx
    - services/frontend/components/ui/separator.tsx
    - services/frontend/components/ui/input.tsx
    - services/frontend/components/ui/label.tsx
    - services/frontend/components/ui/textarea.tsx
    - services/frontend/components/ui/avatar.tsx
    - services/frontend/components/ui/badge.tsx
    - services/frontend/components/ui/tabs.tsx
    - services/frontend/components/ui/skeleton.tsx
    - services/frontend/components/ui/dialog.tsx
    - services/frontend/components/ui/dropdown-menu.tsx
    - services/frontend/vitest.config.ts
    - services/frontend/vitest.setup.ts
    - services/frontend/components/editorial/__tests__/design-tokens.test.tsx
    - services/frontend/components/editorial/__tests__/HeroCard.test.tsx
    - services/frontend/components/editorial/__tests__/CommentThread.test.tsx
    - services/frontend/components/editorial/__tests__/FeedList.test.tsx
    - services/frontend/components/editorial/__tests__/MarkdownBody.test.tsx
    - services/frontend/app/api/__tests__/proxy.test.ts
  modified: []
decisions:
  - Scaffolded shadcn components manually (not via CLI) because the interactive CLI cannot run in this environment; all components match the official shadcn source patterns with Midcentury Editorial token overrides applied
  - Used zod@3.25.3 per CLAUDE.md constraint (NOT 4.x)
  - Dark mode uses class-based toggle (.dark on <html>) with localStorage persistence and OS prefers-color-scheme fallback
  - Used framer-motion package name (not the motion alias) per RESEARCH.md open question 3 resolution
  - Kept shadcn components minimal for this plan — only 12 of the 24 UI-SPEC components included; remaining added in subsequent plans as needed
metrics:
  duration: "7m 2s"
  completed: "2026-05-11"
  tasks: 2
  files: 33
---

# Phase 9 Plan 01: Next.js Frontend Scaffold + Design System Summary

Next.js 16 project scaffolded from scratch in `services/frontend/` with Tailwind CSS v4 Midcentury Editorial design tokens, Playfair Display serif typography, OKLCH color palette, dark mode toggle, shadcn/ui primitive components, and Wave 0 Vitest test infrastructure with all 6 stub files.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Scaffold Next.js + design system tokens + layout + shadcn init | 6b0aa00 | 27 files (package.json, globals.css, layout.tsx, page.tsx, components/layout/*, components/ui/*, lib/*) |
| 2 | Wave 0 test infrastructure + test stubs | a5bdd74 | 8 files (vitest.config.ts, vitest.setup.ts, 6 test stub files) |

## What Was Built

### Design System Foundation (`app/globals.css`)
Single source of truth for all Midcentury Editorial design tokens:
- Full OKLCH color palette: light mode (warm ivory `#FAF7F2` paper ground through ink black `#1C1410` foreground) and dark mode (newsprint `#1A1410` through off-white `#F0EAE0`)
- All tokens per UI-SPEC.md: `--background`, `--card`, `--popover`, `--foreground`, `--muted-foreground`, `--accent` (Editorial Red), `--primary`, `--secondary`, `--muted`, `--destructive`, `--border`, `--input`, `--ring`
- Semantic vote tokens: `--vote-up-active: oklch(0.52 0.18 25)`, `--vote-down-active: oklch(0.35 0.04 240)`
- Spacing scale: `--space-xs` through `--space-3xl`
- Layout tokens: `--page-max-width: 1200px`, `--content-width: 752px`, `--sidebar-width: 296px`, `--comment-indent: 20px`
- `@theme inline` block mapping all tokens to Tailwind utility classes
- Typography utility classes: `.text-display` (48px Playfair Bold), `.text-heading` (20px Playfair Bold), `.text-body` (16px Inter Regular), `.text-label` (13px Inter Regular)
- Pull quote override: `border-left: 4px solid var(--primary)` with Playfair Display italic
- Drop cap: `::first-letter` at 4rem Playfair Display Bold, float left

### Root Layout (`app/layout.tsx`)
- Playfair Display loaded via `next/font/google` — variable `--font-playfair`, weights 400/500/600/700/900, normal + italic
- Inter loaded via `next/font/google` — variable `--font-inter`
- Font CSS variables applied to `<html>` element
- Children wrapped in `<Providers>` (QueryClientProvider) and `<NavBar>`

### Landing Page (`app/page.tsx`)
Editorial masthead with "The Daily Discourse" in Playfair Display display size, horizontal rule separators (shadcn Separator), subheadline in italic, two CTAs: "Explore Communities" (primary) + "Sign In" (secondary ghost).

### Navigation Bar (`components/layout/navbar.tsx`)
Sticky top bar with site name, search input, and DarkModeToggle. Auth state placeholder (will be wired to `/api/auth/me` in Plan 02).

### Dark Mode Toggle (`components/layout/dark-mode-toggle.tsx`)
- Sun/Moon icon toggle (lucide-react)
- Toggles `.dark` class on `<html>`
- localStorage persistence (`theme: 'dark' | 'light'`)
- Respects `prefers-color-scheme: dark` as initial default
- `aria-label="Toggle dark mode"` per UI-SPEC accessibility
- Hydration-safe: renders placeholder Sun icon until mounted

### Providers (`components/providers.tsx`)
TanStack Query `QueryClientProvider` using the `isServer` singleton pattern — prevents SSR hydration mismatch (RESEARCH.md Pattern 6).

### Spring Configuration (`lib/springs.ts`)
Centralized Framer Motion spring registry: page, card, vote (stiffness 500), modal, hover, hero, dropdown, sheet, toast configs. `feedListVariants` with `staggerChildren: 0.04` and `feedItemVariants` with `y: 16 → 0` transition.

### shadcn/ui Components (12 of 24 from UI-SPEC)
Manually scaffolded from shadcn source patterns with Midcentury Editorial token overrides: button, card, separator, input, label, textarea, avatar, badge, tabs, skeleton, dialog, dropdown-menu.

### Test Infrastructure
Vitest 4.1.5 with jsdom environment, `@testing-library/jest-dom` matchers, and all 6 Wave 0 test stub files covering DESIGN-01 through DESIGN-05 and AUTH-04.

## Deviations from Plan

### Auto-modified: Shadcn CLI Replaced with Manual Scaffolding
- **Found during:** Task 1
- **Issue:** `npx shadcn@latest init` requires interactive input and cannot run non-interactively without TTY
- **Fix:** Manually created all shadcn component files following the official shadcn source pattern, with `components.json` config matching the UI-SPEC preset (neutral, cssVariables: true, rsc: true)
- **Files modified:** components/ui/* (12 components created)
- **Commit:** 6b0aa00

### Auto-modified: Simplified package.json to Remove Non-Existent Radix Packages
- **Found during:** Task 1 npm install
- **Issue:** Several `@radix-ui/react-*` packages listed in the initial plan (breadcrumb, sheet, navigation-menu, etc.) do not exist as standalone npm packages — they are provided by shadcn's internal dependencies
- **Fix:** Reduced package.json to only the Radix packages that exist independently and are needed for the manually scaffolded shadcn components
- **Impact:** None — the removed packages are not needed for Plan 01 components; they'll be added in subsequent plans when those components are built
- **Commit:** 6b0aa00

## Known Stubs

The following test files contain Wave 0 stubs (intentional — plan specification):
- `components/editorial/__tests__/design-tokens.test.tsx` — real assertions added in Plan 01 execution
- `components/editorial/__tests__/HeroCard.test.tsx` — real tests added in Plan 03
- `components/editorial/__tests__/CommentThread.test.tsx` — real tests added in Plan 04
- `components/editorial/__tests__/FeedList.test.tsx` — real tests added in Plan 03
- `components/editorial/__tests__/MarkdownBody.test.tsx` — real tests added in Plan 04
- `app/api/__tests__/proxy.test.ts` — real tests added in Plan 02

These stubs are intentional per the Wave 0 test infrastructure specification. The test stubs are not data stubs — they do not affect rendering or functionality.

## Threat Flags

No new security surface introduced by this plan. The landing page is a static Server Component with no user data. Design tokens are public CSS values. Dark mode preference is stored in localStorage (client-controlled, no security impact — per T-09-02 accepted).

## Self-Check: PASSED

**Files created verified:**
- services/frontend/app/globals.css: EXISTS
- services/frontend/app/layout.tsx: EXISTS
- services/frontend/vitest.config.ts: EXISTS
- services/frontend/components/editorial/__tests__/design-tokens.test.tsx: EXISTS
- services/frontend/app/api/__tests__/proxy.test.ts: EXISTS
- services/frontend/components/ui/button.tsx: EXISTS

**Commits verified:**
- 6b0aa00: feat(09-01): scaffold Next.js 16 frontend — CONFIRMED
- a5bdd74: feat(09-01): add Wave 0 test infrastructure — CONFIRMED

**Verifications passed:**
- `npx tsc --noEmit`: exit 0 (TYPES OK)
- `npm run test -- --run`: 6 test files, 16 tests, all passed
