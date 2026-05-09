# Phase 5: Search Service - Research

**Researched:** 2026-05-09
**Domain:** Go microservice — Elasticsearch 8.19, kafka-go consumer, gRPC + grpc-gateway, full-text search + autocomplete
**Confidence:** HIGH

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| SRCH-01 | User can search posts by title and body (full-text via Elasticsearch) | posts index with `multi_match` on title + body fields; verified ES 8.19 `search_as_you_type` or standard `text` field approach |
| SRCH-02 | User can search communities by name and description | communities index with `multi_match` on name + description fields |
| SRCH-03 | Search results can be scoped to a specific community | `bool` query with `filter` clause on `community_id` keyword field |
| SRCH-04 | Search index updated asynchronously via Kafka events (post.created, post.updated, post.deleted, community.created) | kafka-go `FetchMessage`/`CommitMessages` consumer on `posts.events` + `comment.created` topics; event payload enrichment needed |
| SRCH-05 | Community name autocomplete on post-creation form | ES `search_as_you_type` field on communities index name field; prefix query pattern |
</phase_requirements>

---

## Summary

Phase 5 introduces a brand-new `search-service` Go microservice — a clean greenfield service with its own Go module, Docker Compose entry, and dedicated Elasticsearch indices. Unlike Phase 4 which extended the existing posts binary, Phase 5 creates a new binary (`services/search/`) that runs two concurrent goroutines: a gRPC/HTTP server (search queries) and a Kafka consumer loop (index maintenance).

The dominant technical concerns are: (1) correctly defining Elasticsearch index mappings before the first document write — `dynamic: false` prevents field proliferation and ES guessing wrong types; (2) the Kafka event topology mismatch — the current producer emits `posts.events` topic for post + community events, but the `post.created` payload does NOT include `body` or `url`, and `community.created` does NOT include `description`. The search service needs these fields for meaningful full-text indexing. The producer payloads must be enriched, or the search consumer must enrich via gRPC call to the posts service; (3) autocomplete uses ES `search_as_you_type` field type on the community `name` field — not the completion suggester (which requires a separate suggest API call).

The service is a new Go module (`services/search/go.mod`) requiring two new dependencies: `github.com/elastic/go-elasticsearch/v9` and the existing `github.com/segmentio/kafka-go` (already in the workspace). All other scaffolding patterns (config, Dockerfile, `main.go` two-listener pattern, healthz, EventProducer-style reuse) are direct replicas of the auth or posts service.

**Primary recommendation:** Create a new `services/search/` microservice with two indices (`posts`, `communities`), one Kafka consumer goroutine reading `posts.events` and `comment.created` topics, and a SearchService gRPC interface. Enrich `post.created` event payloads at the producer side (add `body` and `url` fields) rather than doing cross-service gRPC calls in the consumer hot path.

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Full-text search queries (posts + communities) | API / Backend (search service) | Elasticsearch | gRPC handler executes ES query; ES handles relevance scoring |
| Index mapping definition | Database / Storage (Elasticsearch) | API / Backend | Mappings must be created once at service startup via `IndicesCreate` — not per-document |
| Kafka event consumption + index maintenance | API / Backend (search service) | — | Consumer goroutine decodes event JSON, calls ES Index/Delete; runs in same binary as gRPC server |
| Community name autocomplete | Database / Storage (Elasticsearch) | API / Backend | `search_as_you_type` field handles prefix matching in ES; Go handler just issues `multi_match` prefix query |
| Community filter scoping (SRCH-03) | API / Backend (search service) | Elasticsearch | `bool` query with `filter.term` on `community_id` keyword field — executed at ES level, not in Go |
| Event payload enrichment (body, description) | API / Backend (posts service producer) | — | Enrichment belongs at publish time (producer), not at consume time (search consumer) to avoid extra gRPC calls in hot path |
| Docker Compose service registration | CDN / Static (infra config) | — | New `search-service` block in `docker-compose.yml` depends_on elasticsearch + kafka |

---

## Standard Stack

### Core (new dependencies for services/search/go.mod)

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/elastic/go-elasticsearch/v9` | v9.4.0 | Official ES typed + low-level client | Only official Go client for ES 8.x/9.x; v9 client backward-compatible with ES 8.19 per official docs |
| `github.com/segmentio/kafka-go` | v0.4.51 | Kafka consumer (FetchMessage/CommitMessages) | Already in workspace; pure Go, no CGO; established in existing services |
| `go.uber.org/zap` | v1.28.0 | Structured JSON logging | Already in workspace; production standard |
| `google.golang.org/grpc` | v1.81.0 | gRPC server + service registration | Already in workspace; established in all services |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | v2.29.0 | REST/JSON HTTP proxy | Already in workspace; all services use dual listener pattern |
| `google.golang.org/protobuf` | v1.36.11 | Protobuf runtime | Already in workspace |
| `github.com/go-playground/validator/v10` | v10.30.2 | Input validation | Already in workspace |

**New to add to `services/search/go.mod`:**
- `github.com/elastic/go-elasticsearch/v9 v9.4.0` — only truly new dependency

All other dependencies are already used in the workspace and will be fetched from the module proxy.

[VERIFIED: services/posts/go.mod — kafka-go, zap, grpc, grpc-gateway, protobuf, validator all present]
[CITED: github.com/elastic/go-elasticsearch README — v9 client is backward-compatible with ES 8.x clusters]

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/stretchr/testify` | v1.11.1 | Test assertions + mocks | Unit tests for search service and consumer logic |
| `github.com/testcontainers/testcontainers-go` | v0.42.0 | Integration tests with real ES + Kafka | Integration tests for ES index operations |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `search_as_you_type` field for autocomplete | Completion suggester | Completion suggester requires separate suggest API call and different index format; `search_as_you_type` is simpler and supports `multi_match` queries just like other fields |
| Enriching event payloads at producer side | Cross-service gRPC call in consumer | gRPC call adds latency and creates coupling in the consumer hot path; producing the full payload at create time is simpler and keeps consumers stateless |
| Two separate Kafka readers (one per topic) | Single reader reading multiple topics | kafka-go v0.4.x `ReaderConfig` supports only one `Topic` per reader; two readers in separate goroutines is the correct pattern for consuming both `posts.events` and `comment.created` |

