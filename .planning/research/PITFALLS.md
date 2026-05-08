# Pitfalls Research

**Domain:** Reddit Clone — Microservices (Go, gRPC-Gateway, Traefik, Kafka, Elasticsearch, Next.js, Kubernetes)
**Researched:** 2026-05-08
**Confidence:** HIGH (verified against official gRPC-Go, gRPC-Gateway, kafka-go, Elasticsearch 8.x, Traefik v3, Kubernetes, Next.js docs via Context7)

---

## Critical Pitfalls

### Pitfall 1: gRPC Connection Reuse Not Configured — Silent Connection Starvation

**What goes wrong:**
Services create a new gRPC `Conn` per request, or create a `Conn` at startup without keepalive parameters. Under load, connections to idle services get killed by L4 proxies (kube-proxy, cloud load balancers) after ~60-90 seconds. Subsequent RPCs return `codes.Unavailable` until the client reconnects — often silently, appearing to callers as a slow timeout rather than an error.

**Why it happens:**
gRPC-Go's `grpc.NewClient` does not configure keepalive by default. The gRPC-Go docs explicitly list this as a "why do I need keepalive?" scenario: L4 proxies terminate idle connections and the client doesn't know. Developers assume "connected at startup = stays connected."

**How to avoid:**
Configure both client and server keepalive parameters at service construction time. Per gRPC-Go docs (HIGH confidence, Context7 `/grpc/grpc-go`):

```go
// Client side — in every service that calls another service
conn, _ := grpc.NewClient("auth-service:50051",
    grpc.WithKeepaliveParams(keepalive.ClientParameters{
        Time:                10 * time.Second,
        Timeout:             3 * time.Second,
        PermitWithoutStream: true, // keep alive even if no active RPCs
    }),
    grpc.WithDefaultServiceConfig(`{
        "methodConfig": [{
            "name": [{"service": ""}],
            "retryPolicy": {
                "maxAttempts": 4,
                "initialBackoff": "0.1s",
                "maxBackoff": "1s",
                "backoffMultiplier": 2,
                "retryableStatusCodes": ["UNAVAILABLE"]
            }
        }]
    }`),
)

// Server side — in every gRPC server init
s := grpc.NewServer(
    grpc.KeepaliveParams(keepalive.ServerParameters{
        MaxConnectionIdle:     15 * time.Minute,
        MaxConnectionAge:      30 * time.Minute,
        MaxConnectionAgeGrace: 5 * time.Second,
        Time:                  5 * time.Second,
        Timeout:               1 * time.Second,
    }),
    grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
        MinTime:             5 * time.Second,
        PermitWithoutStream: true,
    }),
)
```

Reuse the `grpc.Conn` instance (singleton per target) — never create per-request.

**Warning signs:**
- RPCs to a service that has had no traffic for >60 seconds suddenly return `codes.Unavailable`
- Error rate spikes after idle periods but clears itself on retry
- Log messages showing reconnect attempts after initial connection succeeded

**Phase to address:**
Phase 2 (Auth Service) and every subsequent service. Establish the connection initialization pattern in Auth Service first; copy it to all services.

---

### Pitfall 2: Kafka Consumer `ReadMessage` Auto-Commits Before Processing — Message Loss on Crash

**What goes wrong:**
`kafka-go`'s `reader.ReadMessage()` automatically commits the offset when using a consumer group. If the Search service crashes after receiving a `post.created` event but before writing to Elasticsearch, the message is marked as consumed and will never be re-delivered. The post is now missing from search permanently.

**Why it happens:**
kafka-go docs (HIGH confidence, Context7 `/segmentio/kafka-go`) state: "When using consumer groups, `ReadMessage` automatically commits offsets." This is convenient for low-stakes workloads but incorrect for indexing pipelines where processing failure must trigger redelivery.

**How to avoid:**
Use `FetchMessage` + `CommitMessages` pattern (explicit commits) so offset is only committed after successful Elasticsearch write:

```go
for {
    m, err := r.FetchMessage(ctx) // does NOT auto-commit
    if err != nil {
        log.Printf("fetch error: %v", err)
        continue
    }

    // Process: write to Elasticsearch
    if err := indexDocument(ctx, m); err != nil {
        log.Printf("index failed, will retry: %v", err)
        // do NOT commit — message will be redelivered
        continue
    }

    // Only commit after confirmed successful write
    if err := r.CommitMessages(ctx, m); err != nil {
        log.Printf("commit failed: %v", err)
    }
}
```

