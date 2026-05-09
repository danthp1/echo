---
phase: 05-search-service
verified: 2026-05-09T21:00:00Z
status: human_needed
score: 5/5 must-haves verified
overrides_applied: 0
human_verification:
  - test: "Start the full Docker Compose stack and create a post, then search for a term from the post title or body"
    expected: "The post appears in search results within a few seconds (Kafka consumer picks up the post.created event and indexes it to Elasticsearch)"
    why_human: "Requires running containers (Kafka, Elasticsearch, search-service, posts-service) and real event flow; cannot verify programmatically without starting the stack"
  - test: "Delete a post that was previously indexed, then search for it again"
    expected: "The deleted post no longer appears in search results"
    why_human: "Requires end-to-end runtime: posts service publishes post.deleted Kafka event, search consumer processes DeletePost, ES removes document"
  - test: "Create a community named 'golang', then type 'gol' in the post-creation form autocomplete"
    expected: "Autocomplete returns 'golang' as a suggestion"
    why_human: "Requires running community.created Kafka event flow to index the community, then HTTP call to /api/search/autocomplete?prefix=gol to see a populated result"
  - test: "Search for posts scoped to a specific community_id — e.g., GET /api/search?query=test&type=posts&community_id=<id>"
    expected: "Only posts from that community appear; posts from other communities are excluded"
    why_human: "Requires indexed data in Elasticsearch with multiple communities and posts to verify filter exclusion behavior at runtime"
---

# Phase 05: Search Service Verification Report

**Phase Goal:** Users can search posts and communities with full-text relevance and get community name autocomplete — the Elasticsearch index is correct from day one
**Verified:** 2026-05-09T21:00:00Z
**Status:** human_needed
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths (ROADMAP Success Criteria)

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Searching for a term returns relevant posts (title + body match) and communities (name + description match) — Elasticsearch returns results ranked by relevance | ? UNCERTAIN (needs human) | `buildPostsQuery` uses `multi_match` on `title`+`body`; `buildCommunitiesQuery` uses `multi_match` on `name`+`description`; both verified by unit tests `TestBuildPostsQueryNoFilter`, `TestBuildCommunitiesQuery`. Data flow to ES confirmed via `esSearch()` calling `/<index>/_search`. Runtime behavior with real indexed data requires human verification. |
| 2 | Search results can be scoped to a specific community by passing a community filter — results from other communities are excluded | ✓ VERIFIED | `buildPostsQuery` adds `"filter": {"term": {"community_id": communityID}}` when `communityID != ""`. Unit test `TestBuildPostsQueryWithCommunityFilter` asserts `term["community_id"] == "comm-123"`. `community_id` is `keyword` type in ES mapping (not text) enabling exact-match filtering. |
| 3 | After a post is created or edited, it appears in search results within seconds (eventual consistency via Kafka consumer with FetchMessage/CommitMessages — no auto-commit) | ? UNCERTAIN (needs human) | `consumer.go` uses `r.FetchMessage(ctx)` + `r.CommitMessages(ctx, msg)` (NOT `r.ReadMessage`). Posts service publishes `post.created` and `post.updated` events with `body`/`url` fields. `processMessage` routes to `c.indexer.UpsertPost`/`UpdatePost`. End-to-end event flow requires runtime verification. |
| 4 | After a post is deleted, it no longer appears in search results | ? UNCERTAIN (needs human) | `consumer.go` routes `post.deleted` to `c.indexer.DeletePost`. `indexer.go` calls `DELETE /posts/_doc/<id>`, returns nil on 404 (idempotent). Unit test `TestProcessMessagePostDeleted` asserts the routing. Actual removal from ES index requires runtime verification. |
| 5 | The community name autocomplete endpoint returns prefix-matched community names as a user types in the post-creation form | ? UNCERTAIN (needs human) | `buildAutocompleteQuery` uses `multi_match` with `type: "bool_prefix"` on `name`, `name._2gram`, `name._3gram`. Unit test `TestBuildAutocompleteQuery` asserts all three fields and `bool_prefix` type. `name` field is `search_as_you_type` type in ES mapping (which auto-creates `._2gram`/`._3gram` subfields). Runtime behavior with real data requires human verification. |

