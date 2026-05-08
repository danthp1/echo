# Phase 1: Infrastructure Foundation - Pattern Map

**Mapped:** 2026-05-09
**Files analyzed:** 9 new files (greenfield — no existing codebase)
**Analogs found:** 0 / 9 (greenfield project; all patterns sourced from official upstream examples)

---

## File Classification

| New File | Role | Data Flow | Closest Analog | Match Quality |
|----------|------|-----------|----------------|---------------|
| `docker-compose.yml` | config | event-driven (healthcheck dependency chain) | None — greenfield | no analog |
| `Makefile` | config | batch (target orchestration) | None — greenfield | no analog |
| `buf.yaml` | config | transform (proto → Go) | None — greenfield | no analog |
| `buf.gen.yaml` | config | transform (proto → Go) | None — greenfield | no analog |
| `buf.lock` | config | transform (dep pinning) | None — greenfield | no analog |
| `proto/health/health.proto` | model | request-response (gRPC) | None — greenfield | no analog |
| `k8s/namespaces/reddit-clone-namespace.yaml` | config | N/A (declarative manifest) | None — greenfield | no analog |
| `k8s/namespaces/reddit-infra-namespace.yaml` | config | N/A (declarative manifest) | None — greenfield | no analog |

**Note:** This is a greenfield project with no existing source files. All patterns below are sourced from official upstream documentation and verified examples cited in RESEARCH.md. The planner should treat the excerpts here as the authoritative copy pattern for implementers.

---

## Pattern Assignments

### `docker-compose.yml` (config, event-driven healthcheck chain)

**Analog:** None (greenfield). Patterns sourced from official upstream examples — see Sources in RESEARCH.md.

**Service structure pattern:**
Each service follows the same four-section structure: `image:`, `container_name:`, `environment:`, `ports:`, `volumes:`, `healthcheck:`, `depends_on:`. The ordering of sections is consistent across all 7 services.

**PostgreSQL four-instance pattern** (RESEARCH.md §Code Examples, lines 543–582):
```yaml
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
# postgres-comments: port 5434, db comments_db, volume postgres_comments_data
# postgres-messages: port 5435, db messaging_db, volume postgres_messages_data
```

**Redis pattern** (RESEARCH.md §Pattern 2, lines 223–231):
```yaml
redis:
  image: redis:8.6
  container_name: redis
  ports:
    - "6379:6379"
  volumes:
    - redis_data:/data
  healthcheck:
    test: ["CMD", "redis-cli", "ping"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 5s
```

**Kafka KRaft pattern** (RESEARCH.md §Pattern 1, lines 168–196):
```yaml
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

**CRITICAL — Kafka env var names:**
- Use `CLUSTER_ID` (not `KAFKA_CLUSTER_ID`) — verified from Apache Kafka GitHub official example
- `KAFKA_ADVERTISED_LISTENERS` must include BOTH `PLAINTEXT_HOST://localhost:9092` (host access) AND `PLAINTEXT://kafka:19092` (inter-container). Single-listener configs break inter-container communication.
- Kafka has NO `depends_on` — it is a root dependency

**Elasticsearch single-node dev pattern** (RESEARCH.md §Code Examples, lines 586–606):
```yaml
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

**CRITICAL — `xpack.security.enabled=false` is mandatory:** ES 8.x enables security by default. Without this, the healthcheck returns HTTP 401 and the container never becomes healthy, blocking all dependent services.

**MinIO pattern** (RESEARCH.md §Code Examples, lines 609–630):
```yaml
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

**Traefik label-based discovery pattern** (RESEARCH.md §Pattern 6, lines 408–424):
```yaml
traefik:
  image: traefik:v3.6.15
  container_name: traefik
  command:
    - "--api.insecure=true"
    - "--providers.docker=true"
    - "--providers.docker.exposedbydefault=false"
    - "--entryPoints.web.address=:80"
    - "--entryPoints.websecure.address=:443"
    - "--ping"
  ports:
    - "80:80"
    - "443:443"
    - "8080:8080"
  volumes:
    - "/var/run/docker.sock:/var/run/docker.sock:ro"
  healthcheck:
    test: ["CMD", "traefik", "healthcheck", "--ping"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 10s
  depends_on:
    kafka:
      condition: service_healthy
    elasticsearch:
      condition: service_healthy
    redis:
      condition: service_healthy
```

