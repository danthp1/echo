# Phase 5: Search Service - Pattern Map

**Mapped:** 2026-05-09
**Files analyzed:** 12
**Analogs found:** 11 / 12

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|-------------------|------|-----------|----------------|---------------|
| `services/search/cmd/server/main.go` | service-entrypoint | request-response + event-driven | `services/posts/cmd/server/main.go` | exact |
| `services/search/internal/config/config.go` | config | — | `services/posts/internal/config/config.go` | exact |
| `services/search/internal/consumer/consumer.go` | consumer | event-driven | `services/posts/internal/events/producer.go` (mirror, consume-side) | role-match |
| `services/search/internal/indexer/indexer.go` | service | CRUD (ES write) | `services/posts/internal/service/posts_service.go` (CRUD write pattern) | role-match |
| `services/search/internal/indexer/setup.go` | utility | CRUD (ES index create) | `services/posts/internal/migrate/migrate.go` (startup idempotent setup) | role-match |
| `services/search/internal/service/search_service.go` | service | request-response | `services/posts/internal/service/posts_service.go` | exact |
| `services/search/go.mod` | config | — | `services/posts/go.mod` | exact |
| `services/search/Dockerfile` | config | — | `services/posts/Dockerfile` | exact |
| `proto/search/v1/search.proto` | config | — | `proto/posts/v1/posts.proto` | exact |
| `docker-compose.yml` | config | — | existing `posts-service` block | exact |
| `go.work` | config | — | existing `go.work` (additive `use` line) | exact |
| `Makefile` | config | — | existing `test-posts` / `test-posts-integration` targets | exact |
| `services/posts/internal/service/posts_service.go` | service | CRUD (producer patch) | self — additive field patch | n/a |
| `services/posts/internal/service/communities_service.go` | service | CRUD (producer patch) | self — additive field patch | n/a |

---

## Pattern Assignments

### `services/search/cmd/server/main.go` (service-entrypoint, request-response + event-driven)

**Analog:** `services/posts/cmd/server/main.go`

**Imports pattern** (lines 14-41):
```go
import (
    "context"
    "fmt"
    "log"
    "net"
    "net/http"
    "strings"
    "time"

    "go.uber.org/zap"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    "google.golang.org/grpc/reflection"

    "github.com/grpc-ecosystem/grpc-gateway/v2/runtime"

    searchv1 "github.com/dthoesen/reddit-clone/gen/go/search/v1"
    "github.com/dthoesen/reddit-clone/services/search/internal/config"
    "github.com/dthoesen/reddit-clone/services/search/internal/consumer"
    "github.com/dthoesen/reddit-clone/services/search/internal/indexer"
    "github.com/dthoesen/reddit-clone/services/search/internal/service"
)
```

**Config + logger startup pattern** (posts `main.go` lines 44-52):
```go
cfg := config.Load()

logger, err := zap.NewProduction()
if err != nil {
    log.Fatalf("failed to create logger: %v", err)
}
defer logger.Sync() //nolint:errcheck
```

**ES client init + EnsureIndices** — call before consumer goroutine (no existing analog; use RESEARCH.md Pattern 2):
```go
// ES setup must complete before consumer goroutine starts (Pitfall 1).
esClient, err := elasticsearch.NewTypedClient(elasticsearch.Config{
    Addresses: []string{cfg.ESAddr},
})
if err != nil {
    logger.Fatal("failed to create ES client", zap.Error(err))
}

ctx := context.Background()
if err := indexer.EnsureIndices(ctx, esClient, logger); err != nil {
    logger.Fatal("ES index setup failed", zap.Error(err))
}
```

**Two-goroutine pattern** — consumer in background, gRPC server blocks main (posts `main.go` lines 129-134 + consumer-specific):
```go
// Start Kafka consumer in background goroutine — runs independently from gRPC server.
cancelCtx, cancel := context.WithCancel(context.Background())
defer cancel()

go func() {
    consumer.NewConsumer(strings.Split(cfg.KafkaBrokers, ","), esClient, logger).Run(cancelCtx)
}()
```

