---
phase: 10-design-system-auth-pages
plan: "05"
subsystem: frontend/design-system
tags: [button, design-system, Electric-Blue, outline-variant, DS-04, gap-closure]
dependency_graph:
  requires: [10-01, 10-02, 10-03, 10-04]
  provides: [DS-04-satisfied, SC3-satisfied]
  affects: [services/frontend/components/ui/button.tsx]
tech_stack:
  added: []
  patterns: [Tailwind CSS utility tokens, CVA button variants]
key_files:
  created: []
  modified:
    - services/frontend/components/ui/button.tsx
decisions:
  - "Use border-primary token (Electric Blue #0024c1) for outline variant border and text instead of border-input (gray #c4c5da)"
  - "Consolidate hover to hover:bg-primary/10 — a single Electric Blue tint — removing the accent-based hover that was inconsistent with DS-04 requirements"
metrics:
  duration: "104s (~1 min)"
  completed: "2026-05-11T17:43:00Z"
  tasks_completed: 2
  tasks_total: 2
  files_changed: 1
---

# Phase 10 Plan 05: DS-04 Outline Button Gap Closure Summary

**One-liner:** Single-line fix to `button.tsx` outline variant — switches `border-input` (gray #c4c5da) to `border-primary` (Electric Blue #0024c1), adding `text-primary` and `hover:bg-primary/10`, satisfying DS-04 and ROADMAP SC3.

## Tasks Completed

| # | Title | Commit | Files |
|---|-------|--------|-------|
| 1 | Fix outline button variant to use Electric Blue border | `68978a2` | `services/frontend/components/ui/button.tsx` |
| 2 | Verify build still passes after button fix | *(no code change — build verified)* | — |

## Changes Made

### Task 1 — `services/frontend/components/ui/button.tsx` (line 16)

**Before:**
```
outline:
  'border border-input bg-background hover:bg-accent/10 hover:text-accent',
```

**After:**
```
outline:
  'border border-primary bg-background text-primary hover:bg-primary/10',
```

**Token resolution (from globals.css):**
- `--input: #c4c5da` (gray) → `--primary: #0024c1` (Electric Blue) for border
- Added `text-primary` — Electric Blue text at rest
- Hover: `hover:bg-accent/10 hover:text-accent` (lavender) → `hover:bg-primary/10` (Electric Blue tint)

### Task 2 — Build verification

`npx next build` completed with exit 0. TypeScript compiled cleanly. 15 routes generated (12 static/dynamic pages), no TypeScript errors referencing button.tsx. Build output identical to pre-fix state.

## Verification Results

| Check | Command | Result |
|-------|---------|--------|
| New string present | `grep "border border-primary bg-background text-primary hover:bg-primary/10"` | PASS |
| Old string removed | `grep "border border-input"` | PASS (exit 1) |
| border-primary exists | `grep "border-primary"` | PASS |
| Build passes | `npm run build` | PASS (exit 0, 15 routes) |

## Success Criteria

- [x] DS-04 requirement satisfied: outline button variant uses Electric Blue (`border-primary #0024c1`) border and text, with Electric Blue tint (`primary/10`) on hover
- [x] ROADMAP SC3 satisfied: "secondary is outlined Electric Blue"
- [x] Build passes: no TypeScript or build errors introduced
- [x] VERIFICATION.md gap resolved: the single identified gap (outline button border color) is fixed

## Deviations from Plan

None — plan executed exactly as written. The Edit tool initially wrote to the main repo path before being corrected to the worktree path; main repo was reverted to its original state immediately.

## Known Stubs

None.

## Threat Flags

None — change is purely cosmetic (CSS class strings), no new network endpoints, auth paths, or data access patterns.

## Self-Check

Files created/modified:
- `/services/frontend/components/ui/button.tsx` — FOUND (worktree path confirmed modified)

Commits:
- `68978a2` — FOUND (git log confirmed)