This guarantees **at-least-once delivery** — the Search service may index a document twice if it crashes between Elasticsearch write and offset commit, so the Elasticsearch upsert must use `_id = post_id` to be idempotent (overwrite is safe).

**Warning signs:**
- Search results missing posts that were successfully created
- No error logs during indexing but search returns fewer results than DB
- Discrepancy grows after service restarts

**Phase to address:**
Phase 5 (Search Service). Establish the FetchMessage/CommitMessages pattern from day one of Search Service implementation.

---

### Pitfall 3: Vote Idempotency Not Enforced at DB Layer — Phantom Vote Counts

**What goes wrong:**
Browser double-clicks, network retries, and optimistic UI reversals all result in multiple `VotePost` RPC calls. If the vote is recorded as an INSERT rather than an UPSERT, a user ends up with multiple vote records per post, inflating scores. This is nearly impossible to diagnose after the fact.

**Why it happens:**
The naive implementation stores votes as `INSERT INTO post_votes (user_id, post_id, direction)`. On retry, a second row is inserted. Vote count becomes `SELECT SUM(direction)` — now wrong.

**How to avoid:**
Enforce idempotency at the database schema level with a unique constraint and use UPSERT:

```sql
-- Schema
CREATE TABLE post_votes (
    user_id   UUID NOT NULL,
    post_id   UUID NOT NULL,
    direction SMALLINT NOT NULL CHECK (direction IN (-1, 0, 1)),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (user_id, post_id)  -- enforces one vote per user per post
);

-- Vote write (Go)
INSERT INTO post_votes (user_id, post_id, direction)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, post_id)
DO UPDATE SET direction = EXCLUDED.direction, created_at = NOW();
```

Direction `0` means "removed vote" — use it instead of DELETE so the row remains and re-voting is an UPSERT, not an INSERT. Vote score = `SUM(direction)` where direction != 0.

The same pattern applies identically to `comment_votes`.

**Warning signs:**
- Vote counts drift upward over time without corresponding user activity
- A single user appears to have cast 2+ votes on the same post in the DB
- Vote count inconsistency after retry storms

**Phase to address:**
Phase 3 (Posts Service voting) and Phase 4 (Comments Service voting). Define the schema constraint before writing any vote handler.

---

### Pitfall 4: Hot Score Computed on Read — Feed Becomes Unusable at Scale

**What goes wrong:**
The hot sort formula `log10(max(abs(ups - downs), 1)) + sign * epoch / 45000` is computed in the SQL `ORDER BY` clause on every feed request. At 10K+ posts per community, this is a full table scan with float arithmetic on every row for every page load.

**Why it happens:**
Hot score computation looks simple enough to inline. Developers add `ORDER BY hot_score_formula(upvotes, downvotes, created_at) DESC` to the feed query. It works fine in dev with 50 posts. It falls over in demo when a community has 1K posts.

**How to avoid:**
Store `hot_score` as a computed column, updated at vote time:

```sql
ALTER TABLE posts ADD COLUMN hot_score DOUBLE PRECISION DEFAULT 0;
CREATE INDEX idx_posts_community_hot ON posts (community_id, hot_score DESC);
```

The vote handler recalculates and persists `hot_score` synchronously:
```go
func computeHotScore(ups, downs int64, createdAt time.Time) float64 {
    score := float64(ups - downs)
    order := math.Log10(math.Max(math.Abs(score), 1))
    sign := 0.0
    if score > 0 { sign = 1.0 } else if score < 0 { sign = -1.0 }
    seconds := float64(createdAt.Unix()) - 1134028003.0 // reddit epoch
    return order + sign*seconds/45000.0
}
```

Feed query becomes `WHERE community_id = $1 ORDER BY hot_score DESC LIMIT 25` — O(log n) with the index, fast at any post count.

**Warning signs:**
- Feed queries take >100ms with 500+ posts in a community
- `EXPLAIN` shows `Seq Scan` on posts table for feed queries
- CPU spikes on database during feed loads

**Phase to address:**
Phase 3 (Posts Service feed listing). Add `hot_score` column and index to the initial schema migration. Do not defer.

---

### Pitfall 5: Nested Comment Tree Loaded with N+1 Queries

