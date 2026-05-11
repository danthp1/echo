# Phase 8: API Gateway + Kubernetes - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-05-11
**Phase:** 08-api-gateway-kubernetes
**Areas discussed:** JWT middleware scope, Traefik IngressRoute vs. Ingress, K8s resource sizing, K8s storage strategy

---

## All Areas

| Option | Description | Selected |
|--------|-------------|----------|
| Discuss gray areas interactively | Standard question-by-question discussion | |
| Claude decides everything | User delegated all implementation decisions to Claude | ✓ |

**User's choice:** "u decide on everything"
**Notes:** User delegated all gray area decisions to Claude. Claude made reasonable defaults based on CLAUDE.md recommendations, existing codebase patterns (docker-compose.yml, k8s/namespaces/), and the STATE.md critical pitfalls.

---

## Claude's Discretion

All gray areas were decided by Claude:

- **JWT middleware scope** — Public routes: `/api/auth/login`, `/api/auth/register`, `/api/search/*`, `/api/users/:id`, `/health*`. All others protected.
- **Traefik IngressRoute vs. Ingress** — IngressRoute CRDs per CLAUDE.md recommendation; Traefik via Helm chart.
- **K8s resource sizing** — Backend services: 100m/128Mi requests, 500m/256Mi limits, HPA 1–3 @ 70% CPU. Frontend: 200m/256Mi requests, 1000m/512Mi limits.
- **K8s storage strategy** — StatefulSet + PVC for all infra. StorageClass `standard`. Sizes: PostgreSQL 5Gi ×4, Redis 1Gi, Kafka 5Gi, Elasticsearch 10Gi, MinIO 20Gi.
- **posts service router scope** — Must cover `/api/moderation/*` and `/api/images/*` in addition to existing prefixes (Phase 7 added these routes to the posts service binary).

## Deferred Ideas

- OpenTelemetry distributed tracing sidecar — future observability phase
- TLS/HTTPS via cert-manager — production hardening, not in Phase 8 scope
- External-secrets-operator for K8s Secrets — production hardening
- Helm chart packaging of application services — out of portfolio scope
- Kibana in K8s — dev-only tooling, not needed for Phase 8
