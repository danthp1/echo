---
phase: 05-search-service
reviewed: 2026-05-09T00:00:00Z
depth: standard
files_reviewed: 19
files_reviewed_list:
  - gen/go/search/v1/search.pb.go
  - gen/go/search/v1/search.pb.gw.go
  - gen/go/search/v1/search_grpc.pb.go
  - proto/search/v1/search.proto
  - services/posts/internal/service/communities_service.go
  - services/posts/internal/service/posts_service.go
  - services/search/cmd/server/main.go
  - services/search/go.mod
  - services/search/go.sum
  - services/search/internal/config/config.go
  - services/search/internal/consumer/consumer.go
  - services/search/internal/consumer/consumer_test.go
  - services/search/internal/consumer/export_test.go
  - services/search/internal/indexer/indexer.go
  - services/search/internal/indexer/indexer_test.go
  - services/search/internal/indexer/setup.go
  - services/search/internal/service/export_test.go
  - services/search/internal/service/search_service.go
  - services/search/internal/service/search_service_test.go
findings:
  critical: 3
  warning: 7
  info: 3
  total: 13
status: issues_found
---

# Phase 05: Code Review Report

**Reviewed:** 2026-05-09T00:00:00Z
**Depth:** standard
**Files Reviewed:** 19
**Status:** issues_found

## Summary

The search service implements Elasticsearch indexing via Kafka consumption and exposes gRPC + grpc-gateway HTTP endpoints. The overall structure is sound — the interface-based consumer/indexer split, explicit ES index setup before consumer start, and idempotent upsert semantics are all correct decisions.

However there are three blockers: the `http.Server` has no read/write timeouts (a well-known denial-of-service vector), the `Indexer` reads `ES_ADDR` from the environment a second time instead of using the already-parsed `config.Config` value (a config-split that will bite in production if only `config.Load()` is invoked at startup), and path-segment injection into Elasticsearch URLs is unvalidated, allowing crafted IDs to hit unintended ES endpoints. Seven warnings cover missing HTTP client timeouts on the ES client, silent `json.Marshal` error ignoring, fragile `strings.Contains` for the "not_found" check, the hard-coded `time.Sleep` in main, missing graceful shutdown, and the `DeletePost` ES HTTP 200-only success check. Three info items flag dead code and magic numbers.

---

## Critical Issues

### CR-01: HTTP server has no read/write timeouts — denial-of-service vector

**File:** `services/search/cmd/server/main.go:104`
**Issue:** The `http.Server` is created with only `Addr` and `Handler` set. Without `ReadTimeout`, `WriteTimeout`, and `IdleTimeout`, a client that opens a connection and sends headers slowly (Slowloris) or holds a response open can exhaust goroutines and file descriptors. This is classified as a blocker because the HTTP endpoint is directly reachable (port 8080) and no upstream timeout is configured for it in the reviewed code.

**Fix:**
```go
httpServer := &http.Server{
    Addr:         httpAddr,
    Handler:      gwmux,
    ReadTimeout:  10 * time.Second,
    WriteTimeout: 30 * time.Second,
    IdleTimeout:  120 * time.Second,
}
```

---

### CR-02: `Indexer.New` and `EnsureIndices` re-read `ES_ADDR` from environment instead of using `config.Config`

**File:** `services/search/internal/indexer/indexer.go:30-38` and `services/search/internal/indexer/setup.go:63-66`
**Issue:** Both `indexer.New` and `EnsureIndices` call `os.Getenv("ES_ADDR")` directly, defaulting to `"http://elasticsearch:9200"` when the variable is absent. `config.Load()` in `main.go` already resolves `ES_ADDR` with a different default (`"http://localhost:9200"`). This split means:

1. The two defaults are **inconsistent**: `config.go` defaults to `localhost:9200`, while the indexer defaults to `elasticsearch:9200`. In a local dev run without the env var set, `config.Load()` returns `localhost:9200` but the indexer silently contacts the Docker-compose hostname — a configuration lie that is hard to diagnose.
2. The `config.Config` value is not threaded through to `indexer.New`, so setting `ES_ADDR` via `config.Load` has no effect on write operations if someone later patches config loading to use a vault/secret store rather than raw `os.Getenv`.

**Fix:** Pass `cfg.ESAddr` explicitly:
```go
// indexer/indexer.go
func New(es *elasticsearch.TypedClient, esAddr string, logger *zap.Logger) *Indexer {
    return &Indexer{es: es, esAddr: esAddr, http: &http.Client{Timeout: 10 * time.Second}, logger: logger}
}

// indexer/setup.go
func EnsureIndices(ctx context.Context, es *elasticsearch.TypedClient, esAddr string, logger *zap.Logger) error { ... }

// main.go
if err := indexer.EnsureIndices(ctx, esClient, cfg.ESAddr, logger); err != nil { ... }
idx := indexer.New(esClient, cfg.ESAddr, logger)
```