**gRPC server registration pattern** (posts `main.go` lines 114-134):
```go
grpcAddr := ":" + cfg.GRPCPort
grpcLis, err := net.Listen("tcp", grpcAddr)
if err != nil {
    logger.Fatal("failed to listen on gRPC port", zap.String("addr", grpcAddr), zap.Error(err))
}

grpcServer := grpc.NewServer()
searchv1.RegisterSearchServiceServer(grpcServer, service.NewSearchServer(esClient, logger))
reflection.Register(grpcServer)

go func() {
    logger.Info("gRPC server starting", zap.String("addr", grpcAddr))
    if err := grpcServer.Serve(grpcLis); err != nil {
        logger.Fatal("gRPC server failed", zap.Error(err))
    }
}()

time.Sleep(100 * time.Millisecond) // give gRPC a moment to bind before gateway dials
```

**grpc-gateway mux pattern** (posts `main.go` lines 141-185):
```go
gwAddr := "0.0.0.0:" + cfg.GRPCPort
conn, err := grpc.NewClient(gwAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
if err != nil {
    logger.Fatal("failed to dial gRPC for gateway", zap.String("addr", gwAddr), zap.Error(err))
}
defer conn.Close() //nolint:errcheck

gwmux := runtime.NewServeMux() // no X-User-ID matcher needed — search is public

if err := searchv1.RegisterSearchServiceHandler(ctx, gwmux, conn); err != nil {
    logger.Fatal("failed to register search gateway handler", zap.Error(err))
}

if err := gwmux.HandlePath("GET", "/healthz", func(w http.ResponseWriter, r *http.Request, _ map[string]string) {
    w.WriteHeader(http.StatusOK)
    fmt.Fprint(w, "ok")
}); err != nil {
    logger.Fatal("failed to register /healthz handler", zap.Error(err))
}

httpAddr := ":" + cfg.HTTPPort
httpServer := &http.Server{Addr: httpAddr, Handler: gwmux}

logger.Info("search service ready",
    zap.String("grpc_addr", grpcAddr),
    zap.String("http_addr", httpAddr),
)
if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
    logger.Fatal("HTTP server failed", zap.Error(err))
}
```

---

### `services/search/internal/config/config.go` (config)

**Analog:** `services/posts/internal/config/config.go` (lines 1-34 — full file)

**Full pattern** (copy structure, replace fields):
```go
package config

import "os"

type Config struct {
    ESAddr       string
    KafkaBrokers string
    GRPCPort     string
    HTTPPort     string
}

func Load() *Config {
    return &Config{
        ESAddr:       getEnv("ES_ADDR", "http://localhost:9200"),
        KafkaBrokers: getEnv("KAFKA_BROKERS", "localhost:9092"),
        GRPCPort:     getEnv("GRPC_PORT", "50053"),
        HTTPPort:     getEnv("HTTP_PORT", "8080"),
    }
}

func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return fallback
}
```

Note: No DB_URL, REDIS_ADDR, or AUTH_GRPC_ADDR — search service has no PostgreSQL or Redis dependency.

---

### `services/search/internal/consumer/consumer.go` (consumer, event-driven)

**Analog:** `services/posts/internal/events/producer.go` (mirror pattern — same kafka-go library, consumer-side)

**Imports pattern** (model after producer.go lines 1-12):
```go
package consumer

import (
    "context"
    "encoding/json"

    "github.com/segmentio/kafka-go"
    "go.uber.org/zap"

    "github.com/dthoesen/reddit-clone/services/search/internal/indexer"
)
```

**Struct + constructor pattern** (model after producer.go lines 15-32):
```go
type Consumer struct {
    brokers []string
    indexer *indexer.Indexer
    logger  *zap.Logger
}

func NewConsumer(brokers []string, idx *indexer.Indexer, logger *zap.Logger) *Consumer {
    return &Consumer{
        brokers: brokers,
        indexer: idx,
        logger:  logger,
    }
}
```