**Installation:**
```bash
cd services/search && go get github.com/elastic/go-elasticsearch/v9@v9.4.0
```

**Version verification:**
```bash
npm view  # N/A — Go module
go list -m github.com/elastic/go-elasticsearch/v9@v9.4.0
```

[VERIFIED: go-elasticsearch v9.4.0 confirmed in CLAUDE.md as the standard version]

---

## Architecture Patterns

### System Architecture Diagram

```
Kafka topics (produced by posts-service):
  "posts.events"   → type: "post.created" | "post.updated" | "post.deleted" | "community.created"
  "comment.created" → type: "comment.created"  (future: index comments in v2)
           |
           v
[search-service Kafka Consumer goroutine]
  posts-consumer   ← reads "posts.events" topic, GroupID: "search-service-posts"
  (FetchMessage → decode type field → ES operation → CommitMessages)
           |
           +----- post.created / post.updated  →  ES Index(posts index, post_id)
           +----- post.deleted                 →  ES Delete(posts index, post_id)
           +----- community.created            →  ES Index(communities index, community_id)
           |
           v
[Elasticsearch 8.19 :9200]
  Index: "posts"
    - id (keyword, _id)
    - title (text + search_as_you_type)
    - body (text)
    - community_id (keyword)
    - author_id (keyword)
    - created_at (date)
  Index: "communities"
    - id (keyword, _id)
    - name (text + search_as_you_type)  ← SRCH-05 autocomplete
    - description (text)
    - slug (keyword)
    - created_at (date)

HTTP Request (X-User-ID header optional — search is public)
           |
           v
[grpc-gateway HTTP mux :8080]
           |
           v
[gRPC Server :50053]
  SearchService:
    - Search(query, type, community_id, page, size) → SearchResponse
    - Autocomplete(prefix, type) → AutocompleteResponse

  SearchService reads from Elasticsearch (typed client)
  → bool query with multi_match + optional community_id filter
  → search_as_you_type prefix query for autocomplete
```

### Recommended Project Structure

```
services/search/
├── cmd/server/
│   └── main.go              # Two goroutines: gRPC/HTTP server + Kafka consumer loop
├── internal/
│   ├── config/
│   │   └── config.go        # ES_ADDR, KAFKA_BROKERS, GRPC_PORT, HTTP_PORT env vars
│   ├── consumer/
│   │   └── consumer.go      # Kafka consumer loop — FetchMessage/CommitMessages pattern
│   ├── indexer/
│   │   └── indexer.go       # ES index operations: UpsertPost, DeletePost, UpsertCommunity
│   │   └── setup.go         # CreateIndexIfNotExists — called at startup, idempotent
│   └── service/
│       └── search_service.go # gRPC SearchService handler — queries ES
├── go.mod                   # module github.com/dthoesen/reddit-clone/services/search
├── go.sum
└── Dockerfile               # Mirrors auth/Dockerfile pattern: golang:1.26.3-bookworm + debian:bookworm-slim
proto/
└── search/
    └── v1/
        └── search.proto     # SearchService + AutocompleteService + message types
gen/go/
└── search/
    └── v1/                  # Generated by buf generate
        ├── search.pb.go
        ├── search_grpc.pb.go
        └── search.pb.gw.go
```

### Pattern 1: Elasticsearch Index Mapping — Posts Index

**What:** Explicit mapping with `dynamic: false` — prevents ES from auto-detecting field types on first document write.
**When to use:** Service startup, in `indexer/setup.go`, called once before the consumer loop starts.

```go
// Source: [CITED: elastic.co/guide/en/elasticsearch/reference/8.19/getting-started.html — dynamic: false pattern]
// Source: [CITED: elastic.co/guide/en/elasticsearch/reference/8.19/search-as-you-type.html — search_as_you_type]
const postsIndexMapping = `{
  "settings": {
    "number_of_shards": 1,
    "number_of_replicas": 0
  },
  "mappings": {
    "dynamic": false,
    "properties": {
      "post_id":      { "type": "keyword" },
      "title":        { "type": "search_as_you_type" },
      "body":         { "type": "text" },
      "community_id": { "type": "keyword" },
      "author_id":    { "type": "keyword" },
      "created_at":   { "type": "date" }
    }
  }
}`

const communitiesIndexMapping = `{
  "settings": {
    "number_of_shards": 1,
    "number_of_replicas": 0
  },
  "mappings": {
    "dynamic": false,
    "properties": {
      "community_id": { "type": "keyword" },
      "name":         { "type": "search_as_you_type" },
      "description":  { "type": "text" },
      "slug":         { "type": "keyword" },
      "created_at":   { "type": "date" }
    }
  }
}`
```

**Critical:** `dynamic: false` MUST be set before the first document is written. If the first document arrives before the index is created, ES auto-creates with `dynamic: true` and infers field types — keyword fields become text, autocomplete fields are missing. Use `IndicesExistWithContext` → create if absent.

### Pattern 2: Index Setup — Idempotent Create on Startup

**What:** Create indices if they don't already exist. Safe to call on every restart.
**When to use:** `indexer/setup.go`, called from `main.go` before starting the consumer goroutine.

```go
// Source: [CITED: github.com/elastic/go-elasticsearch/blob/main/docs/reference/examples.md — typed client Index create]
func EnsureIndices(ctx context.Context, es *elasticsearch.TypedClient, logger *zap.Logger) error {
    for _, idx := range []struct {
        name    string
        mapping string
    }{
        {"posts", postsIndexMapping},
        {"communities", communitiesIndexMapping},
    } {
        exists, err := es.Indices.Exists(idx.name).Do(ctx)
        if err != nil {
            return fmt.Errorf("checking index %s: %w", idx.name, err)
        }
        if exists {
            logger.Info("elasticsearch index already exists", zap.String("index", idx.name))
            continue
        }
        res, err := es.Indices.Create(idx.name).Raw([]byte(idx.mapping)).Do(ctx)
        if err != nil || !res {
            return fmt.Errorf("creating index %s: %w", idx.name, err)
        }
        logger.Info("elasticsearch index created", zap.String("index", idx.name))
    }
    return nil
}
```