**No Traefik labels on services in Phase 1.** Service labels (`traefik.enable=true`, `traefik.http.routers.*`) are added in Phases 2–7 when application services are defined.

**Named volumes section** (RESEARCH.md §Code Examples, lines 632–645):
```yaml
volumes:
  postgres_auth_data:
  postgres_posts_data:
  postgres_comments_data:
  postgres_messages_data:
  redis_data:
  elasticsearch_data:
  minio_data:
  # Kafka uses ephemeral /tmp/kraft-combined-logs — no named volume needed for dev
```

**Port exposure constraint (security):** ONLY the ports listed in D-02 may appear in `ports:` sections. Backend microservice ports (gRPC `:5005X`, HTTP `:808X`) MUST NOT appear. When Phases 2–7 add service containers, they connect via the Docker network only — Traefik routes traffic in; no direct host exposure.

---

### `Makefile` (config, batch orchestration)

**Analog:** None (greenfield). Pattern sourced from RESEARCH.md §Pattern 4, lines 350–374.

**Makefile pattern:**
```makefile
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
	@echo "  dev-up  -- Start all infra containers (blocks until healthchecks pass)"
	@echo "  down    -- Stop and remove containers"
	@echo "  proto   -- Generate Go stubs from proto files"
	@echo "  logs    -- Follow container logs"
```

**CRITICAL — use `docker compose` (v2 plugin, two words with a space), NOT `docker-compose` (v1 Python binary, deprecated and removed from Docker Desktop).**

**`--wait` flag behavior:** `docker compose up -d --wait` exits only after all container healthchecks report healthy. This makes `make dev-up` a blocking operation — suitable for CI and scripted workflows.

**Optional additional targets the planner may add:**
- `make proto-update`: runs `buf dep update && buf generate` (for when BSR dependencies change)
- `make install-tools`: runs `go install` for all three protoc plugins (onboarding helper)
- `make ps`: runs `docker compose ps` (quick status check)

---

### `buf.yaml` (config, transform proto → Go)

**Analog:** None (greenfield). Pattern sourced from RESEARCH.md §Pattern 3, lines 300–317 (verified from bufbuild/buf source: `buf_yaml_file.go`).

**buf.yaml v2 format:**
```yaml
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

**CRITICAL — v2 format differences from v1:**
- `modules: [{path: proto}]` replaces top-level `name:` from v1
- The `path:` value is relative to the file location (project root) — points at the `proto/` directory
- `deps:` replaces the old `build.deps` structure
- Do NOT use top-level `name:` key (v1 syntax) — it will fail in v2

**Note on `go_package` in proto files:** The Go module owner path (`github.com/OWNER/reddit-clone`) is a placeholder. The implementer must replace `OWNER` with the actual GitHub username before running `buf generate`. This affects `health.proto`'s `go_package` option.

---

### `buf.gen.yaml` (config, transform proto → Go)

**Analog:** None (greenfield). Pattern sourced from RESEARCH.md §Pattern 3, lines 319–337 (verified from grpc-gateway repo `buf.gen.yaml` + buf source `buf_gen_yaml_file.go`).

**buf.gen.yaml v2 format:**
```yaml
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

**CRITICAL — v2 plugin syntax:**
- Use `local: protoc-gen-go` (not `plugin: go` which is v1 syntax)
- `local:` means the binary must be on the developer's `PATH` (installed via `go install`)
- `out: gen/go` puts all generated stubs under `gen/go/` with per-package subdirectories
- `paths=source_relative` preserves the directory structure from `proto/` inside `gen/go/`

