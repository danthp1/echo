# Architecture Patterns

**Domain:** Reddit Clone — Microservices with Go, gRPC, Kubernetes
**Researched:** 2026-05-08
**Confidence:** HIGH (verified against official gRPC-Go, Traefik, Kubernetes, Next.js, Kafka, Elasticsearch docs)

---

## System Overview

The system uses a **feature-based microservice split** with Traefik as the API Gateway and
gRPC-Gateway bridging REST clients (browser/Next.js) to internal gRPC services. All services
are stateless containers; state lives in per-service PostgreSQL databases, a shared Redis
cluster, Kafka topics, and an Elasticsearch cluster.

```
Browser / Next.js Frontend
         |
         | HTTPS (REST/JSON)
         v
 ┌──────────────────┐
 │   Traefik v3     │  ← API Gateway + Ingress Controller
 │  (port 80/443)   │    JWT validation via middleware
 └────────┬─────────┘
          │ internal gRPC (HTTP/2)
          ├──────────────────────────────────────────┐
          │                                          │
          v                                          v
 ┌────────────────┐                       ┌─────────────────┐
 │  Auth Service  │                       │  Posts Service  │
 │  :50051 gRPC   │◄──────────────────────│  :50052 gRPC    │
 │  :8081 HTTP    │  ValidateToken call   │  :8082 HTTP     │
 └────────┬───────┘                       └────────┬────────┘
          │ Redis (sessions)                        │ Kafka (vote.cast)
          v                                         v
 ┌────────────────┐                       ┌─────────────────┐
 │  Redis Cluster │                       │ Comments Service│
 │  :6379         │                       │  :50053 gRPC    │
 └────────────────┘                       │  :8083 HTTP     │
                                          └────────┬────────┘
 ┌────────────────┐  Kafka (post.created)          │
 │ Search Service │◄───────────────────────────────┘
 │  :50054 gRPC   │  Kafka (comment.created)
 │  :8084 HTTP    │  Kafka (post.updated)
 └────────┬───────┘
          │ Elasticsearch
          v
 ┌─────────────────┐
 │ Elasticsearch   │
 │  :9200          │
 └─────────────────┘

 ┌─────────────────────┐
 │  Messaging Service  │
 │  :50055 gRPC        │
 │  :8085 HTTP         │
 └─────────────────────┘

 ┌─────────────────────┐
 │   Kafka Broker      │
 │  :9092              │
 └─────────────────────┘
```

---

## Component Boundaries

### 1. Auth Service

**Owns:** User accounts, credentials, JWT lifecycle, refresh tokens.

| Responsibility | Detail |
|---------------|--------|
| User registration | Hash password (bcrypt), persist to `auth_db.users` |
| Login | Verify password, issue JWT access token (15 min TTL) + refresh token (7 days) |
| Token refresh | Validate refresh token from Redis, issue new access token |
| Logout | Delete refresh token from Redis; access token expires naturally |
| Token validation | gRPC endpoint `ValidateToken(token) → UserClaims` called by gateway and other services |
| User identity data | `user_id`, `username`, `email`, `created_at` only — profile details owned by Posts service |

**Database:** `auth_db` (PostgreSQL) — tables: `users`, `refresh_tokens`

**Redis:** Key `refresh:{user_id}:{token_id}` → TTL 7 days. Also key `session:{jti}` for
token revocation blacklist (optional but valuable for logout).

**Does NOT own:** Post history, karma, community membership, profile display data.

**gRPC service:**
```protobuf
service AuthService {
  rpc Register(RegisterRequest) returns (RegisterResponse);
  rpc Login(LoginRequest) returns (LoginResponse);
  rpc RefreshToken(RefreshTokenRequest) returns (RefreshTokenResponse);
  rpc Logout(LogoutRequest) returns (LogoutResponse);
  rpc ValidateToken(ValidateTokenRequest) returns (UserClaims);
}
```

---

### 2. Posts Service

**Owns:** Posts, communities (subreddits), votes on posts, community membership, user profiles
(display data: bio, avatar URL, karma aggregates).