[CITED: github.com/elastic/go-elasticsearch/blob/main/docs/reference/getting-started.md]

### Pattern 3: Kafka Consumer with Explicit Commits (FetchMessage/CommitMessages)

**What:** The success criterion explicitly requires `FetchMessage`/`CommitMessages` — not `ReadMessage` (which auto-commits). This ensures failed ES writes do not advance the offset.
**When to use:** `consumer/consumer.go` — the only Kafka consumption pattern in this phase.

```go
// Source: [VERIFIED: Context7 /segmentio/kafka-go — FetchMessage/CommitMessages pattern]
func (c *Consumer) Run(ctx context.Context) {
    r := kafka.NewReader(kafka.ReaderConfig{
        Brokers: c.brokers,
        GroupID: "search-service-posts",
        Topic:   "posts.events",
        MaxBytes: 10e6,
    })
    defer r.Close()

    for {
        msg, err := r.FetchMessage(ctx)
        if err != nil {
            if ctx.Err() != nil {
                return // clean shutdown
            }
            c.logger.Error("kafka fetch error", zap.Error(err))
            continue
        }

        if err := c.processMessage(ctx, msg); err != nil {
            c.logger.Error("failed to process message — NOT committing offset",
                zap.String("topic", msg.Topic),
                zap.Int64("offset", msg.Offset),
                zap.Error(err))
            // Do NOT commit — offset stays at this message for retry
            continue
        }

        if err := r.CommitMessages(ctx, msg); err != nil {
            c.logger.Error("failed to commit kafka offset", zap.Error(err))
        }
    }
}
```

**Note on NOT committing on ES failure:** Kafka will redeliver the message on the next FetchMessage call if the offset is not committed. This gives at-least-once semantics — ES upserts are idempotent (same document ID overwrites), so redelivery is safe for created/updated events. Delete events are also safe — deleting an already-deleted document returns 404, which should be treated as success (not an error).

[VERIFIED: Context7 /segmentio/kafka-go — FetchMessage/CommitMessages code examples]

### Pattern 4: Event Routing in processMessage

**What:** The `posts.events` topic carries multiple event types distinguished by the `"type"` field in the JSON payload. The consumer decodes the type and routes to the appropriate ES operation.

```go
// Source: [VERIFIED: services/posts/internal/service/posts_service.go — event payload structure]
// Source: [VERIFIED: services/posts/internal/service/communities_service.go — community event payload]

type eventEnvelope struct {
    Type string `json:"type"`
}

type postCreatedEvent struct {
    Type        string `json:"type"`
    PostID      string `json:"post_id"`
    CommunityID string `json:"community_id"`
    AuthorID    string `json:"author_id"`
    Title       string `json:"title"`
    Body        string `json:"body"`        // ADDED: must be in producer payload
    URL         string `json:"url"`         // ADDED: must be in producer payload
}

type postUpdatedEvent struct {
    Type   string `json:"type"`
    PostID string `json:"post_id"`
    Title  string `json:"title"`
    Body   string `json:"body"`             // ADDED: must be in producer payload
}

type postDeletedEvent struct {
    Type   string `json:"type"`
    PostID string `json:"post_id"`
}

type communityCreatedEvent struct {
    Type        string `json:"type"`
    CommunityID string `json:"community_id"`
    Name        string `json:"name"`
    Slug        string `json:"slug"`
    CreatorID   string `json:"creator_id"`
    Description string `json:"description"` // ADDED: must be in producer payload
}

func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) error {
    var env eventEnvelope
    if err := json.Unmarshal(msg.Value, &env); err != nil {
        c.logger.Warn("unrecognized event payload — skipping", zap.Error(err))
        return nil // do not block offset on malformed messages
    }

    switch env.Type {
    case "post.created":
        var e postCreatedEvent
        json.Unmarshal(msg.Value, &e)
        return c.indexer.UpsertPost(ctx, e)
    case "post.updated":
        var e postUpdatedEvent
        json.Unmarshal(msg.Value, &e)
        return c.indexer.UpdatePost(ctx, e)
    case "post.deleted":
        var e postDeletedEvent
        json.Unmarshal(msg.Value, &e)
        return c.indexer.DeletePost(ctx, e.PostID)
    case "community.created":
        var e communityCreatedEvent
        json.Unmarshal(msg.Value, &e)
        return c.indexer.UpsertCommunity(ctx, e)
    default:
        c.logger.Debug("unknown event type — ignoring", zap.String("type", env.Type))
        return nil // known-unknown types do not block offset
    }
}
```

### Pattern 5: ES Document Upsert (Index API)

**What:** Use the Index API to create or overwrite a document by ID. This is the correct upsert pattern for post-created and post-updated events.
**When to use:** `indexer/indexer.go` — UpsertPost, UpsertCommunity.

```go
// Source: [CITED: github.com/elastic/go-elasticsearch/blob/main/docs/reference/examples.md — typed client index]
func (idx *Indexer) UpsertPost(ctx context.Context, e postCreatedEvent) error {
    doc := map[string]any{
        "post_id":      e.PostID,
        "title":        e.Title,
        "body":         e.Body,
        "community_id": e.CommunityID,
        "author_id":    e.AuthorID,
        "created_at":   time.Now().UTC().Format(time.RFC3339),
    }
    data, _ := json.Marshal(doc)
    res, err := idx.es.Index("posts").Id(e.PostID).Raw(data).Do(ctx)
    if err != nil {
        return fmt.Errorf("ES index post %s: %w", e.PostID, err)
    }
    _ = res
    return nil
}
```

### Pattern 6: ES Delete — Treat 404 as Success

**What:** Deleting an already-absent document returns a 404 from Elasticsearch. This is not an error for the search indexer — the desired end state (document absent) is already satisfied.

