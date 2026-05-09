---
phase: "05"
plan: "04"
subsystem: search-service
tags: [search, unit-tests, docker, elasticsearch, kafka-consumer, wave-4]
dependency_graph:
  requires:
    - services/search/internal/consumer/consumer.go (from Plan 03)
    - services/search/internal/service/search_service.go (from Plan 03)
    - services/search/internal/indexer/indexer.go (from Plan 02)
    - services/search/internal/indexer/setup.go (from Plan 02)
    - services/search/Dockerfile (from Plan 02)
  provides:
    - services/search/internal/consumer/consumer_test.go (6 routing tests)
    - services/search/internal/consumer/export_test.go (processMessage exposed)
    - services/search/internal/service/search_service_test.go (6 query builder tests)
    - services/search/internal/service/export_test.go (query builder functions exposed)
    - services/search/internal/indexer/indexer_test.go (1 constructor test)
    - All Wave 0 t.Skip() stubs replaced with real assertions
    - Docker image builds and runs healthy with ES 8.x compatibility fix
  affects:
    - services/search/internal/consumer/consumer.go (IndexerInterface added)
    - services/search/internal/indexer/indexer.go (plain http for ES 8.x compat)
    - services/search/internal/indexer/setup.go (plain http for ES 8.x compat)
    - services/search/internal/service/search_service.go (plain http for ES 8.x compat)
    - services/search/go.mod (testify v1.11.1 added)
    - services/auth/go.mod, services/posts/go.mod (direct deps promoted by go work sync)
tech_stack:
  added:
    - github.com/stretchr/testify v1.11.1 (search module tests)
  patterns:
    - export_test.go pattern for exposing unexported functions/methods for testing
    - IndexerInterface in consumer package enabling mock injection
    - testify/mock for consumer routing tests with interface-based mocking
    - plain net/http for Elasticsearch operations (workaround for v9 client ES 8.x incompatibility)
    - ES_ADDR env var for base URL resolution in both indexer and search service
key_files:
  created:
    - services/search/internal/consumer/export_test.go
    - services/search/internal/service/export_test.go
  modified:
    - services/search/internal/consumer/consumer.go (IndexerInterface + field type change)
    - services/search/internal/consumer/consumer_test.go (Wave 0 stubs replaced with 6 real tests)
    - services/search/internal/service/search_service_test.go (Wave 0 stubs replaced with 6 real tests)
    - services/search/internal/indexer/indexer_test.go (Wave 0 stub replaced with constructor test)
    - services/search/internal/indexer/indexer.go (rewritten for ES 8.x compat)
    - services/search/internal/indexer/setup.go (rewritten for ES 8.x compat)
    - services/search/internal/service/search_service.go (rewritten for ES 8.x compat)
    - services/search/go.mod (testify added)
decisions:
  - export_test.go pattern used to expose unexported functions without breaking encapsulation
  - IndexerInterface added to consumer package enabling mock injection in tests
  - Plain net/http replaces TypedClient for all ES write/read operations due to v9 client sending incompatible headers against ES 8.x
  - ES_ADDR env var provides base URL for both indexer and search service (consistent with Docker Compose config)
metrics:
  duration: "18 min"
  completed: "2026-05-09T20:44:56Z"
  tasks_completed: 2
  files_changed: 12
---

# Phase 05 Plan 04: Unit Tests + Docker Build Verification Summary

Unit tests for all search service packages (consumer routing, query builders, indexer constructor); Docker build and E2E smoke verified; ES 8.x TypedClient incompatibility fixed using plain net/http throughout.

## Tasks Completed

| Task | Name | Commit | Key Files |
|------|------|--------|-----------|
| 1 | Unit tests for consumer event routing and search query builders | 9ce7801 | consumer.go (IndexerInterface), consumer_test.go, export_test.go (x2), search_service_test.go, indexer_test.go |
| 2 | Docker build verification + E2E smoke (with ES 8.x compat fix) | 99fbb68 | indexer.go, setup.go, search_service.go (all rewritten for plain http) |

## Verification Results