| Responsibility | Detail |
|---------------|--------|
| Community CRUD | Create/join/list communities; store in `posts_db.communities` |
| Post CRUD | Create/edit/delete posts (text, link, image URL) in `posts_db.posts` |
| Post voting | Record vote in `posts_db.post_votes`; publish `vote.cast` event to Kafka |
| Karma aggregates | Denormalized `karma` column on `users` table (mirror of auth user_id) updated via Kafka consumer |
| Feed/listing | Paginated post lists sorted by hot/new/top score |
| Community membership | `posts_db.memberships` table |

**Database:** `posts_db` (PostgreSQL) — tables: `posts`, `communities`, `post_votes`,
`memberships`, `user_profiles`

**Redis:** Hot post scores cached as sorted sets: `hot:{community_id}` → post_id scores.
TTL 5 minutes. Cache invalidated on new votes via Kafka consumer within service.

**Kafka produces:**
- `post.created` — payload: `{post_id, community_id, title, body, author_id, created_at}`
- `post.updated` — payload: `{post_id, title, body, updated_at}`
- `post.deleted` — payload: `{post_id}`
- `vote.cast` (post) — payload: `{target_id, target_type:"post", user_id, direction, delta}`

**Does NOT own:** Comments, direct messages, search index.

**gRPC service:**
```protobuf
service PostsService {
  rpc CreatePost(CreatePostRequest) returns (Post);
  rpc GetPost(GetPostRequest) returns (Post);
  rpc ListPosts(ListPostsRequest) returns (ListPostsResponse);
  rpc UpdatePost(UpdatePostRequest) returns (Post);
  rpc DeletePost(DeletePostRequest) returns (DeletePostResponse);
  rpc VotePost(VotePostRequest) returns (VotePostResponse);
  rpc CreateCommunity(CreateCommunityRequest) returns (Community);
  rpc GetCommunity(GetCommunityRequest) returns (Community);
  rpc JoinCommunity(JoinCommunityRequest) returns (JoinCommunityResponse);
  rpc GetUserProfile(GetUserProfileRequest) returns (UserProfile);
}
```

---

### 3. Comments Service

**Owns:** Threaded comments on posts, votes on comments.

| Responsibility | Detail |
|---------------|--------|
| Comment CRUD | Nested comments via `parent_comment_id` (adjacency list); stored in `comments_db.comments` |
| Comment voting | `comments_db.comment_votes`; publishes `vote.cast` event (target_type:"comment") |
| Comment tree | Recursive CTE query for thread rendering; max depth enforced at 8 levels |

**Database:** `comments_db` (PostgreSQL) — tables: `comments`, `comment_votes`

**Redis:** Comment count per post cached as `comment_count:{post_id}`. Invalidated on new comment.

**Kafka produces:**
- `comment.created` — payload: `{comment_id, post_id, parent_comment_id, author_id, body, created_at}`
- `comment.deleted` — payload: `{comment_id, post_id}`
- `vote.cast` (comment) — payload: `{target_id, target_type:"comment", user_id, direction, delta}`

**Calls (gRPC):** Auth service `ValidateToken` — to verify author identity on write operations.
Does NOT query Posts service directly; post_id is a foreign key by value (not enforced cross-DB).

**gRPC service:**
```protobuf
service CommentsService {
  rpc CreateComment(CreateCommentRequest) returns (Comment);
  rpc GetComment(GetCommentRequest) returns (Comment);
  rpc ListComments(ListCommentsRequest) returns (ListCommentsResponse);
  rpc DeleteComment(DeleteCommentRequest) returns (DeleteCommentResponse);
  rpc VoteComment(VoteCommentRequest) returns (VoteCommentResponse);
}
```

---

### 4. Search Service

**Owns:** Elasticsearch index; no PostgreSQL. Acts as a pure read-side projection of content
published by Posts and Comments via Kafka.