```go
// Source: [CITED: github.com/elastic/go-elasticsearch/blob/main/docs/reference/getting-started.md — delete doc]
func (idx *Indexer) DeletePost(ctx context.Context, postID string) error {
    _, err := idx.es.Delete("posts", postID).Do(ctx)
    if err != nil {
        // 404 Not Found is acceptable — document was never indexed or already deleted
        if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "not_found") {
            return nil
        }
        return fmt.Errorf("ES delete post %s: %w", postID, err)
    }
    return nil
}
```

**Note:** The typed client (go-elasticsearch v9) returns an error for non-2xx responses. The `strings.Contains` approach works but a better pattern is checking `*elastic.Error` type assertion for status code 404. Use the typed error check when possible.

### Pattern 7: Search Query — Multi-Match + Bool Filter (SRCH-01, SRCH-02, SRCH-03)

**What:** Full-text search with optional community scoping. `multi_match` on `title` + `body`; optional `bool.filter` on `community_id` keyword.

```go
// Source: [CITED: elastic.co/guide/en/elasticsearch/reference/8.19/query-dsl-bool-query.html]
// For posts search (SRCH-01 + SRCH-03 scoping):
query := map[string]any{
    "query": map[string]any{
        "bool": map[string]any{
            "must": map[string]any{
                "multi_match": map[string]any{
                    "query":  userQuery,
                    "fields": []string{"title", "body"},
                    "type":   "best_fields",
                },
            },
            // Only include filter when community_id is provided (SRCH-03)
            "filter": func() any {
                if communityID != "" {
                    return map[string]any{
                        "term": map[string]any{"community_id": communityID},
                    }
                }
                return nil
            }(),
        },
    },
    "from": (page - 1) * size,
    "size": size,
}
```

**Implementation note:** Build the query as `map[string]any` (raw JSON approach) rather than using the typed client builder — the typed builder for complex nested bool queries is verbose in Go. Use `es.Search().Index("posts").Raw(jsonBytes).Do(ctx)`.

[CITED: elastic.co/guide/en/elasticsearch/reference/8.19/query-dsl-bool-query.html]

### Pattern 8: Autocomplete — search_as_you_type (SRCH-05)

**What:** Prefix match on community names using `search_as_you_type` field type. A `multi_match` query against `name` and `name._2gram` (auto-generated sub-fields) returns prefix-matched documents.

```go
// Source: [CITED: elastic.co/guide/en/elasticsearch/reference/8.19/search-as-you-type.html]
// Query for community name prefix (SRCH-05):
query := map[string]any{
    "query": map[string]any{
        "multi_match": map[string]any{
            "query":  prefixInput,
            "type":   "bool_prefix",
            "fields": []string{"name", "name._2gram", "name._3gram"},
        },
    },
    "size": 10,
    "_source": []string{"community_id", "name", "slug"},
}
```

**Why `search_as_you_type` + `bool_prefix` over Completion Suggester:**
- Completion suggester requires a separate `_suggest` API call and a dedicated `suggest` field in the mapping — more setup complexity.
- `search_as_you_type` integrates naturally with the `multi_match` / `bool_prefix` query used for regular searches.
- For portfolio-scale, the performance difference is negligible.

[CITED: elastic.co/guide/en/elasticsearch/reference/8.19/search-as-you-type.html]

### Pattern 9: SearchService gRPC Handler

**What:** The gRPC server struct follows the exact same established pattern as all other services.

```go
// Source: [VERIFIED: services/posts/internal/service/posts_service.go — service struct pattern]
type SearchServer struct {
    searchv1.UnimplementedSearchServiceServer
    es       *elasticsearch.TypedClient
    logger   *zap.Logger
    validate *validator.Validate
}

func NewSearchServer(es *elasticsearch.TypedClient, logger *zap.Logger) *SearchServer {
    return &SearchServer{
        es:       es,
        logger:   logger,
        validate: validator.New(),
    }
}
```

### Pattern 10: Producer Payload Enrichment (Breaking Change Fix)

**What:** The `posts.events` topic currently ships post events WITHOUT `body`, `url`, and community events WITHOUT `description`. The search service needs these fields. The fix is to add them to the existing producer calls in `services/posts/internal/service/posts_service.go` and `communities_service.go`.

```go
// Source: [VERIFIED: services/posts/internal/service/posts_service.go — CreatePost handler, line 106-112]
// CURRENT (incomplete for search):
s.producer.Produce(ctx, "posts.events", post.ID, map[string]any{
    "type":         "post.created",
    "post_id":      post.ID,
    "community_id": post.CommunityID,
    "author_id":    post.AuthorID,
    "title":        post.Title,
    // body and url MISSING
})

// NEEDED (adds body and url for SRCH-01):
bodyStr := ""
if post.Body != nil { bodyStr = *post.Body }
urlStr := ""
if post.URL != nil { urlStr = *post.URL }
s.producer.Produce(ctx, "posts.events", post.ID, map[string]any{
    "type":         "post.created",
    "post_id":      post.ID,
    "community_id": post.CommunityID,
    "author_id":    post.AuthorID,
    "title":        post.Title,
    "body":         bodyStr,
    "url":          urlStr,
})
```

Similarly for `community.created`: add `"description": community.Description` to the payload.
And for `post.updated`: add `"body": bodyStr` to the payload.

**This is a required change to the Phase 4 codebase (services/posts/), not just the new search service.**

[VERIFIED: services/posts/internal/service/posts_service.go — actual payload inspected at lines 106-112, 290-294]
[VERIFIED: services/posts/internal/service/communities_service.go — actual payload inspected at lines 85-91]

### Pattern 11: main.go — Two-Goroutine Architecture

**What:** The search service runs two concurrent components in one binary: the gRPC/HTTP server (query path) and the Kafka consumer loop (indexing path). These are independent goroutines started from `main.go`.

```go
// Source: [ASSUMED — pattern for search service with dual responsibilities]
// Kafka consumer runs in a background goroutine:
go func() {
    consumer.Run(ctx) // blocking loop
}()

// gRPC + HTTP server runs on the main goroutine (or as another goroutine with shutdown coordination)
// ctx is a context.WithCancel — cancel triggers clean consumer shutdown
```

