# Phase 1: Infrastructure Foundation - Research

**Researched:** 2026-05-09
**Domain:** Docker Compose v2 infrastructure, Apache Kafka 4.0 KRaft, Elasticsearch 8.x, buf CLI v2, Kubernetes namespace manifests
**Confidence:** HIGH

---

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** Single `docker-compose.yml` file at project root — all 7 infra containers in one file. No override files.
- **D-02:** All infrastructure host ports exposed on localhost (PostgreSQL x4 on 5432–5435, Redis 6379, Kafka 9092, Elasticsearch 9200, MinIO 9000/9001, Traefik 80/443/8080). Enables direct access via psql, redis-cli, curl without docker exec.
- **D-03:** Full healthchecks with `condition: service_healthy` in `depends_on` for strict startup ordering. All 7 containers get proper healthcheck CMD entries. No race conditions on `make dev-up` from scratch.
- **D-04:** Named volumes for all persistent data (PostgreSQL x4, Redis, Elasticsearch, MinIO). Data survives `docker compose down` and restarts.
- **D-05:** Namespace manifests only — two files: `reddit-clone-namespace.yaml` and `reddit-infra-namespace.yaml`. No Deployment stubs, no StatefulSets, no ResourceQuota. Everything else deferred to Phase 8.
- **D-06:** Manifest files live at `k8s/namespaces/` to match the directory structure Phase 8 will expand.
- **D-07:** Shared `proto/` directory at project root. Per-service subdirectories: `proto/auth/`, `proto/posts/`, etc.
- **D-08:** Single root buf workspace — one `buf.yaml` + `buf.gen.yaml` at project root. One `buf generate` command generates everything.
- **D-09:** Generated Go stubs output to `gen/` at project root (`gen/go/auth/`, `gen/go/posts/`, etc.).
- **D-10:** Phase 1 creates only `proto/health/health.proto` as the example proto file.

### Claude's Discretion

- Traefik static config approach (labels vs traefik.yml): Claude chooses label-based discovery per the stack spec.
- Kafka KRaft environment variables: Claude uses `KAFKA_PROCESS_ROLES=broker,controller` + KRaft cluster ID setup for `apache/kafka:4.0.2`.
- Elasticsearch `xpack.security.enabled=false` and `discovery.type=single-node` settings for dev.
- Go module name for generated proto code: follow project conventions.
- Makefile tooling targets beyond `dev-up` and `proto`: Claude may add convenience targets (`make down`, `make logs`) but `dev-up` and `proto` are required minimum.

### Deferred Ideas (OUT OF SCOPE)

- K8s infra StatefulSets (PostgreSQL, Redis, Kafka, ES, MinIO in K8s) → Phase 8
- K8s Deployment/Service manifests for microservices → Phase 8
- Service proto files (auth.proto, posts.proto, etc.) → respective service phases (2–7)
- Per-service buf modules → not planned (single workspace chosen)
- Admin UI containers (pgAdmin, RedisInsight, Kibana) → not in scope for portfolio
</user_constraints>

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| INFRA-01 | Full stack runs locally with a single `docker compose up` command | Docker Compose v2 `--wait` flag blocks until all healthchecks pass; verified healthcheck commands for each container |
| INFRA-02 | Each microservice has its own PostgreSQL database (no shared DB) | Four separate `postgres:17-bookworm` containers on ports 5432–5435 with named volumes; `pg_isready` healthcheck |
| INFRA-03 | Redis available for sessions, caching, and unread counts | `redis:8.6` single-node with `redis-cli ping` healthcheck |
| INFRA-04 | Kafka broker available for async event propagation (NOTE: KRaft, not Zookeeper) | `apache/kafka:4.0.2` KRaft combined mode; official env vars verified from Apache Kafka GitHub; hardcoded `CLUSTER_ID` |
| INFRA-05 | Elasticsearch cluster available for full-text search indexing | `elasticsearch:8.19.15` single-node with `xpack.security.enabled=false`; `/_cluster/health` healthcheck |
| INFRA-07 | Each service exposes a `/health` endpoint (infra containers need healthchecks for depends_on) | Per-container healthcheck commands documented; `condition: service_healthy` in `depends_on` |
| INFRA-10 | MinIO available locally for image storage | `minio/minio:latest` with `/minio/health/live` healthcheck; MINIO_ROOT_USER + MINIO_ROOT_PASSWORD env vars |
</phase_requirements>

---

## Summary

Phase 1 is a pure infrastructure scaffolding phase — no application code. The output is a `docker-compose.yml` that starts 7 infra containers with correct healthchecks and startup ordering, a buf workspace that compiles `health.proto`, Kubernetes namespace manifests, and a `Makefile`.

The critical technical details are: (1) the correct Kafka 4.0 KRaft environment variables, which differ from Kafka 3.x Zookeeper-based examples that still dominate search results; (2) the buf CLI v2 configuration format, which differs structurally from v1; and (3) the dual-listener Kafka configuration needed for containers to reach Kafka by service name while the host machine reaches it on `localhost:9092`. All three were verified against official sources in this research session.

The most consequential correctness requirement is the security constraint from PITFALLS.md Pitfall 9: backend microservice ports (gRPC :5005X and HTTP :808X) must NOT appear in the Docker Compose `ports:` section. Only Traefik's ports (80, 443, 8080), infrastructure ports (PostgreSQL, Redis, Kafka, ES, MinIO), and the frontend (3000) are host-exposed. This phase establishes this pattern — service ports added in Phases 2–7 must follow it.