| Responsibility | Detail |
|---------------|--------|
| Index posts | Consumes `post.created`, `post.updated`, `post.deleted` — upserts/deletes docs in `posts` index |
| Index comments | Consumes `comment.created`, `comment.deleted` — upserts/deletes docs in `comments` index |
| Index communities | Consumes `community.created` — upserts in `communities` index |
| Full-text search | Exposes `Search(query, type, filters) → SearchResults` gRPC endpoint |
| No writes from users | Read-only for clients; write path is exclusively via Kafka |

**Database:** None (PostgreSQL). State is Elasticsearch only.

**Elasticsearch indices:**
- `posts` — fields: `post_id`, `community_id`, `title`, `body`, `author_id`, `score`, `created_at`
- `communities` — fields: `community_id`, `name`, `description`, `member_count`

**Kafka consumes:**
- `post.created`, `post.updated`, `post.deleted`
- `comment.created`, `comment.deleted`
- `community.created`

**Lag tolerance:** Search index can be seconds behind (eventual consistency acceptable).

**gRPC service:**
```protobuf
service SearchService {
  rpc Search(SearchRequest) returns (SearchResponse);
}
```

---

### 5. Messaging Service

**Owns:** Direct messages (DMs) between users.

| Responsibility | Detail |
|---------------|--------|
| Send message | Store in `messaging_db.messages`; sender/recipient by user_id (from JWT claims) |
| List conversations | Paginated inbox; group messages by conversation (sender+recipient pair) |
| Read receipts | Mark messages as read; `read_at` timestamp |
| No real-time push | Polling-based for portfolio scope; WebSocket upgrade is future work |

**Database:** `messaging_db` (PostgreSQL) — tables: `messages`, `conversations`

**Redis:** Unread message count per user: `unread:{user_id}` → counter. Incremented on send,
decremented on read.

**Kafka:** Does not produce or consume (DMs are synchronous request-response for MVP).

**Calls (gRPC):** Auth service `ValidateToken` for write authorization.

**gRPC service:**
```protobuf
service MessagingService {
  rpc SendMessage(SendMessageRequest) returns (Message);
  rpc ListConversations(ListConversationsRequest) returns (ListConversationsResponse);
  rpc GetMessages(GetMessagesRequest) returns (GetMessagesResponse);
  rpc MarkRead(MarkReadRequest) returns (MarkReadResponse);
}
```

---

### 6. API Gateway (Traefik v3)

**Owns:** External ingress, routing, JWT validation, rate limiting. Not a custom service —
uses Traefik with configuration.

| Responsibility | Detail |
|---------------|--------|
| Route HTTP → gRPC-HTTP | Each Go service exposes an HTTP/1.1 + gRPC port; Traefik routes by path prefix |
| JWT validation | Traefik JWT middleware validates token signature using shared secret (Kubernetes Secret) |
| Claim forwarding | Validated JWT claims forwarded as headers: `X-User-ID`, `X-Username`, `X-User-Role` |
| Auth bypass | `/api/auth/login`, `/api/auth/register` routes skip JWT middleware |
| Rate limiting | Traefik `rateLimit` middleware on write endpoints |
| TLS termination | Traefik handles HTTPS; internal services communicate over plain HTTP/gRPC |

**Why validate at gateway, not services:** Gateway validation avoids redundant crypto per
service call; services trust `X-User-ID` header set by gateway. Internal gRPC calls between
services (e.g., Comments → Auth) use a separate internal validation path with a service
account token, not the user JWT.

**Routing table:**
```
/api/auth/*      → auth-service:8081      (no JWT required for /login, /register)
/api/posts/*     → posts-service:8082     (JWT required)
/api/comments/*  → comments-service:8083  (JWT required)
/api/search/*    → search-service:8084    (no JWT required for read)
/api/messages/*  → messaging-service:8085 (JWT required)
/                → frontend:3000          (no JWT; Next.js handles its own auth state)
```

---

### 7. Next.js Frontend

**Owns:** UI rendering, browser session cookies, client-side state. No separate BFF service.

