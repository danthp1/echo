---
phase: 08-api-gateway-kubernetes
plan: "04"
subsystem: kubernetes-routing
tags: [traefik, ingressroute, networkpolicy, jwt, kubernetes, helm]
dependency_graph:
  requires: ["08-02", "08-03"]
  provides: ["k8s-routing", "k8s-network-isolation"]
  affects: ["k8s/ingress", "k8s/middleware", "k8s/traefik", "k8s/network-policies", "k8s/secrets"]
tech_stack:
  added:
    - "Traefik JWT plugin (traefik-jwt-plugin v0.10.0, Apache 2.0) — JWT validation at gateway"
    - "Traefik IngressRoute CRDs (traefik.io/v1alpha1) — Kubernetes routing layer"
    - "Kubernetes NetworkPolicy (networking.k8s.io/v1) — namespace ingress isolation"
  patterns:
    - "Cross-namespace Middleware reference (allowCrossNamespace: true in Helm values)"
    - "Dual-router pattern for public/protected route split within a service"
    - "Priority-based routing for /api/users public read override"
    - "Headless namespace isolation — traefik -> reddit-clone -> reddit-infra"
key_files:
  created:
    - k8s/traefik/values.yaml
    - k8s/middleware/jwt-middleware.yaml
    - k8s/secrets/README.md
    - k8s/ingress/ingressroute-auth.yaml
    - k8s/ingress/ingressroute-users-public.yaml
    - k8s/ingress/ingressroute-posts.yaml
    - k8s/ingress/ingressroute-search.yaml
    - k8s/ingress/ingressroute-messaging.yaml
    - k8s/network-policies/reddit-clone-network-policy.yaml
    - k8s/network-policies/reddit-infra-network-policy.yaml
  modified: []
decisions:
  - "Used environment variable expansion ${JWT_SECRET} in Middleware CRD instead of urn:k8s:secret: URN (Assumption A2 risk mitigation — URN format may be Hub-only; env var mount via Helm values.yaml is confirmed pattern for community plugin)"
  - "D-01 compliance: /api/users gets a dedicated public IngressRoute (users-public, priority 20) to allow unauthenticated profile reads; posts-protected uses priority 10 and excludes /api/users from its match rule"
  - "kubectl dry-run --validate=client could not run (no active K8s cluster); YAML validated via Python yaml.safe_load_all confirming correct apiVersion, kind, namespace, podSelector, and policyTypes"
metrics:
  duration: "2m 48s"
  completed_date: "2026-05-11"
  tasks_completed: 3
  tasks_total: 3
  files_created: 10
  files_modified: 0
---

# Phase 08 Plan 04: Traefik IngressRoutes + NetworkPolicies Summary

**One-liner:** Traefik Helm values with traefik-jwt-plugin v0.10.0, JWT Middleware CRD, 5 IngressRoute CRDs (public/protected split), and 2 NetworkPolicies isolating reddit-clone and reddit-infra namespaces.

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Traefik Helm values + JWT Middleware CRD + secrets README | 21a79a0 | k8s/traefik/values.yaml, k8s/middleware/jwt-middleware.yaml, k8s/secrets/README.md |
| 2 | IngressRoute CRDs for all services | cc42819 | k8s/ingress/ingressroute-auth.yaml, ingressroute-users-public.yaml, ingressroute-posts.yaml, ingressroute-search.yaml, ingressroute-messaging.yaml |
| 3 | NetworkPolicies for reddit-clone and reddit-infra | 31779dd | k8s/network-policies/reddit-clone-network-policy.yaml, reddit-infra-network-policy.yaml |

## What Was Built

### Task 1: Traefik Helm Values + JWT Middleware CRD

**`k8s/traefik/values.yaml`** configures the Traefik Helm chart with:
- `experimental.plugins.jwt` pointing to `github.com/traefik-plugins/traefik-jwt-plugin` v0.10.0
- `providers.kubernetesCRD.allowCrossNamespace: true` (required for Middleware in traefik ns, IngressRoute in reddit-clone ns)
- JWT secret mounted as `JWT_SECRET` env var from `jwt-secret` K8s Secret via `secretKeyRef`
- Dashboard disabled, single replica

**`k8s/middleware/jwt-middleware.yaml`** defines a `Middleware` CRD in the `traefik` namespace:
- `spec.plugin.jwt.Keys: ["${JWT_SECRET}"]` — env var expansion from Traefik pod
- `spec.plugin.jwt.JwtHeaders: {X-User-ID: user_id}` — maps `user_id` JWT claim to `X-User-ID` header
- `spec.plugin.jwt.Required: true` — returns 401 on missing/invalid tokens

**`k8s/secrets/README.md`** documents all required `kubectl create secret` commands for three namespaces (traefik, reddit-clone, reddit-infra). Secret YAML files are not committed.