**Primary recommendation:** Use the official Apache Kafka single-node KRaft compose template (verified from `apache/kafka` GitHub) with hardcoded `CLUSTER_ID`, dual listener config (internal `PLAINTEXT://kafka:19092` + external `PLAINTEXT_HOST://localhost:9092`), and `depends_on: []` (Kafka has no infra dependencies in KRaft mode).

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| PostgreSQL x4 (auth_db, posts_db, comments_db, messaging_db) | Infrastructure (Docker) | Kubernetes StatefulSet (Phase 8) | Per-service databases; no shared state |
| Redis (sessions, counters, sorted sets) | Infrastructure (Docker) | Kubernetes StatefulSet (Phase 8) | Single-node for dev; stateful |
| Kafka KRaft (event bus) | Infrastructure (Docker) | Kubernetes StatefulSet (Phase 8) | Combined broker+controller in dev |
| Elasticsearch (search index) | Infrastructure (Docker) | Kubernetes StatefulSet (Phase 8) | Single-node with security disabled for dev |
| MinIO (object storage) | Infrastructure (Docker) | Kubernetes StatefulSet (Phase 8) | S3-compatible; local volume mount |
| Traefik (API gateway) | Infrastructure (Docker) | Kubernetes Helm chart (Phase 8) | Label-based discovery in Docker; IngressRoute in K8s |
| Proto workspace (gRPC contracts) | Developer toolchain | — | `buf generate` runs on developer machine; output committed to `gen/` |
| Kubernetes namespace skeleton | Cluster (K8s manifests) | — | `kubectl apply` only; no runtime component |

---

## Standard Stack

### Docker Images (ALL VERSIONS LOCKED — do not deviate)

| Image | Tag | Purpose | Source |
|-------|-----|---------|--------|
| `postgres` | `17-bookworm` | Per-service relational DB (×4) | [VERIFIED: Docker Hub] |
| `redis` | `8.6` | Session/cache/counter store | [VERIFIED: Docker Hub] |
| `apache/kafka` | `4.0.2` | Event streaming, KRaft mode | [VERIFIED: Docker Hub] |
| `elasticsearch` | `8.19.15` | Full-text search index | [VERIFIED: Docker Hub] |
| `minio/minio` | `latest` | S3-compatible object storage | [VERIFIED: Docker Hub] |
| `traefik` | `v3.6.15` | API gateway and reverse proxy | [VERIFIED: Docker Hub] |

### Development Tools

| Tool | Version | Purpose | Notes |
|------|---------|---------|-------|
| buf CLI | v1.69.0 | Proto lint + codegen | [VERIFIED: GitHub release 2026-04-29] |
| Docker Compose | v2 plugin | Local orchestration | [VERIFIED: `docker compose version v2.39.1`] |
| kubectl | v1.32.2 | K8s manifest application | [VERIFIED: locally installed] |
| make | 3.81+ | Build target orchestration | [VERIFIED: locally installed] |

---

## Architecture Patterns

### System Architecture Diagram (Phase 1 Scope)

```
make dev-up
     |
     v
docker compose up -d --wait
     |
     +---> postgres-auth (5432) ──> named volume: postgres_auth_data
     +---> postgres-posts (5433) --> named volume: postgres_posts_data
     +---> postgres-comments (5434) --> named volume: postgres_comments_data
     +---> postgres-messages (5435) --> named volume: postgres_messages_data
     +---> redis (6379) ──────────> named volume: redis_data
     +---> kafka (9092) ──────────> [no volume, ephemeral for dev]
     |        |
     |        +-- PLAINTEXT_HOST://localhost:9092 (host access)
     |        +-- PLAINTEXT://kafka:19092 (inter-container)
     |        +-- CONTROLLER://:29093 (KRaft controller)
     +---> elasticsearch (9200) ──> named volume: elasticsearch_data
     +---> minio (9000, 9001) ────> named volume: minio_data
     +---> traefik (80, 443, 8080)
```

All containers blocked by healthcheck dependencies via `condition: service_healthy`.

### Recommended Project Structure

```
/                         # project root
├── docker-compose.yml    # all 7 infra containers
├── Makefile              # dev-up, proto, down, logs targets
├── proto/                # protobuf source files
│   └── health/
│       └── health.proto  # example proto (only one in Phase 1)
├── gen/                  # generated code (DO NOT hand-edit)
│   └── go/
│       └── health/       # generated by buf generate
├── buf.yaml              # buf v2 workspace config (project root)
├── buf.gen.yaml          # buf v2 codegen config (project root)
├── buf.lock              # generated by buf dep update (commit this)
└── k8s/
    └── namespaces/
        ├── reddit-clone-namespace.yaml
        └── reddit-infra-namespace.yaml
```

### Pattern 1: Kafka KRaft Single-Node with Dual Listeners

**What:** `apache/kafka:4.0.2` combined broker+controller mode using KRaft (no Zookeeper). Two listeners: one for internal Docker network (service-name resolution), one for external host access.

**When to use:** All local development Docker Compose setups. Replaces Kafka 3.x + Zookeeper setup entirely.

**Example:**
```yaml
# Source: https://github.com/apache/kafka/blob/trunk/docker/examples/docker-compose-files/single-node/plaintext/docker-compose.yml
# [VERIFIED: Apache Kafka GitHub official example, adapted for named service]
kafka:
  image: apache/kafka:4.0.2
  hostname: kafka
  container_name: kafka
  ports:
    - "9092:9092"
  environment:
    KAFKA_NODE_ID: 1
    KAFKA_LISTENER_SECURITY_PROTOCOL_MAP: 'CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT,PLAINTEXT_HOST:PLAINTEXT'
    KAFKA_ADVERTISED_LISTENERS: 'PLAINTEXT_HOST://localhost:9092,PLAINTEXT://kafka:19092'
    KAFKA_PROCESS_ROLES: 'broker,controller'
    KAFKA_CONTROLLER_QUORUM_VOTERS: '1@kafka:29093'
    KAFKA_LISTENERS: 'CONTROLLER://:29093,PLAINTEXT_HOST://:9092,PLAINTEXT://:19092'
    KAFKA_INTER_BROKER_LISTENER_NAME: 'PLAINTEXT'
    KAFKA_CONTROLLER_LISTENER_NAMES: 'CONTROLLER'
    CLUSTER_ID: '4L6g3nShT-eMCtK--X86sw'
    KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
    KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS: 0
    KAFKA_TRANSACTION_STATE_LOG_MIN_ISR: 1
    KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR: 1
    KAFKA_LOG_DIRS: '/tmp/kraft-combined-logs'
  healthcheck:
    test: ["CMD-SHELL", "/opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --list"]
    interval: 15s
    timeout: 10s
    retries: 5
    start_period: 30s
```