| Responsibility | Detail |
|---------------|--------|
| SSR pages | Server Components fetch from gateway (posts list, community pages) — SEO-friendly |
| API Route Handlers | Act as a thin BFF proxy (`/api/[...slug]/route.ts`) — forward requests to gateway, add Authorization header from cookie |
| Session cookie | HttpOnly cookie stores JWT; never exposed to client-side JS |
| Static assets | Next.js `public/` dir; fonts, images served by Next.js container |

**Why not a separate BFF service:** Next.js Route Handlers already provide server-side
request interception. A separate Go BFF would duplicate routing with no benefit for this
scope. The Next.js container is its own deployment unit; if it grows, extract later.

**Data flow:** Browser → Next.js Route Handler → API Gateway → Microservice → Response.

---

## Data Ownership Map

| Entity | Owner Service | Other Services Access Via |
|--------|--------------|--------------------------|
| users (credentials) | Auth | gRPC `ValidateToken` returns user_id |
| user profiles (display) | Posts | gRPC `GetUserProfile` |
| communities | Posts | gRPC `GetCommunity`; Kafka event for Search |
| posts | Posts | Kafka events for Search; post_id by value for Comments |
| post votes | Posts | Kafka `vote.cast` event |
| comments | Comments | Kafka events for Search |
| comment votes | Comments | Kafka `vote.cast` event |
| direct messages | Messaging | No cross-service access |
| search index | Search | gRPC `Search` |
| sessions/tokens | Auth + Redis | Redis key lookup |

**Cross-service DB rule:** No service queries another service's PostgreSQL directly. All
cross-service data access goes through gRPC calls or Kafka events. This is the database-per-service
boundary enforced architecturally.

---

## Data Flow Directions

### Write flow (Post creation)
```
Browser POST /api/posts
  → Gateway (validate JWT, extract X-User-ID)
  → Posts Service HTTP :8082
    → Write to posts_db.posts
    → Produce post.created to Kafka
      → Search Service consumes → index into Elasticsearch
  → 201 response to browser
```

### Vote flow (Post upvote — eventual consistency)
```
Browser PUT /api/posts/{id}/vote
  → Gateway → Posts Service
    → Upsert posts_db.post_votes (idempotent by user_id + post_id)
    → INCR/DECR Redis sorted set hot:{community_id}
    → Produce vote.cast to Kafka
      (downstream consumers for future notifications)
  → 200 response (optimistic — browser already updated count)
```

### Search flow
```
Browser GET /api/search?q=golang
  → Gateway (no JWT required)
  → Search Service HTTP :8084
    → Query Elasticsearch posts + communities indices
  → 200 response with ranked results
```

### Authentication flow
```
Browser POST /api/auth/login
  → Gateway (JWT middleware SKIPPED for this route)
  → Auth Service HTTP :8081
    → Verify credentials → bcrypt compare
    → Generate JWT (HS256, 15 min) + refresh token (UUID)
    → Store refresh token in Redis: refresh:{user_id}:{jti} TTL 7d
    → Return {access_token, refresh_token}
  → Next.js Route Handler sets HttpOnly cookie
  → 200 response
```

### Inter-service gRPC call (Comments → Auth for token validation)
```
Comments Service receives CreateComment via gateway
  → Gateway already validated JWT, passes X-User-ID header
  → Comments Service trusts X-User-ID (no second JWT validation needed)
  → Writes comment with author_id = X-User-ID
```
Note: Direct gRPC Auth calls from other services are used only for admin/internal operations
where user context from gateway headers is insufficient.

---

## Kafka Topic Structure

| Topic | Partitioning Key | Producers | Consumers | Retention |
|-------|-----------------|-----------|-----------|-----------|
| `post.created` | `community_id` | Posts | Search | 7 days |
| `post.updated` | `post_id` | Posts | Search | 7 days |
| `post.deleted` | `post_id` | Posts | Search | 7 days |
| `comment.created` | `post_id` | Comments | Search | 7 days |
| `comment.deleted` | `post_id` | Comments | Search | 7 days |
| `community.created` | `community_id` | Posts | Search | 7 days |
| `vote.cast` | `target_id` | Posts, Comments | (future: notification service) | 3 days |

