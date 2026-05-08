<!-- GSD:project-start source:PROJECT.md -->
## Project

**Reddit Clone — Midcentury Editorial**

Ein vollständiger Reddit-Klon mit Midcentury-Editorial-Ästhetik (Print-Magazin-Feeling der 50er/60er Jahre — Spalten, Typografie, Whitespace wie TIME oder Life Magazine). Das Projekt dient als Portfolio-Vorlage und zeigt eine produktionsreife Microservice-Architektur auf Kubernetes mit lokaler Docker-Entwicklungsumgebung. Alle Komponenten sind Free Open Source Software und horizontal skalierbar.

**Core Value:** Eine vollständig funktionsfähige Reddit-Alternative die lokal per Docker demonstriert und auf Kubernetes deployed werden kann — mit einem unverwechselbaren Midcentury-Print-Look der es von jedem anderen Klon unterscheidet.

### Constraints

- **Architecture**: Microservices (feature-based split) — Kubernetes-ready, jeder Service eine eigene Verantwortlichkeit
- **Infrastructure**: Docker Compose lokal, Kubernetes für Produktion — beide Setups müssen funktionieren
- **Tech**: Ausschließlich FOSS-Komponenten — keine proprietären Managed Services
- **Design**: Midcentury Editorial — konsequent durchgehalten, kein Stilbruch
- **Scale**: Horizontal skalierbar — Services dürfen keinen lokalen State halten
<!-- GSD:project-end -->

<!-- GSD:stack-start source:research/STACK.md -->
## Technology Stack

