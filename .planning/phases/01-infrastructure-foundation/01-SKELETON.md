# Walking Skeleton — Reddit Clone (Midcentury Editorial)

**Phase:** 1
**Generated:** 2026-05-09

## Capability Proven End-to-End

A developer can run `make dev-up` to start all infrastructure containers (PostgreSQL x4, Redis, Kafka KRaft, Elasticsearch, MinIO, Traefik) with passing healthchecks, run `make proto` to compile a gRPC health.proto into Go stubs, and apply Kubernetes namespace manifests with `kubectl apply --dry-run=client -f k8s/namespaces/` — the full infrastructure foundation for 9 phases of microservice development is operational.

## Architectural Decisions

| Decision | Choice | Rationale |
|---|---|---|
| Container orchestration (dev) | Docker Compose v2 with `--wait` | Native healthcheck blocking; single command startup; v2 plugin is the only supported option |
| Database isolation | PostgreSQL 17-bookworm x4 (auth_db, posts_db, comments_db, messaging_db) | Database-per-service pattern prevents schema coupling; independent deployment per service |
| Event streaming | Apache Kafka 4.0.2 KRaft (no Zookeeper) | KRaft eliminates Zookeeper container; simplifies compose; 4.0 is current stable |
| Search index | Elasticsearch 8.19.15 single-node | AGPL license satisfies FOSS constraint; v9 Go client backward-compatible with 8.x cluster |
| Object storage | MinIO (S3-compatible) | Self-hosted FOSS; same Go SDK as AWS S3; single container for dev |
| API Gateway | Traefik v3.6.15 with Docker provider | Native Docker label discovery; JWT middleware built-in; no separate config file needed |
| Cache/sessions | Redis 8.6 single-node | TTL-based sessions; sorted sets for hot feeds; single-node sufficient for dev |
| Proto toolchain | buf CLI v1.69.0 (v2 config format) | Replaces raw protoc; lint + breaking change detection + codegen in one tool |
| Generated code output | `gen/go/` at project root | Clearly separated from source protos; `paths=source_relative` preserves structure |
| Kubernetes scope | Namespace manifests only in Phase 1 | Full K8s manifests (Deployments, StatefulSets, HPA) deferred to Phase 8 |
| Directory layout | Service protos in `proto/{service}/`, K8s in `k8s/`, gen code in `gen/` | Convention for all 9 phases to follow |

## Stack Touched in Phase 1

- [x] Infrastructure scaffold — Docker Compose with 7+ containers, all healthchecked
- [x] Build toolchain — buf v2 workspace compiles proto to Go stubs
- [x] Deployment skeleton — K8s namespace manifests apply cleanly
- [x] Orchestration — Makefile `dev-up` and `proto` targets wrap the stack
- [ ] ~~Routing~~ — N/A (no application services in Phase 1)
- [ ] ~~Database read/write~~ — N/A (containers running; schema migrations in Phase 2)
- [ ] ~~UI~~ — N/A (frontend in Phase 9)

## Out of Scope (Deferred to Later Slices)

- Application service code (Go microservices) — Phases 2-7
- Service proto files (auth.proto, posts.proto, etc.) — respective service phases
- Database migrations and schema — Phases 2-7
- Traefik routing labels on services — Phases 2-7
- K8s Deployments, StatefulSets, HPA, NetworkPolicy — Phase 8
- Next.js frontend — Phase 9
- Admin UI containers (pgAdmin, RedisInsight, Kibana) — not in scope for portfolio
- Kafka named volume (topics auto-create when services produce)

## Subsequent Slice Plan

Each later phase adds one vertical slice on top of this skeleton without altering its architectural decisions:

- Phase 2: Auth Service — register, login, logout, JWT lifecycle (first Go service, first DB migration, first gRPC endpoint)
- Phase 3: Posts Service + Communities — CRUD, voting, feeds (first Kafka producer, first Traefik route labels)
- Phase 4: Comments Service + User Profiles — threaded comments, karma
- Phase 5: Search Service — Elasticsearch index consumer (first Kafka consumer)
- Phase 6: Messaging + Notifications — DMs, inbox, async notifications
- Phase 7: Moderation + Media — mod actions, MinIO image uploads (first object storage usage)
- Phase 8: API Gateway + Kubernetes — Traefik JWT middleware, full K8s manifests
- Phase 9: Next.js Frontend — Midcentury Editorial design system, BFF proxy, SSR