**Vote counting rationale:** Vote counts are maintained synchronously in PostgreSQL by the
owning service (Posts, Comments). Kafka `vote.cast` events are for downstream fanout only
(future notifications, activity feeds). The source of truth for vote count is the DB, not
Kafka. This avoids event replay complexity for MVP.

**Consumer group IDs:**
- `search-service` — consumes all indexing topics
- `posts-service` — consumes `vote.cast` for karma updates (future)

---

## gRPC Port Conventions

| Service | gRPC Port | HTTP/REST Port | Purpose of HTTP port |
|---------|-----------|---------------|---------------------|
| Auth | 50051 | 8081 | gRPC-Gateway REST proxy + health |
| Posts | 50052 | 8082 | gRPC-Gateway REST proxy + health |
| Comments | 50053 | 8083 | gRPC-Gateway REST proxy + health |
| Search | 50054 | 8084 | gRPC-Gateway REST proxy + health |
| Messaging | 50055 | 8085 | gRPC-Gateway REST proxy + health |

**Each Go service runs two listeners:**
1. gRPC server on `:5005X` — used for direct inter-service calls
2. gRPC-Gateway HTTP multiplexer on `:808X` — used by Traefik for external routing

This pattern is verified in gRPC-Gateway docs: run both in same binary, gRPC listener for
internal mesh, HTTP listener for gateway ingress.

---

## Local Development Architecture (Docker Compose)

### Service Graph with Port Assignments

```yaml
# Ports: host:container
services:
  traefik:         80:80, 443:443, 8080:8080 (dashboard)
  frontend:        3000:3000
  auth-service:    8081:8081, 50051:50051
  posts-service:   8082:8082, 50052:50052
  comments-service: 8083:8083, 50053:50053
  search-service:  8084:8084, 50054:50054
  messaging-service: 8085:8085, 50055:50055

  # Infrastructure
  postgres-auth:    5432:5432
  postgres-posts:   5433:5432
  postgres-comments: 5434:5432
  postgres-messages: 5435:5432
  redis:            6379:6379
  kafka:            9092:9092
  zookeeper:        2181:2181
  elasticsearch:    9200:9200, 9300:9300
  kibana:           5601:5601   # dev only, not in K8s manifests
```

### Health Check Pattern

Each Go service exposes `GET /health` on its HTTP port returning `{"status":"ok"}`.
Docker Compose `depends_on` with `condition: service_healthy` ensures startup ordering.

**Startup order:**
1. PostgreSQL instances (each with `pg_isready` healthcheck)
2. Redis (ping healthcheck)
3. Zookeeper → Kafka (topic creation in init container)
4. Elasticsearch (cluster health API)
5. Auth, Posts, Comments, Messaging services (depend on their respective postgres + redis)
6. Search service (depends on kafka + elasticsearch)
7. Traefik (depends on all backend services)
8. Frontend (depends on traefik)

### Traefik Docker Provider

Traefik uses the Docker provider (label-based discovery) in Docker Compose. Each service
container carries labels:
```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.auth.rule=PathPrefix(`/api/auth`)"
  - "traefik.http.services.auth.loadbalancer.server.port=8081"
  - "traefik.http.routers.auth.middlewares=jwt-auth@file"  # skip for /login, /register
```

---

## Kubernetes Architecture

### Namespace Strategy

```
reddit-clone/           ← all application services
reddit-infra/           ← PostgreSQL, Redis, Kafka, Elasticsearch
```

Two namespaces: application and infrastructure. Keeps RBAC clean; infra namespace gets
more restrictive network policies. For portfolio, both deploy to same cluster.

### Per-Service Kubernetes Resources

Each microservice gets:
```
Deployment          ← pod spec, image, env from Secret
Service             ← ClusterIP for internal gRPC mesh
HorizontalPodAutoscaler ← min:1, max:5, CPU target 70%
```

### Ingress (Traefik Helm chart)

