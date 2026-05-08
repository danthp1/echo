---
phase: 01-infrastructure-foundation
reviewed: 2026-05-09T00:00:00Z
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
  critical: 3
  warning: 5
  info: 3
  total: 11
status: issues_found
---

# Phase 01: Code Review Report

**Reviewed:** 2026-05-09T00:00:00Z
**Depth:** standard
**Files Reviewed:** 11
**Status:** issues_found

## Summary

This phase establishes the Docker Compose infrastructure (9 containers), buf v2 protobuf workspace, and Kubernetes namespace manifests. The generated Go stubs are committed per design decision D-09.

Three blockers are present: hardcoded credentials in docker-compose.yml expose all database services with well-known passwords on host-mapped ports; Kafka data is written to an ephemeral `/tmp` path and silently lost on container restart; and the grpc-gateway plugin is wired up in buf.gen.yaml without HTTP annotations in the proto file, meaning the plugin either produces dead code or produces nothing — but the intent is unclear and will cause confusion. Five warnings cover Traefik's insecure dashboard, a floating Docker image tag, non-deterministic plugin versions in `install-tools`, Traefik's incorrect functional dependency chain, and the custom health proto diverging from gRPC's standard health protocol.

---

## Critical Issues

### CR-01: Hardcoded default credentials in docker-compose.yml

**File:** `docker-compose.yml:9-11, 27-29, 45-47, 63-65, 154-155`
**Issue:** All four PostgreSQL containers use `POSTGRES_PASSWORD: postgres` and MinIO uses `MINIO_ROOT_PASSWORD: minioadmin`. These are literal defaults hard-coded in a committed file. The host-port mappings (5432–5435, 9000–9001) expose these services on the developer's machine with well-known passwords. Any process on localhost or on a shared network can connect to these databases with no credential rotation possible. The `.gitignore` excludes `.env` files but the compose file never references them — there is no mechanism to substitute real credentials without editing the committed file.
**Fix:** Move all secrets to a `.env` file (already in `.gitignore`) and reference them via `${VAR}` interpolation:
```yaml
# docker-compose.yml
environment:
  POSTGRES_DB: auth_db
  POSTGRES_USER: ${POSTGRES_USER:-postgres}
  POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}   # no default — fail-fast if unset
```
Provide a `.env.example` (committed) documenting required variables. Remove hardcoded passwords from the committed YAML.

---

### CR-02: Kafka log data written to ephemeral /tmp — silently lost on container restart

**File:** `docker-compose.yml:116`
**Issue:** `KAFKA_LOG_DIRS: '/tmp/kraft-combined-logs'` writes all Kafka topic data into `/tmp` inside the container. `/tmp` is not a mounted volume. When the Kafka container is stopped and restarted (`docker compose down` / `docker compose up`), all topic data and consumer group offsets are permanently lost with no warning. The comment at line 204 acknowledges this: "Kafka uses ephemeral /tmp/kraft-combined-logs — no named volume for dev." However, this creates a correctness hazard: any integration test or service that produces events and expects to consume them will fail silently after a restart, producing intermittent failures that are hard to diagnose.
**Fix:** Add a named volume for Kafka data:
```yaml
# docker-compose.yml — kafka service
volumes:
  - kafka_data:/tmp/kraft-combined-logs

# volumes section
volumes:
  kafka_data:
```
If ephemeral behavior is intentional for dev, document it prominently in the service block and add a `docker compose down -v` note to the Makefile's `down` target.

---

### CR-03: grpc-gateway plugin configured in buf.gen.yaml but health.proto has no HTTP annotations

**File:** `buf.gen.yaml:11-14`, `proto/health/v1/health.proto`
**Issue:** `buf.gen.yaml` lists `protoc-gen-grpc-gateway` as a code generator for the entire `proto/` module. However `health.proto` has no `google.api.http` annotations on the `Check` RPC. The grpc-gateway plugin will either (a) generate an empty registration file with no HTTP routes, or (b) emit only a `Register*HandlerFromEndpoint` stub that does nothing. The `gen/` directory confirms that only `health.pb.go` and `health_grpc.pb.go` were produced — no `health.pb.gw.go` file exists. This means buf silently skipped the gateway output. The plugin dependency (`buf.build/grpc-ecosystem/grpc-gateway`) is pinned in `buf.lock` and `buf.yaml` but produces no useful output for this proto. Developers reading this config will assume HTTP gateway routes exist for the health service when none do.
**Fix:** Either add HTTP annotations to expose the health check over REST:
```protobuf
// proto/health/v1/health.proto
import "google/api/annotations.proto";

service HealthService {
  rpc Check(CheckRequest) returns (CheckResponse) {
    option (google.api.http) = {
      get: "/healthz"
    };
  }
}
```
Or remove the `protoc-gen-grpc-gateway` plugin from `buf.gen.yaml` until a service actually uses HTTP annotations. Leaving an unused plugin in the generator config creates misleading configuration.

---

## Warnings

### WR-01: Traefik dashboard exposed without authentication

**File:** `docker-compose.yml:176`
**Issue:** `--api.insecure=true` enables the Traefik dashboard and REST API on port 8080 with no authentication. Anyone who can reach the host on port 8080 can read all routing configuration, middleware config, and TLS state. This is documented as a Traefik anti-pattern for any environment beyond a purely local loopback setup.
**Fix:** Either bind the dashboard to loopback only or enable Traefik's basic auth middleware on the API endpoint. At minimum, bind the dashboard port to localhost:
```yaml
ports:
  - "127.0.0.1:8080:8080"  # dashboard localhost-only
```

---