**FetchMessage/CommitMessages loop** (RESEARCH.md Pattern 3 — no existing analog in codebase):
```go
// Run starts the Kafka consumer loop. Blocks until ctx is cancelled.
// Uses FetchMessage/CommitMessages (NOT ReadMessage) for at-least-once guarantees.
// ES upserts are idempotent — redelivery after failure is safe.
func (c *Consumer) Run(ctx context.Context) {
    r := kafka.NewReader(kafka.ReaderConfig{
        Brokers:  c.brokers,
        GroupID:  "search-service-posts",
        Topic:    "posts.events",
        MaxBytes: 10e6,
    })
    defer r.Close()

    for {
        msg, err := r.FetchMessage(ctx)
        if err != nil {
            if ctx.Err() != nil {
                return // clean shutdown via context cancel
            }
            c.logger.Error("kafka fetch error", zap.Error(err))
            continue
        }

        if err := c.processMessage(ctx, msg); err != nil {
            c.logger.Error("failed to process message — NOT committing offset",
                zap.String("topic", msg.Topic),
                zap.Int64("offset", msg.Offset),
                zap.Error(err))
            continue // do NOT commit — Kafka redelivers this message
        }

        if err := r.CommitMessages(ctx, msg); err != nil {
            c.logger.Error("failed to commit kafka offset", zap.Error(err))
        }
    }
}
```

**Event type routing** (RESEARCH.md Pattern 4 — event struct definitions):
```go
type eventEnvelope struct {
    Type string `json:"type"`
}

type postCreatedEvent struct {
    Type        string `json:"type"`
    PostID      string `json:"post_id"`
    CommunityID string `json:"community_id"`
    AuthorID    string `json:"author_id"`
    Title       string `json:"title"`
    Body        string `json:"body"`
    URL         string `json:"url"`
}

type postUpdatedEvent struct {
    Type   string `json:"type"`
    PostID string `json:"post_id"`
    Title  string `json:"title"`
    Body   string `json:"body"`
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
    Description string `json:"description"`
}

func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) error {
    var env eventEnvelope
    if err := json.Unmarshal(msg.Value, &env); err != nil {
        c.logger.Warn("unrecognized event payload — skipping", zap.Error(err))
        return nil // malformed messages do not block offset
    }

    switch env.Type {
    case "post.created":
        var e postCreatedEvent
        json.Unmarshal(msg.Value, &e)
        return c.indexer.UpsertPost(ctx, e.PostID, e.CommunityID, e.AuthorID, e.Title, e.Body)
    case "post.updated":
        var e postUpdatedEvent
        json.Unmarshal(msg.Value, &e)
        return c.indexer.UpdatePost(ctx, e.PostID, e.Title, e.Body)
    case "post.deleted":
        var e postDeletedEvent
        json.Unmarshal(msg.Value, &e)
        return c.indexer.DeletePost(ctx, e.PostID)
    case "community.created":
        var e communityCreatedEvent
        json.Unmarshal(msg.Value, &e)
        return c.indexer.UpsertCommunity(ctx, e.CommunityID, e.Name, e.Slug, e.Description)
    default:
        c.logger.Debug("unknown event type — ignoring", zap.String("type", env.Type))
        return nil // known-unknown types do not block offset
    }
}
```

---

### `services/search/internal/indexer/indexer.go` (service, CRUD ES write)

**Analog:** `services/posts/internal/service/posts_service.go` — constructor + struct pattern (lines 17-35); error handling pattern (lines 130-138)

**Struct + constructor pattern** (model after posts_service.go lines 17-35):
```go
package indexer

import (
    "context"
    "encoding/json"
    "fmt"
    "strings"
    "time"

    "github.com/elastic/go-elasticsearch/v9"
    "go.uber.org/zap"
)

type Indexer struct {
    es     *elasticsearch.TypedClient
    logger *zap.Logger
}

func New(es *elasticsearch.TypedClient, logger *zap.Logger) *Indexer {
    return &Indexer{es: es, logger: logger}
}
```

