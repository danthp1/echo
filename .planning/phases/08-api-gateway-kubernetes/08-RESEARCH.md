# Phase 8: API Gateway + Kubernetes - Research

**Researched:** 2026-05-11
**Domain:** Traefik v3 JWT middleware, Kubernetes manifests (Deployment/Service/HPA/StatefulSet/NetworkPolicy), Helm chart configuration
**Confidence:** HIGH (most findings verified via Context7 official Traefik docs + codebase inspection)

---

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** Public routes (no JWT required): `/api/auth/login`, `/api/auth/register`, `/api/search/*`, `/api/users/:id` (read-only profile), and `/health*` (liveness probes). All other routes require a valid JWT.
- **D-02:** JWT middleware validates the HS256 token using the same secret configured in the auth service. On valid token, Traefik injects `X-User-ID` header. On invalid/missing token for protected routes, Traefik returns 401 before the request reaches a service.
- **D-03:** The posts router in docker-compose must be updated to also cover `/api/moderation/*` and `/api/images/*` (moderation and image upload routes built in Phase 7 as part of the posts service). Comments routes (`/api/comments/*`) are also served by posts service — add to posts router if not already covered.
- **D-04:** Use Traefik `IngressRoute` CRDs (not standard `Ingress` objects) for K8s routing. Traefik is installed via its official Helm chart (`traefik/traefik`) so IngressRoute CRDs are registered.
- **D-05:** In Docker Compose, JWT middleware is configured via Traefik dynamic config labels on the service containers (not a file provider). The JWT secret is passed as an environment variable to the Traefik container.
- **D-06 (Claude's discretion):** Backend services (auth, posts, search, messaging): `requests: cpu=100m, memory=128Mi` / `limits: cpu=500m, memory=256Mi`. HPA: `minReplicas=1`, `maxReplicas=3`, `targetCPUUtilizationPercentage=70`.
- **D-07 (Claude's discretion):** Frontend (Next.js, Phase 9 placeholder): `requests: cpu=200m, memory=256Mi` / `limits: cpu=1000m, memory=512Mi`. HPA: same 1–3 replicas.
- **D-08 (Claude's discretion):** Infra components are StatefulSets — no HPA (stateful workloads do not scale horizontally in this project).
- **D-09 (Claude's discretion):** All infra StatefulSets use PVCs with `storageClassName: standard`. PVC sizes: PostgreSQL ×4 = 5Gi each, Redis = 1Gi, Kafka = 5Gi, Elasticsearch = 10Gi, MinIO = 20Gi.
- **D-10:** Two namespaces: `reddit-clone` (services + frontend) and `reddit-infra` (PostgreSQL, Redis, Kafka, Elasticsearch, MinIO). NetworkPolicy restricts backend service pods to only accept ingress from the Traefik namespace.

### Claude's Discretion

- Exact Traefik JWT middleware configuration format (ForwardAuth vs. native JWT plugin) — Claude chooses the Traefik v3 native JWT middleware approach per CLAUDE.md
- K8s Secret naming conventions for DB credentials and JWT secret
- Whether to use a single `IngressRoute` per service or one aggregate `IngressRoute`
- ConfigMap vs. Secret for non-sensitive config like port numbers
- Exact Traefik Helm values (ingress class, replica count, dashboard exposure)

### Deferred Ideas (OUT OF SCOPE)

- OpenTelemetry sidecar pattern for distributed tracing
- Kibana deployment for log visualization
- External-secrets-operator for K8s Secrets management
- TLS termination / HTTPS certificates (cert-manager + Let's Encrypt)
- Helm chart packaging of application services

</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| INFRA-06 | Traefik v3 API Gateway routes HTTP to backend services with JWT middleware | JWT plugin approach, ForwardAuth pattern, Docker Compose label configuration documented below |
| INFRA-08 | Kubernetes manifests exist for all services (Deployment, Service, HPA) in a `k8s/` directory | HPA autoscaling/v2 API, resource sizing from D-06/D-07, directory structure documented below |
| INFRA-09 | Kubernetes manifests exist for all infrastructure components using two namespaces | StatefulSet + PVC patterns for PostgreSQL/Redis/Kafka/ES/MinIO, `reddit-infra` namespace confirmed |
| AUTH-05 | JWT is validated at the API Gateway (Traefik) — services trust `X-User-ID` header forwarded by gateway | JWT claim `user_id` confirmed in codebase; plugin JwtHeaders mapping `X-User-ID: user_id` documented |

</phase_requirements>

---

## Summary

Phase 8 wires all existing backend services behind Traefik's JWT validation and produces complete Kubernetes manifests. The work is primarily configuration and YAML authoring — no service code changes required.

**Critical discovery: The Traefik OSS JWT middleware is NOT built-in to the open-source Traefik v3 binary.** CLAUDE.md's claim that "JWT middleware is built-in without a plugin" is incorrect — that feature belongs to **Traefik Hub** (a paid product). In open-source Traefik v3, two valid approaches exist: (1) the `traefik-jwt-plugin` community plugin from the official Traefik plugin catalog (`github.com/traefik-plugins/traefik-jwt-plugin`, v0.10.0, Apache 2.0 license), or (2) ForwardAuth pointing to an `/auth/validate` HTTP endpoint on the auth service. The community plugin is the cleaner fit for this project because it avoids adding a new HTTP handler to the auth service, supports HS256 symmetric keys, and injects JWT payload claims as request headers via `JwtHeaders` — exactly what `X-User-ID` forwarding requires.

The auth service JWT structure is confirmed from source: claims are `user_id`, `email`, `username` (not the standard `sub` claim). Algorithm is HS256. Issuer is `"reddit-clone-auth"`. The Traefik plugin forwards the `user_id` claim as `X-User-ID` via `JwtHeaders: {"X-User-ID": "user_id"}`.

Kubernetes manifests follow the pattern established in `k8s/namespaces/` — hand-written YAML (not Helm-packaged) per CLAUDE.md recommendation. Traefik itself uses the official Helm chart for IngressRoute CRD registration. NetworkPolicy restricts backend pod ingress to only traffic from the `traefik` namespace.

**Primary recommendation:** Use `github.com/traefik-plugins/traefik-jwt-plugin` v0.10.0 (Apache 2.0) as the JWT middleware in both Docker Compose and Kubernetes. Configure via Traefik experimental plugins static config. Public routes get separate routers without the middleware label; protected routes get `traefik.http.routers.{name}.middlewares=jwt-auth@docker`.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| JWT token validation | API Gateway (Traefik) | — | AUTH-05 explicitly assigns validation to the gateway; services trust `X-User-ID` header |
| X-User-ID header injection | API Gateway (Traefik) | — | Plugin extracts `user_id` claim and injects as header before forwarding to backend |
| Route protection (401 on missing JWT) | API Gateway (Traefik) | — | Traefik middleware chain rejects before requests reach service pods |
| Public route exemption | API Gateway (Traefik) | — | Separate routers per service (auth routes / protected routes) without middleware on public routers |
| Service-to-service auth | Backend services (gRPC) | — | gRPC port (50051–50054) internal only; services call auth.ValidateToken gRPC for peer-to-peer trust |
| Traffic isolation between namespaces | Kubernetes NetworkPolicy | — | NetworkPolicy blocks direct pod-to-pod access; only Traefik namespace pods can reach backend services |
| Horizontal pod autoscaling | Kubernetes HPA | Deployment | CPU-based scaling via autoscaling/v2 API |
| Persistent storage for infra | Kubernetes PVC | StatefulSet | StatefulSets mount PVCs; no HPA for stateful workloads |

## Standard Stack

### Core
| Library / Tool | Version | Purpose | Why Standard |
|----------------|---------|---------|--------------|
| `traefik:v3.6.15` | v3.6.15 | API gateway, reverse proxy, JWT middleware host | Pinned in CLAUDE.md and already in docker-compose.yml |
| `github.com/traefik-plugins/traefik-jwt-plugin` | v0.10.0 | JWT validation + claim-to-header injection in Traefik | Official Traefik plugin catalog; Apache 2.0 license; HS256 support; `JwtHeaders` forwards claims; latest release 2025-05-05 |
| Traefik Helm chart `traefik/traefik` | 26.x (chart) | Install Traefik in K8s, register IngressRoute CRDs | Official chart; CLAUDE.md mandates Helm for Traefik only; chart version 26+ tested with traefik-jwt-plugin per plugin README |
| `kubectl` | v1.32.2 | Apply K8s manifests | Already installed [VERIFIED: `kubectl version --client`] |
| `helm` | v3.19.0 | Install Traefik chart | Already installed [VERIFIED: `helm version`] |

### Supporting
| Library / Tool | Version | Purpose | When to Use |
|----------------|---------|---------|-------------|
| `networking.k8s.io/v1 NetworkPolicy` | K8s built-in | Restrict backend pod ingress to Traefik namespace | All backend service Deployments in `reddit-clone` namespace |
| `autoscaling/v2 HorizontalPodAutoscaler` | K8s built-in | CPU-based scaling for stateless services | Auth, posts, search, messaging, frontend |
| `apps/v1 StatefulSet` | K8s built-in | Ordered, stable pod identities for infra components | PostgreSQL ×4, Redis, Kafka, Elasticsearch, MinIO |
| `v1 PersistentVolumeClaim` | K8s built-in | Persistent storage for StatefulSet pods | All infra StatefulSets in `reddit-infra` namespace |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| traefik-jwt-plugin | ForwardAuth to auth service HTTP endpoint | ForwardAuth requires adding `/auth/validate` HTTP handler to auth service (proto has no HTTP annotation for ValidateToken — it is gRPC-only). Adds latency per request. traefik-jwt-plugin validates JWT in-process at the gateway without a network hop. |
| traefik-jwt-plugin | Traefik Hub JWT middleware | Traefik Hub is a paid product. Not FOSS. CLAUDE.md constraint is FOSS-only. |
| Per-service IngressRoute objects | Single aggregate IngressRoute | Per-service objects allow per-route middleware scoping; aggregate needs complex rule expressions. CLAUDE.md pattern uses per-service labels in Docker Compose — carry the same topology to K8s. |
| `autoscaling/v2` HPA | `autoscaling/v1` HPA | v1 is deprecated in K8s 1.25+. v2 supports multiple metrics and `targetCPUUtilizationPercentage` via the `metrics` array. |

**Installation (Traefik Helm):**
```bash
helm repo add traefik https://traefik.github.io/charts
helm repo update
helm upgrade --install traefik traefik/traefik \
  --namespace traefik --create-namespace \
  --values k8s/traefik/values.yaml
```

## Architecture Patterns

### System Architecture Diagram

```
External Client
      |
      v
[Traefik :80] ──── jwt-auth middleware (traefik-jwt-plugin)
      |                    |
      |          reads Authorization header
      |          validates HS256 signature
      |          injects X-User-ID header from user_id claim
      |
      +──── /api/auth/* (public router, NO middleware) ────> [auth-service :8080]
      |
      +──── /api/auth/login, /api/auth/register (no JWT)
      |     /api/auth/logout, /api/auth/refresh (protected)
      |
      +──── /api/posts/*, /api/communities/*, /api/votes/*,
      |     /api/users/*, /api/comments/*,
      |     /api/moderation/*, /api/images/* (protected) ──> [posts-service :8080]
      |
      +──── /api/search/* (public router, NO middleware) ──> [search-service :8080]
      |
      +──── /api/messages/*, /api/notifications/* (protected) ─> [messaging-service :8080]
      |
      +──── /health* (public, liveness probes)
```

In Kubernetes the same topology maps to IngressRoute CRDs in `reddit-clone` namespace pointing to Service objects. NetworkPolicy enforces that pods in `reddit-clone` and `reddit-infra` only accept ingress from pods with `app.kubernetes.io/name: traefik` in the `traefik` namespace.

### Recommended Project Structure
```
k8s/
├── namespaces/                # EXISTING — reddit-clone and reddit-infra
│   ├── reddit-clone-namespace.yaml
│   └── reddit-infra-namespace.yaml
├── traefik/                   # NEW — Helm values for Traefik install
│   └── values.yaml
├── services/                  # NEW — per-service K8s manifests
│   ├── auth-deployment.yaml
│   ├── auth-service.yaml
│   ├── auth-hpa.yaml
│   ├── posts-deployment.yaml
│   ├── posts-service.yaml
│   ├── posts-hpa.yaml
│   ├── search-deployment.yaml
│   ├── search-service.yaml
│   ├── search-hpa.yaml
│   ├── messaging-deployment.yaml
│   ├── messaging-service.yaml
│   ├── messaging-hpa.yaml
│   ├── frontend-deployment.yaml   # placeholder for Phase 9
│   ├── frontend-service.yaml
│   └── frontend-hpa.yaml
├── infra/                     # NEW — StatefulSet + PVC manifests
│   ├── postgres-auth-statefulset.yaml
│   ├── postgres-posts-statefulset.yaml
│   ├── postgres-comments-statefulset.yaml
│   ├── postgres-messages-statefulset.yaml
│   ├── redis-statefulset.yaml
│   ├── kafka-statefulset.yaml
│   ├── elasticsearch-statefulset.yaml
│   └── minio-statefulset.yaml
├── ingress/                   # NEW — Traefik IngressRoute CRDs
│   ├── ingressroute-auth.yaml
│   ├── ingressroute-posts.yaml
│   ├── ingressroute-search.yaml
│   └── ingressroute-messaging.yaml
├── middleware/                # NEW — Traefik Middleware CRD
│   └── jwt-middleware.yaml
├── secrets/                   # NEW — K8s Secrets (gitignored or SOPS-encrypted)
│   └── README.md              # documents required secrets (not committed)
└── network-policies/          # NEW — NetworkPolicy restricting pod ingress
    ├── reddit-clone-network-policy.yaml
    └── reddit-infra-network-policy.yaml
```

### Pattern 1: Traefik JWT Plugin — Docker Compose

The plugin requires two changes to `docker-compose.yml`:

**Step 1: Enable plugin in Traefik static config (command flags or mounted config file)**

Because the current docker-compose.yml uses `command:` args (no static config file), the cleanest approach is to add a static `traefik.yml` file mounted as a volume. The `--experimental.plugins.*` flags are verbose as CLI args.

```yaml
# traefik/traefik.yml (static config — mounted into container)
api:
  insecure: true
ping: {}
entryPoints:
  web:
    address: ":80"
  websecure:
    address: ":443"
providers:
  docker:
    exposedByDefault: false
experimental:
  plugins:
    jwt:
      moduleName: "github.com/traefik-plugins/traefik-jwt-plugin"
      version: "v0.10.0"
```

```yaml
# docker-compose.yml — Traefik service changes
traefik:
  image: traefik:v3.6.15
  container_name: traefik
  # Remove --command flags; use config file instead
  command:
    - "--configFile=/etc/traefik/traefik.yml"
  volumes:
    - /var/run/docker.sock:/var/run/docker.sock:ro
    - ./traefik/traefik.yml:/etc/traefik/traefik.yml:ro
  environment:
    - JWT_SECRET=${JWT_SECRET:-dev-secret-change-in-production}
  ports:
    - "80:80"
    - "443:443"
    - "8080:8080"
```

**Step 2: Define jwt-auth middleware on the Traefik container (Docker label provider)**

The middleware definition must be on the Traefik container itself or on any container with `traefik.enable=true`. The conventional approach is to define global middleware on the Traefik container:

```yaml
# Source: Context7 /traefik/traefik — Docker label middleware declaration
traefik:
  labels:
    - "traefik.enable=true"
    # Define the JWT middleware using the installed plugin
    # JwtHeaders maps JWT payload claim -> HTTP request header name
    # Required=true enforces 401 on missing/invalid JWT
    - "traefik.http.middlewares.jwt-auth.plugin.jwt.Keys=${JWT_SECRET}"
    - "traefik.http.middlewares.jwt-auth.plugin.jwt.JwtHeaders.X-User-ID=user_id"
    - "traefik.http.middlewares.jwt-auth.plugin.jwt.Required=true"
```

**Step 3: Public routes on the auth service — separate routers**

The auth service needs two routers: one public (login/register with no middleware), one protected (logout/refresh with middleware):

```yaml
# Source: CONTEXT.md D-01 + Traefik separate-router pattern
auth-service:
  labels:
    - "traefik.enable=true"
    # Public auth routes — no JWT required
    - "traefik.http.routers.auth-public.rule=PathPrefix(`/api/auth/login`) || PathPrefix(`/api/auth/register`)"
    - "traefik.http.routers.auth-public.entrypoints=web"
    - "traefik.http.services.auth.loadbalancer.server.port=8080"
    # Protected auth routes — JWT required
    - "traefik.http.routers.auth-protected.rule=PathPrefix(`/api/auth`)"
    - "traefik.http.routers.auth-protected.entrypoints=web"
    - "traefik.http.routers.auth-protected.middlewares=jwt-auth@docker"
    - "traefik.http.routers.auth-protected.service=auth"
    - "traefik.http.routers.auth-public.service=auth"
```

**Step 4: Posts service router — must cover Phase 7 routes**

```yaml
posts-service:
  labels:
    - "traefik.enable=true"
    - "traefik.http.routers.posts.rule=PathPrefix(`/api/posts`) || PathPrefix(`/api/communities`) || PathPrefix(`/api/votes`) || PathPrefix(`/api/users`) || PathPrefix(`/api/comments`) || PathPrefix(`/api/moderation`) || PathPrefix(`/api/images`)"
    - "traefik.http.routers.posts.entrypoints=web"
    - "traefik.http.routers.posts.middlewares=jwt-auth@docker"
    - "traefik.http.services.posts.loadbalancer.server.port=8080"
```

NOTE: `/api/users/:id` (public profile read) — CONTEXT.md D-01 lists it as public. However, the posts service handles all of `/api/users/*` including both public reads AND protected operations. This conflict requires either: (a) split the `/api/users` route into public and protected routers with more specific path rules, or (b) accept that `/api/users/*` is always protected and the frontend handles auth transparently. **Planner must decide** — this is an open question (see Open Questions section).

**Step 5: Search service — public router**

```yaml
search-service:
  labels:
    - "traefik.enable=true"
    - "traefik.http.routers.search.rule=PathPrefix(`/api/search`)"
    - "traefik.http.routers.search.entrypoints=web"
    # NO middleware — search is public per D-01
    - "traefik.http.services.search.loadbalancer.server.port=8080"
```

### Pattern 2: Traefik JWT Plugin — Kubernetes (IngressRoute CRD)

**Traefik Helm values.yaml:**

```yaml
# k8s/traefik/values.yaml
# Source: Context7 /traefik/traefik + traefik-jwt-plugin README
experimental:
  plugins:
    jwt:
      moduleName: "github.com/traefik-plugins/traefik-jwt-plugin"
      version: "v0.10.0"

providers:
  kubernetesCRD:
    enabled: true
    allowCrossNamespace: true   # Needed: Middleware in traefik ns, IngressRoute in reddit-clone ns

ports:
  web:
    exposedPort: 80

ingressRoute:
  dashboard:
    enabled: false   # No public dashboard in production

additionalArguments: []
```

**JWT Middleware CRD (installed in traefik namespace):**

```yaml
# k8s/middleware/jwt-middleware.yaml
# Source: Context7 /traefik/traefik — plugin middleware CRD format
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: jwt-auth
  namespace: traefik
spec:
  plugin:
    jwt:
      Keys:
        - "urn:k8s:secret:jwt-secret:JWT_SECRET"
      JwtHeaders:
        X-User-ID: user_id
      Required: true
```

```yaml
# k8s/secrets/jwt-secret.yaml (DO NOT COMMIT — document only)
apiVersion: v1
kind: Secret
metadata:
  name: jwt-secret
  namespace: traefik
type: Opaque
stringData:
  JWT_SECRET: "dev-secret-change-in-production"
```

**IngressRoute for auth service (public routes):**

```yaml
# k8s/ingress/ingressroute-auth.yaml
# Source: Context7 /traefik/traefik IngressRoute pattern
apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: auth-public
  namespace: reddit-clone
spec:
  entryPoints:
    - web
  routes:
  - match: PathPrefix(`/api/auth/login`) || PathPrefix(`/api/auth/register`)
    kind: Rule
    services:
    - name: auth-service
      port: 8080
    # No middlewares — public routes
---
apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: auth-protected
  namespace: reddit-clone
spec:
  entryPoints:
    - web
  routes:
  - match: PathPrefix(`/api/auth`)
    kind: Rule
    middlewares:
    - name: jwt-auth
      namespace: traefik
    services:
    - name: auth-service
      port: 8080
```

### Pattern 3: Kubernetes Deployment + Service + HPA

```yaml
# k8s/services/auth-deployment.yaml
# Source: Context7 /traefik/traefik Deployment pattern + CONTEXT.md D-06
apiVersion: apps/v1
kind: Deployment
metadata:
  name: auth-service
  namespace: reddit-clone
spec:
  replicas: 1
  selector:
    matchLabels:
      app: auth-service
  template:
    metadata:
      labels:
        app: auth-service
    spec:
      containers:
      - name: auth-service
        image: reddit-clone/auth-service:latest
        ports:
        - containerPort: 8080
          name: http
        - containerPort: 50051
          name: grpc
        env:
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: jwt-secret
              key: JWT_SECRET
        - name: DB_URL
          valueFrom:
            secretKeyRef:
              name: auth-db-secret
              key: DB_URL
        - name: REDIS_ADDR
          value: "redis.reddit-infra.svc.cluster.local:6379"
        resources:
          requests:
            cpu: "100m"
            memory: "128Mi"
          limits:
            cpu: "500m"
            memory: "256Mi"
        livenessProbe:
          httpGet:
            path: /healthz
            port: 8080
          initialDelaySeconds: 15
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /healthz
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
---
apiVersion: v1
kind: Service
metadata:
  name: auth-service
  namespace: reddit-clone
spec:
  selector:
    app: auth-service
  ports:
  - name: http
    port: 8080
    targetPort: 8080
  - name: grpc
    port: 50051
    targetPort: 50051
---
# Source: Context7 K8s autoscaling/v2 HPA
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: auth-service
  namespace: reddit-clone
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: auth-service
  minReplicas: 1
  maxReplicas: 3
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
```

### Pattern 4: Kubernetes StatefulSet + PVC for Infrastructure

```yaml
# k8s/infra/postgres-auth-statefulset.yaml
# Source: CLAUDE.md K8s patterns + CONTEXT.md D-09
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: postgres-auth
  namespace: reddit-infra
spec:
  serviceName: postgres-auth
  replicas: 1
  selector:
    matchLabels:
      app: postgres-auth
  template:
    metadata:
      labels:
        app: postgres-auth
    spec:
      containers:
      - name: postgres
        image: postgres:17-bookworm
        env:
        - name: POSTGRES_DB
          value: auth_db
        - name: POSTGRES_USER
          valueFrom:
            secretKeyRef:
              name: postgres-auth-secret
              key: POSTGRES_USER
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-auth-secret
              key: POSTGRES_PASSWORD
        ports:
        - containerPort: 5432
        resources:
          requests:
            cpu: "250m"
            memory: "256Mi"
          limits:
            cpu: "1000m"
            memory: "1Gi"
        volumeMounts:
        - name: data
          mountPath: /var/lib/postgresql/data
        livenessProbe:
          exec:
            command: ["pg_isready", "-U", "postgres", "-d", "auth_db"]
          initialDelaySeconds: 30
          periodSeconds: 10
  volumeClaimTemplates:
  - metadata:
      name: data
    spec:
      accessModes: ["ReadWriteOnce"]
      storageClassName: standard
      resources:
        requests:
          storage: 5Gi
---
apiVersion: v1
kind: Service
metadata:
  name: postgres-auth
  namespace: reddit-infra
spec:
  selector:
    app: postgres-auth
  ports:
  - port: 5432
    targetPort: 5432
  clusterIP: None  # Headless service for StatefulSet
```

### Pattern 5: Kubernetes NetworkPolicy

```yaml
# k8s/network-policies/reddit-clone-network-policy.yaml
# Source: Context7 /traefik/traefik multi-tenant K8s + CONTEXT.md D-10
# Restricts backend service pods to only accept ingress from the traefik namespace.
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-traefik-ingress-only
  namespace: reddit-clone
spec:
  podSelector: {}  # Applies to ALL pods in reddit-clone namespace
  policyTypes:
  - Ingress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: traefik
  # Allow inter-service gRPC within the same namespace
  - from:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: reddit-clone
    ports:
    - port: 50051
    - port: 50052
    - port: 50053
    - port: 50054
```

```yaml
# k8s/network-policies/reddit-infra-network-policy.yaml
# Restricts infra pods to only accept ingress from services in reddit-clone namespace.
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-services-ingress-only
  namespace: reddit-infra
spec:
  podSelector: {}
  policyTypes:
  - Ingress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: reddit-clone
```

### Anti-Patterns to Avoid

- **Using `spec.plugin.jwt` in Middleware CRD without the plugin installed:** The Traefik OSS binary will silently ignore or error on unknown plugin middleware if the `experimental.plugins` static config is absent. Always configure the plugin in static config first.
- **Defining middleware on the wrong container:** In Docker Compose with the Docker provider, middleware labels on services other than Traefik are valid — but global middleware (available to all routers) is best defined on the Traefik container itself to avoid coupling it to any one service.
- **Single router for auth routes:** Mixing public and protected routes on one router with a single middleware chain means the middleware cannot be selectively bypassed. Use separate routers per CONTEXT.md "Specifics" section.
- **`autoscaling/v1` for HPA:** The `v1` API exposes only `targetCPUUtilizationPercentage` at top level and is deprecated in K8s 1.25+. Use `autoscaling/v2` with the `metrics` array.
- **ClusterIP Service for StatefulSet:** Use a headless Service (`clusterIP: None`) for StatefulSets to preserve pod identity and DNS names (`postgres-auth-0.postgres-auth.reddit-infra.svc.cluster.local`).
- **Storing JWT_SECRET in Docker Compose env file unencrypted:** Document that `.env` must NOT be committed. Use a `.env.example` file with placeholder values.
- **NetworkPolicy without labeling the traefik namespace:** The `namespaceSelector` in NetworkPolicy matches namespace labels, not namespace names. The Traefik namespace must have the label `kubernetes.io/metadata.name: traefik` — this is automatically applied by K8s 1.21+ for all namespaces, so no manual labeling is needed.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| JWT validation in Traefik | Custom middleware Go plugin | `traefik-jwt-plugin` v0.10.0 | Handles HS256/RS256, expiry, claim extraction, header injection — 20+ edge cases |
| K8s secret management | Plaintext secrets in YAML | `stringData:` in K8s Secret (base64 auto-encoded) + `.gitignore` for secret files | K8s Secrets are base64 in etcd; for demo portfolio, this is sufficient per CLAUDE.md |
| JWT parsing in backend services | Each service re-validates JWT | Trust `X-User-ID` header after gateway validation | AUTH-05 explicitly states services trust the forwarded header |
| Port exposure control in Docker Compose | Custom iptables rules | Remove `ports:` from service containers, keep only Traefik ports exposed | Docker networks handle isolation; only Traefik needs host port bindings |

**Key insight:** The gateway validates once; all backend services trust the `X-User-ID` header injected by Traefik. No service needs to import `golang-jwt/jwt` except the auth service itself.

## Common Pitfalls

### Pitfall 1: CLAUDE.md JWT Middleware Claim

**What goes wrong:** CLAUDE.md states "JWT middleware is built-in without a plugin" — this is inaccurate. Attempting to configure a JWT middleware without installing the plugin will result in Traefik silently failing to create the middleware or producing a startup error about unknown middleware type.

**Why it happens:** The JWT middleware documented at `doc.traefik.io/traefik` is a **Traefik Hub** feature, not part of the open-source binary. The documentation is on the same domain but applies to the paid Hub product.

**How to avoid:** Always configure `experimental.plugins.jwt` in the Traefik static config before referencing `plugin.jwt` in any middleware definition. Verify in Traefik dashboard that the middleware appears in the middleware list.

**Warning signs:** Traefik startup log shows "plugin not found" or the middleware rule is silently ignored (requests pass through without JWT validation).

**Evidence:** Context7 source `https://github.com/traefik/traefik/blob/master/docs/content/features/index.md` explicitly states: "Traefik Hub products offer advanced authentication and authorization methods not found in the basic proxy. These include JWT authentication, OAuth 2.0..." [VERIFIED: Context7 /traefik/traefik]

### Pitfall 2: JWT Claim Name — `user_id` not `sub`

**What goes wrong:** Configuring `JwtHeaders: {"X-User-ID": "sub"}` in the plugin will forward an empty or missing header because the auth service uses a custom claim name `user_id`, not the standard RFC 7519 `sub` claim.

**Why it happens:** The auth service's `AuthClaims` struct uses `json:"user_id"` for the custom claim. `RegisteredClaims` embeds standard fields but the user identifier is not mapped to `sub`.

**How to avoid:** Use `JwtHeaders: {"X-User-ID": "user_id"}` exactly. Confirmed by reading `services/auth/internal/token/jwt.go` lines 12-17. [VERIFIED: codebase grep]

**Warning signs:** Backend services receive `X-User-ID: ` (empty) or `X-User-ID` header is absent on requests where the user is authenticated.

### Pitfall 3: Router Priority Conflicts

**What goes wrong:** When two routers have overlapping path rules (e.g., `PathPrefix('/api/auth/login')` on the public router and `PathPrefix('/api/auth')` on the protected router), Traefik uses rule length as a tiebreaker. The more specific rule wins. If both have the same priority, behavior is undefined.

**Why it happens:** Traefik v3 assigns priority based on rule expression length by default. `PathPrefix('/api/auth/login')` (26 chars) wins over `PathPrefix('/api/auth')` (18 chars). This is the correct behavior for public route exemption.

**How to avoid:** Use longer, more specific rules for public routes. No explicit `priority:` label needed if rule lengths differ. Verify with Traefik dashboard → Routers view to confirm routing decisions.

**Warning signs:** `/api/auth/login` returns 401 instead of 200, indicating the protected router matched instead of the public router.

### Pitfall 4: Plugin Requires Network Access During Startup

**What goes wrong:** The traefik-jwt-plugin is fetched from the Traefik plugin catalog at startup if not already cached. In air-gapped or slow network environments, the container fails to start because the plugin download times out.

**Why it happens:** Traefik experimental plugins are downloaded dynamically from `plugins-pilot.traefik.io` (or similar endpoint) at startup.

**How to avoid:** In Docker Compose, a `traefik/plugins-local/` volume mount can provide the plugin from a pre-downloaded local copy. For CI/CD, pre-warm the Docker layer with a build that includes the plugin cache. For Kubernetes, add `resources.requests` and startup probes to allow sufficient startup time.

**Warning signs:** Traefik container enters a crash loop with "failed to download plugin" or "context deadline exceeded" in logs.

### Pitfall 5: allowCrossNamespace Required for K8s Multi-Namespace Setup

**What goes wrong:** `IngressRoute` in `reddit-clone` namespace references `Middleware` in `traefik` namespace. Without `allowCrossNamespace: true` in the Helm values, Traefik silently ignores the cross-namespace middleware reference and the route works but with no JWT validation.

**Why it happens:** Traefik CRD provider defaults to `allowCrossNamespace: false` for security isolation. [VERIFIED: Context7 /traefik/traefik `providers.kubernetescrd.allowcrossnamespace`]

**How to avoid:** Set `providers.kubernetesCRD.allowCrossNamespace: true` in `k8s/traefik/values.yaml`.

**Warning signs:** Routes work but the JWT middleware is never applied — all requests (even unauthenticated) reach backend services.

### Pitfall 6: Kafka StatefulSet Requires ConfigMap for KRaft

**What goes wrong:** The Kafka KRaft configuration requires environment variables that are complex for a StatefulSet (node ID must match pod ordinal, advertised listeners must include pod DNS). A direct port of the docker-compose environment to a K8s StatefulSet will not produce a working Kafka cluster.

**Why it happens:** `KAFKA_NODE_ID` must be unique per pod in a multi-replica setup, and `KAFKA_ADVERTISED_LISTENERS` must reference the pod's stable DNS name (`kafka-0.kafka.reddit-infra.svc.cluster.local`).

**How to avoid:** For a single-replica demo deployment (replicas: 1), set `KAFKA_NODE_ID: 1` directly. For multi-replica, use a ConfigMap + init container to derive node ID from the pod hostname. Phase 8 uses single-replica per D-08. [ASSUMED]

**Warning signs:** Kafka pod enters CrashLoopBackOff with "Inconsistent metadata" or "KRaft quorum failure" errors.

## Code Examples

Verified patterns from official sources:

### Docker Compose: JWT Plugin Middleware Label Format

```yaml
# Source: traefik-jwt-plugin README (github.com/traefik-plugins/traefik-jwt-plugin)
# Middleware defined on Traefik container, referenced @docker by other routers
traefik:
  labels:
    - "traefik.enable=true"
    - "traefik.http.middlewares.jwt-auth.plugin.jwt.Keys=${JWT_SECRET}"
    - "traefik.http.middlewares.jwt-auth.plugin.jwt.JwtHeaders.X-User-ID=user_id"
    - "traefik.http.middlewares.jwt-auth.plugin.jwt.Required=true"
```

### Docker Compose: Service Protected Router

```yaml
# Source: Context7 /traefik/traefik Docker label patterns
posts-service:
  labels:
    - "traefik.enable=true"
    - "traefik.http.routers.posts.rule=PathPrefix(`/api/posts`) || PathPrefix(`/api/communities`) || PathPrefix(`/api/votes`) || PathPrefix(`/api/users`) || PathPrefix(`/api/comments`) || PathPrefix(`/api/moderation`) || PathPrefix(`/api/images`)"
    - "traefik.http.routers.posts.entrypoints=web"
    - "traefik.http.routers.posts.middlewares=jwt-auth@docker"
    - "traefik.http.services.posts.loadbalancer.server.port=8080"
```

### K8s: HPA autoscaling/v2 Format

```yaml
# Source: Context7 K8s autoscaling/v2 (Kubernetes built-in)
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: auth-service
  namespace: reddit-clone
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: auth-service
  minReplicas: 1
  maxReplicas: 3
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
```

### K8s: Traefik Middleware CRD with Plugin

```yaml
# Source: Context7 /traefik/traefik + traefik-jwt-plugin README
# Middleware must be in the traefik namespace; IngressRoute references it with namespace: traefik
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: jwt-auth
  namespace: traefik
spec:
  plugin:
    jwt:
      Keys:
        - "urn:k8s:secret:jwt-secret:JWT_SECRET"
      JwtHeaders:
        X-User-ID: user_id
      Required: true
```

### K8s: IngressRoute with cross-namespace Middleware reference

```yaml
# Source: Context7 /traefik/traefik IngressRoute + middleware namespace
apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: posts-protected
  namespace: reddit-clone
spec:
  entryPoints:
    - web
  routes:
  - match: PathPrefix(`/api/posts`) || PathPrefix(`/api/communities`) || PathPrefix(`/api/votes`) || PathPrefix(`/api/users`) || PathPrefix(`/api/comments`) || PathPrefix(`/api/moderation`) || PathPrefix(`/api/images`)
    kind: Rule
    middlewares:
    - name: jwt-auth
      namespace: traefik
    services:
    - name: posts-service
      port: 8080
```

### K8s: NetworkPolicy — allow only Traefik ingress

```yaml
# Source: Context7 /traefik/traefik multi-tenant K8s
# kubernetes.io/metadata.name is auto-set on all namespaces since K8s 1.21+
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-traefik-ingress-only
  namespace: reddit-clone
spec:
  podSelector: {}
  policyTypes:
  - Ingress
  ingress:
  - from:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: traefik
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `autoscaling/v1` HPA with top-level `targetCPUUtilizationPercentage` | `autoscaling/v2` with `metrics` array | K8s 1.23 (GA), v1 deprecated 1.25 | All new HPAs must use v2 |
| Kafka + Zookeeper | Kafka KRaft (no Zookeeper) | Kafka 3.3 (KRaft stable), 4.0 (ZK removed) | Single Kafka StatefulSet, no Zookeeper companion |
| Traefik v2 `IngressRoute` with v1alpha1 CRDs | Traefik v3 `IngressRoute` with `traefik.io/v1alpha1` | Traefik v3.0 | Same CRD version string but v3 has behavior changes for cross-namespace refs |
| Traefik Hub JWT middleware (paid) | `traefik-jwt-plugin` community plugin (Apache 2.0) | Plugin catalog established ~2021 | FOSS-compatible JWT validation without Hub subscription |

**Deprecated/outdated:**
- Traefik v2 `Ingress` with annotations: replaced by IngressRoute CRDs. CLAUDE.md mandates IngressRoute.
- `autoscaling/v1`: Deprecated. Use `autoscaling/v2`.
- Zookeeper: Removed from Kafka 4.x. Not needed.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `traefik-jwt-plugin` Docker label format is `traefik.http.middlewares.{name}.plugin.jwt.{Key}={Value}` (dot notation for plugin config via labels) | Pattern 1 code examples | If the Docker label format for plugin config uses a different syntax, middleware definition will fail silently |
| A2 | The `urn:k8s:secret:jwt-secret:JWT_SECRET` reference format works with `traefik-jwt-plugin` (not just with Traefik Hub's built-in JWT middleware) | Pattern 2 K8s JWT Middleware | Plugin may require a plain string key rather than K8s secret URN; may need to mount as env var and reference differently |
| A3 | Kafka StatefulSet with `replicas: 1` and a single KRaft node works without a ConfigMap for per-pod node ID derivation | Pitfall 6 | If multi-replica Kafka is attempted, this assumption breaks |
| A4 | `storageClassName: standard` exists in the target cluster (minikube/kind default) | Pattern 4 StatefulSet | Custom clusters may use a different default storage class name |

**High-risk assumption: A1 and A2** — The Docker label syntax for plugin-based middleware configuration should be verified against the traefik-jwt-plugin documentation by running a minimal Docker Compose test. The README shows the Kubernetes CRD format but does not explicitly show Docker label format. The `JwtHeaders` map in CRD format becomes `traefik.http.middlewares.{name}.plugin.jwt.JwtHeaders.{HeaderName}={ClaimName}` in label format based on Traefik's general label dotpath convention [ASSUMED].

## Open Questions

1. **Public `/api/users/:id` vs. protected `/api/users/*`**
   - What we know: CONTEXT.md D-01 lists `/api/users/:id` as public (profile read). The posts service handles all `/api/users/*` including both public reads and protected write operations (e.g., updating user karma internally).
   - What's unclear: Whether to split `/api/users` into two routers or accept that all `/api/users/*` requests require JWT.
   - Recommendation: Check how the frontend uses `/api/users` — if the profile page requires viewing unauthenticated (browsable profiles), split the router with `/api/users/{user_id}` (GET-only public) and `/api/users` (protected). If authenticated-only browsing is acceptable for Phase 9, treat all `/api/users/*` as protected and revisit in Phase 9.

2. **Docker Compose plugin label format for `JwtHeaders` map**
   - What we know: CRD format uses `JwtHeaders: {X-User-ID: user_id}`. Traefik Docker label convention is dotpath (`middlewares.{name}.{type}.{field}`).
   - What's unclear: Whether `JwtHeaders.X-User-ID=user_id` is the correct label sub-key for a map field in the plugin config. Hyphens in label keys may need special handling.
   - Recommendation: Execute a `docker compose up traefik` test with the plugin label and verify via the Traefik dashboard that the middleware appears with correct config. Alternatively, use a static dynamic config file (`providers.file`) to define the middleware, which avoids label escaping complexity.

3. **traefik-jwt-plugin Docker label plugin config syntax**
   - What we know: The plugin README shows Kubernetes CRD format and CLI `--experimental.plugins.*` flag format. It does not show Docker Compose label format for plugin config.
   - What's unclear: The exact label syntax for `Keys`, `JwtHeaders`, `Required` plugin config values.
   - Recommendation: Prefer the file provider approach for defining the JWT middleware in Docker Compose: mount a `traefik/dynamic.yml` file with the middleware definition, and configure Traefik with `--providers.file.filename=/etc/traefik/dynamic.yml`. This avoids Docker label escaping entirely and mirrors what the K8s CRD does.

4. **`Required: true` behavior on health endpoints**
   - What we know: CONTEXT.md D-01 lists `/health*` as public. The auth middleware uses `Required: true`.
   - What's unclear: If the health check path `/healthz` is served by backend service containers on their internal port (not through Traefik), does the JWT middleware even apply? Health checks in Docker use direct container port (`curl http://localhost:8080/healthz`) — not through Traefik.
   - Recommendation: Health check paths in docker-compose.yml use `localhost` (not Traefik). In K8s, liveness/readiness probes also hit the pod directly (not through the Ingress). The `/health*` exemption is for external access only (e.g., a Kubernetes operator that checks health via the external URL). This should be a separate public router in Traefik for completeness.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Docker Desktop | Docker Compose dev | ✓ | 28.3.2 | — |
| kubectl | Apply K8s manifests | ✓ | v1.32.2 | — |
| helm | Install Traefik chart | ✓ | v3.19.0 | — |
| minikube | Local K8s cluster for testing | ✓ | v1.37.0 | kind (not installed) |
| kind | Alternative local K8s cluster | ✗ | — | minikube ✓ |
| Network access to plugin catalog | traefik-jwt-plugin download at startup | ✓ (assumed — Docker Desktop connected) | — | Pre-download plugin files locally |

**Missing dependencies with no fallback:** None — all required tools are available.

**Missing dependencies with fallback:** kind is absent but minikube provides equivalent local K8s.

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go `testing` stdlib + `testify` v1.11.1 |
| Config file | None (test files live alongside source) |
| Quick run command | `cd services/auth && go test ./internal/... -count=1` |
| Full suite command | `make test-auth && make test-posts && make test-search && make test-messaging` |

Phase 8 produces YAML/configuration artifacts, not Go code. Go unit tests do not validate YAML correctness. Validation uses integration smoke tests instead.

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| INFRA-06 | Traefik routes requests through JWT middleware | Integration smoke | `curl -s -o /dev/null -w "%{http_code}" http://localhost/api/posts` == 401 (no token) | ❌ Wave 0 |
| INFRA-06 | Public routes bypass JWT (login returns 200) | Integration smoke | `curl -s -o /dev/null -w "%{http_code}" -X POST http://localhost/api/auth/login -d '{}'` != 401 | ❌ Wave 0 |
| INFRA-06 | Valid JWT grants access (200) | Integration smoke | `curl -H "Authorization: Bearer $TOKEN" http://localhost/api/posts` == 200 | ❌ Wave 0 |
| AUTH-05 | X-User-ID header forwarded to service | Integration smoke | Service logs show `X-User-ID` header present on authenticated request | ❌ Wave 0 |
| INFRA-08 | K8s manifests exist and are valid YAML | Lint/dry-run | `kubectl apply --dry-run=client -f k8s/services/` | ❌ Wave 0 |
| INFRA-09 | Infra K8s manifests exist and are valid | Lint/dry-run | `kubectl apply --dry-run=client -f k8s/infra/` | ❌ Wave 0 |

### Sampling Rate

- **Per task commit:** `docker compose up traefik -d && curl -s http://localhost/api/posts -o /dev/null -w "%{http_code}"` (should return 401)
- **Per wave merge:** Full smoke test suite + `kubectl apply --dry-run=client -f k8s/`
- **Phase gate:** All 5 success criteria verified before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] `scripts/smoke-test-gateway.sh` — covers INFRA-06 and AUTH-05 (JWT validation, public route exemption, X-User-ID forwarding)
- [ ] `kubectl apply --dry-run=client` used as linting for all K8s YAML files — no new test file needed, just the K8s manifests themselves

*(No Go test files needed for this phase — it is infrastructure/config only)*

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes | traefik-jwt-plugin validates HS256 JWT at gateway; services trust forwarded header |
| V3 Session Management | yes | JWT 15-min TTL enforced by `exp` claim; plugin rejects expired tokens |
| V4 Access Control | yes | Traefik middleware rejects unauthenticated requests with 401; public routes explicitly exempted |
| V5 Input Validation | no | This phase is configuration only; input validation lives in service handlers |
| V6 Cryptography | yes | HS256 with shared secret — same secret in auth service and Traefik plugin config; secret rotation requires coordinated update |

### Known Threat Patterns for This Stack

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| JWT secret exposure in docker-compose.yml | Information Disclosure | Use environment variable `${JWT_SECRET}` from `.env` file; never commit `.env`; document in `.env.example` |
| `X-User-ID` header spoofing by external clients | Spoofing | Traefik strips and re-injects `X-User-ID` from verified JWT — any client-supplied header is overwritten |
| Unauthenticated access to internal gRPC ports (50051–50054) | Elevation of Privilege | gRPC ports are not exposed as host ports in Docker Compose; in K8s, NetworkPolicy blocks external access; services communicate via ClusterIP |
| JWT algorithm confusion attack (`alg: none`) | Tampering | Auth service `ParseAccessToken` enforces `(*jwt.SigningMethodHMAC)` type assertion — rejects non-HMAC algorithms [VERIFIED: codebase] |
| K8s Secrets stored in git | Information Disclosure | Use `.gitignore` for secrets YAML files; document creation procedure; for production, use external-secrets-operator (deferred per CONTEXT.md) |

## Sources

### Primary (HIGH confidence)
- Context7 `/websites/doc_traefik_io_traefik` — JWT middleware docs, IngressRoute pattern, Docker label patterns, allowCrossNamespace, ForwardAuth
- Context7 `/traefik/traefik` — Plugin experimental config, Helm values, Middleware CRD, NetworkPolicy multi-tenant, features matrix (Hub vs OSS)
- `services/auth/internal/token/jwt.go` — JWT claim structure (`user_id`, HS256, issuer `reddit-clone-auth`) [VERIFIED: codebase read]
- `docker-compose.yml` — Current routing rules, service ports, existing Traefik config [VERIFIED: codebase read]
- `k8s/namespaces/` — Existing namespace manifests [VERIFIED: codebase read]
- `github.com/traefik-plugins/traefik-jwt-plugin` README (v0.10.0, 2025-05-05) — Plugin config options, `JwtHeaders` map, symmetric key support, `Required` field [VERIFIED: GitHub raw fetch]
- GitHub API `api.github.com/repos/traefik-plugins/traefik-jwt-plugin/releases/latest` — v0.10.0 confirmed current [VERIFIED: API call]

### Secondary (MEDIUM confidence)
- Context7 `/traefik/traefik` `docs/content/features/index.md` — "Traefik Hub products offer advanced authentication… JWT authentication" confirms JWT is Hub-only in OSS Traefik
- Context7 `/traefik/traefik` `docs/content/reference/routing-configuration/http/middlewares/jwt.md` — JWT middleware config structure (from Traefik repo, but content applies to Hub)

### Tertiary (LOW confidence)
- A1 (Docker label format for plugin config): `traefik.http.middlewares.{name}.plugin.jwt.{Key}={Value}` — inferred from Traefik's general dotpath label convention; not explicitly shown in plugin README
- A2 (K8s secret URN format in plugin): `urn:k8s:secret:name:key` reference format — confirmed in Hub JWT docs but may not be supported by community plugin

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — tool versions verified from registry/codebase; plugin existence and Apache 2.0 license verified
- Architecture: HIGH — patterns derived from official Context7 docs and codebase inspection
- JWT claim names: HIGH — read directly from `services/auth/internal/token/jwt.go`
- JWT middleware approach: MEDIUM — Hub vs OSS distinction verified; plugin Docker label syntax ASSUMED (A1)
- K8s manifest patterns: HIGH — standard K8s resource formats, autoscaling/v2 verified
- NetworkPolicy: HIGH — `kubernetes.io/metadata.name` auto-label behavior verified in K8s docs

**Research date:** 2026-05-11
**Valid until:** 2026-06-10 (30 days — Traefik plugin catalog and K8s APIs are stable)
