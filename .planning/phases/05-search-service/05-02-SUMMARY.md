---
phase: "05"
plan: "02"
subsystem: search-service
tags: [search, elasticsearch, indexer, docker, wave-2]
dependency_graph:
  requires:
    - services/search/go.mod (from Plan 01)
    - services/search/internal/config/config.go (from Plan 01)
    - go.work (search module registered)
  provides:
    - services/search/internal/indexer/setup.go (EnsureIndices)
    - services/search/internal/indexer/indexer.go (Indexer CRUD)
    - services/search/Dockerfile
    - docker-compose.yml search-service block
    - Makefile search targets
  affects:
    - go.work.sum (new ES + zap transitive deps)
    - services/search/go.mod (added go-elasticsearch/v9 and zap)
    - services/search/go.sum (new)
    - docker-compose.yml
    - Makefile
tech_stack:
  added:
    - github.com/elastic/go-elasticsearch/v9 v9.4.0 (search go.mod)
    - go.uber.org/zap v1.28.0 (search go.mod)
  patterns:
    - Elasticsearch TypedClient with io.Reader for Raw() API calls
    - dynamic:false index mappings to prevent field type inference
    - keyword type for ID/slug fields enabling exact-match filtering
    - search_as_you_type for full-text + autocomplete fields
    - idempotent index existence check before creation
    - 404-tolerant DeletePost and UpdatePost operations
    - multi-stage Dockerfile with workspace-aware module copy pattern
key_files:
  created:
    - services/search/internal/indexer/setup.go
    - services/search/internal/indexer/indexer.go
    - services/search/Dockerfile
  modified:
    - services/search/go.mod (added ES + zap dependencies)
    - services/search/go.sum (new)
    - go.work.sum (transitive deps added)
    - docker-compose.yml (search-service block added)
    - Makefile (search targets + PHONY update)
decisions:
  - ES v9 TypedClient Raw() method requires io.Reader not []byte; used bytes.NewReader wrapping
  - dynamic:false on both indices prevents Elasticsearch from inferring community_id as text type (would break exact-match filtering)
  - Dockerfile mirrors posts service workspace-aware COPY pattern for consistent multi-stage build behavior
metrics:
  duration: "4 min"
  completed: "2026-05-09T20:18:48Z"
  tasks_completed: 2
  files_changed: 7
---

# Phase 05 Plan 02: ES Indexer + Docker Infrastructure Summary

Elasticsearch indexer package with explicit dynamic:false mappings and CRUD operations (EnsureIndices, UpsertPost, UpdatePost, DeletePost, UpsertCommunity); search service Dockerfile, Docker Compose entry, and Makefile targets.

## Tasks Completed

| Task | Name | Commit | Key Files |
|------|------|--------|-----------|
| 1 | ES index setup + indexer write operations | 1acf480 | services/search/internal/indexer/setup.go, indexer.go, go.mod, go.sum |
| 2 | Dockerfile + Docker Compose + Makefile targets | 5ca4379 | services/search/Dockerfile, docker-compose.yml, Makefile |

## Verification Results

1. `cd services/search && go build ./internal/indexer/...` — PASS
2. `docker compose config --quiet` — PASS (valid YAML)
3. `grep -q "search-service" docker-compose.yml` — PASS
4. `grep -q "build-search" Makefile` — PASS
5. Dockerfile contains workspace-aware COPY for auth + posts + search go.mod files — PASS

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed ES v9 TypedClient Raw() expecting io.Reader not []byte**
- **Found during:** Task 1 (go build ./internal/indexer/... failed)
- **Issue:** The plan's code passed `[]byte` to `.Raw()` but the go-elasticsearch v9 TypedClient API requires `io.Reader`. Affected: `es.Index().Raw()`, `es.Update().Raw()`, `es.Indices.Create().Raw()`
- **Fix:** Wrapped all `[]byte` values with `bytes.NewReader()` (indexer.go) and `bytes.NewBufferString()` (setup.go); added `"bytes"` import to both files
- **Files modified:** services/search/internal/indexer/indexer.go, services/search/internal/indexer/setup.go
- **Commit:** 1acf480

## Known Stubs

None — all indexer operations are fully wired to the Elasticsearch TypedClient. No hardcoded placeholder values.

## Threat Flags

| Flag | File | Description |
|------|------|-------------|
| threat_flag: new-network-endpoint | docker-compose.yml | Port 50053 (gRPC) and 8083 (HTTP) exposed for search-service; /api/search route added to Traefik. Dev-only, no auth middleware applied (consistent with other services at this phase). |

These are expected new surfaces for the search service. Auth middleware will be applied in Phase 8 (Kubernetes + Traefik IngressRoute) per the project plan.

## Self-Check: PASSED

| Item | Status |
|------|--------|
| services/search/internal/indexer/setup.go | FOUND |
| services/search/internal/indexer/indexer.go | FOUND |
| services/search/Dockerfile | FOUND |
| search-service in docker-compose.yml | FOUND |
| build-search in Makefile | FOUND |
| Commit 1acf480 | FOUND |
| Commit 5ca4379 | FOUND |