**UpsertPost pattern** (RESEARCH.md Pattern 5 — ES Index API):
```go
func (idx *Indexer) UpsertPost(ctx context.Context, postID, communityID, authorID, title, body string) error {
    doc := map[string]any{
        "post_id":      postID,
        "title":        title,
        "body":         body,
        "community_id": communityID,
        "author_id":    authorID,
        "created_at":   time.Now().UTC().Format(time.RFC3339),
    }
    data, _ := json.Marshal(doc)
    _, err := idx.es.Index("posts").Id(postID).Raw(data).Do(ctx)
    if err != nil {
        return fmt.Errorf("ES index post %s: %w", postID, err)
    }
    return nil
}
```

**DeletePost — treat 404 as success** (RESEARCH.md Pattern 6):
```go
func (idx *Indexer) DeletePost(ctx context.Context, postID string) error {
    _, err := idx.es.Delete("posts", postID).Do(ctx)
    if err != nil {
        if strings.Contains(err.Error(), "404") || strings.Contains(err.Error(), "not_found") {
            return nil // desired state (absent) already satisfied
        }
        return fmt.Errorf("ES delete post %s: %w", postID, err)
    }
    return nil
}
```

**Error handling pattern** — copy from posts_service.go lines 130-138:
```go
// Pattern: check sentinel errors before logging + returning gRPC status.
// For indexer, return fmt.Errorf wrapping so consumer can log context.
if err == repository.ErrPostNotFound {
    return nil, status.Error(codes.NotFound, "post not found")
}
s.logger.Error("operation failed", zap.String("id", id), zap.Error(err))
return nil, status.Error(codes.Internal, "failed to perform operation")
```

---

### `services/search/internal/indexer/setup.go` (utility, ES index create)

**Analog:** `services/posts/internal/migrate/migrate.go` — idempotent startup setup pattern (lines 26-42)

**Idempotent setup pattern** (model after migrate.go RunMigrations — check-then-create):
```go
// EnsureIndices creates the posts and communities indices if they do not exist.
// Safe to call on every restart. Must be called before the consumer goroutine starts.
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
        _, err = es.Indices.Create(idx.name).Raw([]byte(idx.mapping)).Do(ctx)
        if err != nil {
            return fmt.Errorf("creating index %s: %w", idx.name, err)
        }
        logger.Info("elasticsearch index created", zap.String("index", idx.name))
    }
    return nil
}
```

**Index mappings** (RESEARCH.md Pattern 1 — must set `dynamic: false`):
```go
const postsIndexMapping = `{
  "settings": { "number_of_shards": 1, "number_of_replicas": 0 },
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
  "settings": { "number_of_shards": 1, "number_of_replicas": 0 },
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

---

### `services/search/internal/service/search_service.go` (service, request-response)

**Analog:** `services/posts/internal/service/posts_service.go`

**Struct + constructor pattern** (posts_service.go lines 17-35):
```go
package service

import (
    "context"
    "encoding/json"

    "github.com/elastic/go-elasticsearch/v9"
    "github.com/go-playground/validator/v10"
    "go.uber.org/zap"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"

    searchv1 "github.com/dthoesen/reddit-clone/gen/go/search/v1"
)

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

**Input validation + size clamping** (model after posts_service.go lines 57-64 + ListPosts lines 161-164):
```go
type searchInput struct {
    Query string `validate:"required,max=200"`
}

// Clamp size to prevent resource exhaustion (same pattern as ListPosts limit clamp).
if req.GetSize() <= 0 || req.GetSize() > 50 {
    size = 10
}
if req.GetPage() <= 0 {
    page = 1
}
from := (page - 1) * size

if err := s.validate.Struct(searchInput{Query: req.GetQuery()}); err != nil {
    s.logger.Warn("search validation failed", zap.Error(err))
    return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)
}
```

**ES search query builder — posts (SRCH-01 + SRCH-03)** (RESEARCH.md Pattern 7):
```go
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

