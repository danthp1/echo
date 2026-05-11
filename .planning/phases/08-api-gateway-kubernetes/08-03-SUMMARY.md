---
phase: 08-api-gateway-kubernetes
plan: 03
subsystem: infra
tags: [kubernetes, statefulset, postgresql, redis, kafka, elasticsearch, minio, k8s-manifests]

# Dependency graph
requires:
  - phase: 01-infrastructure-foundation
    provides: k8s namespace manifests (reddit-clone-namespace.yaml, reddit-infra-namespace.yaml)
provides:
  - Kubernetes StatefulSet + headless Service manifests for all 8 infrastructure components in reddit-infra namespace
  - postgres-auth, postgres-posts, postgres-comments, postgres-messages StatefulSets with 5Gi PVCs
  - Redis StatefulSet with 1Gi PVC and redis-cli ping probe
  - Kafka StatefulSet with KRaft mode (single-node), 5Gi PVC, pod DNS advertised listeners
  - Elasticsearch StatefulSet (single-node, 10Gi PVC, ES_JAVA_OPTS heap cap)
  - MinIO StatefulSet with 20Gi PVC and minio-secret credentials
affects: [08-04-network-policies, future-k8s-deployment, phase-09-frontend]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Kubernetes StatefulSet + headless Service (clusterIP: None) in same YAML file"
    - "PVC volumeClaimTemplates with storageClassName=standard for minikube/kind compatibility"
    - "Kafka KRaft single-node StatefulSet with pod DNS for advertised listeners"

key-files:
  created:
    - k8s/infra/postgres-auth-statefulset.yaml
    - k8s/infra/postgres-posts-statefulset.yaml
    - k8s/infra/postgres-comments-statefulset.yaml
    - k8s/infra/postgres-messages-statefulset.yaml
    - k8s/infra/redis-statefulset.yaml
    - k8s/infra/kafka-statefulset.yaml
    - k8s/infra/elasticsearch-statefulset.yaml
    - k8s/infra/minio-statefulset.yaml
  modified: []

key-decisions:
  - "storageClassName=standard used for all PVCs (compatible with minikube and kind)"
  - "All StatefulSet manifests include both StatefulSet and headless Service in same YAML file"
  - "Kafka uses single-replica KRaft mode with pod DNS (kafka-0.kafka.reddit-infra.svc.cluster.local)"
  - "kubectl dry-run validation unavailable (no live cluster) — content-level validation used instead"

patterns-established:
  - "Pattern: K8s infra StatefulSet always paired with headless Service in same file (clusterIP: None)"
  - "Pattern: PVC volumeClaimTemplates with storageClassName=standard"

requirements-completed: [INFRA-09]

# Metrics
duration: 2min
completed: 2026-05-11
---

# Phase 8 Plan 03: Infrastructure StatefulSet Manifests Summary

**8 Kubernetes StatefulSet + headless Service manifests for PostgreSQL x4, Redis, Kafka (KRaft), Elasticsearch, and MinIO in the reddit-infra namespace with correctly sized PVCs and health probes**

## Performance

- **Duration:** 2min
- **Started:** 2026-05-11T09:05:09Z
- **Completed:** 2026-05-11T09:07:27Z
- **Tasks:** 2
- **Files modified:** 8 created

## Accomplishments

- 4 PostgreSQL StatefulSets (auth_db, posts_db, comments_db, messaging_db) with per-service secrets, pg_isready probes, and 5Gi PVCs
- 4 additional infra StatefulSets: Redis (1Gi), Kafka KRaft (5Gi, pod DNS listeners), Elasticsearch (10Gi, ES_JAVA_OPTS heap cap), MinIO (20Gi, secret credentials)
- All 8 manifests use namespace=reddit-infra, clusterIP=None headless Services, and storageClassName=standard

## Task Commits

Each task was committed atomically:

1. **Task 1: Create PostgreSQL x4 StatefulSet manifests** - `bb43d00` (feat)
2. **Task 2: Create Redis, Kafka, Elasticsearch, MinIO StatefulSet manifests** - `f5da8a4` (feat)

## Files Created/Modified

- `k8s/infra/postgres-auth-statefulset.yaml` - PostgreSQL StatefulSet + headless Service for auth_db (postgres-auth-secret, 5Gi PVC)
- `k8s/infra/postgres-posts-statefulset.yaml` - PostgreSQL StatefulSet + headless Service for posts_db (postgres-posts-secret, 5Gi PVC)
- `k8s/infra/postgres-comments-statefulset.yaml` - PostgreSQL StatefulSet + headless Service for comments_db (postgres-comments-secret, 5Gi PVC)
- `k8s/infra/postgres-messages-statefulset.yaml` - PostgreSQL StatefulSet + headless Service for messaging_db (postgres-messages-secret, 5Gi PVC)
- `k8s/infra/redis-statefulset.yaml` - Redis StatefulSet + headless Service (redis:8.6, 1Gi PVC, redis-cli ping probe)
- `k8s/infra/kafka-statefulset.yaml` - Kafka KRaft StatefulSet + headless Service (apache/kafka:4.0.2, 5Gi PVC, pod DNS listeners, KAFKA_LOG_DIRS=/var/kafka/data)
- `k8s/infra/elasticsearch-statefulset.yaml` - Elasticsearch StatefulSet + headless Service (elasticsearch:8.19.15, 10Gi PVC, single-node, ES_JAVA_OPTS=-Xms512m -Xmx512m)
- `k8s/infra/minio-statefulset.yaml` - MinIO StatefulSet + headless Service (minio/minio:latest, 20Gi PVC, minio-secret credentials)