**Pre-requisite binaries** (must be installed before `buf generate` runs):
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
```

---

### `buf.lock` (config, dependency pinning)

**Analog:** None (greenfield). This file is auto-generated — do not hand-write it.

**Generation pattern:**
```bash
buf dep update
```

Run once after `buf.yaml` is written. Generates `buf.lock` with pinned BSR commit hashes for `buf.build/googleapis/googleapis` and `buf.build/grpc-ecosystem/grpc-gateway`. Commit `buf.lock` to the repository.

**CRITICAL:** `buf generate` fails with "failed to resolve dependency" if `buf.lock` does not exist. The implementer must run `buf dep update` before the first `buf generate` run. The Makefile `make proto` target assumes `buf.lock` already exists; the initial setup step is `buf dep update` (or `make proto-update` if that target is added).

---

### `proto/health/health.proto` (model, request-response gRPC)

**Analog:** None (greenfield). Pattern sourced from RESEARCH.md §Pattern 7, lines 429–458 (standard gRPC health check proto structure).

**health.proto pattern:**
```protobuf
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

**File location:** `proto/health/health.proto`

**`go_package` option format:** `"github.com/OWNER/reddit-clone/gen/go/health/v1;healthv1"`
- Path segment `gen/go/health/v1` matches the `out: gen/go` + `paths=source_relative` config in `buf.gen.yaml`
- The short package alias after the semicolon (`healthv1`) is the Go package name used in import statements
- Replace `OWNER` with the actual GitHub username before running `buf generate`

**Package naming convention for future protos:** Follow the pattern `{service}.v1` for the package name. The `go_package` path will be `github.com/OWNER/reddit-clone/gen/go/{service}/v1;{service}v1`. Example for auth service: `package auth.v1;` with `go_package = "github.com/OWNER/reddit-clone/gen/go/auth/v1;authv1"`.

---

### `k8s/namespaces/reddit-clone-namespace.yaml` (config, declarative manifest)

**Analog:** None (greenfield). Pattern sourced from RESEARCH.md §Pattern 5 and §Code Examples, lines 384–400.

**Namespace manifest pattern:**
```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: reddit-clone
  labels:
    name: reddit-clone
```

**Validation command:** `kubectl apply --dry-run=client -f k8s/namespaces/` — works without a live cluster, confirms YAML is well-formed and the resource schema is valid.

---

### `k8s/namespaces/reddit-infra-namespace.yaml` (config, declarative manifest)

**Analog:** None (greenfield). Same pattern as `reddit-clone-namespace.yaml`.

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: reddit-infra
  labels:
    name: reddit-infra
```

---

## Shared Patterns

### Healthcheck Structure
**Apply to:** All 7 containers in `docker-compose.yml`

Every container healthcheck uses the same four-field structure. Timing values vary per container based on startup characteristics:

```yaml
healthcheck:
  test: [...]          # container-specific command
  interval: Xs         # how often to run (10s for fast containers, 20s for ES)
  timeout: Xs          # max time for test command (5s or 10s)
  retries: N           # failures before marking unhealthy (5 for most, 10 for ES)
  start_period: Xs     # grace period before retries count (10s–60s; ES needs 60s)
```

Timing reference:
| Container | interval | timeout | retries | start_period |
|-----------|----------|---------|---------|--------------|
| postgres-* | 10s | 5s | 5 | 10s |
| redis | 10s | 5s | 5 | 5s |
| kafka | 15s | 10s | 5 | 30s |
| elasticsearch | 20s | 10s | 10 | 60s |
| minio | 15s | 10s | 5 | 20s |
| traefik | 10s | 5s | 5 | 10s |

### depends_on with condition: service_healthy
**Apply to:** Any container that must wait for another to be ready
**Source:** RESEARCH.md §Pattern 2, lines 280–295

```yaml
# Template for any service that depends on infrastructure being healthy
some-service:
  depends_on:
    postgres-auth:
      condition: service_healthy
    redis:
      condition: service_healthy
```

Kafka and Elasticsearch have no `depends_on` entries — they are root infrastructure dependencies with no prerequisites. The four PostgreSQL instances are also independent of each other. Traefik depends on kafka, elasticsearch, and redis being healthy (so it starts after infra is ready to receive traffic routing).

### Named Volume Declaration
**Apply to:** `docker-compose.yml` top-level `volumes:` section
**Source:** RESEARCH.md §Code Examples, lines 632–645

Declare all named volumes at the top level. Use bare declarations (no driver options needed for local dev):
```yaml
volumes:
  volume_name:    # bare declaration — uses default local driver