**ES autocomplete query — communities (SRCH-05)** (RESEARCH.md Pattern 8):
```go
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

**ES query execution + error handling** (model after posts_service.go GetPost error handling lines 130-138):
```go
res, err := s.es.Search().Index("posts").Raw(queryBytes).Do(ctx)
if err != nil {
    s.logger.Error("ES search failed", zap.String("query", req.GetQuery()), zap.Error(err))
    return nil, status.Error(codes.Internal, "search failed")
}
```

---

### `services/search/go.mod` (config)

**Analog:** `services/posts/go.mod` (lines 1-13 — module + require block)

**Module declaration pattern** (posts/go.mod lines 1-13):
```
module github.com/dthoesen/reddit-clone/services/search

go 1.26.3

require (
    github.com/elastic/go-elasticsearch/v9 v9.4.0
    github.com/go-playground/validator/v10 v10.30.2
    github.com/segmentio/kafka-go v0.4.51
    github.com/stretchr/testify v1.11.1
    go.uber.org/zap v1.28.0
    google.golang.org/grpc v1.81.0
    google.golang.org/protobuf v1.36.11
    github.com/grpc-ecosystem/grpc-gateway/v2 v2.29.0
)
```

Note: No `pgx/v5`, `golang-migrate`, `redis/go-redis` — search service has no PostgreSQL or Redis. The only new dependency (not in workspace) is `github.com/elastic/go-elasticsearch/v9 v9.4.0`.

---

### `services/search/Dockerfile` (config)

**Analog:** `services/posts/Dockerfile` (lines 1-43 — full file; CRITICAL: must mirror workspace copy section)

**Critical workspace-aware copy pattern** (posts/Dockerfile lines 5-20):
```dockerfile
# ─── Build stage ──────────────────────────────────────────────────────────────
FROM golang:1.26.3-bookworm AS builder
WORKDIR /app

# Copy workspace files for module resolution
COPY go.work go.work

# Copy root module files
COPY go.mod go.sum ./

# Copy all service module files referenced in go.work (workspace resolver requires them all)
COPY services/search/go.mod services/search/go.sum ./services/search/
COPY services/auth/go.mod services/auth/go.sum ./services/auth/
COPY services/posts/go.mod services/posts/go.sum ./services/posts/

# Copy generated proto stubs (required by services/search imports)
COPY gen/ ./gen/

# Download module dependencies
RUN cd services/search && go mod download

# Copy service source (after deps to maximise Docker layer cache)
COPY services/search/ ./services/search/

# Build the static binary
RUN cd services/search && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -o /search-server ./cmd/server

# ─── Runtime stage ────────────────────────────────────────────────────────────
FROM debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends curl ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /search-server /search-server

EXPOSE 50053 8080

ENTRYPOINT ["/search-server"]
```

**Pitfall 4 note:** Failing to copy `services/auth/go.mod` and `services/posts/go.mod` breaks `go mod download` even though the search service does not directly import those modules — the go workspace resolver requires all workspace member `go.mod` files to be present. Copy the exact workspace-aware pattern from `services/posts/Dockerfile`.

---

### `proto/search/v1/search.proto` (config)

**Analog:** `proto/posts/v1/posts.proto` (lines 1-8 syntax + package declaration + go_package option)

**Header + go_package pattern** (posts.proto lines 1-8):
```protobuf
syntax = "proto3";

package search.v1;

import "google/api/annotations.proto";

option go_package = "github.com/dthoesen/reddit-clone/gen/go/search/v1;searchv1";
```

**Service + HTTP annotation pattern** (posts.proto lines 129-161 — rpc with `option (google.api.http)`):
```protobuf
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
```

**Message definition pattern** (posts.proto lines 44-58 — flat fields, no nesting):
```protobuf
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

buf code generation runs automatically via `buf generate` (buf.gen.yaml already configured with `paths=source_relative` — new `proto/search/v1/` directory is picked up without changes to buf.gen.yaml).

---

### `docker-compose.yml` — search-service block (config)

**Analog:** `posts-service` block in `docker-compose.yml` (lines 235-267)