Similarly, `service.NewSearchServer` has the same flaw (`services/search/internal/service/search_service.go:35-38`); it must also accept `esAddr` as a parameter.

---

### CR-03: Unsanitized document IDs injected into Elasticsearch URL paths — path traversal / endpoint confusion

**File:** `services/search/internal/indexer/indexer.go:79,99,118,142`
**Issue:** `postID` and `communityID` values received from Kafka events are interpolated directly into HTTP paths:

```go
idx.esRequest(ctx, http.MethodPut, "/posts/_doc/"+postID, data)
idx.esRequest(ctx, http.MethodPost, "/posts/_update/"+postID, data)
idx.esRequest(ctx, http.MethodDelete, "/posts/_doc/"+postID, nil)
idx.esRequest(ctx, http.MethodPut, "/communities/_doc/"+communityID, data)
```

If a crafted event carries `postID = "../_cat/indices"` or `postID = "abc/_delete_by_query"`, the resulting URL is `http://elasticsearch:9200/posts/_doc/../_cat/indices`, which Elasticsearch may resolve as a different endpoint. While the attack vector requires controlling a Kafka message (reducing severity if the broker is internal-only), the Kafka topic `posts.events` is produced by the posts service running in the same cluster — an SSRF or insider threat model where a compromised posts service can direct arbitrary ES HTTP calls from the search service.

**Fix:** Validate that IDs are non-empty and contain only URL-safe characters (alphanumeric, hyphen, underscore) before use in URL construction. Alternatively, use `url.PathEscape`:

```go
import "net/url"

func (idx *Indexer) UpsertPost(ctx context.Context, postID, communityID, authorID, title, body string) error {
    if postID == "" {
        return fmt.Errorf("UpsertPost: postID must not be empty")
    }
    path := "/posts/_doc/" + url.PathEscape(postID)
    ...
}
```

Apply the same to `UpdatePost`, `DeletePost`, and `UpsertCommunity`.

---

## Warnings

### WR-01: `http.Client` used for all ES calls has no timeout

**File:** `services/search/internal/indexer/indexer.go:38` and `services/search/internal/service/search_service.go:43`
**Issue:** Both `Indexer` and `SearchServer` create `&http.Client{}` with no `Timeout`. A hung or slow Elasticsearch node will block a goroutine indefinitely, eventually causing all consumer goroutines or gRPC handler goroutines to pile up.
**Fix:**
```go
http: &http.Client{Timeout: 10 * time.Second},
```

---

### WR-02: `json.Marshal` errors silently ignored in indexer and query builders

**File:** `services/search/internal/indexer/indexer.go:78,98,140` and `services/search/internal/service/search_service.go:210,226,242`
**Issue:** All six `json.Marshal` calls use the blank identifier `data, _ := json.Marshal(doc)`. While `json.Marshal` rarely fails on `map[string]any` with string/primitive values, this pattern silently sends an empty body to Elasticsearch on any unexpected failure, causing a confusing 400/500 response rather than a clear local error.
**Fix:**
```go
data, err := json.Marshal(doc)
if err != nil {
    return fmt.Errorf("marshalling document: %w", err)
}
```
For query builders that return `[]byte`, return `([]byte, error)` and propagate.

---

### WR-03: `strings.Contains(string(respBody), "not_found")` is fragile

**File:** `services/search/internal/indexer/indexer.go:103,122`
**Issue:** The `UpdatePost` and `DeletePost` methods check for "not_found" by substring-matching the raw response body. Elasticsearch 8.x returns `{"result":"not_found"}` for `_update` on a missing doc and `{"_id":"...","result":"not_found"}` for `_delete`. However, this substring match will also trigger if any field value in the document itself contains the string "not_found" (e.g., a user named "not_found"). The correct check is to inspect `resp.StatusCode == 404`.

The 404 path for `_update` is actually status 404, so the `http.StatusNotFound` check on line 103 already covers it correctly — the `strings.Contains` branch is redundant and dangerous.

**Fix:** Remove the `strings.Contains` checks and rely solely on the HTTP status code:
```go
if status == http.StatusNotFound {
    idx.logger.Warn("post not found for update, skipping", zap.String("post_id", postID))
    return nil
}
```

---

### WR-04: `DeletePost` only accepts HTTP 200 as success — misses HTTP 200 variants

**File:** `services/search/internal/indexer/indexer.go:126`
**Issue:** After removing the `not_found` string check (see WR-03), the current success condition is `status != http.StatusOK`. Elasticsearch DELETE `/_doc/:id` returns **200 OK** when the document was found and deleted. However, if the document was present but the shard is under heavy load, ES can return **202 Accepted**. More importantly, the response is `{"result":"deleted"}` on 200. The current code correctly handles 200 and 404. The edge case is that HTTP 202 would be treated as an error. This is a low-probability issue but worth guarding:

