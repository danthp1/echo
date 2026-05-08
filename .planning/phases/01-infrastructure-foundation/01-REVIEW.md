---
phase: 01-infrastructure-foundation
reviewed: 2026-05-08T23:27:11Z
depth: standard
files_reviewed: 11
files_reviewed_list:
  - .gitignore
  - Makefile
  - buf.gen.yaml
  - buf.lock
  - buf.yaml
  - docker-compose.yml
  - gen/go/health/v1/health.pb.go
  - gen/go/health/v1/health_grpc.pb.go
  - k8s/namespaces/reddit-clone-namespace.yaml
  - k8s/namespaces/reddit-infra-namespace.yaml
  - proto/health/v1/health.proto
findings:
  critical: 4
  warning: 5
  info: 3
  total: 12
status: issues_found
---

# Phase 01: Code Review Report

**Reviewed:** 2026-05-08T23:27:11Z
**Depth:** standard
**Files Reviewed:** 11
**Status:** issues_found

## Summary

This phase delivers the Docker Compose walking skeleton (9 containers), buf v2 protobuf toolchain configuration, committed generated Go health service stubs, and two Kubernetes namespace manifests. The structure is largely correct and follows the CLAUDE.md stack specification. However, four blockers must be resolved before this code ships: hardcoded credentials for all databases and MinIO are committed to the repository; Redis has no authentication and is exposed on the host network without password protection, making the session/token store trivially accessible; Traefik incorrectly depends on Kafka and Elasticsearch at startup, causing up to a 260-second delay before the API gateway is reachable; and there is no `go.mod` in the repository, meaning the committed generated stubs cannot be imported by any Go service in subsequent phases. Five warnings address the Traefik insecure dashboard, the MinIO floating `latest` tag, non-deterministic plugin version installation in `install-tools`, the custom health proto being incompatible with standard Kubernetes gRPC probes, and the ephemeral Kafka log directory.

---

## Critical Issues

### CR-01: Hardcoded Default Credentials Committed to Repository

**File:** `docker-compose.yml:10,29,48,67,154-155`
**Issue:** All four PostgreSQL containers use the literal value `POSTGRES_PASSWORD: postgres` and MinIO uses `MINIO_ROOT_PASSWORD: minioadmin`. These credentials are hard-coded in a file that is committed to git. The host-port bindings (5432–5435, 9000–9001) expose these services on all host interfaces with well-known, unrotatable passwords. The `.gitignore` already covers `.env` files but the compose file never references environment variable substitution — there is no path to credential replacement without modifying the committed YAML. Any developer who clones this repo immediately has working credentials for every database service.
**Fix:** Move all secrets to a `.env` file (already gitignored) and reference them via substitution. Add a committed `.env.example` documenting required variables without values:
```yaml
# docker-compose.yml
environment:
  POSTGRES_DB: auth_db
  POSTGRES_USER: ${POSTGRES_USER:-postgres}
  POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}     # no default — fails fast if unset
```
```bash
# .env.example (committed)
POSTGRES_USER=postgres
POSTGRES_PASSWORD=                            # required: set a local value
MINIO_ROOT_USER=minioadmin
MINIO_ROOT_PASSWORD=                          # required: set a local value
REDIS_PASSWORD=                               # required: see CR-02
```

---

### CR-02: Redis Exposed on Host Network with No Authentication

**File:** `docker-compose.yml:80-92`
**Issue:** The Redis container has no `--requirepass` argument, no `command:` override, and no `REDIS_PASSWORD` environment variable. Port `6379:6379` binds to `0.0.0.0` on the host. Any process on the developer's machine — or on a shared network — can connect to Redis, read all session tokens and JWT refresh tokens, write arbitrary cache entries, and flush the store. Redis is the session and hot-feed store for this application; unauthenticated access is a direct path to session hijacking. This is a security vulnerability in the session store, distinct from the credential issue in CR-01.
**Fix:** Add a password via command argument:
```yaml
redis:
  image: redis:8.6
  container_name: redis
  command: ["redis-server", "--requirepass", "${REDIS_PASSWORD}"]
  environment:
    REDIS_PASSWORD: ${REDIS_PASSWORD}
  ports:
    - "127.0.0.1:6379:6379"    # also bind to loopback only
```
All Go services using `go-redis/v9` must then supply the password in their connection URL or client options.

---

### CR-03: Traefik `depends_on` Incorrectly Blocks on Kafka and Elasticsearch