**Why one binary:** The search service has no database state and no authentication complexity. Splitting into a separate indexer binary would add operational overhead (two containers, two Docker Compose entries) for zero architectural benefit at portfolio scale.

### Pattern 12: New Service Port Assignment

**What:** Each service claims unique gRPC and HTTP ports. Current assignments:
- auth-service: gRPC :50051, HTTP :8081
- posts-service: gRPC :50052, HTTP :8082
- search-service: gRPC :50053, HTTP :8083

[VERIFIED: docker-compose.yml — auth at 50051/8081, posts at 50052/8082, slots 50053/8083 are free]

### Anti-Patterns to Avoid

- **`dynamic: true` (default):** If the index is auto-created by Elasticsearch on the first document write, field types will be guessed. `community_id` will become `text` instead of `keyword` — breaking the filter query (SRCH-03). Always call `EnsureIndices` at startup before the consumer loop starts.
- **Using `ReadMessage` instead of `FetchMessage`/`CommitMessages`:** `ReadMessage` auto-commits the offset BEFORE your ES write completes. If the ES write fails, the offset is already advanced and the event is lost forever. The success criterion explicitly requires explicit commits.
- **Treating 404 from ES delete as an error:** ES returns 404 when deleting a non-existent document. The consumer should treat this as success — the desired state (document absent) is already satisfied. A failed 404 would prevent offset commit and cause infinite retry.
- **Separate goroutine per Kafka message for ES writes:** Each `processMessage` call should complete synchronously (return before CommitMessages). Spawning goroutines for ES writes decouples the ES write from the commit, making at-least-once guarantees impossible.
- **Single Kafka reader for multiple topics:** `kafka.ReaderConfig.Topic` is a single string. Use two separate `kafka.Reader` instances (each in its own goroutine) for `posts.events` and `comment.created`.
- **Building search queries with the typed API builder for complex bool queries:** The typed API builder (structs) for `bool` + `multi_match` + `filter` in Go is verbose and error-prone. Use `Raw([]byte(jsonString))` for non-trivial queries — matches what every ES tutorial shows and is easier to debug.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Prefix search / autocomplete | Custom prefix scanner in Go | `search_as_you_type` field + `bool_prefix` query | ES indexes n-grams at write time; O(1) prefix lookup; custom Go prefix scan is O(n) over all community names |
| Relevance scoring | Custom TF-IDF in Go | ES `multi_match` with BM25 | ES's built-in BM25 relevance is battle-tested and returns ranked results out of the box |
| Community filter scoping | Filter in Go after fetching all results | `bool.filter.term` on `community_id` | Filter at the ES layer uses the keyword index and skips the relevance scoring step — much faster |
| Offset management | Manual Kafka offset tracking | `FetchMessage` + `CommitMessages` with consumer group | kafka-go consumer groups manage partition assignments and offset storage in Kafka — no manual tracking needed |
| Index existence check | Attempt create and catch error | `IndicesExist` → create only if absent | `IndicesCreate` on an existing index returns 400 (Bad Request) not a retryable error; idempotent check avoids false failures on restarts |

**Key insight:** Elasticsearch is not a database query engine — it is a dedicated search engine with built-in tokenization, stemming, and relevance ranking. Implementing any of these features in Go application code replicates what ES already does better and faster.

---

## Critical Payload Mismatch Discovery

The current Kafka event payloads (as of Phase 4 code) are **incomplete for search indexing**. This is a breaking issue for SRCH-01 and SRCH-02.

### Current State vs Required State

| Event | Topic | Current Payload | Missing for Search |
|-------|-------|-----------------|-------------------|
| `post.created` | `posts.events` | `post_id`, `community_id`, `author_id`, `title` | `body`, `url` |
| `post.updated` | `posts.events` | `post_id`, `title` | `body` |
| `post.deleted` | `posts.events` | `post_id` | nothing missing |
| `community.created` | `posts.events` | `community_id`, `name`, `slug`, `creator_id` | `description` |

**Fix required in Phase 5 Wave 0 (alongside proto):** Modify the three producer calls in `services/posts/internal/service/posts_service.go` and `communities_service.go` to include the missing fields. These are additive changes — no breaking change to existing consumers since JSON unmarshaling ignores unknown fields.

[VERIFIED: services/posts/internal/service/posts_service.go — inspected producer calls at lines 106-112, 290-294, 334-337]
[VERIFIED: services/posts/internal/service/communities_service.go — inspected producer call at lines 85-91]

---

## Common Pitfalls

### Pitfall 1: Dynamic Mapping Auto-Creates Wrong Field Types

**What goes wrong:** Elasticsearch auto-creates the `posts` or `communities` index on the first document write (because `IndicesExist` check was skipped). The `community_id` field is inferred as `text` (not `keyword`) — the `term` filter query in SRCH-03 returns zero results for all community-scoped searches.
**Why it happens:** The consumer starts before the setup step runs, or the startup sequence doesn't wait for ES to be healthy.
**How to avoid:** In `main.go`, call `EnsureIndices()` before starting the consumer goroutine. Use `depends_on: condition: service_healthy` in Docker Compose (already true for elasticsearch in existing config).
**Warning signs:** Community-scoped search returns 0 results even when unscoped search returns results; `GET /posts/_mapping` shows `community_id` as `text` type.

[CITED: elastic.co/guide/en/elasticsearch/reference/8.19/dynamic.html]

### Pitfall 2: `ReadMessage` Loses Events on ES Failure

**What goes wrong:** Using `r.ReadMessage(ctx)` instead of `r.FetchMessage(ctx)` + `r.CommitMessages(ctx, msg)`. When the ES Index call fails (e.g., ES is briefly unavailable), the offset was already auto-committed — the failed event is never retried. Posts will appear in Kafka but not in the search index.
**Why it happens:** `ReadMessage` is simpler and appears in most introductory kafka-go tutorials.
**How to avoid:** Always use `FetchMessage` + `CommitMessages` in the search consumer. The success criterion (SC-3) explicitly specifies this.
**Warning signs:** Search index falls behind after any ES downtime; posts that existed before ES restart are not findable.