### Task 2: IngressRoute CRDs

Five IngressRoute objects in `reddit-clone` namespace implement the public/protected routing split:

| IngressRoute | Paths | Middleware | Backend |
|--------------|-------|------------|---------|
| auth-public | `/api/auth/login`, `/api/auth/register` | None | auth-service:8080 |
| auth-protected | `/api/auth` | jwt-auth@traefik | auth-service:8080 |
| users-public | `/api/users` (priority 20) | None | posts-service:8080 |
| posts-protected | `/api/posts`, `/api/communities`, `/api/votes`, `/api/comments`, `/api/moderation`, `/api/images` (priority 10) | jwt-auth@traefik | posts-service:8080 |
| search-public | `/api/search` | None | search-service:8080 |
| messaging-protected | `/api/messages`, `/api/notifications` | jwt-auth@traefik | messaging-service:8080 |

The `users-public` IngressRoute at priority 20 takes precedence over `posts-protected` at priority 10, ensuring unauthenticated user profile reads work (D-01 compliance).

### Task 3: NetworkPolicies

**`reddit-clone-network-policy.yaml`** (`allow-traefik-ingress-only` in `reddit-clone` ns):
- `podSelector: {}` — applies to all pods
- Allows HTTP ingress from `traefik` namespace (by `kubernetes.io/metadata.name: traefik` auto-label)
- Allows gRPC ports 50051–50054 from within `reddit-clone` namespace for inter-service calls

**`reddit-infra-network-policy.yaml`** (`allow-services-ingress-only` in `reddit-infra` ns):
- `podSelector: {}` — applies to all pods
- Allows ingress only from `reddit-clone` namespace

This creates a strict three-tier isolation: External → Traefik → reddit-clone services → reddit-infra databases/caches.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing Critical Config] Used env var expansion instead of urn:k8s:secret: URN**
- **Found during:** Task 1
- **Issue:** The research file (08-RESEARCH.md) noted Assumption A2 — the `urn:k8s:secret:jwt-secret:JWT_SECRET` format may be Traefik Hub-only and not supported by the community `traefik-jwt-plugin`. The plan's Middleware CRD action section already addressed this with an env var approach.
- **Fix:** Used `${JWT_SECRET}` with a Helm values `env:` block that mounts the K8s Secret as an env var on the Traefik pod. This is a confirmed working pattern for the community plugin.
- **Files modified:** k8s/middleware/jwt-middleware.yaml, k8s/traefik/values.yaml
- **Commit:** 21a79a0

## Known Stubs

None — all files are complete configuration artifacts. No data stubs or placeholder values exist in the K8s manifests beyond `${JWT_SECRET}` (intentional env var reference, not a stub).

## Threat Flags

No new security-relevant surfaces beyond what is in the plan's threat model. The NetworkPolicies implement the T-8-10 and T-8-13 mitigations. T-8-11 (cross-namespace middleware bypass) is accepted per plan.

## Verification Results

All plan verification checks passed:

1. `kubernetes.io/metadata.name: traefik` present in reddit-clone NetworkPolicy
2. `kubernetes.io/metadata.name: reddit-clone` present in reddit-infra NetworkPolicy
3. 5 IngressRoute files exist in `k8s/ingress/`
4. 3 files reference `namespace: traefik` (auth-protected, posts-protected, messaging-protected)
5. `ingressroute-search.yaml` has 0 `namespace: traefik` refs (public)
6. `ingressroute-users-public.yaml` has 0 `namespace: traefik` refs (public)
7. `k8s/traefik/values.yaml` contains `allowCrossNamespace: true`
8. `/api/users` does NOT appear in the `match:` rule of `ingressroute-posts.yaml`

Note: `kubectl apply --dry-run=client` could not be run (no active K8s cluster at execution time). YAML structure was validated with Python `yaml.safe_load_all` confirming correct `apiVersion: networking.k8s.io/v1`, `kind: NetworkPolicy`, namespace, `podSelector: {}`, and `policyTypes: [Ingress]`.

## Self-Check: PASSED

All 10 created files verified present:
- k8s/traefik/values.yaml: FOUND
- k8s/middleware/jwt-middleware.yaml: FOUND
- k8s/secrets/README.md: FOUND
- k8s/ingress/ingressroute-auth.yaml: FOUND
- k8s/ingress/ingressroute-users-public.yaml: FOUND
- k8s/ingress/ingressroute-posts.yaml: FOUND
- k8s/ingress/ingressroute-search.yaml: FOUND
- k8s/ingress/ingressroute-messaging.yaml: FOUND
- k8s/network-policies/reddit-clone-network-policy.yaml: FOUND
- k8s/network-policies/reddit-infra-network-policy.yaml: FOUND

All 3 task commits verified present:
- 21a79a0: FOUND
- cc42819: FOUND
- 31779dd: FOUND