**File:** `docker-compose.yml:194-200`
**Issue:** Traefik declares `depends_on` with `condition: service_healthy` for `kafka`, `elasticsearch`, and `redis`. Traefik is an HTTP reverse proxy — it has no functional dependency on any of these services. Elasticsearch has `start_period: 60s` and up to 10 retries at 20-second intervals, giving a worst-case wait of 260 seconds before Traefik is allowed to start. Kafka adds another 30-second start window. During this entire window `make dev-up --wait` will not return and `80:80` is unresponsive, preventing any end-to-end verification of the stack. Additionally, if Elasticsearch fails its healthcheck entirely, Traefik never starts even though it could serve traffic independently.
**Fix:** Remove the `depends_on` block from the Traefik service entirely. Traefik discovers routes via Docker label polling at runtime and requires no upstream services to be healthy in order to accept connections:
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
    - /var/run/docker.sock:/var/run/docker.sock:ro
  healthcheck:
    test: ["CMD", "traefik", "healthcheck", "--ping"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 10s
  # No depends_on — Traefik routes via Docker label discovery, not service state
```

---

### CR-04: No `go.mod` — Generated Stubs Cannot Be Imported

**File:** `gen/go/health/v1/health.pb.go:179` (embedded module path `github.com/dthoesen/reddit-clone/gen/go/health/v1;healthv1`)
**Issue:** The generated Go files encode the module import path `github.com/dthoesen/reddit-clone/gen/go/health/v1` in the proto raw descriptor and in the package declaration. There is no `go.mod` at the repository root (confirmed: no `go.mod` exists anywhere in the repo). Without a root `go.mod` declaring `module github.com/dthoesen/reddit-clone`, any Go service in Phase 2+ that attempts to import `github.com/dthoesen/reddit-clone/gen/go/health/v1` will fail with a module resolution error. The `.gitignore` comment on line 25 explicitly states generated stubs are committed "so downstream services can import them without running buf generate" — this rationale is broken without a module declaration.
**Fix:** Create a root `go.mod`. This is a prerequisite for all subsequent Go service development:
```
module github.com/dthoesen/reddit-clone

go 1.26.3
```
Then run `go mod tidy` once the first Go service's dependencies are added.

---

## Warnings

### WR-01: `install-tools` Installs Plugins at `@latest` — Version Drift from Committed Stubs

**File:** `Makefile:29-31`
**Issue:** All three `go install` commands use `@latest`:
```makefile
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
```
The committed stubs record their generator versions in file headers: `protoc-gen-go v1.36.11` and `protoc-gen-go-grpc v1.6.1`. If a developer runs `make install-tools` on a different date and `@latest` resolves to newer versions, `buf generate` produces different output, creating spurious diffs in the committed `gen/` tree. This directly undermines the stated rationale for committing generated stubs (`.gitignore` line 25).
**Fix:** Pin to the exact versions that produced the committed stubs:
```makefile
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.1
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.29.0
```

---

### WR-02: MinIO Uses Floating `latest` Tag

**File:** `docker-compose.yml:150`
**Issue:** `image: minio/minio:latest` is a non-deterministic tag. Every `docker compose pull` may resolve to a different MinIO version. All other services in this file are pinned to specific versions (postgres:17-bookworm, redis:8.6, kafka:4.0.2, elasticsearch:8.19.15, traefik:v3.6.15). CLAUDE.md documents a specific MinIO release tag (`RELEASE.2025-09-07T16-13-09Z`) which was not applied.
**Fix:**
```yaml
image: minio/minio:RELEASE.2025-09-07T16-13-09Z
```

---

### WR-03: Custom Health Proto Is Incompatible with Kubernetes gRPC Health Probes

**File:** `proto/health/v1/health.proto:1-23`
**Issue:** The custom `health.v1.HealthService/Check` RPC does not conform to the gRPC standard health checking protocol (`grpc.health.v1.Health/Check`). Kubernetes' native gRPC probe type (available since k8s 1.24, via `spec.containers[].livenessProbe.grpc`) and the `grpc-health-probe` CLI tool both exclusively target `grpc.health.v1.Health/Check`. A pod implementing only this custom service will fail all standard k8s liveness and readiness probes, causing the pod to be killed in a restart loop. The `CheckResponse_ServingStatus` enum mirrors the standard enum values but under a different package path — they are not interchangeable with the standard types.
**Fix:** Replace or augment with the standard gRPC health protocol. The standard server is already a transitive dependency of `google.golang.org/grpc`:
```go
import (
    "google.golang.org/grpc/health"
    "google.golang.org/grpc/health/grpc_health_v1"
)

// In each service's gRPC server setup:
healthServer := health.NewServer()
grpc_health_v1.RegisterHealthServer(grpcServer, healthServer)
healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
```
The custom `health.v1.HealthService` can be kept for internal use if desired, but standard k8s probes require `grpc.health.v1`.

---

### WR-04: Traefik Dashboard Exposed Without Authentication

**File:** `docker-compose.yml:176,185`
**Issue:** `--api.insecure=true` enables the Traefik dashboard and REST API on port 8080 without any authentication. The dashboard exposes the full routing configuration, middleware configs, and all backend service addresses. Port `8080:8080` binds to `0.0.0.0`, making it reachable from other machines on the same network segment. For a portfolio project demonstrating production-ready patterns, this is a visible gap.
**Fix:** At minimum, bind the dashboard port to loopback only:
```yaml
ports:
  - "127.0.0.1:80:80"
  - "127.0.0.1:443:443"
  - "127.0.0.1:8080:8080"
```

---

### WR-05: Kafka Log Data Is Ephemeral — Lost on Container Restart Without Warning

**File:** `docker-compose.yml:116,204`
**Issue:** `KAFKA_LOG_DIRS: '/tmp/kraft-combined-logs'` writes all Kafka topic data and consumer group offsets to `/tmp` inside the container. `/tmp` is part of the container's ephemeral writable layer and is destroyed on `docker compose down`. There is no named volume for Kafka. The comment at line 204 acknowledges this, but the comment is in the volumes section, separated from the Kafka service definition by ~80 lines. A developer running integration tests, stopping the stack, and restarting will find all topic data and consumer offsets silently reset, producing intermittent test failures. The Search service consuming post/comment/vote events is the primary victim.
**Fix:** Either add a named volume to persist Kafka data, or add a prominent in-service comment and update the `down` target to communicate the data loss:
```yaml
kafka:
  # WARNING: Topic data and consumer offsets are NOT persisted between restarts.
  # All Kafka data is lost on 'docker compose down'. This is intentional for
  # clean-slate dev resets. To persist data, uncomment the volume below and
  # add 'kafka_data:' to the top-level volumes section.
  volumes: []
  # volumes:
  #   - kafka_data:/tmp/kraft-combined-logs
```
```makefile
down: ## Stop containers (WARNING: Kafka data lost; use 'down -v' to also remove DB volumes)
	docker compose down
```

---

## Info

### IN-01: `.gitignore` Missing Secret File Patterns

**File:** `.gitignore:1-27`
**Issue:** The `.gitignore` does not exclude TLS certificate/key files (`*.pem`, `*.key`, `*.crt`) or a `secrets/` directory. When Traefik is configured for HTTPS (Phase 2+), developers will generate TLS certificates locally. Without these patterns, a `traefik-tls.key` or `certs/` directory will appear as untracked but won't be actively blocked from accidental commit. The file also only ignores `.env.local` and `.env.*.local` — a plain `.env.production` or `.env.staging` would not be ignored.
**Fix:**
```gitignore
# TLS certificates and private keys — never commit
*.pem
*.key
*.crt
*.cert
*.p12
certs/
secrets/

# Additional environment file patterns
.env.*
!.env.example
```

---

### IN-02: `Makefile` Missing `generate` and `test` Targets Documented in CLAUDE.md

**File:** `Makefile:1`
**Issue:** CLAUDE.md specifies `make generate` ("Single `make generate` runs buf") and `make test` ("`make test` runs unit + integration"). Neither target exists — only `proto` and `proto-update` are defined. A developer following the CLAUDE.md conventions will get `make: *** No rule to make target 'generate'` and `make: *** No rule to make target 'test'`.
**Fix:**
```makefile
.PHONY: dev-up down proto proto-update generate test logs ps install-tools help

generate: proto ## Alias: generate Go stubs from proto files (runs buf generate)

test: ## Run unit and integration tests
	go test ./...
```

---

### IN-03: `grpc-gateway` BSR Dependency Pulls Unused Annotations for Current Proto

**File:** `buf.yaml:6`, `buf.lock:7-9`
**Issue:** `buf.yaml` declares `buf.build/grpc-ecosystem/grpc-gateway` as a BSR dependency and `buf.gen.yaml` configures the `protoc-gen-grpc-gateway` local plugin. However `health.proto` has no `google.api.http` annotations, so the gateway plugin produces no output (confirmed: only `health.pb.go` and `health_grpc.pb.go` exist in `gen/`; no `health.pb.gw.go`). The BSR dependency is justified for future protos that will use HTTP annotations, making this a forward-looking but currently inert configuration. It is not a bug, but developers reading the config will expect a gateway-generated file and may be confused by its absence.
**Fix:** No immediate action required if Phase 2 protos will add HTTP annotations. Consider adding a comment in `buf.gen.yaml` to document intent:
```yaml
  # grpc-gateway: generates HTTP reverse-proxy from google.api.http annotations.
  # health.proto has no HTTP annotations; this plugin will activate when
  # service protos are added in Phase 2+.
  - local: protoc-gen-grpc-gateway
    out: gen/go
    opt:
      - paths=source_relative
```

---

_Reviewed: 2026-05-08T23:27:11Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