Traefik is deployed via Helm chart as the IngressController. A single `IngressRoute`
(Traefik CRD) replaces the standard Kubernetes Ingress resource, enabling JWT middleware
attachment per route.

```yaml
apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: reddit-clone
  namespace: reddit-clone
spec:
  entryPoints: [websecure]
  routes:
  - match: PathPrefix(`/api/auth/login`) || PathPrefix(`/api/auth/register`)
    kind: Rule
    services:
    - name: auth-service
      port: 8081
  - match: PathPrefix(`/api/posts`)
    kind: Rule
    middlewares:
    - name: jwt-auth
    services:
    - name: posts-service
      port: 8082
```

### Secrets Management (No Vault)

For portfolio scope, use **Kubernetes native Secrets** (base64 encoded, RBAC-protected).
Each service mounts its secrets as environment variables via `envFrom.secretRef`.

Secret structure per service:
```
Secret: auth-service-secrets
  DB_PASSWORD: <postgres password>
  JWT_SECRET: <signing key>
  REDIS_URL: redis://redis:6379

Secret: posts-service-secrets
  DB_PASSWORD: <postgres password>
  REDIS_URL: redis://redis:6379
  KAFKA_BROKERS: kafka:9092
```

**Note:** For portfolio demonstration, document that in production this would use
external-secrets-operator or Sealed Secrets. The architecture doesn't lock in a secrets
manager; the `envFrom.secretRef` pattern is the same regardless.

### HPA Configuration

```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: posts-service-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: posts-service
  minReplicas: 1
  maxReplicas: 5
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
```

**Stateless requirement:** All services must be stateless (no local disk, no in-memory
locks). State flows through PostgreSQL, Redis, or Kafka. This is already enforced by the
architecture — horizontal scaling works without coordination.

---

## Anti-Patterns to Avoid

### Anti-Pattern 1: Synchronous cross-service DB fan-out for feed ranking
**What goes wrong:** Posts service joins against Comments DB to show comment counts on feed.
**Why bad:** Cross-DB join requires either HTTP call per post or shared database — breaks
service isolation.
**Instead:** Comments service maintains a `comment_count:{post_id}` key in shared Redis.
Posts service reads this Redis key when building feed. No gRPC call needed for a count.

### Anti-Pattern 2: Gateway as orchestrator
**What goes wrong:** Gateway calls Auth, then Posts, then Comments and assembles a response.
**Why bad:** Gateway becomes a bottleneck with business logic; defeats microservice independence.
**Instead:** Gateway routes only. Client-side (Next.js Server Component) makes parallel
fetches: one for post data, one for comments, assembled in RSC before hydration.

### Anti-Pattern 3: JWT validation in every service
**What goes wrong:** Each service independently validates JWT on every request.
**Why bad:** Redundant crypto work; key rotation requires updating every service simultaneously.
**Instead:** Gateway validates JWT once, forwards `X-User-ID` header. Services trust this header
(enforced by network policy — only Traefik can reach services). Internal gRPC calls use service
account tokens, not user JWTs.

### Anti-Pattern 4: Kafka for vote count source of truth
**What goes wrong:** Vote counts are computed by replaying Kafka `vote.cast` events.
**Why bad:** Replay time grows with data; requires full topic retention; hard to query for
current count without consumer state.
**Instead:** PostgreSQL is the vote count source of truth (upsert on `post_votes`). Kafka
carries the event for downstream effects only. Count = `SELECT COUNT(*) FROM post_votes WHERE post_id = $1 AND direction = 1` — fast with index.

### Anti-Pattern 5: One Kafka topic per user action
**What goes wrong:** `user.123.voted.post.456` style per-entity topics.
**Why bad:** Kafka has per-partition overhead; thousands of topics degrade broker metadata performance.
**Instead:** Single `vote.cast` topic, partitioned by `target_id`. Consumer uses key-based
routing to handle specific entity types.

---

## Build Order (Dependency Graph)

Services have hard build dependencies. Building out of order means integration tests will
fail because dependencies are not available.

