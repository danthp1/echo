---
phase: 10-design-system-auth-pages
plan: "02"
subsystem: frontend/layout
tags: [sidebar, bottom-nav, fonts, navigation, layout, hanken-grotesk, playfair-display, rebrand]
dependency_graph:
  requires:
    - services/frontend/components/ui/logo.tsx (Plan 01 — Logo component)
    - services/frontend/app/globals.css (Plan 01 — CSS tokens including --sidebar-width, --bottom-nav-height)
    - services/frontend/lib/auth.ts (getCurrentUser for sidebar auth state)
    - services/frontend/components/layout/dark-mode-toggle.tsx (reused in sidebar)
  provides:
    - services/frontend/components/layout/sidebar.tsx (Fixed left sidebar navigation)
    - services/frontend/components/layout/bottom-nav.tsx (Mobile bottom navigation bar)
    - services/frontend/app/layout.tsx (Updated root layout — Hanken Grotesk, no NavBar, Editorial Echo branding)
  affects:
    - All pages (root layout change affects every route)
    - Wave 3 plans (Plans 03, 04) that build auth pages needing no-sidebar auth layout
tech_stack:
  added: []
  patterns:
    - usePathname for active route detection in client components
    - useQuery with queryKey ['auth', 'me'] for sidebar auth state
    - next/font/google Hanken_Grotesk with weight array
    - Responsive visibility control via className prop (hidden md:flex / md:hidden)
    - CSS variable offset pattern: md:pl-[var(--sidebar-width)]
key_files:
  created:
    - services/frontend/components/layout/sidebar.tsx
    - services/frontend/components/layout/bottom-nav.tsx
  modified:
    - services/frontend/app/layout.tsx
decisions:
  - "Sidebar uses 'use client' + useQuery pattern (same as NavBar) for auth state — Server Component approach would require prop drilling through layout which creates unnecessary coupling."
  - "NavLink is an internal function component (not exported) — no need to expose it; sidebar.tsx is the only consumer."
  - "Bottom nav includes 5 items (Home, Popular, All, Create, Settings) matching the plan spec — 'All' added per plan requirement even though spec table mentions only 4."
  - "Register button in guest sidebar footer labeled 'Create Account' per UI-SPEC copywriting contract."
metrics:
  duration: "2m"
  completed: "2026-05-11T17:12:36Z"
  tasks_completed: 2
  files_changed: 3
---

# Phase 10 Plan 02: Sidebar + BottomNav + Font Swap Summary

Replaced top NavBar with a fixed left Sidebar and mobile BottomNav, swapped Inter for Hanken Grotesk as the body font, and rebranded all metadata to "Editorial Echo". The sidebar is the primary navigation element for all subsequent phase work.

## Tasks Completed

| # | Task | Commit | Files |
|---|------|--------|-------|
| 1 | Create Sidebar and BottomNav components | 21061c1 | components/layout/sidebar.tsx, components/layout/bottom-nav.tsx |
| 2 | Update root layout — font swap, remove NavBar, add Sidebar+BottomNav, rebrand metadata | d5457be | app/layout.tsx |

## What Was Built

### Sidebar (`components/layout/sidebar.tsx`)

Fixed left navigation component (`position: fixed; left: 0; top: 0; h-full; w-[var(--sidebar-width)]; z-40`).

Structure (top to bottom):
- **Logo header** (border-b): `<Logo>` SVG + "Editorial Echo" text wrapped in `<Link href="/">`
- **Nav section** (flex-1, p-3): Home, Popular, All links, then `<Separator>`, Create Post, `<Separator>`, Settings, Help
- **Bottom section** (border-t): `<DarkModeToggle>` + auth state block
  - Guest: Sign In (primary button) + Create Account (outline button)
  - Authenticated: username truncated + Sign Out ghost button

Key implementation details:
- `'use client'` directive — required for `usePathname` and `useQuery`
- `NavLink` internal component uses `usePathname()` for active route detection
- Active state: `bg-accent text-primary border-l-2 border-primary font-medium`
- Inactive state: `text-foreground hover:bg-muted`
- Auth state via `useQuery({ queryKey: ['auth', 'me'], queryFn: () => getCurrentUser() })`
- Accepts `className` prop for `hidden md:flex` from root layout

### BottomNav (`components/layout/bottom-nav.tsx`)

Fixed mobile bottom navigation (`position: fixed; bottom: 0; h-[var(--bottom-nav-height)]; z-40`).

5 icon-only items: Home, Popular, All, Create (`/submit`), Settings — all with `<span className="sr-only">` for accessibility.

Key implementation details:
- `'use client'` directive — required for `usePathname`
- Active state: `text-primary`; inactive: `text-muted-foreground hover:text-foreground`
- Each item has `min-h-[44px]` touch target
- Accepts `className` prop for `md:hidden` from root layout

### Root Layout (`app/layout.tsx`)

Full replacement:
- **Fonts**: `Inter` removed, `Hanken_Grotesk` added (variable `--font-hanken`, weight `['400']`)
- **Playfair Display**: weight array trimmed from `['400', '500', '600', '700', '900']` to `['400', '700']`
- **Metadata**: title `'Editorial Echo'`, description `'Soft Precision News — a curated editorial community'`
- **HTML className**: `${playfairDisplay.variable} ${hankenGrotesk.variable}` (was `...${inter.variable}`)
- **Body structure**: NavBar removed; Sidebar + BottomNav added with responsive className; `<main>` offset by `md:pl-[var(--sidebar-width)] pb-[var(--bottom-nav-height)] md:pb-0`

## Verification Results

All plan verification checks passed:

1. `grep -q "Hanken_Grotesk" app/layout.tsx` — PASS
2. `grep -q "Editorial Echo" app/layout.tsx` — PASS
3. `grep -c "Inter" app/layout.tsx` returns 0 — PASS
4. `grep -c "NavBar" app/layout.tsx` returns 0 — PASS
5. `grep -q "export function Sidebar" components/layout/sidebar.tsx` — PASS
6. `grep -q "export function BottomNav" components/layout/bottom-nav.tsx` — PASS

TypeScript check: `tsc --noEmit` from main repo shows only pre-existing test stub error (`sidebar.test.tsx: Cannot find module '../sidebar'`) which is the Wave 0 failing gate created in Plan 01 — this resolves when the merge lands on main. No new type errors introduced.

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None — all components render real data or functional guest state. No placeholder text, hardcoded empty values, or wired-to-nothing components.

## Self-Check: PASSED

Files verified:
- `services/frontend/components/layout/sidebar.tsx` — FOUND (21061c1)
- `services/frontend/components/layout/bottom-nav.tsx` — FOUND (21061c1)
- `services/frontend/app/layout.tsx` — FOUND (d5457be)

Commits verified:
- `21061c1` — feat(10-02): create Sidebar and BottomNav layout components
- `d5457be` — feat(10-02): swap fonts, remove NavBar, add Sidebar+BottomNav, rebrand to Editorial Echo
