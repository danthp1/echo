---
status: partial
phase: 11-home-feed
source: [11-VERIFICATION.md]
started: 2026-05-13T00:00:00Z
updated: 2026-05-13T00:00:00Z
---

## Current Test

[awaiting human testing]

## Tests

### 1. Home page visual layout
expected: Hero/sidebar bento grid renders with Framer Motion stagger animation, Playfair Display font on headline, image-top hero card visible
result: [pending]

### 2. Popular page live feed
expected: Popular page loads live posts from backend API (requires Docker stack running), FeedList renders with hot sort
result: [pending]

### 3. All Posts SortBar interaction
expected: SortBar buttons change the sort URL param, page re-renders with new sort order, range filter works
result: [pending]

### 4. PostCard category label color
expected: Community label (r/{name}) appears in gray (text-muted-foreground) above the headline, NOT in accent blue
result: [pending]

## Summary

total: 4
passed: 0
issues: 0
pending: 4
skipped: 0
blocked: 0

## Gaps