**Fix:**
```go
if status == http.StatusOK || status == http.StatusAccepted || status == http.StatusNotFound {
    return nil
}
return fmt.Errorf("ES delete post %s: HTTP %d: %s", postID, status, respBody)
```

---

### WR-05: `time.Sleep(100 * time.Millisecond)` between gRPC server start and gateway dial is unreliable

**File:** `services/search/cmd/server/main.go:79`
**Issue:** A fixed 100ms sleep is used to "give gRPC a moment to bind before gateway dials." This is a race: on a loaded host or slow CI machine the gRPC listener may not yet be ready. `grpc.NewClient` (the lazy-dial API) does not fail immediately — the dial is deferred — so the sleep achieves nothing in practice with `grpc.NewClient`. If `grpc.Dial` (eager) were used instead, the race would be observable. The sleep adds startup latency with no correctness guarantee.

**Fix:** Remove the sleep. `grpc.NewClient` returns immediately without connecting; the connection is established lazily on the first RPC call. No sleep is needed.

---

### WR-06: No graceful shutdown — in-flight ES writes and Kafka commits are lost on SIGTERM

**File:** `services/search/cmd/server/main.go:27-113`
**Issue:** The `main` function does not listen for OS signals (`SIGTERM`, `SIGINT`). On container stop, the process receives SIGTERM and exits immediately, which:
1. Aborts any in-progress Kafka message processing — the offset was not committed, so the message is redelivered after restart (acceptable for idempotent upserts, but the ES write may have already completed).
2. Drops any in-flight HTTP connections to the gRPC-gateway without a graceful drain.

In a Kubernetes rolling-update scenario this causes visible errors to clients during pod termination.

**Fix:** Add signal handling that calls `grpcServer.GracefulStop()` and `httpServer.Shutdown(ctx)`:
```go
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
<-quit
cancel() // stop Kafka consumer
grpcServer.GracefulStop()
shutCtx, shutCancel := context.WithTimeout(context.Background(), 15*time.Second)
defer shutCancel()
_ = httpServer.Shutdown(shutCtx)
```

---

### WR-07: `Autocomplete` silently truncates prefix at 100 bytes — may split a multi-byte UTF-8 character

**File:** `services/search/internal/service/search_service.go:133-135`
**Issue:** `prefix = prefix[:100]` truncates by byte index, not rune boundary. If the 100th byte is in the middle of a multi-byte UTF-8 sequence (e.g., a Japanese or Arabic character), the resulting string contains an invalid UTF-8 sequence. This string is then JSON-serialised and sent to Elasticsearch, which may reject it with a 400 or corrupt the query.

**Fix:** Use `[]rune` slicing or `utf8.RuneCountInString`:
```go
if utf8.RuneCountInString(prefix) > 100 {
    runes := []rune(prefix)
    prefix = string(runes[:100])
}
```

---

## Info

### IN-01: `es *elasticsearch.TypedClient` field retained in `Indexer` and `SearchServer` but never used

**File:** `services/search/internal/indexer/indexer.go:22` and `services/search/internal/service/search_service.go:26`
**Issue:** Both structs carry a `es *elasticsearch.TypedClient` field (with comments saying "retained for API compatibility / future typed queries") but every actual operation bypasses it in favour of `net/http`. The dead field increases memory usage per instance and confuses readers about which code path is active.
**Fix:** Remove the `es` field (and the `elasticsearch` import in those files) or document with a concrete TODO referencing the issue/ticket that will reintroduce it.

---

### IN-02: Magic number `10e6` (10 MB) for Kafka `MaxBytes` undocumented

**File:** `services/search/internal/consumer/consumer.go:43`
**Issue:** `MaxBytes: 10e6` silently limits the maximum message fetch size to 10 MB. If a post body ever exceeds this (unlikely but possible), the message is silently dropped at the Kafka level. The value should be a named constant with a comment.
**Fix:**
```go
const kafkaMaxMessageBytes = 10 * 1024 * 1024 // 10 MiB — must exceed max post body size
...
MaxBytes: kafkaMaxMessageBytes,
```

---

### IN-03: `EnsureIndices` accepts `*elasticsearch.TypedClient` parameter it never uses

**File:** `services/search/internal/indexer/setup.go:61`
**Issue:** The `es *elasticsearch.TypedClient` parameter in `EnsureIndices` is accepted but never referenced inside the function (the comment says "kept for future use"). This generates a lint warning and misleads callers about what the function does.
**Fix:** Remove the parameter until it is actually needed, or add `_ = es` with a comment citing the specific future use.

---

_Reviewed: 2026-05-09T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