## Recommended Stack
### Core Languages and Runtimes
| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| Go | 1.26.3 | All backend microservices | Statically compiled, tiny containers, first-class gRPC and Kubernetes tooling, strong stdlib concurrency. The runtime of choice across the entire cloud-native Go ecosystem (containerd, etcd, Traefik, Kubernetes itself are Go). |
| Node.js | 22 LTS | Next.js frontend runtime | LTS version paired with Next.js 16. Required by Next.js App Router. |
| TypeScript | 6.0.3 | Frontend type safety | TypeScript 6 ships with full type-script isolated declarations and is the default for Next.js projects. Avoids JS runtime surprises in Next.js Server Components. |
### API Gateway
| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| Traefik | v3.6.15 (stable) | External HTTP ingress, JWT middleware, routing to services | v3.6.x is the current stable series (v3.7.0-rc.3 is in RC as of 2026-05-08). Traefik has native Docker Compose label discovery and Kubernetes IngressRoute CRDs — no additional Nginx config overhead. JWT middleware is built-in without a plugin. Single binary, FOSS (MIT). |
### Frontend
| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| Next.js | 16.2.6 | Frontend framework with SSR | App Router (Server Components + Route Handlers) gives SSR for SEO, a built-in BFF proxy pattern via Route Handlers, and the cleanest TypeScript DX. No separate BFF service needed — Route Handlers proxy to gateway and inject the HttpOnly cookie auth header server-side. |
| React | 19.2.6 | UI component model | Required by Next.js 16. React 19 ships Actions, `use()`, and better Server Component hydration. |
| Tailwind CSS | 4.3.0 | Utility-first styling for Midcentury Editorial theme | v4 drops the `tailwind.config.js` file in favor of CSS-first config — simpler setup. The utility approach lets you build a Midcentury serif/column layout without fighting a component library's opinions. Use with `@tailwindcss/typography` for editorial prose styles. |
### gRPC Stack
| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| `google.golang.org/grpc` | v1.81.0 | gRPC server and client for all Go services | The canonical gRPC-Go implementation. Used by every service for both the internal gRPC listener and inter-service calls. Interceptor chain handles logging and auth token injection. |
| `google.golang.org/protobuf` | v1.36.11 | Protobuf runtime (code generation output) | The modern protobuf-go v2 API. Required by gRPC-Go v1.81+. Replaces the deprecated `github.com/golang/protobuf`. |
| `github.com/grpc-ecosystem/grpc-gateway/v2` | v2.29.0 | Translates REST/JSON HTTP/1.1 → gRPC for external clients | Each service runs a grpc-gateway HTTP mux alongside its gRPC server. Browser and Next.js communicate via REST/JSON through Traefik; internally all calls are gRPC. Protobuf annotations drive HTTP mapping — no hand-written adapters. |
| buf CLI | v1.69.0 | Protobuf lint, breaking-change detection, code generation | Replaces raw `protoc` commands. `buf generate` with a single `buf.gen.yaml` produces Go gRPC stubs + grpc-gateway stubs + OpenAPI specs. `buf lint` enforces naming conventions. Use the `buf.build` BSR to pin googleapis/annotations dependency. |
### Database — Primary Storage
| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| PostgreSQL | 17-bookworm | Per-service relational database (auth\_db, posts\_db, comments\_db, messaging\_db) | Battle-tested FOSS, excellent JSONB for flexible fields, row-level security available, recursive CTEs for comment trees. Each service gets its own instance — database-per-service isolation. pgx is the fastest Go driver. |
| `github.com/jackc/pgx/v5` | v5.9.2 | PostgreSQL driver + connection pool (`pgxpool`) | Faster than `lib/pq` (avoids `database/sql` interface overhead for batch queries). Use `pgxpool.Pool` for connection pooling per service. Native support for PostgreSQL arrays, LISTEN/NOTIFY, and COPY. Direct context propagation. |
| `github.com/golang-migrate/migrate/v4` | v4.19.1 | SQL migration management | File-based SQL migrations (`.up.sql` / `.down.sql`). Works as CLI tool for local dev and as embedded library for service startup migration. Supports PostgreSQL natively. Each service owns its migration directory. |
### Caching and Session Store
| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| Redis | 8.6 (Docker: `redis:8.6`) | Sessions (JWT refresh tokens), hot post sorted sets, unread counters, comment counts | Redis 8.x is the current stable with Valkey compatibility. Session storage with TTL is the canonical Redis use case. Sorted sets (`ZADD`/`ZRANGE`) power the hot-feed ranking without re-querying PostgreSQL on every request. |
| `github.com/redis/go-redis/v9` | v9.19.0 | Official Go Redis client | The official Redis client with connection pooling, pipelining, and Pub/Sub. v9 API matches Redis 7+ and 8+ commands. Context-aware. Use `redis.NewClient` for single-node dev, `redis.NewClusterClient` for production K8s. |
### Async Messaging
| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| Apache Kafka | 4.0.2 (Docker: `apache/kafka:4.0.2`) | Event streaming for post/comment/vote events consumed by Search service | Kafka 4.0 removes Zookeeper entirely (KRaft-native) — eliminates the separate Zookeeper container needed by 3.x. This simplifies Docker Compose by one service. 4.0.2 is the current stable non-RC release. |
| `github.com/segmentio/kafka-go` | v0.4.51 | Pure-Go Kafka client | Pure Go (no librdkafka CGO dependency). `kafka.Writer` for producers, `kafka.Reader` with consumer groups for Search service consumers. Simpler than `confluent-kafka-go` for a portfolio project that doesn't need schema registry or exactly-once semantics. |
### Search
| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| Elasticsearch | 8.19.15 (Docker: `elasticsearch:8.19.15`) | Full-text search index for posts, communities | Use v8.19.x, NOT v9. Reason: Elasticsearch added AGPL as a license option in v8.x (August 2024 announcement "Elasticsearch Is Open Source. Again!") — satisfies the FOSS constraint. v9 is available but v8.19 is the latest stable LTS-style release with broader ecosystem compatibility. |
| `github.com/elastic/go-elasticsearch/v9` | v9.4.0 | Official Go client | Despite using the ES 8.19 Docker image, the v9 Go client is backward-compatible with ES 8.x clusters. The client version and server version do not need to match major versions. v9 client has the cleaner typed API. |
### Image Storage (Optional MVP Feature)
| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| MinIO | `RELEASE.2025-09-07T16-13-09Z` (Docker: `minio/minio:latest`) | S3-compatible object storage for post image uploads | FOSS, self-hostable, S3-API-compatible (same Go SDK as AWS S3). Used only by Posts service for image URL storage. In Docker Compose it's a single container. In K8s it's a StatefulSet with a PVC. The AWS Go SDK (`github.com/aws/aws-sdk-go-v2`) works against MinIO without changes. |
## Supporting Libraries
### Go Service Libraries
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | JWT signing (HS256) and validation | Auth service for issuing tokens. Other services trust `X-User-ID` header set by Traefik, so they do NOT import this library. Only Auth service needs JWT generation. |
| `github.com/go-playground/validator/v10` | v10.30.2 | Input validation via struct tags | Validate request structs (email format, required fields, length constraints) before writing to DB. Use on gRPC request message structs deserialized from Protobuf. |
| `go.uber.org/zap` | v1.28.0 | Structured JSON logging | Production-grade structured logging. Use `zap.NewProduction()` for JSON output in containers. Each service logs `service`, `request_id`, and `user_id` fields. Compatible with Kubernetes log aggregation (Loki, Elastic). |
| `github.com/jmoiron/sqlx` | v1.4.0 | SQL query helpers (named params, struct scan) | Use alongside `pgx/v5` when you want named query parameters and struct scanning. Optional — pgx v5 can scan rows directly, but sqlx reduces boilerplate for multi-column scans. Consider skipping if team is comfortable with pgx v5 native API. |
| `github.com/stretchr/testify` | v1.11.1 | Test assertions and mocks | Standard Go test assertion library. Use `testify/assert` for unit tests and `testify/mock` for interface mocking (e.g., mock the DB interface for service logic tests). |
| `github.com/testcontainers/testcontainers-go` | v0.42.0 | Integration tests with real DB/Redis/Kafka | Start a real PostgreSQL container in `TestMain`, run migrations, exercise the full repository layer. Eliminates in-memory DB mocking that never catches schema mistakes. Use for repository-layer integration tests only; unit tests use mocks. |
### Frontend Libraries
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `@tanstack/react-query` | 5.x (latest) | Client-side data fetching and cache | For Client Components that need reactive data (voting UI, unread counts). Server Components handle SSR; React Query handles browser-side updates without prop drilling. |
| `react-hook-form` | 7.x (latest) | Form state management | Registration, login, post creation forms. Works with zod for schema validation. |
| `zod` | 3.x (latest) | Schema validation for forms and API responses | Validate API response shapes in Route Handlers to catch contract drift early. Share schema definitions between frontend form validation and server-side API validation. |
| `@tailwindcss/typography` | 0.5.x | Tailwind typography plugin for prose styles | Required for the Midcentury Editorial look — applies consistent serif typographic hierarchy to post bodies and community descriptions. |
## Development Tools
| Tool | Purpose | Notes |
|------|---------|-------|
| buf CLI v1.69.0 | Protobuf lint + code generation | `buf generate` replaces `protoc` with plugin chains. Run via `Makefile` target. Pins `googleapis/api` and `googleapis/rpc` via `buf.lock`. |
| `protoc-gen-go` (latest via `go install`) | Generate Go structs from `.proto` | Installed via `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest`. Managed by buf. |
| `protoc-gen-go-grpc` (latest via `go install`) | Generate gRPC service interfaces | Installed via `go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest`. Managed by buf. |
| `protoc-gen-grpc-gateway` (latest via `go install`) | Generate HTTP reverse-proxy from proto annotations | Installed via `go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest`. |
| Docker Compose v2 | Local development orchestration | Use the v2 plugin (`docker compose`, not `docker-compose`). Each service gets `depends_on` with `condition: service_healthy`. |
| Helm v3 | Kubernetes package management (Traefik IngressController) | Install Traefik via official Helm chart to get IngressRoute CRDs registered. Other services use hand-written YAML manifests (simpler, more educational for portfolio). |
| `golang-migrate` CLI | Run DB migrations locally | `migrate -source file://migrations -database postgres://... up`. Also embedded in service startup via the library. |
| Makefile | Orchestrate build, generate, test, migrate tasks | Single `make generate` runs buf. `make test` runs unit + integration. `make build` builds all Docker images. Avoids shell script proliferation. |
## Installation
### Go Services (per service)
# Core
# Database
# Cache
# Messaging
# Search (Search service only)
# Auth service only
# Utilities
# Testing
### buf code generation tools
### Frontend
# Core
# Styling
# Data fetching and forms
# Dev dependencies
## Alternatives Considered
| Category | Recommended | Alternative | Why Not |
|----------|-------------|-------------|---------|
| API Gateway | Traefik v3 | Kong, nginx, Envoy | Kong requires PostgreSQL or DB for config; Nginx lacks first-class Docker label discovery; Envoy is xDS/control-plane complexity overkill for portfolio. Traefik is the simplest FOSS gateway with native Docker Compose + K8s support. |
| Kafka Go client | segmentio/kafka-go | confluent-kafka-go | confluent-kafka-go requires CGO and librdkafka — complicates Docker builds with `CGO_ENABLED=0` multi-stage images. kafka-go is pure Go, compiles to a static binary. Confluent client is better for schema registry + exactly-once, which this project does not need. |
| PostgreSQL driver | pgx/v5 | lib/pq, database/sql | lib/pq is in maintenance mode; the project authors recommend migrating to pgx. database/sql adds interface overhead for batch operations. pgx v5 has better performance and supports PostgreSQL-specific features (COPY, arrays) that lib/pq does not. |
| Search | Elasticsearch 8.19 | OpenSearch 2.x | OpenSearch (AWS fork at Apache 2.0) is a valid FOSS alternative if Elastic's AGPL creates concern. However, the go-elasticsearch client does not work with OpenSearch natively (different API surface for some queries); you would need `opensearch-go` client. Stick with Elasticsearch 8.19 + AGPL — cleaner client ecosystem. |
| Elasticsearch version | 8.19.15 | 9.x | ES v9 is available (9.4.0) but the go-elasticsearch v9 client documentation is fresher for v8 compatibility; v8.19 is the mature LTS line. Migrate to v9 when the ecosystem catches up. Note: v9 client IS backward-compatible with 8.x clusters per the official docs. |
| Object storage | MinIO | Cloudflare R2, AWS S3 | Project constraint is FOSS, self-hostable. MinIO is the only production-grade self-hosted S3-compatible store. R2 and S3 are managed cloud services. |
| Frontend framework | Next.js 16 | Remix, SvelteKit, Nuxt | Next.js has the largest ecosystem, best Go BFF proxy pattern documentation, and RSC + Route Handlers solve the SSR + auth cookie problem cleanly. Remix is a valid alternative but smaller ecosystem. SvelteKit/Nuxt are different languages from the primary skill signal. |
| Tailwind CSS | v4.3.0 | v3.x | v4 removes the need for `tailwind.config.js` (CSS-first configuration). New projects should use v4. v3 is still maintained but the migration path from v3 → v4 requires changes; starting fresh on v4 avoids that debt. |
| CSS approach | Tailwind CSS | CSS Modules, styled-components | The Midcentury Editorial design requires precise typographic control over specific elements. Tailwind v4 + `@tailwindcss/typography` provides this without a heavy runtime (no CSS-in-JS). CSS Modules work but require more boilerplate for a design-heavy project. |
| DB migrations | golang-migrate | Atlas, goose, Flyway | golang-migrate is the most widely used FOSS migration tool in the Go ecosystem. Atlas has a commercial tier; Flyway is JVM-based (adds a dependency). golang-migrate uses plain SQL files — no DSL to learn. |
| Logging | uber-go/zap | zerolog, slog (stdlib) | zap is the production standard for Go microservices. It's faster than logrus, more feature-rich than stdlib slog for structured fields with types, and has the most ecosystem support (OpenTelemetry bridge, gRPC interceptors). zerolog is a valid lightweight alternative. |
| JWT library | golang-jwt/jwt v5 | lestrrat-go/jwx | golang-jwt/jwt is the community-standard fork of the original dgrijalva/jwt-go (which is abandoned). v5 API is clean. lestrrat-go/jwx is more complete (JWK, JWE support) but overkill for HS256 signing. |
## What NOT to Use
| Avoid | Why | Use Instead |
|-------|-----|-------------|
| `github.com/golang/protobuf` | Deprecated. The old v1 protobuf API. google.golang.org/grpc v1.60+ dropped it as a direct dependency. Using it causes import conflicts with `google.golang.org/protobuf` (v2 API). | `google.golang.org/protobuf` v1.36.11 |
| `github.com/dgrijalva/jwt-go` | Abandoned (no maintenance since 2020). Has known CVE for improper token validation (CVE-2020-26160). | `github.com/golang-jwt/jwt/v5` v5.3.1 (community fork with security fixes) |
| `github.com/lib/pq` | In maintenance mode — no new features. Ecosystem has moved to pgx. Lacks pgx performance (no batch protocol, no COPY). | `github.com/jackc/pgx/v5` v5.9.2 |
| Zookeeper (with Kafka) | Kafka 4.0 removed Zookeeper entirely (KRaft is the only mode). Running a separate Zookeeper container adds complexity with zero benefit. Any tutorial/article showing Zookeeper + Kafka 3.x is outdated for this stack. | Use `apache/kafka:4.0.2` — KRaft mode is built in, no separate container needed. |
| `github.com/olivere/elastic` | Unofficial third-party Elasticsearch Go client. Not maintained for ES v8+. The official `go-elasticsearch/v9` client is now the correct choice with typed API support. | `github.com/elastic/go-elasticsearch/v9` v9.4.0 |
| gRPC `v1.x` interceptor pattern with global error handlers | Older gRPC-Go tutorials show global error interceptors that swallow context cancellations. Use per-RPC contexts and return proper gRPC status codes (`codes.NotFound`, `codes.Unauthenticated`) — Traefik and the gateway handle HTTP status mapping via gRPC-gateway. | Proper gRPC status codes via `google.golang.org/grpc/status` and `google.golang.org/grpc/codes` |
| Next.js Pages Router | Legacy routing system. App Router is stable since Next.js 13.4 and is the recommended model for all new projects. Pages Router has no Server Components — you lose SSR data fetching optimization and the clean BFF Route Handler pattern. | Next.js App Router (`app/` directory) |
| `docker-compose` v1 (Python binary) | Deprecated and removed from Docker Desktop. The v2 plugin is `docker compose` (Go binary, built into Docker CLI). Shell scripts and Makefiles must use `docker compose`, not `docker-compose`. | Docker Compose v2 plugin: `docker compose up` |
| Elasticsearch SSPL / Elastic License v2 | The project constraint is FOSS. Elasticsearch versions 7.11–8.x with only SSPL or ELv2 licenses are not OSI-approved open source. **Use ES 8.19+ which offers AGPL as a license option** — AGPL is OSI-approved. The Docker Hub image `elasticsearch:8.19.15` ships with AGPL as an available license since Elastic's August 2024 re-open-source announcement. | `elasticsearch:8.19.15` with AGPL license selection |
| Shared PostgreSQL instance across services | Defeats the database-per-service isolation pattern. If two services share a DB, their schemas become coupled and independent deployment breaks. | Separate PostgreSQL container per service: `postgres-auth:5432`, `postgres-posts:5433`, `postgres-comments:5434`, `postgres-messages:5435` |
## Stack Patterns by Context
- Use individual `postgres:17-bookworm` containers with host-port offsets (5432, 5433, 5434, 5435)
- Use `apache/kafka:4.0.2` with `KAFKA_PROCESS_ROLES=broker,controller` (KRaft, no Zookeeper container)
- Use `redis:8.6` single-node (not cluster)
- Use `elasticsearch:8.19.15` single-node with `discovery.type=single-node` and `xpack.security.enabled=false`
- Use Traefik Docker provider (label-based discovery, no static config file)
- Use `minio/minio:latest` with a local volume mount for image storage
- PostgreSQL: StatefulSet per service with a PersistentVolumeClaim, or use CloudNativePG operator for production-grade HA
- Redis: StatefulSet with `redis:8.6` + `redis.conf` for maxmemory policy (`allkeys-lru`)
- Kafka: StatefulSet with KRaft mode; 3 replicas for production partition replication
- Elasticsearch: StatefulSet with 3 nodes for cluster mode; or single-node for portfolio demo
- Traefik: Deployed via Helm chart (`traefik/traefik`) as IngressController; use `IngressRoute` CRD (not standard `Ingress`) to attach JWT middleware per route
- All service configs via Kubernetes Secrets (base64); document path to external-secrets-operator for real production
- Add OpenTelemetry collector sidecar pattern; instrument each Go service with `go.opentelemetry.io/otel` SDK
- Traefik has native OpenTelemetry tracing export — no service changes needed for gateway traces
- Kibana (`kibana:8.19.15`) ships alongside Elasticsearch for log visualization in Docker Compose dev
## Version Compatibility
| Package A | Compatible With | Notes |
|-----------|-----------------|-------|
| `google.golang.org/grpc@v1.81.0` | `google.golang.org/protobuf@v1.36.11` | grpc-go v1.60+ requires protobuf v2 API (`google.golang.org/protobuf`). Do NOT mix with `github.com/golang/protobuf` v1. |
| `github.com/grpc-ecosystem/grpc-gateway/v2@v2.29.0` | `google.golang.org/grpc@v1.81.0`, `google.golang.org/protobuf@v1.36.11` | grpc-gateway v2.x requires grpc-go v1.x and protobuf v2. All three must be on the v2 protobuf API. |
| `github.com/elastic/go-elasticsearch/v9@v9.4.0` | Elasticsearch Docker `8.19.15` or `9.x` | v9 client is backward-compatible with ES 8.x. You can run the v9 client against an ES 8.19 cluster. Major version must not be more than 1 apart per Elastic's compatibility policy. |
| `apache/kafka:4.0.2` | `github.com/segmentio/kafka-go@v0.4.51` | kafka-go v0.4.x supports Kafka protocol 2.x–4.x. Kafka 4.0 removed Zookeeper but the wire protocol is backward-compatible. kafka-go works with KRaft brokers. |
| `redis:8.6` | `github.com/redis/go-redis/v9@v9.19.0` | go-redis v9 supports Redis 6.x, 7.x, and 8.x. No compatibility issues. |
| Next.js `16.2.6` | React `19.2.6`, TypeScript `6.0.3` | Next.js 16 requires React 19. TypeScript 6 is fully supported. Do not mix Next.js 16 with React 18 — App Router features depend on React 19 Actions API. |
| Tailwind CSS `4.3.0` | Next.js `16.2.6` | Use `@tailwindcss/postcss` plugin (not the v3 PostCSS config). Tailwind v4 uses a CSS `@import "tailwindcss"` entry point instead of `@tailwind base/components/utilities` directives. |
| Go `1.26.3` | All above Go modules | All modules listed require "two most recent minor Go versions." Go 1.26.x is fully supported by grpc-go, pgx v5, kafka-go, and go-redis. |
## Sources
- Go module proxy (`proxy.golang.org`) — verified versions for all Go packages: HIGH confidence
- npm registry (`registry.npmjs.org`) — Next.js 16.2.6, React 19.2.6, TypeScript 6.0.3, Tailwind 4.3.0: HIGH confidence
- Docker Hub (`hub.docker.com`) — Redis 8.6, Elasticsearch 8.19.15, Kafka 4.0.2, PostgreSQL 17, MinIO latest: HIGH confidence
- `go.dev/dl/?mode=json` — Go 1.26.3 stable: HIGH confidence
- Context7 (`/grpc/grpc-go`) — grpc-go v1.73.0 shown in Context7 index but proxy.golang.org confirmed v1.81.0 current: HIGH confidence (proxy takes precedence)
- Context7 (`/grpc-ecosystem/grpc-gateway`) — grpc-gateway installation patterns, v2 plugin install commands: HIGH confidence
- Context7 (`/segmentio/kafka-go`) — Producer/consumer API patterns: HIGH confidence
- Context7 (`/redis/go-redis`) — v9 installation, `go get github.com/redis/go-redis/v9`: HIGH confidence
- Context7 (`/golang-jwt/jwt`) — v5 HS256 signing code patterns: MEDIUM confidence (source reputation medium)
- Context7 (`/elastic/go-elasticsearch`) — v9 client installation, ES 8.x backward compatibility: HIGH confidence
- Context7 (`/jackc/pgx`) — pgxpool v5 installation, connection pool usage: HIGH confidence
- Context7 (`/golang-migrate/migrate`) — CLI usage, PostgreSQL driver: HIGH confidence
- Context7 (`/bufbuild/buf`) — buf v2 config format, `buf generate` usage: HIGH confidence
- Context7 (`/vercel/next.js`) — App Router, Route Handler proxy pattern, v15/v16 upgrade notes: HIGH confidence
- Context7 (`/websites/doc_traefik_io_traefik`) — JWT middleware, Docker labels, IngressRoute CRDs: HIGH confidence
- Context7 (`/tailwindlabs/tailwindcss.com`) — v4.1 installation, CSS-first config: HIGH confidence
- Traefik CHANGELOG (`github.com/traefik/traefik`) — v3.6.15 stable, v3.7.0-rc.3 in RC: HIGH confidence
- Elastic blog ("Elasticsearch Is Open Source. Again!") — AGPL license added to ES 8.x/9.x, satisfying FOSS constraint: HIGH confidence
<!-- GSD:stack-end -->

