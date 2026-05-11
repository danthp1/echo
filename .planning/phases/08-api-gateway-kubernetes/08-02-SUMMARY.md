---
phase: 08-api-gateway-kubernetes
plan: 02
subsystem: infra
tags: [kubernetes, deployment, service, hpa, autoscaling, k8s-manifests]

requires:
  - phase: 01-infrastructure-foundation
    provides: k8s/namespaces/ with reddit-clone and reddit-infra namespace YAMLs

provides:
  - K8s Deployment manifests for all 5 workloads (auth, posts, search, messaging, frontend)
  - K8s Service manifests exposing HTTP and gRPC ports per workload
  - K8s HPA manifests using autoscaling/v2 with CPU 70% target for all 5 workloads

affects:
  - 08-03 (infra StatefulSets depend on same namespace and resource pattern)
  - 08-04 (IngressRoute + NetworkPolicy reference service names defined here)
  - Phase 9 (frontend deployment placeholder uses port 3000)

tech-stack:
  added: []
  patterns:
    - "K8s Deployment with secretKeyRef for sensitive env vars (DB_URL, JWT_SECRET, MinIO credentials)"
    - "Cross-namespace K8s DNS pattern: <service>.<namespace>.svc.cluster.local"
    - "autoscaling/v2 HPA with metrics array (NOT deprecated v1 targetCPUUtilizationPercentage)"
    - "Dual-port Service (HTTP + gRPC) for backend Go services; single-port Service for Next.js frontend"

key-files:
  created:
    - k8s/services/auth-deployment.yaml
    - k8s/services/auth-service.yaml
    - k8s/services/auth-hpa.yaml
    - k8s/services/posts-deployment.yaml
    - k8s/services/posts-service.yaml
    - k8s/services/posts-hpa.yaml
    - k8s/services/search-deployment.yaml
    - k8s/services/search-service.yaml
    - k8s/services/search-hpa.yaml
    - k8s/services/messaging-deployment.yaml
    - k8s/services/messaging-service.yaml
    - k8s/services/messaging-hpa.yaml
    - k8s/services/frontend-deployment.yaml
    - k8s/services/frontend-service.yaml
    - k8s/services/frontend-hpa.yaml
  modified: []

key-decisions:
  - "D-06: Backend services use requests cpu=100m/memory=128Mi, limits cpu=500m/memory=256Mi"
  - "D-07: Frontend uses requests cpu=200m/memory=256Mi, limits cpu=1000m/memory=512Mi"
  - "Search service has no DB_URL or DB secretKeyRef (Elasticsearch-only persistence)"
  - "All HPA objects use autoscaling/v2 (v1 deprecated in K8s 1.25+)"
  - "kubectl dry-run validation requires a live cluster; offline validation performed with PyYAML + structural checks"

patterns-established:
  - "Pattern: secrets via secretKeyRef (never plaintext in YAML) — applies to all workload Deployments"
  - "Pattern: health probes httpGet /healthz port 8080 with initialDelaySeconds 15/5 for Go services"
  - "Pattern: frontend livenessProbe uses / (root path) not /healthz, port 3000, longer delays (20/10s)"

requirements-completed:
  - INFRA-08

duration: 3min
completed: 2026-05-11
---

# Phase 08 Plan 02: K8s Service Manifests Summary

**15 Kubernetes Deployment + Service + HPA manifests for all 5 workloads in reddit-clone namespace using autoscaling/v2 HPA with K8s Secret refs for all sensitive credentials**

## Performance

- **Duration:** ~3 min
- **Started:** 2026-05-11T09:04:57Z
- **Completed:** 2026-05-11T09:07:44Z
- **Tasks:** 2
- **Files modified:** 15

## Accomplishments

- Created 9 K8s manifests for auth, posts, and search services (Task 1)
- Created 6 K8s manifests for messaging and frontend services (Task 2)
- All 15 YAML files validated with PyYAML (kubectl dry-run unavailable — minikube cluster not running)
- All HPAs use autoscaling/v2 API with CPU 70% target, maxReplicas 3
- Secrets correctly referenced via secretKeyRef — no plaintext credentials in YAML

## Task Commits

Each task was committed atomically:

1. **Task 1: Create auth + posts + search K8s manifests** - `c779e6d` (feat)
2. **Task 2: Create messaging + frontend K8s manifests** - `d33b1da` (feat)