```
Level 0 (Infrastructure — no code dependencies):
  PostgreSQL, Redis, Kafka + Zookeeper, Elasticsearch

Level 1 (Must build first — blocks everything else):
  Auth Service
  Reason: Every other service needs to validate user tokens.
          API Gateway JWT middleware needs the signing key (shared secret).

Level 2 (Can build in parallel after Level 1):
  Posts Service
    Depends on: Auth Service (token validation for writes), Kafka (event publishing)
  Comments Service
    Depends on: Auth Service (token validation), Kafka (event publishing)
    Note: References post_id by value — does NOT need Posts Service running to build

Level 3 (Can build after Level 2):
  Search Service
    Depends on: Kafka topics (must exist), Elasticsearch (must be running)
    Kafka topics created by Posts and Comments services (auto-create or init script)
  Messaging Service
    Depends on: Auth Service only
    Can actually build at Level 2 but deprioritized (lower user impact)

Level 4 (Needs all backend services):
  API Gateway Configuration (Traefik)
    Depends on: All services registered and health-checking

Level 5 (Needs gateway):
  Next.js Frontend
    Depends on: Gateway routing table finalized
    Can develop UI components earlier against mock API
```

**Blocking dependency summary:**

| Service | Blocked Until |
|---------|--------------|
| Posts | Auth service `ValidateToken` endpoint exists |
| Comments | Auth service `ValidateToken` endpoint exists |
| Messaging | Auth service `ValidateToken` endpoint exists |
| Search | Kafka topics exist (Posts + Comments must produce at least once) |
| Gateway config | All backend services health endpoints available |
| Frontend (full) | Gateway routing complete |
| Frontend (UI) | Can start immediately with mocked API responses |

**Recommended phase build sequence:**
1. Infrastructure provisioning (Docker Compose file, K8s manifests for infra)
2. Auth Service (JWT, register, login, token validation)
3. Posts Service (communities, posts, voting — core loop)
4. Comments Service (threaded comments, voting)
5. Search Service (Kafka consumers, Elasticsearch indexing, query endpoint)
6. Messaging Service (DMs — lower priority)
7. API Gateway configuration (Traefik routes, JWT middleware)
8. Frontend (Next.js, integrate with all services)

---

## Proto File Structure

```
proto/
  auth/
    auth.proto          ← AuthService definition
  posts/
    posts.proto         ← PostsService definition
    communities.proto   ← Communities embedded in posts service
  comments/
    comments.proto      ← CommentsService definition
  search/
    search.proto        ← SearchService definition
  messaging/
    messaging.proto     ← MessagingService definition
  common/
    types.proto         ← Shared message types: Pagination, Error, UserClaims
```

Each service imports `common/types.proto` for shared types. No circular imports.
Generated Go code goes into `internal/gen/` in each service's module.

---

## Sources

- gRPC-Go official docs (Context7 `/grpc/grpc-go`): server interceptors, metadata, service registration — HIGH confidence
- gRPC-Gateway official docs (Context7 `/grpc-ecosystem/grpc-gateway`): HTTP/gRPC multiplexing pattern — HIGH confidence
- Traefik v3 docs (Context7 `/websites/doc_traefik_io_traefik`): JWT middleware, Docker Compose labels, IngressRoute — HIGH confidence
- Kubernetes official docs (Context7 `/websites/kubernetes_io`): HPA v2, Ingress, Secrets envFrom — HIGH confidence
- kafka-go docs (Context7 `/segmentio/kafka-go`): Producer/consumer, consumer groups — HIGH confidence
- Next.js docs (Context7 `/vercel/next.js`): BFF Route Handlers, proxy pattern — HIGH confidence
- go-elasticsearch docs (Context7 `/elastic/go-elasticsearch`): Index/search client API — HIGH confidence
- golang-jwt docs (Context7 `/golang-jwt/jwt`): HS256 signing, claims validation — MEDIUM confidence (source reputation medium)
- go-redis docs (Context7 `/redis/go-redis`): SET/GET with TTL, INCR, pipeline — HIGH confidence
