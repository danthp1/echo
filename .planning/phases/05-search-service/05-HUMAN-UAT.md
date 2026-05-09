---
status: partial
phase: 05-search-service
source: [05-VERIFICATION.md]
started: 2026-05-09T22:30:00Z
updated: 2026-05-09T22:30:00Z
---

## Current Test

[awaiting human testing]

## Tests

### 1. Post appears in search results after creation
expected: After creating a post via the API, searching for keywords from the post title/body returns that post in results (SRCH-01, SRCH-04)
result: [pending]

### 2. Deleted post disappears from search results
expected: After deleting a post via the API, it no longer appears in search results (SRCH-04)
result: [pending]

### 3. Community search and autocomplete with real indexed data
expected: Searching for a community name returns matching communities; autocomplete on partial community name returns suggestions (SRCH-02, SRCH-05)
result: [pending]

### 4. Community-scoped search excludes posts from other communities at runtime
expected: Searching with a community_id filter only returns posts from that community, not posts from other communities (SRCH-03)
result: [pending]

## Summary

total: 4
passed: 0
issues: 0
pending: 4
skipped: 0
blocked: 0

## Gaps