1. `go test ./services/search/internal/... -count=1` — PASS (13 tests: 6 consumer + 6 service + 1 indexer)
2. `docker compose build search-service` — PASS (exits 0)
3. `docker compose up -d search-service` — container starts healthy
4. `curl -sf http://localhost:8083/healthz` — returns "ok"
5. `curl -sf "http://localhost:8083/api/search?query=test&type=posts&page=1&size=10"` — returns `{"posts":[],"communities":[],"total":"0"}`
6. `curl -sf "http://localhost:8083/api/search/autocomplete?prefix=test"` — returns `{"communities":[]}`
7. `curl -sf http://localhost:9200/_cat/indices` — shows `posts` and `communities` indices (green)

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] go-elasticsearch v9 TypedClient sends ES 8.x-incompatible headers**
- **Found during:** Task 2 (Docker service started but exited with code 1)
- **Issue:** The go-elasticsearch v9 TypedClient hardcodes `Content-Type: application/vnd.elasticsearch+json;compatible-with=9` and `Accept: application/vnd.elasticsearch+json;compatible-with=9` headers on all requests. Elasticsearch 8.19.x rejects these — it only accepts `compatible-with=7` or `compatible-with=8`. This caused `EnsureIndices` to fail with "media_type_header_exception" and the service to exit on startup.
- **Fix:** Rewrote `indexer.go`, `setup.go`, and `search_service.go` to use plain `net/http` with `Content-Type: application/json` headers, which ES 8.x accepts without restriction. The `*elasticsearch.TypedClient` field is retained on structs for API compatibility but not used for HTTP requests.
- **Root cause:** The CLAUDE.md stack recommendation lists `go-elasticsearch/v9` client against `elasticsearch:8.19.15` — the v9 client documentation states backward compatibility with ES 8.x but this compatibility only applies to the API methods, not the version negotiation headers introduced in v9. The plain `application/json` content-type is the correct workaround.
- **Files modified:** services/search/internal/indexer/indexer.go, services/search/internal/indexer/setup.go, services/search/internal/service/search_service.go
- **Commit:** 99fbb68

**2. [Rule 1 - Bug] `Indices.Exists().Do()` returns "status code: 400" error for missing index (404)**
- **Found during:** Task 2 investigation (initial fix attempt)
- **Issue:** The TypedClient `Indices.Exists` API maps a 404 response to a "status code: 400" error instead of returning `false, nil`. This is an underlying client behavior bug.
- **Fix:** Superseded by the broader fix in Deviation 1 (plain net/http replaces all TypedClient calls, including the Exists check which now uses a plain GET request). The 404 response is handled correctly with plain HTTP.
- **Commit:** 99fbb68 (same fix)

## Known Stubs

None — all Wave 0 `t.Skip()` stubs in consumer_test.go, indexer_test.go, and search_service_test.go have been replaced with real assertions. No placeholder values in any implementation files.

## Threat Flags

None — no new network endpoints, auth paths, or schema changes introduced. All changes are test files and a refactor of existing ES client calls from TypedClient to plain net/http. The security surface is unchanged from Plans 02 and 03.

## Self-Check: PASSED

| Item | Status |
|------|--------|
| services/search/internal/consumer/consumer_test.go (contains TestProcessMessage) | FOUND |
| services/search/internal/consumer/export_test.go | FOUND |
| services/search/internal/service/search_service_test.go (contains TestBuildPostsQuery) | FOUND |
| services/search/internal/service/export_test.go | FOUND |
| services/search/internal/indexer/indexer_test.go (contains TestNewIndexer) | FOUND |
| services/search/internal/consumer/consumer.go (contains IndexerInterface) | FOUND |
| All 13 tests pass (go test ./services/search/internal/...) | PASS |
| docker compose build search-service exits 0 | PASS |
| healthz returns "ok" | PASS |
| /api/search returns JSON with posts field | PASS |
| /api/search/autocomplete returns JSON with communities field | PASS |
| Commit 9ce7801 | FOUND |
| Commit 99fbb68 | FOUND |
