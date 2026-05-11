# Phase 8: API Gateway + Kubernetes - Context

**Gathered:** 2026-05-11
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 8 wires all existing backend services through Traefik with proper JWT validation middleware, and writes complete Kubernetes manifests for every service and infrastructure component. This phase does NOT add new application features — it hardens the gateway layer and produces the K8s deployment artifacts.

Specifically:
- Traefik JWT middleware configured on all protected routes; `X-User-ID` forwarded to services
- Public routes explicitly exempted from JWT: `/api/auth/login`, `/api/auth/register`, `/api/search/*`, `/api/users/:id` (profile read), `/health*`
- Kubernetes Deployment + Service + HPA manifests for all 4 backend services (auth, posts, search, messaging) and the Next.js frontend placeholder
- Kubernetes StatefulSet + PVC manifests for all infra components (PostgreSQL ×4, Redis, Kafka, Elasticsearch, MinIO) in the `reddit-infra` namespace
- NetworkPolicy restricting backend pod ingress to traffic from the Traefik namespace only
- Traefik installed via Helm chart in K8s; `IngressRoute` CRDs with `Middleware` refs for JWT

**Not in this phase:** new application features, frontend UI (Phase 9), service-level code changes, monitoring/observability stack.

</domain>

<decisions>
## Implementation Decisions

### JWT Middleware Scope
- **D-01:** Public routes (no JWT required): `/api/auth/login`, `/api/auth/register`, `/api/search/*`, `/api/users/:id` (read-only profile), and `/health*` (liveness probes). All other routes require a valid JWT.
- **D-02:** JWT middleware validates the HS256 token using the same secret configured in the auth service. On valid token, Traefik injects `X-User-ID` header. On invalid/missing token for protected routes, Traefik returns 401 before the request reaches a service.
- **D-03:** The posts router in docker-compose must be updated to also cover `/api/moderation/*` and `/api/images/*` (moderation and image upload routes built in Phase 7 as part of the posts service). Comments routes (`/api/comments/*`) are also served by posts service — add to posts router if not already covered.

### Traefik IngressRoute vs. Ingress
- **D-04:** Use Traefik `IngressRoute` CRDs (not standard `Ingress` objects) for K8s routing. Traefik is installed via its official Helm chart (`traefik/traefik`) so IngressRoute CRDs are registered. This enables JWT `Middleware` chaining per-route — not possible with standard Ingress annotations.
- **D-05:** In Docker Compose, JWT middleware is configured via Traefik dynamic config labels on the service containers (not a file provider). The JWT secret is passed as an environment variable to the Traefik container.