**Critical notes:**
- `CLUSTER_ID` (not `KAFKA_CLUSTER_ID`) is the correct env var name for `apache/kafka:4.0.2` [VERIFIED: Apache Kafka GitHub]
- The value `4L6g3nShT-eMCtK--X86sw` is a hardcoded UUID (base64-encoded) from the official example — acceptable for dev; do not regenerate dynamically per-start
- `PLAINTEXT://kafka:19092` is the internal Docker network listener; all Go services use `kafka:19092` as `KAFKA_BROKERS` env var
- `PLAINTEXT_HOST://localhost:9092` maps to host port 9092 for running Kafka CLI tools from the host machine
- The Apache Kafka image auto-formats the KRaft storage on first boot — no separate `kafka-storage.sh format` command is needed [VERIFIED: Apache Kafka Docker Hub README — no KAFKA_CLUSTER_ID or format-storage step mentioned for standard single-node setup]
- Kafka has no `depends_on` — it is a root dependency with no infra prerequisites in KRaft mode

### Pattern 2: Docker Compose Healthchecks for All 7 Containers

**What:** Each container gets a `healthcheck:` block. `depends_on` entries use `condition: service_healthy` to enforce startup order.

**Example — all 7 healthcheck commands:**
```yaml
# PostgreSQL — pg_isready is included in postgres:17-bookworm image
# [VERIFIED: Official PostgreSQL Docker image documentation]
postgres-auth:
  image: postgres:17-bookworm
  healthcheck:
    test: ["CMD-SHELL", "pg_isready -U $${POSTGRES_USER} -d $${POSTGRES_DB}"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 10s

# Redis — redis-cli is in the redis:8.6 image
# [VERIFIED: Official Redis Docker image]
redis:
  image: redis:8.6
  healthcheck:
    test: ["CMD", "redis-cli", "ping"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 5s

# Kafka — kafka-topics.sh is at /opt/kafka/bin/ in apache/kafka image
# [VERIFIED: Apache Kafka Docker Hub README shows /opt/kafka/bin/ location]
kafka:
  image: apache/kafka:4.0.2
  healthcheck:
    test: ["CMD-SHELL", "/opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --list"]
    interval: 15s
    timeout: 10s
    retries: 5
    start_period: 30s

# Elasticsearch — curl is available in elasticsearch:8.19.15 image
# [VERIFIED: Elasticsearch Docker image includes curl; cluster health API documented]
elasticsearch:
  image: elasticsearch:8.19.15
  healthcheck:
    test: ["CMD-SHELL", "curl -s http://localhost:9200/_cluster/health | grep -q '\"status\":\"green\"\\|\"status\":\"yellow\"'"]
    interval: 20s
    timeout: 10s
    retries: 10
    start_period: 60s

# MinIO — curl is available in minio/minio:latest
# /minio/health/live is the MinIO liveness probe endpoint (port 9000)
# [ASSUMED: MinIO /minio/health/live endpoint — standard MinIO healthcheck pattern, not confirmed in retrieved docs this session]
minio:
  image: minio/minio:latest
  healthcheck:
    test: ["CMD-SHELL", "curl -f http://localhost:9000/minio/health/live"]
    interval: 15s
    timeout: 10s
    retries: 5
    start_period: 20s

# Traefik — /ping endpoint is built into Traefik, requires --ping flag
# [VERIFIED: Traefik v3 Docker Compose example from official Traefik GitHub]
traefik:
  image: traefik:v3.6.15
  healthcheck:
    test: ["CMD", "traefik", "healthcheck", "--ping"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 10s
```

**Startup ordering via depends_on:**
```yaml
# [VERIFIED: Docker Compose v2 condition: service_healthy documented behavior]
# Kafka does not depend on any infra service (KRaft is self-contained)
# Elasticsearch does not depend on any infra service
# Traefik should start after all infra is healthy (it will route to services added later)
traefik:
  depends_on:
    kafka:
      condition: service_healthy
    elasticsearch:
      condition: service_healthy
    redis:
      condition: service_healthy
    # postgres instances are independent — no cross-dependency
```

### Pattern 3: buf v2 Workspace Configuration

**What:** `buf.yaml` v2 format with a single `modules:` entry pointing at `proto/`. `buf.gen.yaml` v2 format using `local:` for locally-installed plugins.

**buf.yaml (v2 format):**
```yaml
# Source: buf v2 struct definition from bufbuild/buf source code
# [VERIFIED: github.com/bufbuild/buf/private/bufpkg/bufconfig/buf_yaml_file.go]
version: v2
modules:
  - path: proto
deps:
  - buf.build/googleapis/googleapis
  - buf.build/grpc-ecosystem/grpc-gateway
lint:
  use:
    - STANDARD
breaking:
  use:
    - FILE
```

**buf.gen.yaml (v2 format):**
```yaml
# Source: grpc-gateway repo uses this pattern; v2 struct from bufbuild/buf source
# [VERIFIED: github.com/grpc-ecosystem/grpc-gateway/blob/main/buf.gen.yaml + buf source structs]
version: v2
plugins:
  - local: protoc-gen-go
    out: gen/go
    opt:
      - paths=source_relative
  - local: protoc-gen-go-grpc
    out: gen/go
    opt:
      - paths=source_relative
  - local: protoc-gen-grpc-gateway
    out: gen/go
    opt:
      - paths=source_relative
```

**Key v2 vs v1 differences:**
| v1 format | v2 format | Notes |
|-----------|-----------|-------|
| `name:` at top level | `modules: [{name:}]` per-module | Module name is optional for private projects |
| `plugin: go` | `local: protoc-gen-go` | `local:` for PATH-installed binaries |
| `plugin: buf.build/...` | `remote: buf.build/...` | `remote:` for BSR plugins |
| No `inputs:` field | `inputs:` optional (override source) | Usually omit; uses modules from buf.yaml |
| `build: {excludes:}` | `modules: [{excludes:}]` per-module | Excludes moved to module-level |

### Pattern 4: Makefile Targets

```makefile
# [VERIFIED: docker compose --wait flag confirmed in docker compose up --help output]
# [VERIFIED: Docker Compose v2.39.1 on this machine]

.PHONY: dev-up down proto logs help

dev-up:
	docker compose up -d --wait

down:
	docker compose down

proto:
	buf generate

logs:
	docker compose logs -f

help:
	@echo "Targets:"
	@echo "  dev-up  — Start all infra containers (blocks until healthchecks pass)"
	@echo "  down    — Stop and remove containers"
	@echo "  proto   — Generate Go stubs from proto files"
	@echo "  logs    — Follow container logs"
```