**Service block pattern** (model exactly after posts-service, adapt ports + env):
```yaml
  # ─── Search Service ──────────────────────────────────────────────────────────
  search-service:
    build:
      context: .
      dockerfile: services/search/Dockerfile
    container_name: search-service
    environment:
      ES_ADDR: "http://elasticsearch:9200"
      KAFKA_BROKERS: "kafka:19092"
      GRPC_PORT: "50053"
      HTTP_PORT: "8080"
    ports:
      - "50053:50053"
      - "8083:8080"
    depends_on:
      elasticsearch:
        condition: service_healthy
      kafka:
        condition: service_healthy
    healthcheck:
      test: ["CMD-SHELL", "curl -sf http://localhost:8080/healthz || exit 1"]
      interval: 10s
      timeout: 5s
      retries: 5
      start_period: 15s
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.search.rule=PathPrefix(`/api/search`)"
      - "traefik.http.routers.search.entrypoints=web"
      - "traefik.http.services.search.loadbalancer.server.port=8080"
```

Key differences from posts-service:
- No `postgres-*` depends_on (no DB)
- No `redis` depends_on (no Redis)
- `depends_on: elasticsearch` + `kafka` only
- Ports 50053/8083 (per RESEARCH.md Pattern 12, verified free)

---

### `go.work` — additive entry (config)

**Analog:** Existing `go.work` (lines 1-7 — `use` block)

**Pattern** (add one line to the `use` block):
```
go 1.26.3

use (
    .
    ./services/auth
    ./services/posts
    ./services/search    // add this line
)
```

Run `go work use ./services/search` from the project root after creating `services/search/go.mod`. This must happen before any `go build` at workspace scope.

---

### `Makefile` — search service targets (config)

**Analog:** Existing `test-posts` / `test-posts-integration` targets (Makefile lines 24-31)

**Pattern** (copy posts targets, replace service name and binary name):
```makefile
## Search service targets

build-search: ## Build search service Docker image
	docker compose build search-service

test-search: ## Run search service tests (unit only, no Docker required)
	cd services/search && go test ./internal/... -count=1

test-search-integration: ## Run search service integration tests (requires Docker)
	cd services/search && go test ./internal/... -tags=integration -count=1
```

Add `build-search test-search test-search-integration` to the `.PHONY` line at the top of the Makefile.

---

### `services/posts/internal/service/posts_service.go` — producer payload patch (CRUD write)

**File:** `services/posts/internal/service/posts_service.go` (existing file, additive change)

**Current payload at lines 106-112** (verified from source):
```go
s.producer.Produce(ctx, "posts.events", post.ID, map[string]any{
    "type":         "post.created",
    "post_id":      post.ID,
    "community_id": post.CommunityID,
    "author_id":    post.AuthorID,
    "title":        post.Title,
    // body and url MISSING — required for SRCH-01
})
```

**Required change** — add `body` and `url` fields (additive, no existing consumers broken):
```go
bodyStr := ""
if post.Body != nil {
    bodyStr = *post.Body
}
urlStr := ""
if post.URL != nil {
    urlStr = *post.URL
}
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

**Current payload at lines 290-294** (post.updated):
```go
s.producer.Produce(ctx, "posts.events", updated.ID, map[string]any{
    "type":    "post.updated",
    "post_id": updated.ID,
    "title":   updated.Title,
    // body MISSING — required for SRCH-01 index freshness
})
```

**Required change** — add `body` field:
```go
updatedBody := ""
if updated.Body != nil {
    updatedBody = *updated.Body
}
s.producer.Produce(ctx, "posts.events", updated.ID, map[string]any{
    "type":    "post.updated",
    "post_id": updated.ID,
    "title":   updated.Title,
    "body":    updatedBody,
})
```

The `post.deleted` payload at lines 334-337 is complete — no change needed.

---

### `services/posts/internal/service/communities_service.go` — producer payload patch (CRUD write)

**File:** `services/posts/internal/service/communities_service.go` (existing file, additive change)

**Current payload at lines 85-91** (verified from source):
```go
s.producer.Produce(ctx, "posts.events", community.ID, map[string]any{
    "type":         "community.created",
    "community_id": community.ID,
    "name":         community.Name,
    "slug":         community.Slug,
    "creator_id":   community.CreatorID,
    // description MISSING — required for SRCH-02
})
```

**Required change** — add `description` field:
```go
s.producer.Produce(ctx, "posts.events", community.ID, map[string]any{
    "type":         "community.created",
    "community_id": community.ID,
    "name":         community.Name,
    "slug":         community.Slug,
    "creator_id":   community.CreatorID,
    "description":  community.Description,
})
```

---

## Shared Patterns

### Zap Logger Initialization
**Source:** `services/posts/cmd/server/main.go` lines 48-52
**Apply to:** `services/search/cmd/server/main.go`
```go
logger, err := zap.NewProduction()
if err != nil {
    log.Fatalf("failed to create logger: %v", err)
}
defer logger.Sync() //nolint:errcheck
```

### gRPC Status Error Pattern
**Source:** `services/posts/internal/service/posts_service.go` — used throughout (e.g., lines 49-50, 62-64)
**Apply to:** `services/search/internal/service/search_service.go`
```go
// InvalidArgument for bad input:
return nil, status.Errorf(codes.InvalidArgument, "invalid input: %v", err)