## Decisions Made

- storageClassName=standard selected for all PVCs — compatible with minikube default storage provisioner and kind; matches D-09 from CONTEXT.md
- Kafka uses single-replica KRaft with hardcoded KAFKA_NODE_ID=1 — avoids ConfigMap/init-container complexity for single-node demo deployment (per D-08, no HPA for stateful workloads)
- Kafka advertised listeners use pod DNS (kafka-0.kafka.reddit-infra.svc.cluster.local) instead of localhost — required for inter-service Kafka connections from reddit-clone namespace
- kubectl dry-run validation replaced with Python content-level validation — no live K8s cluster was available; all required fields verified programmatically

## Deviations from Plan

### Auto-fixed Issues

None - plan executed exactly as written.

### Deviation: kubectl dry-run validation not available

The plan's verification step called for `kubectl apply --dry-run=client` validation. No live Kubernetes cluster is running in this environment (kubectl returns "connection refused"). This is expected in a development environment without an active cluster.

**Mitigation applied:** Python content-level validation verified all required fields in each file:
- `namespace: reddit-infra` present in all 8 files
- `clusterIP: None` present in all 8 Service definitions
- `storageClassName: standard` present in all 8 PVC templates
- Correct DB names, secret names, image tags, PVC sizes per component
- All key_links verified: kafka KAFKA_LOG_DIRS=/var/kafka/data (not /tmp/kraft-combined-logs)

This validation confirms structural correctness. A `kubectl apply --dry-run=client` against a running cluster (e.g., `minikube start`) would be the final gate before deployment.

## Issues Encountered

- No live Kubernetes cluster available for kubectl dry-run validation (expected — local dev environment). Content-level validation substituted.

## Threat Model Compliance

All T-8-07, T-8-08, T-8-09 mitigations applied:
- T-8-07: PostgreSQL credentials stored via secretKeyRef (postgres-{name}-secret), not hardcoded
- T-8-08: Elasticsearch resource limits set (cpu=1000m, memory=1Gi) with ES_JAVA_OPTS=-Xms512m -Xmx512m to cap heap
- T-8-09: MinIO credentials stored via secretKeyRef (minio-secret), not hardcoded

## Known Stubs

None — all manifests reference real K8s Secrets that must be created before deployment. Secret creation is documented in the plan but intentionally not committed (contains credentials). No placeholder or mock values hardcoded in manifests.

## User Setup Required

Before deploying to Kubernetes, the following Secrets must be created in the `reddit-infra` namespace:

```bash
# PostgreSQL secrets (one per database)
kubectl create secret generic postgres-auth-secret \
  --namespace reddit-infra \
  --from-literal=POSTGRES_USER=postgres \
  --from-literal=POSTGRES_PASSWORD=<secure-password>

kubectl create secret generic postgres-posts-secret \
  --namespace reddit-infra \
  --from-literal=POSTGRES_USER=postgres \
  --from-literal=POSTGRES_PASSWORD=<secure-password>

kubectl create secret generic postgres-comments-secret \
  --namespace reddit-infra \
  --from-literal=POSTGRES_USER=postgres \
  --from-literal=POSTGRES_PASSWORD=<secure-password>

kubectl create secret generic postgres-messages-secret \
  --namespace reddit-infra \
  --from-literal=POSTGRES_USER=postgres \
  --from-literal=POSTGRES_PASSWORD=<secure-password>

# MinIO secret
kubectl create secret generic minio-secret \
  --namespace reddit-infra \
  --from-literal=MINIO_ROOT_USER=minioadmin \
  --from-literal=MINIO_ROOT_PASSWORD=<secure-password>
```

## Next Phase Readiness

- All 8 infra StatefulSet manifests are ready for `kubectl apply -f k8s/infra/` after secrets creation
- Kafka advertised listeners use stable pod DNS — services in reddit-clone namespace can connect to `kafka.reddit-infra.svc.cluster.local:19092`
- PostgreSQL instances reachable at `postgres-{name}.reddit-infra.svc.cluster.local:5432`
- Redis reachable at `redis.reddit-infra.svc.cluster.local:6379`
- Elasticsearch reachable at `elasticsearch.reddit-infra.svc.cluster.local:9200`
- MinIO API reachable at `minio.reddit-infra.svc.cluster.local:9000`

---
*Phase: 08-api-gateway-kubernetes*
*Completed: 2026-05-11*