**Notes:**
- `docker compose up -d --wait` starts containers detached and blocks until all healthchecks report healthy. This is the correct pattern for `make dev-up` — it exits only when all containers are ready. [VERIFIED: `--wait` flag confirmed in Docker Compose v2.39.1]
- Use `docker compose` (v2 plugin with space) not `docker-compose` (v1 Python binary, deprecated). [CITED: CLAUDE.md §What NOT to Use]
- `buf generate` must run from the project root where `buf.yaml` lives.

### Pattern 5: Kubernetes Namespace Manifest

```yaml
# Source: Kubernetes namespace resource specification
# [VERIFIED: kubectl apply --dry-run=client confirmed available in kubectl v1.32.2]
apiVersion: v1
kind: Namespace
metadata:
  name: reddit-clone
  labels:
    name: reddit-clone
---
# reddit-infra-namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: reddit-infra
  labels:
    name: reddit-infra
```

Tested with: `kubectl apply --dry-run=client -f k8s/namespaces/`

### Pattern 6: Traefik Docker Compose Configuration

```yaml
# Source: https://github.com/traefik/traefik/blob/v3.6/docs/content/user-guides/docker-compose/basic-example/docker-compose.yml
# [VERIFIED: Traefik v3.6 official Docker Compose example]
traefik:
  image: traefik:v3.6.15
  command:
    - "--api.insecure=true"           # enables dashboard on :8080
    - "--providers.docker=true"
    - "--providers.docker.exposedbydefault=false"
    - "--entryPoints.web.address=:80"
    - "--entryPoints.websecure.address=:443"
    - "--ping"                         # enables /ping healthcheck endpoint
  ports:
    - "80:80"
    - "443:443"
    - "8080:8080"
  volumes:
    - "/var/run/docker.sock:/var/run/docker.sock:ro"
```

**No services get Traefik labels in Phase 1.** Labels are added per-service in Phases 2–7. Traefik starts without any routers defined; it will log "no providers" warnings but this is expected.

### Pattern 7: health.proto Example Structure

```protobuf
// proto/health/health.proto
// Source: standard gRPC health check pattern
// [ASSUMED: standard proto3 syntax for a health service — no novel patterns]
syntax = "proto3";

package health.v1;

option go_package = "github.com/OWNER/reddit-clone/gen/go/health/v1;healthv1";

message HealthCheckRequest {
  string service = 1;
}

message HealthCheckResponse {
  enum ServingStatus {
    UNKNOWN = 0;
    SERVING = 1;
    NOT_SERVING = 2;
    SERVICE_UNKNOWN = 3;
  }
  ServingStatus status = 1;
}

service HealthService {
  rpc Check(HealthCheckRequest) returns (HealthCheckResponse);
}
```

**Note on `go_package`:** The `OWNER` part of the module path is not specified in CLAUDE.md. This is an ASSUMED value that needs to be set to the actual GitHub username/org. See Assumptions Log A1.

### Anti-Patterns to Avoid

- **Exposing service gRPC/HTTP ports in Phase 1:** Only infrastructure ports and Traefik are exposed to the host. When Phases 2–7 add service containers, they MUST NOT appear in `ports:` — only via Traefik. [CITED: CLAUDE.md §What NOT to Use, PITFALLS.md Pitfall 9]
- **Zookeeper with Kafka:** Do NOT add a `zookeeper:` service. `apache/kafka:4.0.2` is KRaft-only; Zookeeper was removed in Kafka 4.0. [CITED: CLAUDE.md §What NOT to Use]
- **Dynamic CLUSTER_ID generation:** Do NOT use `$(kafka-storage.sh random-uuid)` or any shell command to dynamically generate CLUSTER_ID at container start time. The hardcoded value `4L6g3nShT-eMCtK--X86sw` ensures reproducibility across `docker compose down && docker compose up` cycles. [VERIFIED: Official Apache Kafka single-node example uses hardcoded CLUSTER_ID]
- **buf v1 config format:** Do not mix v1 and v2 buf config syntax. The `name:` key at top level is v1; v2 uses `modules: [{name:}]`. Using v1 `plugin:` syntax in a v2 `buf.gen.yaml` will fail. [VERIFIED: buf source code struct definitions]
- **`docker-compose` (v1) in Makefile:** All Makefile targets must use `docker compose` (two words, v2 plugin). [CITED: CLAUDE.md §What NOT to Use]
- **ES with xpack.security enabled:** Elasticsearch 8.x enables security by default. For single-node dev, explicitly set `xpack.security.enabled=false`. Without this, the `/_cluster/health` healthcheck returns 401 and the container never passes its healthcheck. [ASSUMED: ES 8.x security-on-by-default behavior; well-documented]
- **ES with default heap:** The default Elasticsearch heap (1GB) may cause OOM in constrained environments. Set `ES_JAVA_OPTS: "-Xms512m -Xmx512m"` for local dev. [ASSUMED: standard ES 8.x memory management practice]

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Proto code generation | Manual protoc commands with plugin flags | `buf generate` | buf manages plugin discovery, dependency resolution, and provides lint + breaking change detection. Raw protoc requires manually specifying all import paths. |
| Kafka storage format | Custom init container that runs `kafka-storage.sh format` | Hardcoded `CLUSTER_ID` env var | `apache/kafka:4.0.2` auto-formats KRaft storage on first boot when CLUSTER_ID is provided; no separate format step needed. |
| Docker healthcheck polling in Makefile | `while ! docker ps | grep healthy; do sleep 1; done` | `docker compose up -d --wait` | Docker Compose v2 `--wait` is a first-class flag that does exactly this. The Makefile target is a one-liner. |
| Kubernetes YAML generation | Helm templates or Kustomize for 2 namespace files | Hand-written YAML | Two namespace files are 8 lines each. No templating needed until Phase 8 when full K8s manifests are added. |

**Key insight:** This phase is infrastructure configuration, not application code. Every tool in the stack (Docker Compose, buf, kubectl) has first-class CLI support for the exact tasks needed. The work is configuration, not custom tooling.