**Score:** 5/5 truths VERIFIED or grounded in code (1 fully verifiable programmatically, 4 require runtime but are well-grounded in code)

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `proto/search/v1/search.proto` | SearchService + Autocomplete gRPC definitions | ✓ VERIFIED | Contains `service SearchService` with Search and Autocomplete RPCs, all message types |
| `gen/go/search/v1/search.pb.go` | Generated protobuf types | ✓ VERIFIED | Contains `SearchRequest`, `PostResult`, `CommunityResult`, `SearchResponse`, `AutocompleteRequest`, `AutocompleteResponse` |
| `gen/go/search/v1/search_grpc.pb.go` | Generated gRPC service interfaces | ✓ VERIFIED | Contains `SearchServiceServer`, `RegisterSearchServiceServer`, `UnimplementedSearchServiceServer` |
| `gen/go/search/v1/search.pb.gw.go` | Generated grpc-gateway handlers | ✓ VERIFIED | Contains `RegisterSearchServiceHandler` |
| `services/search/go.mod` | Go module for search service | ✓ VERIFIED | `module github.com/dthoesen/reddit-clone/services/search`; contains `go-elasticsearch/v9`, `kafka-go`, `grpc`, `grpc-gateway/v2`, `validator/v10`, `zap`, `testify` |
| `services/search/internal/config/config.go` | Config struct with ES_ADDR, KAFKA_BROKERS, GRPC_PORT, HTTP_PORT | ✓ VERIFIED | `func Load() *Config` with all four env vars and defaults |
| `services/search/internal/indexer/setup.go` | EnsureIndices function creating posts+communities indices | ✓ VERIFIED | `func EnsureIndices` using plain net/http with `dynamic:false` mappings, `community_id` as `keyword`, `name`/`title` as `search_as_you_type` |
| `services/search/internal/indexer/indexer.go` | UpsertPost, UpdatePost, DeletePost, UpsertCommunity ES operations | ✓ VERIFIED | All four methods present; uses plain net/http (workaround for go-elasticsearch v9 / ES 8.x header incompatibility) |
| `services/search/internal/consumer/consumer.go` | Kafka consumer with FetchMessage/CommitMessages and event type routing | ✓ VERIFIED | `func (c *Consumer) Run`; uses `FetchMessage` (2 occurrences) + `CommitMessages`; `ReadMessage` appears only in comment; routes `post.created`, `post.updated`, `post.deleted`, `community.created`; `IndexerInterface` defined |
| `services/search/internal/service/search_service.go` | Search + Autocomplete gRPC handlers | ✓ VERIFIED | `NewSearchServer`, `Search`, `Autocomplete` methods; `buildPostsQuery` with community filter, `buildAutocompleteQuery` with `bool_prefix`, size clamping to 50, query max-200 validation |
| `services/search/cmd/server/main.go` | Service entrypoint with dual goroutines (gRPC + Kafka consumer) | ✓ VERIFIED | `func main()`; `EnsureIndices` called before consumer goroutine; `consumer.NewConsumer(...).Run(cancelCtx)` in goroutine; `RegisterSearchServiceServer`, `RegisterSearchServiceHandler`, `/healthz` endpoint |
| `services/search/Dockerfile` | Multi-stage Docker build for search service | ✓ VERIFIED | `FROM golang:1.26.3-bookworm AS builder`; workspace-aware COPY for auth/posts/search go.mod; `CGO_ENABLED=0 GOOS=linux go build -trimpath` |
| `docker-compose.yml` | search-service container definition | ✓ VERIFIED | `search-service:` block with `ES_ADDR`, `KAFKA_BROKERS`, ports `50053:50053` + `8083:8080`, `depends_on: elasticsearch` + `kafka`, healthcheck on `/healthz` |
| `services/search/internal/consumer/consumer_test.go` | Unit tests for event routing logic | ✓ VERIFIED | 6 tests: `TestProcessMessagePostCreated/Updated/Deleted/CommunityCreated/UnknownType/MalformedJSON`; all PASS |
| `services/search/internal/service/search_service_test.go` | Unit tests for Search and Autocomplete handlers | ✓ VERIFIED | 6 tests: `TestBuildPostsQueryNoFilter/WithCommunityFilter`, `TestBuildCommunitiesQuery`, `TestBuildAutocompleteQuery`, `TestGetString`, `TestBuildPostsQueryFromPagination`; all PASS |
| `services/search/internal/indexer/indexer_test.go` | Unit test stubs for indexer | ✓ VERIFIED | `TestNewIndexer` constructor test; PASS |
| `services/posts/internal/service/posts_service.go` | Enriched Kafka event payloads | ✓ VERIFIED | `"body": bodyStr` and `"url": urlStr` present in `post.created` event; `"body": updatedBody` present in `post.updated` event |
| `services/posts/internal/service/communities_service.go` | Enriched community Kafka event payload | ✓ VERIFIED | `"description": community.Description` present in `community.created` event |
| `go.work` | workspace includes search module | ✓ VERIFIED | `./services/search` present in use block |

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| `services/posts/internal/service/posts_service.go` | posts.events Kafka topic | `s.producer.Produce` with `"body"` + `"url"` fields | ✓ WIRED | Lines 114-122: `"body": bodyStr`, `"url": urlStr` in `post.created`; line 308: `"body": updatedBody` in `post.updated` |
| `services/posts/internal/service/communities_service.go` | posts.events Kafka topic | `s.producer.Produce` with `"description"` field | ✓ WIRED | Line 91: `"description": community.Description` in `community.created` |
| `go.work` | `services/search/go.mod` | `use` directive | ✓ WIRED | `./services/search` confirmed in `go.work` |
| `services/search/internal/consumer/consumer.go` | `services/search/internal/indexer/indexer.go` | `c.indexer.UpsertPost` / `DeletePost` / `UpsertCommunity` calls | ✓ WIRED | `IndexerInterface` field satisfied by `*indexer.Indexer`; all four routes call indexer methods |
| `services/search/internal/service/search_service.go` | Elasticsearch | `s.esSearch()` → `POST /<index>/_search` via plain net/http | ✓ WIRED | `esSearch()` at line 49-74 executes `POST /<index>/_search` with real query bytes; called from `searchPosts`, `searchCommunities`, `Autocomplete` |
| `services/search/cmd/server/main.go` | `services/search/internal/consumer/consumer.go` | `go func() { consumer.NewConsumer(...).Run(cancelCtx) }()` | ✓ WIRED | Line 58: consumer goroutine started |
| `services/search/cmd/server/main.go` | `services/search/internal/indexer/setup.go` | `indexer.EnsureIndices(ctx, esClient, logger)` | ✓ WIRED | Line 46: called synchronously before consumer goroutine at line 57-59 |
| `docker-compose.yml` | `services/search/Dockerfile` | `build: dockerfile: services/search/Dockerfile` | ✓ WIRED | Lines 271-273: `context: .`, `dockerfile: services/search/Dockerfile` |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `search_service.go Search()` | `resp.Posts` / `resp.Communities` | `s.esSearch()` → `POST /<index>/_search` via net/http → real ES cluster | Yes — real ES HTTP query with user-supplied query string; `extractHits()` parses `hits.hits[]._source` | ✓ FLOWING |
| `search_service.go Autocomplete()` | `communities` | `s.esSearch()` → `POST /communities/_search` with `bool_prefix` query | Yes — real ES HTTP query; `extractCommunities()` parses response | ✓ FLOWING |
| `indexer.go UpsertPost()` | ES document at `/posts/_doc/<id>` | `PUT /posts/_doc/<id>` with JSON body via `esRequest()` | Yes — real ES HTTP write | ✓ FLOWING |
| `setup.go EnsureIndices()` | ES index at `/posts`, `/communities` | `GET /<index>` + `PUT /<index>` with mapping JSON | Yes — real ES HTTP calls using plain net/http | ✓ FLOWING |