<!-- GSD:conventions-start source:CONVENTIONS.md -->
## Conventions

Conventions not yet established. Will populate as patterns emerge during development.
<!-- GSD:conventions-end -->

<!-- GSD:architecture-start source:ARCHITECTURE.md -->
## Architecture

Architecture not yet mapped. Follow existing patterns found in the codebase.
<!-- GSD:architecture-end -->

<!-- GSD:skills-start source:skills/ -->
## Project Skills

No project skills found. Add skills to any of: `.claude/skills/`, `.agents/skills/`, `.cursor/skills/`, `.github/skills/`, or `.codex/skills/` with a `SKILL.md` index file.
<!-- GSD:skills-end -->

<!-- GSD:workflow-start source:GSD defaults -->
## GSD Workflow Enforcement

Before using Edit, Write, or other file-changing tools, start work through a GSD command so planning artifacts and execution context stay in sync.

Use these entry points:
- `/gsd-quick` for small fixes, doc updates, and ad-hoc tasks
- `/gsd-debug` for investigation and bug fixing
- `/gsd-execute-phase` for planned phase work

Do not make direct repo edits outside a GSD workflow unless the user explicitly asks to bypass it.
<!-- GSD:workflow-end -->



<!-- GSD:profile-start -->
## Developer Profile

> Profile not yet configured. Run `/gsd-profile-user` to generate your developer profile.
> This section is managed by `generate-claude-profile` -- do not edit manually.
<!-- GSD:profile-end -->