**What goes wrong:**
A post with 200 comments renders in 200 sequential `SELECT` queries — one per comment node, each fetching its children. Page load time is proportional to comment count. With adjacency list (parent_id only), recursive loading is the natural but catastrophic pattern.

**Why it happens:**
ORM-style code loads a comment, then iterates its children calling `GetChildren(comment_id)` recursively. Looks clean in code. Generates O(n) database round trips.

**How to avoid:**
Fetch the entire comment tree in a single recursive CTE query:

```sql
WITH RECURSIVE comment_tree AS (
    -- anchor: top-level comments
    SELECT c.*, 0 AS depth
    FROM comments c
    WHERE c.post_id = $1 AND c.parent_comment_id IS NULL

    UNION ALL

    -- recursive: children
    SELECT c.*, ct.depth + 1
    FROM comments c
    JOIN comment_tree ct ON c.parent_comment_id = ct.comment_id
    WHERE ct.depth < 8  -- enforces max depth cap
)
SELECT * FROM comment_tree
ORDER BY depth, created_at;
```

Return the flat list to the frontend; the client rebuilds the tree structure (depth field + parent_comment_id). This is one DB round trip regardless of tree size.

If using the materialized path pattern (FEATURES.md recommends this), the query is even simpler: `WHERE path LIKE $post_path% ORDER BY path`.

**Warning signs:**
- Comment page load time correlates linearly with comment count
- Database logs show hundreds of identical queries with different `parent_comment_id` values
- EXPLAIN shows repeated index scans per comment

**Phase to address:**
Phase 4 (Comments Service). Write the CTE query first; never write per-node recursive fetching.

---

### Pitfall 6: Elasticsearch Dynamic Mapping Creates Unmappable Fields — Index Corruption

**What goes wrong:**
The Search service indexes Kafka events using Elasticsearch's default dynamic mapping. If `post.body` is null in the first document (mapped as null/missing), and the second document has body as a long string, Elasticsearch may infer conflicting types. Worse: if any numeric field (like `score`) is sometimes an integer and sometimes a float, Elasticsearch rejects documents after mapping is locked, silently dropping posts from the index.

**Why it happens:**
Elasticsearch infers schema from the first document per field. Subsequent documents must match. Dynamic mapping `true` (the default) is convenient but produces index corruption when event payloads are inconsistent.

**How to avoid:**
Define explicit index mappings before indexing any document. Per Elasticsearch 8.x docs (HIGH confidence, Context7 `/websites/elastic_co_guide_en_elasticsearch_reference_8_19`), use `dynamic: false` to reject unmapped fields:

```json
PUT /posts
{
  "mappings": {
    "dynamic": false,
    "properties": {
      "post_id":      { "type": "keyword" },
      "community_id": { "type": "keyword" },
      "author_id":    { "type": "keyword" },
      "title":        { "type": "text", "analyzer": "english" },
      "body":         { "type": "text", "analyzer": "english" },
      "score":        { "type": "integer" },
      "created_at":   { "type": "date" }
    }
  }
}
```

Create index mappings in a startup migration in the Search service — before consuming any Kafka events.

**Warning signs:**
- Elasticsearch logs `mapper_parsing_exception` errors
- Some posts index successfully, others silently fail (no error in Search service logs without explicit error checking)
- Search returns results that are weeks old but not recent posts

**Phase to address:**
Phase 5 (Search Service). Index initialization is the first task, before writing any consumer logic.

---

### Pitfall 7: Bulk API `errors: true` Silently Ignored — Partial Index Failures

**What goes wrong:**
The Elasticsearch Bulk API always returns HTTP 200 even when some documents in the batch fail. The Go code checks only `err != nil` from the HTTP client call. Failed documents are dropped silently. Search becomes permanently incomplete.

**Why it happens:**
Developers assume an HTTP 200 response means success. The Elasticsearch Bulk API docs (HIGH confidence, Context7) explicitly state: `"errors": true` in the response body means individual operations failed. The top-level HTTP status is always 200 for a valid bulk request, regardless of per-document errors.

**How to avoid:**
Always parse the bulk response body and check per-item status:

```go
res, err := es.Bulk(bytes.NewReader(body))
if err != nil {
    return fmt.Errorf("bulk request failed: %w", err)
}
defer res.Body.Close()

var bulkResp map[string]interface{}
json.NewDecoder(res.Body).Decode(&bulkResp)

if bulkResp["errors"].(bool) {
    // iterate items, log failures
    for _, item := range bulkResp["items"].([]interface{}) {
        // check each operation's "status" field
    }
}
```