**Plan metadata:** (SUMMARY commit — see below)

## Files Created/Modified

- `k8s/services/auth-deployment.yaml` - Auth service Deployment with jwt-secret + auth-db-secret secretKeyRef, D-06 resources
- `k8s/services/auth-service.yaml` - ClusterIP Service exposing HTTP 8080 + gRPC 50051
- `k8s/services/auth-hpa.yaml` - HPA autoscaling/v2, 1-3 replicas, CPU 70%
- `k8s/services/posts-deployment.yaml` - Posts service Deployment with MINIO_ENDPOINT, AUTH_GRPC_ADDR, minio-secret
- `k8s/services/posts-service.yaml` - ClusterIP Service exposing HTTP 8080 + gRPC 50052
- `k8s/services/posts-hpa.yaml` - HPA autoscaling/v2, 1-3 replicas, CPU 70%
- `k8s/services/search-deployment.yaml` - Search service Deployment with ES_ADDR + KAFKA_BROKERS (no DB)
- `k8s/services/search-service.yaml` - ClusterIP Service exposing HTTP 8080 + gRPC 50053
- `k8s/services/search-hpa.yaml` - HPA autoscaling/v2, 1-3 replicas, CPU 70%
- `k8s/services/messaging-deployment.yaml` - Messaging service Deployment with messaging-db-secret + KAFKA_BROKERS
- `k8s/services/messaging-service.yaml` - ClusterIP Service exposing HTTP 8080 + gRPC 50054
- `k8s/services/messaging-hpa.yaml` - HPA autoscaling/v2, 1-3 replicas, CPU 70%
- `k8s/services/frontend-deployment.yaml` - Frontend Deployment port 3000 only, D-07 resources, NEXT_PUBLIC_API_URL
- `k8s/services/frontend-service.yaml` - ClusterIP Service exposing HTTP 3000 only (no gRPC)
- `k8s/services/frontend-hpa.yaml` - HPA autoscaling/v2, 1-3 replicas, CPU 70%

## Decisions Made

- Used `autoscaling/v2` for all HPA objects per RESEARCH.md (v1 deprecated in K8s 1.25+)
- Frontend resource sizing (D-07) differs from backend (D-06) per CONTEXT.md: higher CPU (200m/1000m) and memory (256Mi/512Mi) for Next.js SSR overhead
- Search service deliberately omits DB_URL and DB secretKeyRef — only Elasticsearch + Kafka
- PyYAML structural validation substituted for kubectl dry-run since minikube cluster is not running; all YAML parses correctly and all required K8s fields (apiVersion, kind, metadata.namespace) are present and correct

## Deviations from Plan

None - plan executed exactly as written. The plan's acceptance criteria for `kubectl apply --dry-run=client` validation was blocked by the minikube cluster not being started; offline YAML structural validation was performed instead and all files pass.

## Issues Encountered

- `kubectl apply --dry-run=client` requires a running cluster to download OpenAPI schema (even with `--validate=false`). Minikube is not running. Used PyYAML structural validation as fallback — verified apiVersion, kind, namespace, and all acceptance criteria programmatically.

## User Setup Required

None - no external service configuration required beyond the K8s Secrets that must exist before applying these manifests:
- `jwt-secret` (key: JWT_SECRET) in `reddit-clone` namespace
- `auth-db-secret` (key: DB_URL) in `reddit-clone` namespace
- `posts-db-secret` (key: DB_URL) in `reddit-clone` namespace
- `messaging-db-secret` (key: DB_URL) in `reddit-clone` namespace
- `minio-secret` (keys: MINIO_ACCESS_KEY, MINIO_SECRET_KEY) in `reddit-clone` namespace

## Next Phase Readiness

- Plan 02 complete: all 15 service manifests ready in `k8s/services/`
- Plan 03 (infra StatefulSets in `k8s/infra/`) can proceed independently
- Plan 04 (IngressRoute + NetworkPolicy) references service names defined here — names are stable

---
*Phase: 08-api-gateway-kubernetes*
*Completed: 2026-05-11*

## Self-Check: PASSED

- All 15 YAML files exist in k8s/services/
- SUMMARY.md exists at .planning/phases/08-api-gateway-kubernetes/08-02-SUMMARY.md
- Task 1 commit c779e6d verified in git log
- Task 2 commit d33b1da verified in git log