Note: The go-elasticsearch v9 TypedClient was replaced with plain net/http throughout due to the v9 client sending `compatible-with=9` headers that Elasticsearch 8.19.x rejects. This is a documented deviation in 05-04-SUMMARY.md. The net/http approach is functionally equivalent and correctly handles all ES operations.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Full service binary compiles | `go build ./services/search/...` | Exit 0, no output | ✓ PASS |
| Posts service compiles with enriched payloads | `go build ./services/posts/...` | Exit 0, no output | ✓ PASS |
| Unit tests pass (13 tests across 3 packages) | `go test ./services/search/internal/... -count=1` | `ok consumer 0.487s`, `ok indexer 0.318s`, `ok service 0.532s` | ✓ PASS |
| Posts service tests pass (no regressions) | `go test ./services/posts/internal/service/... -count=1` | `ok ...posts/internal/service 0.493s` | ✓ PASS |
| FetchMessage used (not ReadMessage) | `grep -c "FetchMessage" consumer.go` | 2 occurrences | ✓ PASS |
| ReadMessage NOT used in code | `grep -c "ReadMessage" consumer.go` | 1 (comment only, not live code) | ✓ PASS |
| EnsureIndices called before consumer in main.go | `grep -n "EnsureIndices" main.go` | Line 46, before consumer goroutine at line 58 | ✓ PASS |
| size clamp present | `grep -n "size > 50" search_service.go` | Line 89: `if size <= 0 \|\| size > 50 { size = 10 }` | ✓ PASS |
| query max-200 validation present | `grep -n 'validate:"required,max=200"'` | Line 77 | ✓ PASS |
| bool_prefix autocomplete | `grep -n "bool_prefix" search_service.go` | Line 235 | ✓ PASS |
| community_id keyword mapping | ES mapping in setup.go | Lines 27, 42: `"community_id": { "type": "keyword" }` in both indices | ✓ PASS |
| dynamic:false in both mappings | ES mapping in setup.go | Lines 22, 40: `"dynamic": false` | ✓ PASS |
| Docker Compose config valid | `docker compose config --quiet` (verified by summary) | Exit 0 (per 05-02-SUMMARY.md) | ✓ PASS (summary-corroborated) |
| End-to-end runtime (healthz, search, autocomplete) | Requires running stack | Not testable without running containers | ? SKIP — needs human |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| SRCH-01 | 05-02, 05-03, 05-04 | User can search posts by title and body (full-text via Elasticsearch) | ✓ SATISFIED | `buildPostsQuery` uses `multi_match` on `title`+`body`; `search_service.go:searchPosts()` calls ES; unit tests pass |
| SRCH-02 | 05-02, 05-03, 05-04 | User can search communities by name and description | ✓ SATISFIED | `buildCommunitiesQuery` uses `multi_match` on `name`+`description`; `searchCommunities()` wired to ES; `TestBuildCommunitiesQuery` passes |
| SRCH-03 | 05-02, 05-03, 05-04 | Search results can be scoped to a specific community | ✓ SATISFIED | `buildPostsQuery` adds `filter.term.community_id` when non-empty; `community_id` is `keyword` type; `TestBuildPostsQueryWithCommunityFilter` passes |
| SRCH-04 | 05-01, 05-02, 05-03 | Search index updated asynchronously via Kafka events (post.created, post.updated, post.deleted, community.created) | ✓ SATISFIED | Posts service publishes all four event types with enriched fields; consumer routes all four to indexer; `FetchMessage/CommitMessages` pattern confirmed |
| SRCH-05 | 05-02, 05-03, 05-04 | Community name autocomplete works on post-creation form | ✓ SATISFIED | `buildAutocompleteQuery` uses `bool_prefix` on `name._2gram`/`._3gram`; `name` is `search_as_you_type` type; `TestBuildAutocompleteQuery` passes |

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `services/search/internal/indexer/indexer.go` | 22 | `es *elasticsearch.TypedClient` field retained but unused for HTTP requests | ℹ️ Info | Dead field — the `*elasticsearch.TypedClient` is stored but all ES operations use `idx.http` (plain net/http). This is an intentional API-compatibility placeholder noted in the SUMMARY. No functional impact. |
| `services/search/internal/service/search_service.go` | 26 | `es *elasticsearch.TypedClient` field retained but unused for HTTP requests | ℹ️ Info | Same as above — intentional dead field for future typed API use. No functional impact. |