### WR-02: minio/minio:latest is a floating tag — non-deterministic builds

**File:** `docker-compose.yml:150`
**Issue:** `image: minio/minio:latest` resolves to a different image digest on every `docker compose pull`. Every other service in this file pins a specific version (postgres:17-bookworm, redis:8.6, kafka:4.0.2, elasticsearch:8.19.15, traefik:v3.6.15). The CLAUDE.md stack spec even lists a specific MinIO release tag (`RELEASE.2025-09-07T16-13-09Z`) but it was not used. A MinIO upgrade can introduce breaking API changes silently.
**Fix:** Pin to the specific release tag from the stack spec:
```yaml
image: minio/minio:RELEASE.2025-09-07T16-13-09Z
```

---

### WR-03: install-tools uses @latest for protoc-gen plugins — version drift from committed stubs

**File:** `Makefile:29-31`
**Issue:** All three `go install` commands use `@latest`:
```makefile
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
```
The committed generated stubs (`gen/go/health/v1/health.pb.go`) were produced by `protoc-gen-go v1.36.11` and `protoc-gen-go-grpc v1.6.1` (documented in file headers). If a developer runs `make install-tools` at a later date, they may install newer plugin versions that regenerate the stubs with different output, creating a spurious diff. This breaks the D-09 rationale for committing generated stubs ("so downstream services can import them without running buf generate").
**Fix:** Pin plugin versions to match what produced the committed stubs:
```makefile
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.1
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.29.0
```

---

### WR-04: Traefik depends_on kafka and elasticsearch — incorrect functional dependency

**File:** `docker-compose.yml:194-200`
**Issue:** Traefik is an HTTP reverse proxy. It has no functional dependency on Kafka or Elasticsearch. Wiring `depends_on: kafka` and `depends_on: elasticsearch` forces Traefik to wait for Kafka (30s start_period + up to 5 retries × 15s = up to 105s) and Elasticsearch (60s start_period + 10 retries × 20s = up to 260s) before starting. This significantly delays the entire dev stack startup and misrepresents the service dependency graph. If Kafka or Elasticsearch fail their healthchecks, Traefik never starts even though it could function independently.
**Fix:** Remove Kafka and Elasticsearch from Traefik's `depends_on`. Traefik should only depend on services whose failure would prevent it from routing correctly. In Phase 1 with no configured routes, it has no upstream dependencies at all:
```yaml
traefik:
  # depends_on: remove entirely, or add only services Traefik actually routes to
```

---

### WR-05: Custom health.proto duplicates gRPC standard health protocol — incompatible with grpc_health_probe

**File:** `proto/health/v1/health.proto`
**Issue:** This file defines a custom `HealthService` with a `Check` RPC. The gRPC ecosystem defines a standard health checking protocol at `grpc.health.v1.Health` (specified in `grpc/health/grpc_health_v1`). Kubernetes `grpc` probe type, the `grpc_health_probe` CLI tool, and most service meshes (Istio, Linkage) use this standard protocol. A service implementing only this custom `health.v1.HealthService` will not be detectable by any of these tools. The `CheckResponse.ServingStatus` enum duplicates the standard enum values but under a different package path, so they are not interchangeable.
**Fix:** Either use the standard gRPC health protocol by importing `grpc/health/v1/health.proto` directly (available from `buf.build/grpc/grpc`), or add the standard protocol as a secondary implementation. For Kubernetes probes, implementing `grpc.health.v1.Health` is required for `spec.containers[].livenessProbe.grpc` to work.

---

## Info

### IN-01: .gitignore missing common Go build artifact patterns

**File:** `.gitignore`
**Issue:** The `.gitignore` covers OS files, IDE files, and Node/env files but omits standard Go build artifacts: compiled binaries (`/bin/`), test binaries (`*.test`), coverage output (`coverage.out`, `coverage.html`), and CPU/memory profiles (`*.prof`). It also omits TLS certificate files (`*.pem`, `*.key`, `*.crt`) which will be needed when Traefik is configured for HTTPS.
**Fix:**
```gitignore
# Go build artifacts
/bin/
*.test
coverage.out
coverage.html
*.prof

# TLS certificates (generated locally, never committed)
*.pem
*.key
*.crt
certs/
```

---

### IN-02: Makefile missing a generate target alias and test target

**File:** `Makefile:1`
**Issue:** The `.PHONY` declaration lists `proto` and `proto-update` but the CLAUDE.md conventions expect `make generate` (referenced multiple times: "Single `make generate` runs buf"). There is no `generate` target — only `proto`. There is also no `test` target despite CLAUDE.md specifying "`make test` runs unit + integration." Developers following the documented conventions will get `make: *** No rule to make target 'generate'`.
**Fix:**
```makefile
generate: proto ## Alias: generate Go stubs from proto files (same as proto)

test: ## Run unit and integration tests
	go test ./...
```

---

### IN-03: buf.lock digest format uses non-standard prefix

**File:** `buf.lock:6, 9`
**Issue:** Both dependency digests use the `b5:` prefix. Buf v2 introduced the `b5` digest algorithm (Blake2b-256 with a specific encoding). This is correct for buf v2 `buf.lock` files. No action needed — this is documented as the v2 format. Noting for awareness: if tooling reports digest mismatches, verifying this prefix is consistent with the installed buf CLI version (v1.69.0) is the first diagnostic step.
**Fix:** No action required. The `b5:` prefix is correct for buf v2 lock files. Document in team onboarding that `buf dep update` must be run with buf CLI v1.32+ which introduced the b5 digest format.

---

_Reviewed: 2026-05-09T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