[VERIFIED: Context7 /segmentio/kafka-go — ReadMessage auto-commits, FetchMessage does not]

### Pitfall 3: go.work Not Updated for New Module

**What goes wrong:** `services/search/go.mod` is created but `go.work` is not updated to include `./services/search`. The root Go workspace cannot resolve imports from the search service. `go build` in the workspace root fails; Docker builds using the workspace copy-pattern also fail.
**Why it happens:** It is easy to create the service directory without remembering the workspace file.
**How to avoid:** As part of creating `services/search/go.mod`, immediately run `go work use ./services/search` to add the module to `go.work`.
**Warning signs:** `go: workspace does not contain module providing package github.com/dthoesen/reddit-clone/services/search/...`

[VERIFIED: go.work — current workspace only has `.`, `./services/auth`, `./services/posts`]

### Pitfall 4: Dockerfile Not Copying Search Module Files

**What goes wrong:** The Dockerfile for the search service copies only `services/search/go.mod` but the workspace resolver also requires `go.work`, root `go.mod`, and the other workspace modules' `go.mod` files (`services/auth`, `services/posts`). The `go mod download` step fails with "inconsistent vendoring" or "cannot find module".
**Why it happens:** Copy-pasting the auth Dockerfile without reading the workspace-aware posts Dockerfile (which copies all workspace module `go.mod` files).
**How to avoid:** The search service Dockerfile must mirror `services/posts/Dockerfile` exactly for the workspace copy section — copy `go.work`, root `go.mod`, `services/auth/go.mod`, `services/posts/go.mod`, and `services/search/go.mod` before `go mod download`.

[VERIFIED: services/posts/Dockerfile — workspace-aware copy pattern at lines 8-15]

### Pitfall 5: Search Builds Before Auth or Posts Module Exists

**What goes wrong:** The search service Dockerfile references `services/auth/go.mod` and `services/posts/go.mod` (as required by go workspace), but during a fresh `docker compose build search-service`, those files must exist in the Docker build context. The build context is the project root (`.`) — all service files are included, so this is fine in practice.
**Why it happens:** Confusion about what the Docker build context includes.
**How to avoid:** The build context in `docker-compose.yml` is `context: .` (project root) — all files are available. Not a real pitfall in this project, but worth documenting.

### Pitfall 6: Missing `go work use` Causes Stale Workspace in Tests

**What goes wrong:** Unit tests in `services/search/` run with `cd services/search && go test ./...` which may not inherit the workspace context. Use `go test -mod=mod` or ensure the `go.work` file is present at the project root.
**Why it happens:** Running tests inside a subdirectory that is part of a workspace but running `go test` without the workspace file in scope.
**How to avoid:** Run tests from the project root with `cd /path/to/project && go test ./services/search/...` or ensure Makefile targets use `cd services/search && go test ./...` (Go workspace-aware since Go 1.18+).

### Pitfall 7: Kafka Topic `posts.events` Carries Mixed Event Types

**What goes wrong:** The consumer assumes the topic contains only `post.created` events and skips the type routing. `community.created` events are silently dropped, communities are never indexed, and SRCH-02 / SRCH-05 never work.
**Why it happens:** The requirement says "post.created, post.updated, post.deleted, community.created events" but the actual Kafka topic is `posts.events` for ALL of these — the type disambiguation is done by the `"type"` JSON field within the message.
**How to avoid:** The consumer always unmarshals the `type` field first and routes based on it. Unknown types are logged at DEBUG and silently skipped (do not block the consumer).

[VERIFIED: services/posts/internal/service/posts_service.go + communities_service.go — both publish to `posts.events` topic]
[VERIFIED: services/posts/internal/service/comments_service.go — comment events use separate `comment.created` topic]

---

## Code Examples

### ES Client Initialization

```go
// Source: [CITED: github.com/elastic/go-elasticsearch/blob/main/docs/reference/index.md]
import "github.com/elastic/go-elasticsearch/v9"

es, err := elasticsearch.NewTypedClient(elasticsearch.Config{
    Addresses: []string{"http://localhost:9200"},
})
if err != nil {
    logger.Fatal("failed to create ES client", zap.Error(err))
}
```

### Search with Raw JSON Query (posts, with optional community filter)

```go
// Source: [CITED: github.com/elastic/go-elasticsearch/blob/main/docs/reference/runningqueries.md + ES 8.19 bool query docs]
func buildPostsQuery(q, communityID string, from, size int) []byte {
    must := map[string]any{
        "multi_match": map[string]any{
            "query":  q,
            "fields": []string{"title", "body"},
            "type":   "best_fields",
        },
    }
    boolQ := map[string]any{"must": must}
    if communityID != "" {
        boolQ["filter"] = map[string]any{
            "term": map[string]any{"community_id": communityID},
        }
    }
    query := map[string]any{
        "query": map[string]any{"bool": boolQ},
        "from":  from,
        "size":  size,
    }
    b, _ := json.Marshal(query)
    return b
}
```

### Autocomplete Query (search_as_you_type + bool_prefix)

```go
// Source: [CITED: elastic.co/guide/en/elasticsearch/reference/8.19/search-as-you-type.html]
func buildAutocompleteQuery(prefix string) []byte {
    query := map[string]any{
        "query": map[string]any{
            "multi_match": map[string]any{
                "query":  prefix,
                "type":   "bool_prefix",
                "fields": []string{"name", "name._2gram", "name._3gram"},
            },
        },
        "size":    10,
        "_source": []string{"community_id", "name", "slug"},
    }
    b, _ := json.Marshal(query)
    return b
}
```

### Proto File Skeleton (proto/search/v1/search.proto)

