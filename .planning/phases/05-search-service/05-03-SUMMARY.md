---
phase: "05"
plan: "03"
subsystem: search-service
tags: [search, kafka-consumer, grpc-handlers, elasticsearch, wave-3]
dependency_graph:
  requires:
    - services/search/internal/indexer/indexer.go (from Plan 02)
    - services/search/internal/indexer/setup.go (from Plan 02)
    - services/search/internal/config/config.go (from Plan 01)
    - gen/go/search/v1 (from Plan 01)
  provides:
    - services/search/internal/consumer/consumer.go (Kafka event consumer)
    - services/search/internal/service/search_service.go (Search + Autocomplete gRPC handlers)
    - services/search/cmd/server/main.go (service entrypoint)
    - Complete search service binary (compilable, ready for Docker)
  affects:
    - services/search/go.mod (added kafka-go, grpc, grpc-gateway, validator)
    - services/search/go.sum (updated)
tech_stack:
  added:
    - github.com/segmentio/kafka-go v0.4.51 (consumer)
    - google.golang.org/grpc v1.81.0 (gRPC server)
    - github.com/grpc-ecosystem/grpc-gateway/v2 v2.29.0 (HTTP/JSON proxy)
    - github.com/go-playground/validator/v10 v10.30.2 (input validation)
  patterns:
    - FetchMessage/CommitMessages pattern for at-least-once Kafka consumption
    - Failed ES writes do not advance offset (retry on redelivery)
    - bytes.NewReader wrapping for ES v9 TypedClient Raw() calls (io.Reader required)
    - EnsureIndices called before consumer start (dynamic:false mapping guarantee)
    - dual-goroutine service entrypoint (consumer + gRPC server, HTTP gateway blocks main)
    - json.Marshal(map[string]any{}) for ES query construction (prevents injection)
    - size clamp + query length validation (DoS mitigation)
key_files:
  created:
    - services/search/internal/consumer/consumer.go
    - services/search/internal/service/search_service.go
    - services/search/cmd/server/main.go
  modified:
    - services/search/go.mod (new direct dependencies: kafka-go, grpc, grpc-gateway, validator)
    - services/search/go.sum (updated checksums)
decisions:
  - ES v9 TypedClient Raw() requires io.Reader (bytes.NewReader); same fix as Plan 02 indexer
  - Search is a public endpoint (no X-User-ID header matcher needed in gwmux config)
  - EnsureIndices is called synchronously before consumer goroutine starts to prevent dynamic mapping
metrics:
  duration: "3 min"
  completed: "2026-05-09T20:24:36Z"
  tasks_completed: 2
  files_changed: 5
---

# Phase 05 Plan 03: Kafka Consumer + Search Handlers + main.go Summary

Complete search service implementation: Kafka consumer with FetchMessage/CommitMessages routing four event types to ES indexer; Search and Autocomplete gRPC handlers with multi_match, community_id filter, bool_prefix autocomplete, size clamping, and query validation; main.go wiring with EnsureIndices-before-consumer ordering.

## Tasks Completed

| Task | Name | Commit | Key Files |
|------|------|--------|-----------|
| 1 | Kafka consumer with FetchMessage/CommitMessages and event routing | 64542cb | services/search/internal/consumer/consumer.go, go.mod, go.sum |
| 2 | Search + Autocomplete handlers + main.go wiring | ed64934 | services/search/internal/service/search_service.go, services/search/cmd/server/main.go, go.mod, go.sum |

## Verification Results

1. `cd services/search && go build ./...` — PASS (full service binary compiles)
2. `grep -c "FetchMessage" consumer/consumer.go` — 2 (FetchMessage used correctly)
3. `grep -c "ReadMessage" consumer/consumer.go` — 1 (only in comment "NOT ReadMessage", not in code)
4. `grep -c "EnsureIndices" cmd/server/main.go` — 1 (PASS)
5. `grep -c "bool_prefix" service/search_service.go` — 1 (PASS)
6. `go test ./internal/... -count=1` — PASS (all test packages: consumer, indexer, service)

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed ES v9 TypedClient Raw() expecting io.Reader not []byte**
- **Found during:** Task 2 (go build ./internal/service/... failed)
- **Issue:** The plan's service code passed `[]byte` directly to `.Raw()` but the go-elasticsearch v9 TypedClient API requires `io.Reader`. Affected: all three `s.es.Search().Index(...).Raw(queryBytes)` call sites in search_service.go
- **Fix:** Added `"bytes"` import and wrapped all `queryBytes` with `bytes.NewReader(queryBytes)` in search_service.go
- **Files modified:** services/search/internal/service/search_service.go
- **Commit:** ed64934
- **Note:** Same pattern fixed in Plan 02 for indexer.go — consistent fix across all ES Raw() callers

## Known Stubs

None — all search handlers are fully wired to Elasticsearch. Consumer routes all four event types. No hardcoded placeholder values or t.Skip() stubs remain in implementation files.

Note: The Wave 0 test stubs in consumer_test.go, indexer_test.go, and search_service_test.go still contain `t.Skip("Wave 0 stub")` calls. These are tracked from Plan 01 — they are intentional test placeholders that will be replaced with real assertions in Plan 04.

## Threat Flags

| Flag | File | Description |
|------|------|-------------|
| threat_flag: es-query-injection mitigated | services/search/internal/service/search_service.go | User-supplied query strings are passed through `json.Marshal(map[string]any{...})` which properly escapes special characters. No string interpolation into raw ES JSON. |
| threat_flag: dos-prevention mitigated | services/search/internal/service/search_service.go | size parameter clamped to max 50; query length validated max 200 chars via validator struct tag. |

T-05-06 (ES query injection), T-05-07 (DoS via size), T-05-08 (Kafka retry storm) all mitigated per threat model. T-05-09 (public search endpoint) accepted per design.

## Self-Check: PASSED

| Item | Status |
|------|--------|
| services/search/internal/consumer/consumer.go | FOUND |
| services/search/internal/service/search_service.go | FOUND |
| services/search/cmd/server/main.go | FOUND |
| Commit 64542cb | FOUND |
| Commit ed64934 | FOUND |
| go build ./... exits 0 | PASS |
| All test packages pass | PASS |