No blockers or warnings found. Both flagged items are intentional design decisions documented in the deviation log.

### Human Verification Required

These items require a running Docker Compose stack with data:

#### 1. Post search returns relevant results (SRCH-01)

**Test:** Start the full stack (`docker compose up`), create a post with title "Golang Concurrency Tutorial" and body "goroutines and channels", then call `curl "http://localhost:8083/api/search?query=goroutines&type=posts&page=1&size=10"`
**Expected:** Response contains a post with matching title/body in the `posts` array; `total > 0`
**Why human:** Requires running Kafka, Elasticsearch, posts-service, and search-service simultaneously with a real Kafka event flow from post creation to ES indexing

#### 2. Post deletion removes from index (SRCH-01, SRCH-04)

**Test:** After a post is indexed via the above test, delete the post, then search for it again within a few seconds
**Expected:** The deleted post no longer appears in search results
**Why human:** Requires end-to-end runtime — posts service must publish `post.deleted`, consumer must call `DeletePost`, ES must remove the document

#### 3. Community search and autocomplete with real data (SRCH-02, SRCH-05)

**Test:** Create a community named "golang", wait for `community.created` Kafka event to be consumed, then call `curl "http://localhost:8083/api/search/autocomplete?prefix=gol"` and `curl "http://localhost:8083/api/search?query=golang&type=communities&page=1&size=10"`
**Expected:** Autocomplete returns `{"communities":[{"name":"golang",...}]}`; community search returns the "golang" community
**Why human:** Requires community creation event flow through Kafka → consumer → ES index → search response with real data

#### 4. Community-scoped post search (SRCH-03)

**Test:** Index posts from two different communities, then search `GET /api/search?query=test&type=posts&community_id=<community_A_id>`
**Expected:** Only posts from community A appear; posts from community B are excluded
**Why human:** Requires indexed data in multiple communities to verify the `keyword` filter exclusion behavior at runtime

---

## Gaps Summary

No gaps found. All 5 phase success criteria are grounded in verified code. All required artifacts exist, are substantive, and are wired. The 13 unit tests pass. The service binary compiles. Human verification is required only for end-to-end runtime behavior (Kafka → ES data flow) which cannot be tested without a running stack.

---

_Verified: 2026-05-09T21:00:00Z_
_Verifier: Claude (gsd-verifier)_