// Internal for unexpected errors:
return nil, status.Error(codes.Internal, "search failed")
```

### validator.New() in Service Constructor
**Source:** `services/posts/internal/service/posts_service.go` lines 28-35
**Apply to:** `services/search/internal/service/search_service.go`
```go
validate: validator.New(),
```

### No-op Producer for Tests
**Source:** `services/posts/internal/service/posts_service_test.go` lines 86-104 — `newNoopProducer()` pattern
**Apply to:** `services/search/internal/service/search_service_test.go` and `consumer_test.go` — use a mock ES client interface (same pattern: concrete struct wrapped, call-recording for assertions)

### Test Package Naming Convention
**Source:** `services/posts/internal/service/posts_service_test.go` line 1 — `package service_test`
**Apply to:** All `*_test.go` files in `services/search/internal/...`

The black-box `_test` package convention (not `package service`) is used consistently across the codebase.

### testify Mock Pattern
**Source:** `services/posts/internal/service/posts_service_test.go` lines 21-78 (mock struct with `mock.Mock` embedding + method stubs returning `m.Called(...)`)
**Apply to:** `services/search/internal/consumer/consumer_test.go` and `search_service_test.go`
```go
type mockIndexer struct {
    mock.Mock
}

func (m *mockIndexer) UpsertPost(ctx context.Context, postID, communityID, authorID, title, body string) error {
    args := m.Called(ctx, postID, communityID, authorID, title, body)
    return args.Error(0)
}
```

### authCtx Helper for Tests
**Source:** `services/posts/internal/service/posts_service_test.go` — `authCtx(userID)` helper used throughout
**Apply to:** Search service tests do NOT need `authCtx` — search is public (no X-User-ID required per RESEARCH.md Security Domain). Use `context.Background()` directly in all search service test cases.

---

## No Analog Found

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `services/search/internal/consumer/consumer.go` (Kafka consumer loop) | consumer | event-driven | No Kafka consumer exists anywhere in the codebase — only a producer (`events/producer.go`). Consumer pattern comes from RESEARCH.md Pattern 3 (verified via Context7 kafka-go docs). |

---

## Metadata

**Analog search scope:** `services/auth/`, `services/posts/`, `proto/`, `docker-compose.yml`, `Makefile`, `go.work`
**Files scanned:** 22 Go source files, 5 proto files, 3 infra config files
**Pattern extraction date:** 2026-05-09

**Critical ordering constraint (Pitfall 1 from RESEARCH.md):**
`EnsureIndices()` in `indexer/setup.go` MUST be called in `main.go` before the consumer goroutine is started. If Elasticsearch auto-creates the index on the first document write with `dynamic: true`, the `community_id` keyword field becomes `text` and SRCH-03 community-scoped search returns zero results permanently until the index is deleted and recreated.