```

Volume naming convention: `{service}_{purpose}_data` (e.g., `postgres_auth_data`, `elasticsearch_data`).

### buf v2 Plugin Key Convention
**Apply to:** `buf.gen.yaml` and any future `buf.gen.yaml` additions

When adding new plugins in future phases:
- `local: protoc-gen-X` — for binaries installed via `go install` to PATH
- `remote: buf.build/X/Y` — for BSR-hosted plugins (requires network; no local install)
- `protoc_builtin: X` — for plugins built into the protoc binary (rarely needed)

Never use the v1 `plugin:` key in a v2 config file.

### Proto Package Naming Convention
**Apply to:** All `.proto` files created in Phases 2–7

Follow the versioned package pattern established in `health.proto`:
- Proto package: `{service}.v1`
- Go package option: `github.com/OWNER/reddit-clone/gen/go/{service}/v1;{service}v1`
- File location: `proto/{service}/{service}.proto`
- Generated output: `gen/go/{service}/v1/`

---

## No Analog Found

All 9 files in this phase have no codebase analog (greenfield project). The planner should use patterns from this document (sourced from official upstream examples) rather than searching for codebase references.

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `docker-compose.yml` | config | event-driven | No existing Docker Compose files in repo |
| `Makefile` | config | batch | No existing Makefile in repo |
| `buf.yaml` | config | transform | No existing buf workspace |
| `buf.gen.yaml` | config | transform | No existing buf codegen config |
| `buf.lock` | config | transform | Auto-generated; not hand-written |
| `proto/health/health.proto` | model | request-response | No existing proto files |
| `k8s/namespaces/reddit-clone-namespace.yaml` | config | declarative | No existing K8s manifests |
| `k8s/namespaces/reddit-infra-namespace.yaml` | config | declarative | No existing K8s manifests |

---

## Critical Constraints for Implementer

These are the highest-risk correctness issues identified in RESEARCH.md. The planner must surface these as explicit checklist items:

1. **Kafka `CLUSTER_ID` (not `KAFKA_CLUSTER_ID`)** — Wrong env var name causes KRaft storage format failure at startup. Value must be the hardcoded string `4L6g3nShT-eMCtK--X86sw` from the official example.

2. **Kafka dual listeners** — `KAFKA_ADVERTISED_LISTENERS` must have BOTH `PLAINTEXT_HOST://localhost:9092` AND `PLAINTEXT://kafka:19092`. Single-listener causes inter-container connection failures in Go services (Phases 2–7).

3. **ES `xpack.security.enabled=false`** — Without this, the cluster health healthcheck returns HTTP 401 and the container never becomes healthy, blocking all `depends_on: condition: service_healthy` services.

4. **buf v2 plugin syntax** — `local: protoc-gen-go` (not `plugin: go`). Using v1 syntax in a v2 config causes a YAML unmarshal error.

5. **`buf dep update` before first `buf generate`** — `buf.lock` must exist. Run `buf dep update` once after `buf.yaml` is created to generate the lock file.

6. **`docker compose` (v2, space) not `docker-compose` (v1, hyphen)** — All Makefile targets must use the v2 plugin syntax.

7. **No backend service ports in Phase 1 `docker-compose.yml`** — Only Traefik (80/443/8080), infrastructure ports (5432–5435, 6379, 9092, 9200, 9000/9001), and future frontend (3000) may appear in `ports:` sections.

8. **`go_package` placeholder** — `github.com/OWNER/reddit-clone` in `health.proto` must be replaced with the real GitHub username before running `buf generate`.

---

## Metadata

**Analog search scope:** Entire project root (greenfield — no source files exist)
**Files scanned:** 0 source files (greenfield)
**Pattern sources:** Official upstream examples cited in RESEARCH.md (Apache Kafka GitHub, Traefik GitHub, buf source code, Kubernetes docs)
**Pattern extraction date:** 2026-05-09
```
