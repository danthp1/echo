---
phase: 07-moderation-media
plan: "04"
subsystem: posts-service
tags: [ogp, kafka-consumer, ssrf-protection, link-preview, async-processing]
dependency_graph:
  requires: ["07-01"]
  provides: ["MEDIA-03"]
  affects: ["services/posts"]
tech_stack:
  added: []
  patterns:
    - "Kafka consumer with FetchMessage/CommitMessages (at-least-once, commit-on-failure)"
    - "SSRF IP blocklist via DNS pre-resolution before HTTP fetch"
    - "golang.org/x/net/html tokenizer for OGP meta tag extraction"
    - "Interface-based dependency injection (PostUpdater) for testability"
key_files:
  created:
    - services/posts/internal/ogp/scraper.go
    - services/posts/internal/ogp/consumer.go
  modified:
    - services/posts/internal/service/posts_service.go
    - services/posts/cmd/server/main.go
decisions:
  - "OGP consumer commits Kafka offset even on scrape failure (leave og_title/og_image NULL rather than block consumer)"
  - "SSRF protection resolves hostname to IPs before HTTP fetch AND re-validates redirect targets in CheckRedirect"
  - "Consumer group ID is ogp-scraper-posts (distinct from search-service-posts for independent offset tracking)"
  - "PostUpdater interface defined in ogp package for mock-friendly testing"
metrics:
  duration: "~2 minutes"
  completed_date: "2026-05-10"
  tasks_completed: 2
  tasks_total: 2
---

# Phase 7 Plan 04: OGP Link Preview Consumer Summary

OGP Kafka consumer with SSRF-protected HTML scraper — reads post.created events, filters for link posts, fetches og:title and og:image metadata, and persists results via UpdateOGP.

## What Was Built

### Task 1: OGP Scraper and Kafka Consumer (commit e68c0c8)

**`services/posts/internal/ogp/scraper.go`**

- `Scrape(ctx, rawURL)` function that validates URL scheme (http/https only), resolves hostname to IP addresses via DNS, checks each resolved IP against the RFC1918 + localhost SSRF blocklist before making any HTTP request
- SSRF blocklist (T-7-04): `127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `::1/128`, `fc00::/7`
- `CheckRedirect` function re-validates redirect targets against the same blocklist to prevent redirect-based SSRF
- `parseOGTags` extracts `og:title` and `og:image` from HTML `<meta>` tags using `golang.org/x/net/html` tokenizer
- Body limited to 512 KB; request timeout 10 seconds; `User-Agent: reddit-clone-ogp-scraper/1.0`

**`services/posts/internal/ogp/consumer.go`**

- `Consumer` struct with `PostUpdater` interface for dependency injection
- `NewConsumer(brokers, postRepo, logger)` constructor
- `Run(ctx)` starts Kafka reader with `GroupID: "ogp-scraper-posts"` on `posts.events` topic
- `processMessage` filters for `type == "post.created"`, then checks `post_type == "link"`; non-link posts silently skipped
- On `processMessage` error: logs error but commits offset to avoid blocking consumer (og fields remain NULL)
- On `UpdateOGP` success: logs og_title for observability

### Task 2: post_type Field and Consumer Wiring (commit 16cafc1)

**`services/posts/internal/service/posts_service.go`**

- Extended `post.created` Kafka event payload with `"post_type": post.PostType` field
- Without this field the OGP consumer could not distinguish link posts from text/image posts

**`services/posts/cmd/server/main.go`**

- Added `ogp` package import
- After `profilesSvc` initialization: `ogpConsumer := ogp.NewConsumer(strings.Split(cfg.KafkaBrokers, ","), postRepo, logger.Named("ogp"))`
- Goroutine launch: `go ogpConsumer.Run(ctx)`
- `postRepo` satisfies `ogp.PostUpdater` interface implicitly (has `UpdateOGP` method from Plan 01)

## Verification

- `go build ./...` exits 0 (full posts service compiles)
- `grep -c "ogp-scraper-posts" consumer.go` returns 2 (config + log)
- `grep -c "127.0.0.0/8" scraper.go` returns 1
- `grep -c '"post_type"' posts_service.go` returns 1
- `grep -c "ogp.NewConsumer" main.go` returns 1

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None — all ogp package functions are fully implemented. The pre-existing stub tests in `consumer_test.go` (which call `t.Fatal("not implemented")`) are intentional placeholders for a future wave; they are tracked in the test file and not a result of this plan's work.

## Threat Flags

| Flag | File | Description |
|------|------|-------------|
| threat_flag: ssrf_mitigation | services/posts/internal/ogp/scraper.go | T-7-04 SSRF blocklist implemented: DNS pre-resolution + RFC1918 IP check + redirect validation. All planned mitigations applied. |

## Self-Check: PASSED

| Check | Result |
|-------|--------|
| services/posts/internal/ogp/scraper.go exists | FOUND |
| services/posts/internal/ogp/consumer.go exists | FOUND |
| Commit e68c0c8 (task 1) exists | FOUND |
| Commit 16cafc1 (task 2) exists | FOUND |