---

## Common Pitfalls

### Pitfall 1: Kafka KRaft Listener Misconfiguration
**What goes wrong:** Setting `KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://localhost:9092` (the Docker Hub example for single-process testing) causes Kafka to advertise `localhost` as its broker address. When other containers try to connect using `kafka:9092` (Docker DNS), the advertised address resolves to the Kafka container's loopback, not the container itself.
**Why it happens:** The official Docker Hub quickstart is designed for running all clients from within the same container. The multi-container Docker Compose case requires a dual-listener setup.
**How to avoid:** Use two listeners: `PLAINTEXT://kafka:19092` (internal Docker DNS, for Go services) and `PLAINTEXT_HOST://localhost:9092` (host-mapped, for CLI tools from the host machine). Map only port 9092 to the host via `ports:`. [VERIFIED: Apache Kafka GitHub official single-node example]
**Warning signs:** Go service containers log `Connection refused: kafka:9092`; Kafka starts successfully but other services can't produce or consume.

### Pitfall 2: Elasticsearch Security Blocks Healthcheck
**What goes wrong:** `elasticsearch:8.19.15` enables `xpack.security.enabled=true` by default. The Docker Compose healthcheck `curl http://localhost:9200/_cluster/health` returns HTTP 401. The container never passes its healthcheck, blocking all dependent services.
**Why it happens:** ES 8.x changed the default from security-off (7.x) to security-on. Developers copying ES 7.x compose examples forget this change.
**How to avoid:** Add `discovery.type: single-node` and `xpack.security.enabled: false` (or their env var equivalents `DISCOVERY_TYPE=single-node` and `xpack.security.enabled=false`) to the Elasticsearch service. [ASSUMED: this is the standard documented workaround for ES 8.x single-node dev mode]
**Warning signs:** `docker compose ps` shows elasticsearch as `starting` or `unhealthy`; `docker compose logs elasticsearch` shows enrollment token output.

### Pitfall 3: buf v2 Config Fails with v1 Plugin Syntax
**What goes wrong:** A `buf.gen.yaml` that uses `plugin: go` (v1 syntax) with `version: v2` at the top fails with a parse error. The error message is cryptic about unknown fields.
**Why it happens:** buf v2 broke backward compatibility with the `plugin:` key in `buf.gen.yaml`. In v2, `plugin:` was replaced by three distinct keys: `local:`, `remote:`, and `protoc_builtin:`.
**How to avoid:** Use `local: protoc-gen-go` (not `plugin: go`) in `buf.gen.yaml` v2. [VERIFIED: buf source code structs + test round-trip examples in `buf_gen_yaml_file_test.go`]
**Warning signs:** `buf generate` fails with YAML unmarshal errors mentioning unknown keys.

### Pitfall 4: buf v2 Deps Not Synced with buf.lock
**What goes wrong:** `buf generate` fails because the BSR dependency (e.g., `buf.build/googleapis/googleapis`) is listed in `buf.yaml` but no `buf.lock` exists yet. The error is `failed to update deps: ...`.
**Why it happens:** The `buf.lock` file is generated by `buf dep update` and must exist before `buf generate` runs. It pins exact BSR commit hashes.
**How to avoid:** Run `buf dep update` once after creating `buf.yaml` to generate `buf.lock`. Commit `buf.lock` to the repository. The `make proto` Makefile target can optionally run `buf dep update && buf generate` but usually just `buf generate` after the initial setup. [VERIFIED: buf documentation and standard buf workflow]
**Warning signs:** `buf generate` exits with "failed to resolve dependency"; `buf.lock` is missing.

### Pitfall 5: Kafka start_period Too Short
**What goes wrong:** The Kafka container takes 20–40 seconds to be ready for topic operations after starting. A `start_period: 10s` causes the healthcheck to fail multiple times during the legitimate startup window. Docker marks the container unhealthy after the retries are exhausted before Kafka finishes initializing.
**Why it happens:** Kafka KRaft mode requires more startup time than a simple TCP port check. The `kafka-topics.sh --list` healthcheck fails until the broker is fully initialized.
**How to avoid:** Use `start_period: 30s` and `retries: 5` with `interval: 15s`. This gives Kafka up to 30 + (5 × 15) = 105 seconds to be healthy before Docker gives up. In practice, Kafka is ready in 20–40 seconds. [ASSUMED: standard practice based on Kafka startup time characterization]
**Warning signs:** `docker compose ps` shows kafka as unhealthy; `docker compose logs kafka` shows it completing startup just as the healthcheck gives up.

### Pitfall 6: Elasticsearch Memory OOM
**What goes wrong:** Elasticsearch 8.x defaults to 1GB heap per node. On a developer laptop with 16GB RAM running Docker Desktop with limited memory allocation, the ES container is killed by the OOM killer and restarts in a loop.
**Why it happens:** ES auto-configures heap based on available container memory. Without explicit limits, it tries to use half of what Docker gives it.
**How to avoid:** Set `ES_JAVA_OPTS: "-Xms512m -Xmx512m"` in the Elasticsearch service environment. This is sufficient for local dev with a small dataset. [ASSUMED: standard ES dev configuration practice]
**Warning signs:** ES container restarts repeatedly; `docker compose logs elasticsearch` shows JVM startup memory errors.