For the Search service's simple indexing use case (one document per Kafka event), use single document index calls rather than bulk, unless throughput demands it. Simpler error handling, lower risk.

**Warning signs:**
- Search results correct at low volume but sparse at high volume
- Elasticsearch index document count is lower than posts table row count
- No indexing errors in logs despite missing documents

**Phase to address:**
Phase 5 (Search Service). Write the error-checking wrapper before writing any index logic.

---

### Pitfall 8: Traefik JWT Middleware Validates Signature Only — Authorization Logic Bypassed

**What goes wrong:**
Traefik's JWT middleware (whether via plugin or Traefik Hub) validates the token signature and expiry, then forwards claims as headers. Services trust `X-User-ID`. But there is no middleware-level check for: role claims, whether the user is banned from the community, or whether the user is the post author for edit operations. Authorization is assumed to happen "somewhere" but never does.

**Why it happens:**
The clean separation of "authentication at gateway, authorization at service" is well-intentioned. But with the `X-User-ID`-forwarding pattern, it's easy to believe the gateway has done all identity verification. Services then skip authorization because "the gateway already validated the token."

**How to avoid:**
Clear division of responsibility:
- **Gateway:** Token signature valid + not expired + `X-User-ID` forwarded. Nothing more.
- **Service layer:** All authorization logic. Posts service checks post ownership before edit/delete. Posts service checks community membership before posting. Posts service checks mod role before mod actions.

Authorization must be an explicit step in every write handler:

```go
func (s *PostsService) UpdatePost(ctx context.Context, req *pb.UpdatePostRequest) (*pb.Post, error) {
    userID := ctx.Value("x-user-id").(string) // from header set by gateway
    post, err := s.db.GetPost(ctx, req.PostId)
    if err != nil { return nil, status.Errorf(codes.NotFound, "post not found") }

    // Explicit ownership check — NOT done by gateway
    if post.AuthorID != userID {
        return nil, status.Errorf(codes.PermissionDenied, "not post author")
    }
    // proceed with update...
}
```

**Warning signs:**
- Any user can edit or delete any other user's post
- Mod-only actions are accessible to regular users
- No `PermissionDenied` errors ever appear in service logs

**Phase to address:**
Phase 3 (Posts Service) and Phase 4 (Comments Service). Define the authorization check pattern in the first write handler and apply consistently.

---

### Pitfall 9: `X-User-ID` Header Injection — Services Accept Spoofed Identity

**What goes wrong:**
Services trust `X-User-ID` as the authenticated user identity. A malicious client sends a crafted `X-User-ID: admin-user-uuid` HTTP request directly to a service port (bypassing Traefik). The service processes it as if an admin acted.

**Why it happens:**
The `X-User-ID` forwarding pattern only works if services are **not reachable** except through Traefik. In Docker Compose development, all service ports are bound to `0.0.0.0` and host-accessible. In Kubernetes without network policies, pods can communicate directly.

**How to avoid:**

In Docker Compose: Do not expose gRPC/HTTP service ports on the host. Only Traefik needs to be on the host network:

```yaml
# BAD — service port reachable directly from host
posts-service:
  ports:
    - "8082:8082"  # remove this in production-parity setups

# GOOD — only Traefik port exposed to host
traefik:
  ports:
    - "80:80"
    - "443:443"
```

In Kubernetes: Apply network policies so only the Traefik pod namespace can reach service pods:

```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-traefik-only
  namespace: reddit-clone
spec:
  podSelector: {}  # applies to all pods in namespace
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: traefik-system
```

**Warning signs:**
- Direct `curl http://localhost:8082/api/posts` with arbitrary `X-User-ID` header succeeds
- Service ports visible in `docker ps` output
- No network policies defined in K8s manifests

**Phase to address:**
Phase 7 (API Gateway Configuration). Docker Compose service port exposure should be restricted from the first Docker Compose file written (Phase 1 infra setup). Kubernetes network policies in Phase 7.

---

### Pitfall 10: Protobuf Field Numbers Changed After First Deployment — Silent Data Corruption

