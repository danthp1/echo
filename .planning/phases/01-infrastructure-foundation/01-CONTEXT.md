# Phase 1: Infrastructure Foundation - Context

**Gathered:** 2026-05-09
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 1 delivers the infrastructure scaffolding for the entire project:
- A single `docker-compose.yml` bringing up all 7 infrastructure containers (PostgreSQL x4, Redis, Kafka KRaft, Elasticsearch, MinIO, Traefik) with full healthchecks
- A buf-based proto workspace scaffold that compiles with `buf generate` (health.proto as the example file, shared proto/ structure for future service protos)
- Kubernetes namespace manifests only (`reddit-clone` and `reddit-infra`) in `k8s/namespaces/`
- A `Makefile` with `make dev-up` and `make proto` as the primary targets

No application service code is written in this phase. No service protos beyond the example health.proto. No K8s Deployments or StatefulSets.

</domain>

<decisions>
## Implementation Decisions

### Docker Compose Layout
- **D-01:** Single `docker-compose.yml` file at project root — all 7 infra containers in one file. No override files.
- **D-02:** All infrastructure host ports exposed on localhost (PostgreSQL x4 on 5432–5435, Redis 6379, Kafka 9092, Elasticsearch 9200, MinIO 9000/9001, Traefik 80/443/8080). Enables direct access via psql, redis-cli, curl without docker exec.
- **D-03:** Full healthchecks with `condition: service_healthy` in `depends_on` for strict startup ordering. All 7 containers get proper healthcheck CMD entries. No race conditions on `make dev-up` from scratch.
- **D-04:** Named volumes for all persistent data (PostgreSQL x4, Redis, Elasticsearch, MinIO). Data survives `docker compose down` and restarts — realistic for portfolio demos.

### Kubernetes Skeleton
- **D-05:** Namespace manifests only — two files: `reddit-clone-namespace.yaml` and `reddit-infra-namespace.yaml`. No Deployment stubs, no StatefulSets, no ResourceQuota. Everything else deferred to Phase 8.
- **D-06:** Manifest files live at `k8s/namespaces/` to match the directory structure Phase 8 will expand (e.g. `k8s/services/`, `k8s/infra/`).

### Proto Workspace Structure
- **D-07:** Shared `proto/` directory at project root. Per-service subdirectories: `proto/auth/`, `proto/posts/`, etc. (to be populated in their respective phases).
- **D-08:** Single root buf workspace — one `buf.yaml` + `buf.gen.yaml` at project root. One `buf generate` command generates everything. No per-service buf modules, no `buf.work.yaml`.
- **D-09:** Generated Go stubs output to `gen/` at project root (`gen/go/auth/`, `gen/go/posts/`, etc.). Clearly separated from source protos.
- **D-10:** Phase 1 creates only `proto/health/health.proto` as the example proto file. Actual service protos (auth.proto, posts.proto, etc.) are written in their respective service phases.

### Claude's Discretion
- Traefik static config approach (labels vs traefik.yml): Claude chooses the most appropriate pattern for Docker Compose label-based discovery per the stack spec.
- Kafka KRaft environment variables: Claude uses the correct `KAFKA_PROCESS_ROLES=broker,controller` + KRaft-specific cluster ID setup for `apache/kafka:4.0.2`.
- Elasticsearch `xpack.security.enabled=false` and `discovery.type=single-node` settings for dev.
- Go module name for generated proto code: follow project conventions (e.g. `github.com/username/reddit-clone`).
- Makefile tooling targets beyond `dev-up` and `proto`: Claude may add convenience targets (e.g. `make down`, `make logs`) but `dev-up` and `proto` are the required minimum.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Stack Specification
- `CLAUDE.md` §Technology Stack — Complete version-pinned stack: all Docker image versions, Go module versions, buf CLI version. **All versions are locked — do not deviate.**
- `CLAUDE.md` §What NOT to Use — Explicitly banned patterns (Zookeeper, old protobuf API, docker-compose v1, etc.)
- `CLAUDE.md` §Stack Patterns by Context — Docker Compose patterns (KRaft no-Zookeeper, ES single-node, Redis single-node)

### Requirements
- `.planning/REQUIREMENTS.md` §Infrastructure — INFRA-01 through INFRA-10, specifically INFRA-01 (single compose up), INFRA-02 (per-service PG), INFRA-03 (Redis), INFRA-04 (Kafka — NOTE: uses KRaft not Zookeeper), INFRA-05 (Elasticsearch), INFRA-07 (health endpoints), INFRA-10 (MinIO)
- `.planning/ROADMAP.md` §Phase 1 — Success criteria (5 items) that define done

### Version Compatibility
- `CLAUDE.md` §Version Compatibility — Compatibility matrix for all packages and Docker images used in Phase 1

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- None — greenfield project, no existing code.

### Established Patterns
- None yet — Phase 1 establishes the patterns all subsequent phases follow.

### Integration Points
- The `docker-compose.yml` created here is the foundation all service containers (Phases 2–8) will be added to.
- The `proto/` directory structure and `buf.yaml` config established here will be extended by each service phase.
- The `gen/` output directory will be consumed by every Go microservice.
- The `k8s/namespaces/` directory will be extended by Phase 8 with full service manifests.

</code_context>

<specifics>
## Specific Ideas

- No specific UI or design references for this phase (pure infrastructure).
- The Makefile `make dev-up` target should wrap `docker compose up -d --wait` so it blocks until all healthchecks pass.
- The Makefile `make proto` target should wrap `buf generate` from the project root.

</specifics>

<deferred>
## Deferred Ideas

- K8s infra StatefulSets (PostgreSQL, Redis, Kafka, ES, MinIO in K8s) → Phase 8
- K8s Deployment/Service manifests for microservices → Phase 8
- Service proto files (auth.proto, posts.proto, comments.proto, etc.) → respective service phases (2–7)
- Per-service buf modules → not planned (single workspace chosen)
- Admin UI containers (pgAdmin, RedisInsight, Kibana) → not in scope for portfolio

</deferred>

---

*Phase: 1-Infrastructure-Foundation*
*Context gathered: 2026-05-09*