```protobuf
// Source: [ASSUMED — pattern from existing proto files in this project]
syntax = "proto3";

package search.v1;

option go_package = "github.com/dthoesen/reddit-clone/gen/go/search/v1;searchv1";

import "google/api/annotations.proto";

service SearchService {
  rpc Search(SearchRequest) returns (SearchResponse) {
    option (google.api.http) = {
      get: "/api/search"
    };
  }
  rpc Autocomplete(AutocompleteRequest) returns (AutocompleteResponse) {
    option (google.api.http) = {
      get: "/api/search/autocomplete"
    };
  }
}

message SearchRequest {
  string query        = 1;
  string type         = 2; // "posts" or "communities"
  string community_id = 3; // optional — SRCH-03 scoping
  int32  page         = 4;
  int32  size         = 5;
}

message PostResult {
  string post_id      = 1;
  string title        = 2;
  string body         = 3;
  string community_id = 4;
  string author_id    = 5;
}

message CommunityResult {
  string community_id = 1;
  string name         = 2;
  string description  = 3;
  string slug         = 4;
}

message SearchResponse {
  repeated PostResult      posts       = 1;
  repeated CommunityResult communities = 2;
  int64                    total       = 3;
}

message AutocompleteRequest {
  string prefix = 1;
}

message AutocompleteResponse {
  repeated CommunityResult communities = 1;
}
```

### Config Pattern (mirrors posts service)