### Kubernetes Resource Sizing
- **D-06 (Claude's discretion):** Backend services (auth, posts, search, messaging): `requests: cpu=100m, memory=128Mi` / `limits: cpu=500m, memory=256Mi`. HPA: `minReplicas=1`, `maxReplicas=3`, `targetCPUUtilizationPercentage=70`.
- **D-07 (Claude's discretion):** Frontend (Next.js, Phase 9 placeholder): `requests: cpu=200m, memory=256Mi` / `limits: cpu=1000m, memory=512Mi`. HPA: same 1–3 replicas.
- **D-08 (Claude's discretion):** Infra components are StatefulSets — no HPA (stateful workloads do not scale horizontally in this project).

### Kubernetes Storage Strategy
- **D-09 (Claude's discretion):** All infra StatefulSets use PVCs with `storageClassName: standard` (compatible with kind, minikube, and most managed K8s clusters). PVC sizes: PostgreSQL ×4 = 5Gi each, Redis = 1Gi, Kafka = 5Gi, Elasticsearch = 10Gi, MinIO = 20Gi.
- **D-10:** Two namespaces as established in Phase 1: `reddit-clone` (services + frontend) and `reddit-infra` (PostgreSQL, Redis, Kafka, Elasticsearch, MinIO). NetworkPolicy restricts backend service pods to only accept ingress from the Traefik namespace.

### Claude's Discretion
- Exact Traefik JWT middleware configuration format (ForwardAuth vs. native JWT plugin) — Claude chooses the Traefik v3 native JWT middleware approach per CLAUDE.md
- K8s Secret naming conventions for DB credentials and JWT secret
- Whether to use a single `IngressRoute` per service or one aggregate `IngressRoute` — Claude decides based on middleware scoping needs (per-route middleware requires per-route `IngressRoute` entries or rules)
- ConfigMap vs. Secret for non-sensitive config like port numbers
- Exact Traefik Helm values (ingress class, replica count, dashboard exposure)

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Stack & Version Constraints
- `CLAUDE.md` §Technology Stack — All pinned versions (Traefik v3.6.15, Go 1.26.3, etc.)
- `CLAUDE.md` §What NOT to Use — Explicitly banned patterns
- `CLAUDE.md` §Stack Patterns by Context — Docker Compose and Kubernetes patterns
- `CLAUDE.md` §API Gateway — Traefik v3 IngressRoute CRD recommendation and JWT middleware rationale

### Phase Requirements
- `.planning/REQUIREMENTS.md` §Infrastructure — INFRA-06, INFRA-08, INFRA-09
- `.planning/REQUIREMENTS.md` §Authentication — AUTH-05 (JWT validated at gateway, services trust X-User-ID)
- `.planning/ROADMAP.md` §Phase 8 — Success criteria (5 items) that define done

### Existing Infrastructure to Extend
- `docker-compose.yml` — Current Traefik config (no JWT middleware yet) and all service labels — this is the authoritative source for service names, ports, and current routing rules
- `k8s/namespaces/reddit-clone-namespace.yaml` — Existing namespace manifest (extend, don't replace)
- `k8s/namespaces/reddit-infra-namespace.yaml` — Existing namespace manifest (extend, don't replace)

### Prior Phase Artifacts Needed
- `.planning/phases/07-moderation-media/07-01-PLAN.md` — Files modified in Phase 7 (especially posts service routes for moderation + MinIO image upload) — Phase 8 must ensure these routes are covered by Traefik labels
- `.planning/STATE.md` §Critical Pitfalls — "Apply Kubernetes NetworkPolicy restricting service ingress to Traefik namespace only"

### Auth Service (JWT secret source)
- `services/auth/internal/config/` — Where JWT secret and algorithm are configured — Traefik JWT middleware must use the same secret

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `docker-compose.yml` Traefik service block — Already uses `traefik:v3.6.15` with Docker provider, `--providers.docker.exposedbydefault=false`, and label-based routing. Phase 8 adds JWT middleware labels on top of existing routing labels.
- `k8s/namespaces/` — Two namespace YAMLs exist; K8s manifests go alongside these in `k8s/` subdirectories (e.g., `k8s/services/`, `k8s/infra/`)

### Established Patterns
- **Service routing labels pattern** (from docker-compose): `traefik.enable=true` + `traefik.http.routers.{name}.rule=PathPrefix(...)` + `traefik.http.services.{name}.loadbalancer.server.port=8080`. Phase 8 adds `traefik.http.routers.{name}.middlewares=jwt-auth@docker` to protected services.
- **gRPC ports not exposed via Traefik**: gRPC ports (50051–50054) are direct container ports; HTTP 8080 is the gateway-facing port for all services. K8s Services expose port 8080 for HTTP and the gRPC port internally.
- **Moderation lives in posts service**: No separate moderation container. The posts service binary handles `/api/moderation/*`, `/api/images/*`, `/api/posts/*`, `/api/communities/*`, `/api/votes/*`, `/api/users/*`, `/api/comments/*`. The posts service Traefik label must cover all these prefixes.

### Integration Points
- Traefik JWT middleware needs the auth service's JWT signing secret — expose via Docker Compose env var on the Traefik container; in K8s via a Secret mounted as env var on the Traefik pod
- NetworkPolicy in K8s targets backend service pods by label selector; Traefik pods must be in a labeled namespace (`traefik`) or the `reddit-clone` namespace depending on Helm chart install target

</code_context>

<specifics>
## Specific Ideas

- STATE.md explicitly flags: "Apply Kubernetes NetworkPolicy restricting service ingress to Traefik namespace only" — this is a critical security item, not optional
- For Docker Compose JWT middleware: use Traefik v3 `plugin` or native JWT middleware. In Traefik v3, the JWT middleware is available via the `jwt` plugin or via ForwardAuth pointing to the auth service. Claude should use the native Traefik v3 JWT validation (not ForwardAuth) as CLAUDE.md states "JWT middleware is built-in without a plugin"
- Public routes must be on separate routers without middleware attached, not just exempted via regex on a single router — Traefik middleware exemptions are router-level, not request-level

</specifics>

<deferred>
## Deferred Ideas

- OpenTelemetry sidecar pattern for distributed tracing — noted in CLAUDE.md K8s section, belongs in a future observability phase
- Kibana deployment for log visualization — dev-only concern, not in Phase 8 scope
- External-secrets-operator for K8s Secrets management — production hardening, out of scope for portfolio demo
- TLS termination / HTTPS certificates (cert-manager + Let's Encrypt) — not in Phase 8 success criteria; Traefik runs on HTTP for demo
- Helm chart packaging of application services — portfolio uses hand-written manifests per CLAUDE.md recommendation

</deferred>

---

*Phase: 8-API-Gateway-Kubernetes*
*Context gathered: 2026-05-11*
