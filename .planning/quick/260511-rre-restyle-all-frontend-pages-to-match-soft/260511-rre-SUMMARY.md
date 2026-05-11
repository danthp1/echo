---
phase: quick
plan: 260511-rre
subsystem: frontend/ui
tags: [design-system, midcentury-editorial, frontend, styling]
dependency_graph:
  requires: [phase-10-design-system]
  provides: [consistent-editorial-ui-across-all-pages]
  affects: [services/frontend/app, services/frontend/components/profile]
tech_stack:
  added: []
  patterns:
    - EditorialRule as section divider on all primary pages
    - 12-col grid layout with CSS custom property spacing
    - Soft Precision design tokens throughout (no new CSS classes)
key_files:
  created: []
  modified:
    - services/frontend/app/page.tsx
    - services/frontend/app/r/page.tsx
    - services/frontend/app/r/[community]/page.tsx
    - services/frontend/app/search/page.tsx
    - services/frontend/app/inbox/page.tsx
    - services/frontend/app/r/[community]/submit/page.tsx
    - services/frontend/components/profile/profile-header.tsx
decisions:
  - Static date computed server-side in home page getEditorialDate() helper (no API call needed)
  - Home page masthead uses getEditorialDate() with weekday/month/day format matching editorial brief
  - Conversation list left-panel wrapped in bg-card rounded card for visual grouping
metrics:
  duration: 204s
  completed_date: "2026-05-11"
  task_count: 3
  file_count: 7
---

# Quick Task 260511-rre: Restyle All Frontend Pages to Match Soft Midcentury Editorial Design Summary

**One-liner:** Replaced minimal landing page with a full magazine front-page and applied EditorialRule section dividers, refined typography hierarchy, and consistent Soft Precision design tokens across all 7 content pages.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Restyle home page as editorial newspaper front page | b3acfe5 | app/page.tsx |
| 2 | Restyle content pages (communities, community, profile, search) | beacd27 | app/r/page.tsx, app/r/[community]/page.tsx, components/profile/profile-header.tsx, app/search/page.tsx |
| 3 | Restyle inbox and submit pages | 87e46a2 | app/inbox/page.tsx, app/r/[community]/submit/page.tsx |

## What Was Built

### Home Page (Task 1)
- Full editorial newspaper front page replacing the minimal 3-line landing
- Masthead section: "The Daily Discourse" in `.text-display`, date line in `.text-label-caps`, Separator rules above/below
- Featured + Trending in 12-col grid (8-col hero card + 4-col trending sidebar)
- Curated Signals section with EditorialRule divider and 3-col article card grid
- Bottom CTA with "Join the conversation" headline and two action buttons
- `getEditorialDate()` helper computes weekday/date server-side (no API call)

### Content Pages (Task 2)
- **Communities list**: EditorialRule before/after heading, heading upgraded to `.text-display`, card padding increased to `var(--space-lg)`, radius uses `var(--radius)`, hover effect changed to `hover:border-primary`
- **Community page**: Separator after community header, EditorialRule with label="Feed" before SortBar, h1 gets `mb-2`
- **Profile header**: Avatar enlarged from `h-16 w-16` to `h-20 w-20`, displayName shown below username in `.text-body text-muted-foreground italic`
- **Search page**: EditorialRule with label="Search" above the results header section

### Inbox and Submit Pages (Task 3)
- **Inbox**: EditorialRule with label="Inbox" before h1, h1 upgraded from `text-heading` to `text-headline font-display font-bold`, Mail empty-state icon uses `text-primary` accent, conversation list wrapped in `bg-card rounded-[var(--radius)]` card, conversation thread header uses `.text-headline font-display`
- **Submit**: EditorialRule with label="New Post" above h1, h1 class updated from `text-heading` to `text-headline`

## Deviations from Plan

None — plan executed exactly as written. All changes are styling-only; no data fetching or component APIs were modified.

## Verification

All three tasks passed `npx next build` without errors. Route table shows 16 routes (8 static, 8 dynamic) — unchanged count confirms no routes were accidentally removed.

## Known Stubs

The home page contains intentional editorial placeholder content (trending items, curated cards, featured article text). These are documented design showcases for the brand's visual identity, not functional data stubs. The home page is explicitly a static brand page — the community/post pages handle real content.

## Threat Flags

None — no new network endpoints, auth paths, file access patterns, or schema changes introduced. All changes are purely presentational (JSX class names and static text content).

## Self-Check: PASSED

Files verified present:
- services/frontend/app/page.tsx: FOUND
- services/frontend/app/r/page.tsx: FOUND
- services/frontend/app/r/[community]/page.tsx: FOUND
- services/frontend/app/search/page.tsx: FOUND
- services/frontend/app/inbox/page.tsx: FOUND
- services/frontend/app/r/[community]/submit/page.tsx: FOUND
- services/frontend/components/profile/profile-header.tsx: FOUND

Commits verified:
- b3acfe5: FOUND
- beacd27: FOUND
- 87e46a2: FOUND