```go
// Source: [VERIFIED: services/posts/internal/config/config.go — exact pattern]
type Config struct {
    ESAddr       string // "http://elasticsearch:9200"
    KafkaBrokers string // "kafka:19092"
    GRPCPort     string // "50053"
    HTTPPort     string // "8080"
}

func Load() *Config {
    return &Config{
        ESAddr:       getEnv("ES_ADDR", "http://localhost:9200"),
        KafkaBrokers: getEnv("KAFKA_BROKERS", "localhost:9092"),
        GRPCPort:     getEnv("GRPC_PORT", "50053"),
        HTTPPort:     getEnv("HTTP_PORT", "8080"),
    }
}
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Completion Suggester for autocomplete | `search_as_you_type` field type | ES 7.2 (2019) | Simpler mapping; integrates with `multi_match`; no separate suggest API call needed |
| Separate Elasticsearch v7 with Zookeeper-style deps | ES 8.19 single-node KRaft-style (no X-Pack required, AGPL) | ES 8.0 + AGPL announcement (2024) | FOSS constraint satisfied; `xpack.security.enabled=false` lets dev run without TLS |
| `github.com/olivere/elastic` third-party client | `github.com/elastic/go-elasticsearch/v9` official client | ES 7.5 (official client released) | Typed API, official support, backward compat with ES 8.x |
| Separate Kafka consumer service (microservice) | Consumer goroutine co-located with search gRPC service | Project design decision | One container, one deployment unit, simpler operational profile |

**Deprecated/outdated:**
- `github.com/olivere/elastic`: Banned in CLAUDE.md §What NOT to Use — not maintained for ES v8+
- Completion Suggester: Still works but `search_as_you_type` is the simpler, more integrated approach for portfolio scope
- Kafka Zookeeper: Not applicable — using Kafka 4.0 KRaft mode (already configured)

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `search_as_you_type` + `bool_prefix` query is the preferred autocomplete approach over Completion Suggester | Standard Stack, Pattern 8 | Autocomplete behavior may differ slightly; both approaches work — risk is LOW, `search_as_you_type` is the more modern documented approach |
| A2 | The search service should be a new binary on port 50053 (gRPC) / 8083 (HTTP) — not merged into another service | Architecture Patterns | If merged into posts service, no new binary needed — but CONTEXT.md does not exist for phase 5; [ASSUMED] new service is architecturally correct |
| A3 | Two separate `kafka.Reader` goroutines required for consuming `posts.events` and `comment.created` topics | Pattern 3, Anti-Patterns | kafka-go v0.4.x may support topic slices in ReaderConfig — needs verification; if so, single reader works. Risk is LOW — two readers is always safe |
| A4 | The `post.updated` event on `posts.events` with `title` only (no body) is an existing limitation that must be fixed | Critical Payload Mismatch | If left unfixed, editing a post removes its body from the search index (body becomes empty string). MEDIUM risk — needs explicit fix in wave |
| A5 | gRPC port 50053 and HTTP host port 8083 are free — no service claims them | Pattern 12, Environment Availability | Verified from docker-compose.yml that 50051/8081 (auth) and 50052/8082 (posts) are taken; 50053/8083 are free |

---

## Open Questions (RESOLVED)

1. **Should `comment.created` events be indexed for search in this phase? (RESOLVED)**
   - What we know: SRCH-01 specifies "search posts by title and body" — comments are not in scope. Phase 4 does produce `comment.created` events. v2 requirements include `CONT-V2-05: Comment search`.
   - What's unclear: Whether the consumer should silently ignore `comment.created` events or index them.
   - Recommendation: The search consumer should subscribe only to `posts.events` for Phase 5. The `comment.created` topic is noted for future expansion. Only one Kafka reader is needed.

2. **Should the search service expose a separate endpoint for searching posts vs. communities, or a single unified endpoint? (RESOLVED)**
   - What we know: SRCH-01 (posts) and SRCH-02 (communities) are separate requirements. SRCH-03 scoping only applies to posts.
   - What's unclear: Whether the frontend wants one search bar that returns mixed results (Reddit-style) or separate search pages.
   - Recommendation: A single `Search` RPC with a `type` field (`"posts"` | `"communities"` | `"all"`) is the most flexible. The proto skeleton above uses this approach.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | All Go services | Yes | 1.26.3 | — |
| Docker + Compose v2 | Integration tests, dev-up | Yes | 28.3.2 / v2.39.1 | — |
| buf CLI | `make proto` for codegen | Yes | 1.69.0 | — |
| Elasticsearch | Index operations, search queries | Via Docker | elasticsearch:8.19.15 (configured in docker-compose.yml) | Start with `make dev-up` |
| Kafka | Event consumption | Via Docker | apache/kafka:4.0.2 (configured in docker-compose.yml) | Start with `make dev-up` |

[VERIFIED: go version go1.26.3 darwin/arm64]
[VERIFIED: Docker 28.3.2, Docker Compose v2.39.1-desktop.1]
[VERIFIED: buf 1.69.0]
[VERIFIED: docker-compose.yml — elasticsearch:8.19.15 with xpack.security.enabled=false, apache/kafka:4.0.2 KRaft]

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go testing + testify v1.11.1 |
| Config file | None — standard `go test` |
| Quick run command | `cd services/search && go test ./internal/... -count=1` |
| Full suite command | `cd services/search && go test ./internal/... -tags=integration -count=1` |
| Makefile alias (unit) | `make test-search` (to be added) |
| Makefile alias (integration) | `make test-search-integration` (to be added) |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| SRCH-01 | Search posts returns title + body matches ranked by relevance | unit | `cd services/search && go test ./internal/service/... -run TestSearchPosts -count=1` | No — Wave 0 |
| SRCH-02 | Search communities returns name + description matches | unit | `cd services/search && go test ./internal/service/... -run TestSearchCommunities -count=1` | No — Wave 0 |
| SRCH-03 | Community filter scopes search results | unit | `cd services/search && go test ./internal/service/... -run TestSearchPostsWithCommunityFilter -count=1` | No — Wave 0 |
| SRCH-04 | Post created/updated/deleted events update the index | unit + integration | `cd services/search && go test ./internal/consumer/... -run TestConsumerRouting -count=1` | No — Wave 0 |
| SRCH-05 | Autocomplete returns prefix-matched community names | unit | `cd services/search && go test ./internal/service/... -run TestAutocomplete -count=1` | No — Wave 0 |

### Sampling Rate

- **Per task commit:** `cd services/search && go test ./internal/... -count=1`
- **Per wave merge:** `cd services/search && go test ./internal/... -count=1`
- **Phase gate:** `cd services/search && go test ./internal/... -tags=integration -count=1` (full suite green before `/gsd-verify-work`)

### Wave 0 Gaps

- [ ] `services/search/internal/service/search_service_test.go` — covers SRCH-01, SRCH-02, SRCH-03, SRCH-05 (unit tests with mock ES client)
- [ ] `services/search/internal/consumer/consumer_test.go` — covers SRCH-04 (unit tests for event routing; integration test for ES indexer)
- [ ] `services/search/internal/indexer/indexer_test.go` — covers ES upsert/delete operations (integration with testcontainers ES)
- [ ] Makefile targets `test-search` and `test-search-integration` (adds to existing Makefile)

---

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | Search is a public read operation (SRCH-01/02/03/05); no auth required per Phase 8 public routes spec |
| V3 Session Management | no | No session state in search service |
| V4 Access Control | no | All search results are public; no user-scoped data returned |
| V5 Input Validation | yes | `validator.v10` struct tags on SearchRequest (query max length, page/size bounds clamping) |
| V6 Cryptography | no | No cryptographic operations |

### Known Threat Patterns for ES / Kafka Consumer

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| ES query injection via user-supplied search string | Tampering | Parameterize all user input via `map[string]any` JSON marshaling — never string-interpolate into raw ES query JSON |
| Uncapped search results (resource exhaustion) | DoS | Clamp `size` parameter: `if size <= 0 || size > 50 { size = 10 }` — same pattern as posts feed limit |
| Kafka consumer lag (ES down during high event volume) | Tampering / Availability | Explicit FetchMessage/CommitMessages keeps unprocessed events in Kafka; ES recovery catches up automatically |
| Search index poisoning via crafted events | Tampering | Kafka topics are not externally accessible (Docker internal network); events originate only from authenticated service handlers |

---

## Sources

### Primary (HIGH confidence)

- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/service/posts_service.go`] — actual Kafka event payloads for post.created/updated/deleted (lines 106-112, 290-294, 334-337)
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/service/communities_service.go`] — actual Kafka event payload for community.created (lines 85-91)
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/internal/service/comments_service.go`] — comment.created topic name (line 96)
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/docker-compose.yml`] — Elasticsearch 8.19.15 config, Kafka 4.0.2 config, existing port assignments
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/Dockerfile`] — workspace-aware multi-stage Docker build pattern
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/go.work`] — current workspace modules (auth, posts only — search not yet added)
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/services/posts/go.mod`] — all existing dependencies, versions
- [VERIFIED: `/Users/I570118/Downloads/Reddit Clone/buf.gen.yaml`, `buf.yaml`] — paths=source_relative; new proto/search/v1/ auto-generated
- [VERIFIED: Context7 `/segmentio/kafka-go`] — FetchMessage/CommitMessages pattern, ReaderConfig, GroupID
- [CITED: `github.com/elastic/go-elasticsearch/blob/main/docs/reference/getting-started.md`] — typed client init, index/delete operations
- [CITED: `elastic.co/guide/en/elasticsearch/reference/8.19/search-as-you-type.html`] — search_as_you_type field type, bool_prefix query
- [CITED: `elastic.co/guide/en/elasticsearch/reference/8.19/query-dsl-bool-query.html`] — bool query with must + filter
- [CITED: `elastic.co/guide/en/elasticsearch/reference/8.19/getting-started.html`] — dynamic: false explicit mapping

### Tertiary (LOW confidence — flagged as ASSUMED)

- Two-goroutine binary pattern for search service (gRPC server + Kafka consumer in same process) — [ASSUMED A2]
- kafka-go v0.4.x single Topic restriction in ReaderConfig — [ASSUMED A3] (likely correct based on API docs but not verified against source)

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — go-elasticsearch v9.4.0 confirmed in CLAUDE.md; all other packages verified in existing go.mod
- Architecture: HIGH — event topology fully verified from source code; ES query patterns cited from official docs
- Pitfalls: HIGH — payload mismatch verified from source code; dynamic mapping pitfall cited from ES 8.19 official docs
- Kafka consumer pattern: HIGH — FetchMessage/CommitMessages verified via Context7 with code examples

**Research date:** 2026-05-09
**Valid until:** 2026-06-08 (stable stack — 30 days)