**What goes wrong:**
A developer renames a proto field and renumbers it (e.g., field 2 `title` becomes field 3 `post_title`). Existing Kafka messages serialized with the old schema are consumed and deserialized with the new schema. Field 2 is now unknown — the value is silently dropped. Search service loses post titles for all messages in the Kafka topic backlog.

**Why it happens:**
Protobuf field names can be changed freely (they're for developer ergonomics), but **field numbers are the wire format**. This is documented in Protobuf best practices but easy to violate when iterating on message design.

**How to avoid:**
- Never renumber existing proto fields. Retired fields get `reserved` declarations:
  ```protobuf
  message Post {
    reserved 2;        // was "old_title" — do not reuse
    reserved "old_title";
    string title = 3; // new field
  }
  ```
- Add new optional fields with new numbers rather than changing existing ones.
- Treat proto files as the contract boundary — any change requires explicit migration review.
- For Kafka events: retain old schema Kafka messages until all consumer instances have restarted with the new schema (Kafka retention handles this via the 7-day window already configured).

**Warning signs:**
- After a proto change, Kafka consumers process messages without errors but write empty fields to Elasticsearch
- Search results correct for new posts but missing data for older posts
- gRPC response fields are empty/zero-value without any error

**Phase to address:**
Phase 2 (Auth Service proto) establishes the pattern. Document the rule in the proto directory's README from day one. Apply to every service phase.

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| Hardcode JWT secret as env var (no rotation mechanism) | Simpler setup, no secret store | Rotating the secret requires restarting all services simultaneously; invalidates all active sessions | Portfolio MVP only — document that production would use external-secrets-operator |
| Single Elasticsearch node (no replica shards) | Faster startup, less RAM | Node failure = search unavailable; no failover | Local dev only — K8s manifest should configure 1 replica shard minimum |
| `ReadMessage` (auto-commit) for Kafka consumers | Less code | Message loss on consumer crash | Never for the Search service indexing pipeline; acceptable for low-stakes logging consumers |
| Skip `hot_score` index; compute on read | Simpler schema | Feed queries degrade quadratically with post count | Never — the index is 2 lines of SQL; add it from day one |
| Services expose all ports in Docker Compose | Easy local debugging | Bypasses gateway auth; security hole | Dev convenience only; document the security implication clearly |
| Use `adjacency list` (parent_id) with recursive Go code instead of DB CTE | Simpler Go code | N+1 DB queries per comment tree load | Never for comment tree rendering — write the CTE query once and reuse |
| No resource limits on K8s pods | Easier manifest writing | One runaway pod can starve the entire node; HPA cannot function without resource requests | Never — resource requests are required for HPA to work at all |
| Dynamic Elasticsearch mapping | Zero setup | Type conflicts corrupt index; requires re-index to fix | Never — create explicit mappings before any indexing |

---

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| gRPC-Gateway + Traefik | Traefik routes to the HTTP port (:808X) but the proto service runs on gRPC port (:5005X). Routing to the gRPC port directly returns HTTP/2 frames that Traefik cannot parse as JSON REST | Route Traefik to the gRPC-Gateway HTTP port (:808X) only. The Go binary listens on both ports; the HTTP port is the REST translation layer |
| gRPC-Gateway HTTP status codes | gRPC `codes.NotFound` maps to HTTP 404 by default, but `codes.InvalidArgument` maps to 400, not 422. Custom status codes require `grpc.SetHeader(ctx, metadata.Pairs("x-http-code", "201"))` + a `ForwardResponseOption` | Register a `WithForwardResponseOption` modifier and a `WithErrorHandler` on the gateway mux to control HTTP status mapping explicitly |
| Kafka `kafka-go` + Kubernetes | Kafka advertised listener is `kafka:9092` (internal Docker DNS). Outside the Docker network, this resolves to nothing. Kubernetes pods in `reddit-infra` namespace reach Kafka as `kafka.reddit-infra.svc.cluster.local:9092` | Set `KAFKA_ADVERTISED_LISTENERS` correctly per environment. In K8s, use the full service DNS name in `KAFKA_BROKERS` env var |
| Elasticsearch go-elasticsearch client + bulk | `go-elasticsearch` v8 uses a typed client API that generates different request body format than v7. The index endpoint changed from `/_doc/{id}` to `/{index}/_doc/{id}` | Use `go-elasticsearch` v8 typed client consistently. Do not mix v7 and v8 API calls |
| Next.js Route Handler as BFF proxy | `fetch()` in Route Handlers does not automatically forward the incoming `Authorization` header to the backend API gateway | Explicitly read the cookie, extract the JWT, and add `Authorization: Bearer {token}` to the upstream fetch call in every Route Handler |
| Traefik Docker label `@docker` vs `@file` middleware reference | In Docker Compose, middlewares defined via labels must be referenced as `jwt-auth@docker`, not `jwt-auth`. In Kubernetes IngressRoute, they're referenced as `jwt-auth@kubernetescrd` | Always include the provider suffix when referencing middlewares across definition boundaries |
| PostgreSQL per-service + Kubernetes | Each service needs its own `postgres-{service}` Deployment + PersistentVolumeClaim. Port-forwarding for local debugging collides if all instances use the same host port | In Docker Compose, map each Postgres to a different host port (5432, 5433, 5434, 5435). In K8s, use internal ClusterIP only; debug via `kubectl port-forward` per instance |

---

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| Hot score computed on read (ORDER BY formula) | Feed page load > 200ms; DB CPU spike on feed requests | Store `hot_score` column, recompute at vote time, index on `(community_id, hot_score DESC)` | ~500 posts per community |
| Comment tree N+1 queries | Comment page load time = O(comment count); slow for popular posts | Single recursive CTE query; return flat list, client reconstructs tree | ~50 comments per post |
| No HPA resource requests | HPA reports `<unknown>/70%` for CPU metric; autoscaling never triggers | Set explicit `resources.requests.cpu` and `resources.requests.memory` on every Deployment | From first K8s deploy — HPA is broken without resource requests |
| No Redis pipeline for vote score update | Each vote = 3 separate Redis commands (GET sorted set, INCR, SET with TTL) | Use `redis.Pipeline()` to batch the three commands into one round trip | ~100 votes/sec sustained |
| Elasticsearch 1-second refresh lag on search after write | User creates post, immediately searches, doesn't find it | Expected behavior — document this as intentional eventual consistency; do not force `refresh=true` on index calls (it serializes writes, destroying throughput) | Every write — this is normal; prevent user confusion with UI messaging |
| gRPC max message size default (4MB) exceeded | Large post bodies or comment trees return `codes.ResourceExhausted` | Set `grpc.MaxRecvMsgSize(1024*1024*16)` and `grpc.MaxSendMsgSize(1024*1024*16)` on both client and server | Post body near 4MB, or comment tree with 500+ comments returned in one call |

---

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| JWT secret same across environments (dev = prod) | Dev secret leak exposes prod tokens | Distinct secrets per environment via Kubernetes Secrets; never hardcode in code |
| `X-User-ID` header accepted from any caller | Privilege escalation — any client can impersonate any user | Services only callable through Traefik (network policy); strip incoming `X-User-ID` headers at the gateway, re-set from validated JWT claims only |
| Kafka broker exposed on Docker host (`9092:9092`) | Any process on the host can produce/consume any event; vote manipulation possible | In Docker Compose, do not expose Kafka port to host. `9092:9092` only needed if using Kafka tools from outside the compose network; use `docker exec` instead |
| No `terminationGracePeriodSeconds` + `preStop` hook | In-flight gRPC requests are dropped when pod receives SIGTERM; callers see `codes.Unavailable` | Add `preStop: exec: ["sleep", "5"]` and set `terminationGracePeriodSeconds: 30` on all service Deployments; gRPC server calls `GracefulStop()` on SIGTERM |
| bcrypt rounds too low | Password hashing is fast; brute-force attacks succeed faster | Use `bcrypt.DefaultCost` (10) minimum; prefer cost 12 for registration (registration is infrequent; cost 12 is imperceptible to users) |
| CORS wildcard (`*`) on gRPC-Gateway HTTP ports | Any origin can make authenticated cross-origin requests | In production, set explicit `Access-Control-Allow-Origin` to the frontend domain only; wildcard only in local dev |

---

## UX Pitfalls

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| Optimistic vote UI not reconciled on error | User upvotes, vote fails silently, displayed count is wrong permanently | Show optimistic update immediately; revert on API error with a toast notification ("Vote failed, try again") |
| Search shows results from deleted posts | User clicks a search result and gets 404 | Search service must consume `post.deleted` Kafka events and remove documents from the index; verify deletion consumer is wired |
| Comment tree collapses on vote | User votes on a comment, page re-renders, tree collapses to top | Keep tree state in client-side state (not full page reload); vote submits via async fetch, updates count in place |
| Feed pagination resets on vote | User is on page 3, votes, page reloads to page 1 | Use cursor-based pagination (`after=<cursor>`), not page numbers; cursor survives votes without losing position |
| Search returns stale data immediately after post edit | User edits post, searches, sees old title | Acknowledge eventual consistency in UI: "Search results may take a few seconds to update" — 1-second Elasticsearch refresh interval is intentional |
| Empty state on search gives no guidance | User searches an empty community, sees blank page | Always render "No results for X" with suggestions; never a blank white screen |

---

## "Looks Done But Isn't" Checklist

- [ ] **Voting:** Verify `ON CONFLICT DO UPDATE` is in the SQL, not just `INSERT`. Test double-click scenario — vote count must not increment twice.
- [ ] **Comment tree:** Verify that the `ListComments` response returns the full tree in one request, not one-per-comment. Check with a post that has 50+ comments.
- [ ] **Search after delete:** Create a post, index it, delete it, search for it — should return zero results. Requires the `post.deleted` Kafka consumer in Search service.
- [ ] **Search after edit:** Update a post title, wait 2 seconds, search old title — should return zero results. Requires `post.updated` consumer updating the index document.
- [ ] **gRPC keepalive:** Let all services idle for 5 minutes, then make a cross-service call. Should succeed without reconnect errors in logs.
- [ ] **Kafka at-least-once:** Kill the Search service mid-consumption, restart it, verify no posts are missing from search index.
- [ ] **Auth at logout:** After logout, verify the JWT still fails at Traefik (wait for 15-min TTL expiry or verify Redis blacklist is checked). Token must not be reusable after logout.
- [ ] **K8s HPA:** Verify `kubectl get hpa` shows actual CPU percentages, not `<unknown>/70%`. If unknown, resource requests are missing.
- [ ] **Graceful shutdown:** Deploy a new image version, observe zero `codes.Unavailable` errors in gateway logs during rollout. Requires `preStop` hook.
- [ ] **BFF proxy auth forwarding:** Open browser DevTools, verify the `Authorization` header is present on API calls from Next.js Route Handlers. Verify the JWT is NOT accessible via JavaScript (HttpOnly cookie check).

---

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| Elasticsearch index corruption (wrong types) | HIGH | Delete index, re-create with explicit mappings, replay all Kafka events from offset 0 (requires Kafka topic retention to still have events) |
| Vote count corruption (missing unique constraint) | HIGH | Write a migration that detects duplicate `(user_id, post_id)` pairs, keeps most recent direction, deletes duplicates. Recalculate all `hot_score` values. Audit for anomalous scores first. |
| Proto field number collision (data already in Kafka) | MEDIUM | Add `reserved` declarations, bump to new field numbers. Deploy consumers before producers. Old messages in topic will have empty new fields — acceptable since they were already being dropped. |
| Search missing posts after consumer crash (auto-commit) | MEDIUM | Earliest recovery: reset consumer group offset to beginning of topic and re-index (`kafka-go` reader `SetOffset`). Requires making the index upsert idempotent (use post_id as `_id`). |
| gRPC connection starvation (no keepalive) | LOW | Add keepalive parameters and redeploy. K8s rolling update handles this without downtime. |
| Hot score unindexed (slow feeds) | LOW | `CREATE INDEX CONCURRENTLY idx_posts_community_hot ON posts(community_id, hot_score DESC)` — runs without locking the table. Feed queries immediately benefit. |

---

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| gRPC connection keepalive | Phase 2 (Auth Service) | Idle 5 min, cross-service call succeeds, no reconnect logs |
| Kafka explicit commit (at-least-once) | Phase 5 (Search Service) | Kill consumer mid-batch, restart, verify no missing documents |
| Vote idempotency UPSERT | Phase 3 (Posts Service) | Double-submit vote API, count does not increment twice |
| Hot score pre-computed + indexed | Phase 3 (Posts Service schema) | `EXPLAIN` feed query shows index scan, not seq scan |
| Comment tree CTE | Phase 4 (Comments Service) | Single DB query in logs per `ListComments` call |
| Elasticsearch explicit mappings | Phase 5 (Search Service startup) | `GET /posts/_mapping` returns full explicit field definitions before first index |
| Elasticsearch bulk error checking | Phase 5 (Search Service) | Force a mapping error, verify it appears in service logs |
| Service authorization logic | Phase 3 (Posts Service) | Attempt to edit another user's post — expect 403 |
| X-User-ID header injection | Phase 1 (Docker Compose) + Phase 7 (K8s network policy) | Direct curl to service port with fake header — must fail or be unreachable |
| Protobuf field numbering | Phase 2 (proto directory README) | Proto review checklist on every PR that touches .proto files |
| Traefik Docker socket exposure | Phase 1 (Docker Compose) | No service ports except Traefik in `ports:` section |
| Graceful shutdown | Phase 7 (K8s Deployments) | Zero error logs during `kubectl rollout restart` |
| Next.js BFF auth forwarding | Phase 8 (Frontend) | DevTools: Authorization header present on API calls, not in JS-readable cookie |

---

## Sources

- gRPC-Go keepalive documentation: `github.com/grpc/grpc-go/blob/master/Documentation/keepalive.md` — HIGH confidence (Context7 `/grpc/grpc-go`)
- gRPC-Go anti-patterns: `github.com/grpc/grpc-go/blob/master/Documentation/anti-patterns.md` — HIGH confidence (Context7 `/grpc/grpc-go`)
- gRPC-Go retry policy: `github.com/grpc/grpc-go/blob/master/examples/features/retry/README.md` — HIGH confidence (Context7 `/grpc/grpc-go`)
- gRPC-Gateway error handling and HTTP status codes: `github.com/grpc-ecosystem/grpc-gateway/blob/main/docs/docs/mapping/customizing_your_gateway.md` — HIGH confidence (Context7 `/grpc-ecosystem/grpc-gateway`)
- kafka-go consumer groups and explicit commits: `github.com/segmentio/kafka-go/blob/main/README.md` — HIGH confidence (Context7 `/segmentio/kafka-go`)
- Elasticsearch near-real-time search and refresh interval: `elastic.co/guide/en/elasticsearch/reference/8.19/near-real-time.html` — HIGH confidence (Context7 `/websites/elastic_co_guide_en_elasticsearch_reference_8_19`)
- Elasticsearch dynamic mapping and explicit mappings: `elastic.co/guide/en/elasticsearch/reference/8.19/dynamic.html` — HIGH confidence
- Elasticsearch bulk API error handling: `elastic.co/guide/en/elasticsearch/reference/8.19/docs-bulk.html` — HIGH confidence
- Elasticsearch shard sizing: `elastic.co/guide/en/elasticsearch/reference/8.19/size-your-shards.html` — HIGH confidence
- Kubernetes HPA resource metrics: `kubernetes.io/docs/concepts/workloads/autoscaling/horizontal-pod-autoscale` — HIGH confidence (Context7 `/websites/kubernetes_io`)
- Kubernetes liveness/readiness/startup probes: `kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes` — HIGH confidence
- Kubernetes preStop hook and graceful shutdown: `kubernetes.io/docs/tutorials/services/pods-and-endpoint-termination-flow` — HIGH confidence
- Traefik JWT middleware claim forwarding: `doc.traefik.io/traefik-hub/api-gateway/expose/middleware` — HIGH confidence (Context7 `/websites/doc_traefik_io_traefik`)
- Traefik router priority and middleware reference: `doc.traefik.io/traefik/reference/routing-configuration/http/routing/rules-and-priority` — HIGH confidence
- Next.js Server Components data fetching and cookie forwarding: `github.com/vercel/next.js/blob/canary/docs/01-app/02-guides/data-security.mdx` — HIGH confidence (Context7 `/vercel/next.js`)
- Next.js authentication proxy pattern: `github.com/vercel/next.js/blob/canary/docs/01-app/02-guides/authentication.mdx` — HIGH confidence
- Reddit hot ranking algorithm: open-source canonical formula (well-documented since 2009)
- ARCHITECTURE.md for this project: `/Users/I570118/Downloads/Reddit Clone/.planning/research/ARCHITECTURE.md`
- FEATURES.md for this project: `/Users/I570118/Downloads/Reddit Clone/.planning/research/FEATURES.md`

---
*Pitfalls research for: Reddit Clone Microservices (Go, gRPC, Kafka, Elasticsearch, Kubernetes)*
*Researched: 2026-05-08*