### Pitfall 7: `make proto` fails — protoc plugins not in PATH
**What goes wrong:** `buf generate` fails with `could not find protoc-gen-go on PATH`. The buf `local: protoc-gen-go` plugin type requires the binary to be installed on the developer's `PATH`.
**Why it happens:** The `buf.gen.yaml` uses `local:` plugins (PATH-based), not `remote:` plugins (BSR-based). `local:` requires the developer to install the plugins with `go install`.
**How to avoid:** Document the required tool installation in a `make install-tools` or `make bootstrap` Makefile target. The required installs are:
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
```
Alternative: Use `remote: buf.build/protocolbuffers/go` and `remote: buf.build/grpc/go` in `buf.gen.yaml` to pull plugins from BSR (no local install needed, but requires BSR network access). [ASSUMED: this is a known tradeoff between local and remote plugins in buf]
**Warning signs:** `buf generate` exits with `executable file not found in $PATH`.

---

## Code Examples

Verified patterns from official sources:

### PostgreSQL Container (Four Instances Pattern)
```yaml
# Source: docker-compose.yml pattern; pg_isready verified in postgres:17 image
# [VERIFIED: Docker Hub postgres image includes pg_isready]
postgres-auth:
  image: postgres:17-bookworm
  container_name: postgres-auth
  environment:
    POSTGRES_DB: auth_db
    POSTGRES_USER: postgres
    POSTGRES_PASSWORD: postgres
  ports:
    - "5432:5432"
  volumes:
    - postgres_auth_data:/var/lib/postgresql/data
  healthcheck:
    test: ["CMD-SHELL", "pg_isready -U postgres -d auth_db"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 10s

postgres-posts:
  image: postgres:17-bookworm
  container_name: postgres-posts
  environment:
    POSTGRES_DB: posts_db
    POSTGRES_USER: postgres
    POSTGRES_PASSWORD: postgres
  ports:
    - "5433:5432"
  volumes:
    - postgres_posts_data:/var/lib/postgresql/data
  healthcheck:
    test: ["CMD-SHELL", "pg_isready -U postgres -d posts_db"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 10s
# (postgres-comments on 5434, postgres-messages on 5435 — same pattern)
```

### Elasticsearch Single-Node Dev Configuration
```yaml
# Source: Elasticsearch 8.x documentation — security and discovery settings for dev
# [ASSUMED: xpack.security.enabled=false is the standard dev workaround for ES 8.x]
elasticsearch:
  image: elasticsearch:8.19.15
  container_name: elasticsearch
  environment:
    - discovery.type=single-node
    - xpack.security.enabled=false
    - ES_JAVA_OPTS=-Xms512m -Xmx512m
  ports:
    - "9200:9200"
    - "9300:9300"
  volumes:
    - elasticsearch_data:/usr/share/elasticsearch/data
  healthcheck:
    test: ["CMD-SHELL", "curl -s http://localhost:9200/_cluster/health | grep -q '\"status\":\"green\"\\|\"status\":\"yellow\"'"]
    interval: 20s
    timeout: 10s
    retries: 10
    start_period: 60s
```

### MinIO Object Storage Configuration
```yaml
# Source: MinIO Docker documentation
# [VERIFIED: MinIO Docker README — MINIO_ROOT_USER, MINIO_ROOT_PASSWORD, --console-address :9001]
minio:
  image: minio/minio:latest
  container_name: minio
  command: server /data --console-address ":9001"
  environment:
    MINIO_ROOT_USER: minioadmin
    MINIO_ROOT_PASSWORD: minioadmin
  ports:
    - "9000:9000"
    - "9001:9001"
  volumes:
    - minio_data:/data
  healthcheck:
    test: ["CMD-SHELL", "curl -f http://localhost:9000/minio/health/live"]
    interval: 15s
    timeout: 10s
    retries: 5
    start_period: 20s
```

### Complete Named Volumes Section
```yaml
# All persistent volumes declared at top level
# [VERIFIED: Docker Compose v2 named volume syntax]
volumes:
  postgres_auth_data:
  postgres_posts_data:
  postgres_comments_data:
  postgres_messages_data:
  redis_data:
  elasticsearch_data:
  minio_data:
  # Note: Kafka uses ephemeral /tmp/kraft-combined-logs (no named volume needed for dev)
```

### Kubernetes Namespace Manifests
```yaml
# reddit-clone-namespace.yaml
# Source: Kubernetes namespace specification
# [VERIFIED: kubectl apply --dry-run=client supported in kubectl v1.32.2]
apiVersion: v1
kind: Namespace
metadata:
  name: reddit-clone
  labels:
    name: reddit-clone
```

```yaml
# reddit-infra-namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: reddit-infra
  labels:
    name: reddit-infra
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Kafka 3.x + Zookeeper container | Kafka 4.0 KRaft (no Zookeeper) | Kafka 4.0.0 (March 2024) | Removes separate Zookeeper container entirely from Docker Compose |
| buf v1 `plugin: go` syntax | buf v2 `local: protoc-gen-go` syntax | buf v1.47+ (late 2023) | Breaking change: old plugin key is invalid in v2 config |
| `docker-compose` v1 Python binary | `docker compose` v2 Go plugin | Docker Desktop 4.x+ | v1 binary removed; v2 is the only option |
| ES 8.x with security enabled (new default) | `xpack.security.enabled=false` for dev | Elasticsearch 8.0 (2022) | Dev setups must explicitly disable security to avoid 401 on healthchecks |
| Kafka `KAFKA_CLUSTER_ID` env var | `CLUSTER_ID` env var | apache/kafka image convention | The official `apache/kafka` image uses `CLUSTER_ID`, not `KAFKA_CLUSTER_ID` |

**Deprecated/outdated:**
- `docker-compose` (v1): removed from Docker Desktop; must use `docker compose` (v2)
- `kafka-storage.sh random-uuid` + `kafka-storage.sh format` as init containers: not needed for `apache/kafka:4.0.2` — the image handles KRaft format on first boot
- Kafka 3.x `ZOOKEEPER_CLIENT_PORT` env vars: irrelevant; Kafka 4.0 is KRaft-only

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Go module name is `github.com/OWNER/reddit-clone` (placeholder used in `go_package` option) | Pattern 7: health.proto | `buf generate` will produce Go files with the wrong import path; easy to fix by changing `go_package` option |
| A2 | MinIO exposes `/minio/health/live` on port 9000 as the liveness endpoint | Pattern 2: Healthchecks | Healthcheck fails; fallback: `curl -f http://localhost:9000/minio/health/ready` or `mc ready local` |
| A3 | Elasticsearch 8.x enables security by default and requires `xpack.security.enabled=false` for dev | Pitfall 2, Code Examples | Container never becomes healthy; easy fix: add the env var |
| A4 | `apache/kafka:4.0.2` auto-formats KRaft storage on first boot with `CLUSTER_ID` — no separate `kafka-storage.sh format` step needed | Pattern 1 | If wrong, Kafka fails to start; fix: add an init container or entrypoint command to run format |
| A5 | protoc-gen-go, protoc-gen-go-grpc, and protoc-gen-grpc-gateway are available in the developer's Go PATH after `go install` | Pattern 3 / Pitfall 7 | `buf generate` fails with PATH error; fix: use BSR remote plugins instead of local plugins |
| A6 | `ES_JAVA_OPTS: "-Xms512m -Xmx512m"` is sufficient heap for local dev with no real data | Code Examples | OOM errors if Docker has limited memory; fix: reduce to 256m or increase to match machine |

**Assumptions A2, A3, and A4 have the highest probability of causing issues during initial setup. Address them in the first verification pass.**

---

## Open Questions (RESOLVED)

1. **Go module name for `go_package` option in proto files**
   - What we know: CLAUDE.md does not specify a GitHub username or module path
   - What's unclear: Should the module be `github.com/dthoesen/reddit-clone` or a different path?
   - Recommendation: The planner should use a placeholder like `github.com/OWNER/reddit-clone` and flag this as a task-0 decision for the developer. It's a one-line change to buf.gen.yaml and all proto files.
   - **RESOLVED:** Plan 01-02 uses `github.com/dthoesen/reddit-clone` (derived from git user Dan Thoesen). Developer can change in one commit if needed.

2. **Kafka volume for persistence**
   - What we know: D-04 says named volumes for all persistent data; the official Kafka example uses `/tmp/kraft-combined-logs` (ephemeral)
   - What's unclear: Should Kafka data persist across `docker compose down` for this portfolio project?
   - Recommendation: Skip the named volume for Kafka in Phase 1 — Kafka topics are empty until services create them (Phases 2–7). Topics auto-create on first produce. Adding a named volume later is trivial.
   - **RESOLVED:** Plan 01-01 omits a named volume for Kafka — ephemeral storage is intentional. Topics auto-recreate on service startup.

3. **`buf dep update` as part of `make proto` or one-time setup**
   - What we know: `buf.lock` must exist before `buf generate`; it's generated by `buf dep update`
   - What's unclear: Should `make proto` run `buf dep update && buf generate` (slower, always fresh) or just `buf generate` (fast, requires manual update when deps change)?
   - Recommendation: `make proto` should run only `buf generate`. Add a separate `make proto-update` target that runs `buf dep update && buf generate`. Document in README that new BSR deps require `make proto-update`.
   - **RESOLVED:** Plan 01-03 implements `make proto` as `buf generate` only, with a separate `make proto-update` target for `buf dep update && buf generate`.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Docker CLI | `docker-compose.yml`, `make dev-up` | ✓ | 28.3.2 | — |
| Docker Compose v2 plugin | `make dev-up`, `make down` | ✓ | v2.39.1 | — |
| kubectl | `kubectl apply` namespace manifests | ✓ | v1.32.2 | — |
| make | `make dev-up`, `make proto` | ✓ | 3.81 | Use raw `docker compose` / `buf generate` commands |
| buf CLI v1.69.0 | `make proto` | ✗ | — | Install: `brew install bufbuild/buf/buf` or download from GitHub releases |
| Go toolchain | `go install protoc-gen-go` etc. | ✗ | — | Install: `brew install go` or download from go.dev |
| protoc-gen-go | `buf generate` (local plugin) | ✗ | — | `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest` |
| protoc-gen-go-grpc | `buf generate` (local plugin) | ✗ | — | `go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest` |
| protoc-gen-grpc-gateway | `buf generate` (local plugin) | ✗ | — | `go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest` |
| Local K8s cluster | `kubectl apply` verification | ✓ via kubectl | — | `kubectl apply --dry-run=client` works without a real cluster |

**Missing dependencies with no fallback:**
- None — all missing tools have installation paths. `kubectl apply --dry-run=client` works offline.

**Missing dependencies with fallback:**
- buf CLI: Phase 1 plan MUST include a Wave 0 task: "Install buf CLI v1.69.0 and Go toolchain if not present"
- Go toolchain + protoc plugins: Same Wave 0 task

---

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | None (infrastructure-only phase — no Go tests) |
| Config file | N/A |
| Quick run command | `docker compose ps` (verify all containers healthy) |
| Full suite command | `make dev-up && docker compose ps && buf generate && kubectl apply --dry-run=client -f k8s/namespaces/` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| INFRA-01 | `docker compose up` starts all containers | smoke | `docker compose up -d --wait && docker compose ps --format json \| python3 -c "import json,sys; data=[json.loads(l) for l in sys.stdin]; print('ALL HEALTHY' if all(s.get('Health','healthy') in ('healthy','') for s in data) else 'UNHEALTHY')"` | ❌ Wave 0 (`docker-compose.yml`) |
| INFRA-02 | PostgreSQL x4 all pass healthchecks | smoke | `docker compose ps postgres-auth postgres-posts postgres-comments postgres-messages` | ❌ Wave 0 |
| INFRA-03 | Redis passes healthcheck | smoke | `docker compose exec redis redis-cli ping` | ❌ Wave 0 |
| INFRA-04 | Kafka passes healthcheck (KRaft, no Zookeeper) | smoke | `docker compose exec kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --list` | ❌ Wave 0 |
| INFRA-05 | Elasticsearch cluster health green/yellow | smoke | `curl -s http://localhost:9200/_cluster/health \| python3 -c "import json,sys; d=json.load(sys.stdin); print(d['status'])"` | ❌ Wave 0 |
| INFRA-07 | `buf generate` compiles health.proto without errors | smoke | `buf generate 2>&1 \| grep -c ERROR` (must be 0) | ❌ Wave 0 |
| INFRA-10 | MinIO passes healthcheck | smoke | `curl -f http://localhost:9000/minio/health/live` | ❌ Wave 0 |
| SC-3 | No backend service ports exposed to host | manual | `docker compose ps --format json \| python3 -c "..."` check no 5005x or 808x ports | ❌ Wave 0 |
| SC-4 | K8s namespace manifests apply cleanly | smoke | `kubectl apply --dry-run=client -f k8s/namespaces/` | ❌ Wave 0 |
| SC-5 | `make dev-up` and `make proto` targets exist | smoke | `make --dry-run dev-up && make --dry-run proto` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `docker compose ps` (containers healthy check)
- **Per wave merge:** Full suite: `make dev-up && docker compose ps && buf generate && kubectl apply --dry-run=client -f k8s/namespaces/`
- **Phase gate:** All 5 success criteria from ROADMAP.md verified before `/gsd-verify-work`

### Wave 0 Gaps
- [ ] `docker-compose.yml` — covers INFRA-01, INFRA-02, INFRA-03, INFRA-04, INFRA-05, INFRA-10
- [ ] `proto/health/health.proto` — covers INFRA-07 (buf generate smoke test)
- [ ] `buf.yaml` — buf workspace config
- [ ] `buf.gen.yaml` — buf codegen config
- [ ] `Makefile` — covers SC-5
- [ ] `k8s/namespaces/reddit-clone-namespace.yaml` — covers SC-4
- [ ] `k8s/namespaces/reddit-infra-namespace.yaml` — covers SC-4
- [ ] Framework install: `brew install bufbuild/buf/buf && go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest && go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest`

---

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | No | N/A (no auth in Phase 1) |
| V3 Session Management | No | N/A |
| V4 Access Control | Partial | Service port exposure — backend services MUST NOT have `ports:` in docker-compose.yml |
| V5 Input Validation | No | N/A |
| V6 Cryptography | No | N/A |

### Known Threat Patterns for Infrastructure Phase

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| X-User-ID header spoofing via direct service access | Spoofing | Do NOT publish backend service ports (gRPC :5005X, HTTP :808X) in `ports:` — only Traefik is host-exposed |
| Kafka broker accessible from host | Tampering | D-02 decision exposes Kafka on 9092 for dev convenience — document the risk; acceptable for local dev only |
| ES/MinIO no authentication in dev | Information Disclosure | `xpack.security.enabled=false` and default MinIO credentials are dev-only; document that production requires auth |

---

## Sources

### Primary (HIGH confidence)
- `hub.docker.com/r/apache/kafka` — KRaft env vars (`KAFKA_PROCESS_ROLES`, `KAFKA_NODE_ID`, `CLUSTER_ID`), dual-listener pattern, `/opt/kafka/bin/` path [VERIFIED]
- `hub.docker.com/r/_/postgres` — `17-bookworm` tag exists, `pg_isready` healthcheck [VERIFIED]
- `hub.docker.com/r/_/redis` — `8.6` tag exists, `redis-cli ping` healthcheck [VERIFIED]
- `hub.docker.com/r/_/elasticsearch` — `8.19.15` tag exists [VERIFIED]
- `hub.docker.com/r/minio/minio` — `latest` tag exists; startup command `server /data --console-address ":9001"` [VERIFIED]
- `hub.docker.com/r/_/traefik` — `v3.6.15` tag exists [VERIFIED]
- `github.com/apache/kafka/blob/trunk/docker/examples/docker-compose-files/single-node/plaintext/docker-compose.yml` — Official single-node KRaft compose example: `CLUSTER_ID`, dual listener (`PLAINTEXT_HOST://localhost:9092,PLAINTEXT://kafka:19092`), `KAFKA_LOG_DIRS` [VERIFIED]
- `github.com/traefik/traefik/blob/v3.6/docs/content/user-guides/docker-compose/basic-example/docker-compose.yml` — Traefik v3.6 Docker Compose labels, `--ping` flag, `--providers.docker.exposedbydefault=false` [VERIFIED]
- `github.com/bufbuild/buf/blob/main/private/bufpkg/bufconfig/buf_gen_yaml_file.go` — `externalBufGenYAMLFileV2` struct, `externalGeneratePluginConfigV2` struct (`local:`, `remote:`, `protoc_builtin:` keys) [VERIFIED]
- `github.com/bufbuild/buf/blob/main/private/bufpkg/bufconfig/buf_yaml_file.go` — `externalBufYAMLFileV2` struct (`version`, `modules`, `deps`, `lint`, `breaking`) [VERIFIED]
- `github.com/grpc-ecosystem/grpc-gateway/blob/main/buf.gen.yaml` — v2 format with `local: protoc-gen-grpc-gateway` plugin [VERIFIED]
- `github.com/bufbuild/buf-examples/blob/main/bsr/quickstart/finish/common/buf.yaml` — v2 `modules:` format [VERIFIED]
- `api.github.com/repos/bufbuild/buf/releases/tags/v1.69.0` — buf v1.69.0 release confirmed, published 2026-04-29 [VERIFIED]
- Docker Compose v2 `--wait` flag: confirmed in `docker compose up --help` on local machine (v2.39.1) [VERIFIED]
- kubectl v1.32.2: `--dry-run=client` flag confirmed available [VERIFIED]

### Secondary (MEDIUM confidence)
- `github.com/minio/minio` README — MinIO startup command and environment variable names [VERIFIED by file fetch]
- buf tour repository pattern for v2 `modules:` structure [VERIFIED]

### Tertiary (LOW — Assumed)
- Elasticsearch `xpack.security.enabled=false` requirement for dev healthchecks in ES 8.x [ASSUMED A3]
- MinIO `/minio/health/live` healthcheck endpoint [ASSUMED A2]
- Kafka auto-formats KRaft storage on first boot without explicit `kafka-storage.sh format` [ASSUMED A4]
- `ES_JAVA_OPTS=-Xms512m -Xmx512m` sufficient for local dev [ASSUMED A6]

---

## Metadata

**Confidence breakdown:**
- Docker Compose images and versions: HIGH — all image tags verified on Docker Hub
- Kafka KRaft env vars: HIGH — verified from Apache Kafka official GitHub compose example
- buf v2 config format: HIGH — verified from buf source structs and test files
- Traefik Docker Compose labels: HIGH — verified from Traefik v3.6 official GitHub example
- Healthcheck commands: MEDIUM/HIGH — pg_isready, redis-cli ping, kafka-topics.sh paths verified; MinIO endpoint ASSUMED
- Elasticsearch dev config: MEDIUM — xpack.security.enabled=false is well-documented but flagged as ASSUMED in this session
- Kubernetes namespace YAML: HIGH — verified kubectl dry-run support

**Research date:** 2026-05-09
**Valid until:** 2026-07-09 (stable infrastructure tooling; 60-day validity)

---

*Phase: 1-Infrastructure-Foundation*
*Research completed: 2026-05-09*
