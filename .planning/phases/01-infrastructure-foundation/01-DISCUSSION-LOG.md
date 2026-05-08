# Phase 1: Infrastructure Foundation - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-05-09
**Phase:** 1-Infrastructure-Foundation
**Areas discussed:** Docker Compose layout, K8s skeleton depth, Proto workspace structure

---

## Docker Compose Layout

### File Structure

| Option | Description | Selected |
|--------|-------------|----------|
| Single file | One docker-compose.yml with all 7 infra containers + Traefik. Simple, single-file. | ✓ |
| Base + override | docker-compose.yml + docker-compose.override.yml for dev-specific settings. | |
| Split infra vs services | Separate infra-only file + services file. | |

**User's choice:** Single file

### Host Port Exposure

| Option | Description | Selected |
|--------|-------------|----------|
| All ports exposed | All infra ports accessible on localhost (PG, Redis, Kafka, ES, MinIO). | ✓ |
| Only Traefik exposed | Only Traefik 80/443/8080 exposed. Matches production posture. | |
| Traefik + admin tools | Traefik + pgAdmin, RedisInsight, Kibana. | |

**User's choice:** All ports exposed

### Healthcheck Strategy

| Option | Description | Selected |
|--------|-------------|----------|
| Full healthchecks + depends_on | Each container has a healthcheck; depends_on uses condition: service_healthy. | ✓ |
| Healthchecks for DBs only | Healthchecks for PostgreSQL/Redis only; others use restart: unless-stopped. | |
| No healthchecks | Rely on application-layer retries. | |

**User's choice:** Full healthchecks + depends_on

### Persistent Data

| Option | Description | Selected |
|--------|-------------|----------|
| Named volumes for all persistent data | Volumes for PG x4, Redis, ES, MinIO. Data survives docker compose down. | ✓ |
| Volumes for PostgreSQL only | Redis/ES/MinIO use ephemeral storage. | |
| Ephemeral (no volumes) | Everything resets on restart. | |

**User's choice:** Named volumes for all persistent data

---

## K8s Skeleton Depth

### How Much to Create Now

| Option | Description | Selected |
|--------|-------------|----------|
| Namespace manifests only | Two Namespace manifests (reddit-clone, reddit-infra) as success criteria specifies. | ✓ |
| Namespaces + service stubs | Namespaces + empty Deployment/Service stubs for each microservice. | |
| Namespaces + infra StatefulSets | Namespaces + infra StatefulSets mirroring Docker Compose. | |

**User's choice:** Namespace manifests only

### File Location

| Option | Description | Selected |
|--------|-------------|----------|
| k8s/namespaces/ | k8s/ at project root with namespaces/ subdirectory. Matches Phase 8 expansion structure. | ✓ |
| k8s/ flat | k8s/ at project root, files directly in it. | |
| deploy/k8s/ | More explicit about purpose. | |

**User's choice:** k8s/namespaces/

---

## Proto Workspace Structure

### Proto File Location

| Option | Description | Selected |
|--------|-------------|----------|
| Shared proto/ at root | One proto/ directory at project root with per-service subdirectories. | ✓ |
| Per-service proto/ directories | Each service owns its protos (services/auth/proto/, etc.). | |
| api/proto/ directory | All protos under api/proto/ to mirror API-first approach. | |

**User's choice:** Shared proto/ at root

### buf Workspace Config

| Option | Description | Selected |
|--------|-------------|----------|
| Single root buf workspace | One buf.yaml + buf.gen.yaml at project root. One buf generate command. | ✓ |
| Per-service buf modules | Each service subdir has its own buf.yaml. | |
| buf.work.yaml workspace | buf.work.yaml + individual buf.yaml per service module. | |

**User's choice:** Single root buf workspace

### Generated Output Location

| Option | Description | Selected |
|--------|-------------|----------|
| gen/ at project root | Generated stubs in gen/go/auth/, gen/go/posts/, etc. Clearly separated. | ✓ |
| Into each service directory | Generated code goes into services/auth/pb/, services/posts/pb/, etc. | |
| pkg/pb/ directory | Follows Go pkg conventions for shared generated code. | |

**User's choice:** gen/ at project root

### Which Proto Files to Create Now

| Option | Description | Selected |
|--------|-------------|----------|
| Scaffold only — health.proto as example | Only proto/health/health.proto as the example file. Service protos in their phases. | ✓ |
| All service proto stubs now | Create auth.proto, posts.proto, etc. as stubs with empty definitions. | |
| Only auth.proto for Phase 2 | Create only auth proto since Phase 2 is next. | |

**User's choice:** Scaffold only — health.proto as example

---

## Claude's Discretion

- Traefik static config approach (labels vs traefik.yml file)
- Kafka KRaft environment variable configuration for apache/kafka:4.0.2
- Elasticsearch xpack.security settings for dev
- Go module name for generated proto output
- Additional Makefile convenience targets beyond the required make dev-up and make proto

## Deferred Ideas

- K8s infra StatefulSets → Phase 8
- K8s Deployment/Service manifests for microservices → Phase 8
- Service proto files (auth, posts, comments, etc.) → respective service phases
- Admin UI containers (pgAdmin, RedisInsight, Kibana) → not in scope
