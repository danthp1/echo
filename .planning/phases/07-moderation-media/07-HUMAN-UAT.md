---
status: partial
phase: 07-moderation-media
source: [07-VERIFICATION.md]
started: 2026-05-11T00:35:00Z
updated: 2026-05-11T00:35:00Z
---

## Current Test

[awaiting human testing]

## Tests

### 1. Image upload end-to-end
expected: POST /upload/image with a valid image file returns 200 with an image_url pointing to MinIO; the URL is reachable from the browser; the post shows the image when created with post_type=image
result: [pending]

### 2. MEDIA-02 visual display in frontend
expected: Image posts render the uploaded image in the feed and post detail view; link posts render og:title and og:image as a link preview card
result: [pending — deferred to Phase 9 Next.js UI]

## Summary

total: 2
passed: 0
issues: 0
pending: 2
skipped: 0
blocked: 0

## Gaps
