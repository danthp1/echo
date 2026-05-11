---
phase: 08-api-gateway-kubernetes
reviewed: 2026-05-11T09:18:37Z
depth: standard
files_reviewed: 35
files_reviewed_list:
  - k8s/infra/elasticsearch-statefulset.yaml
  - k8s/infra/kafka-statefulset.yaml
  - k8s/infra/minio-statefulset.yaml
  - k8s/infra/postgres-auth-statefulset.yaml
  - k8s/infra/postgres-comments-statefulset.yaml
  - k8s/infra/postgres-messages-statefulset.yaml
  - k8s/infra/postgres-posts-statefulset.yaml
  - k8s/infra/redis-statefulset.yaml
  - k8s/ingress/ingressroute-auth.yaml
  - k8s/ingress/ingressroute-messaging.yaml
  - k8s/ingress/ingressroute-posts.yaml
  - k8s/ingress/ingressroute-search.yaml
  - k8s/ingress/ingressroute-users-public.yaml
  - k8s/middleware/jwt-middleware.yaml
  - k8s/network-policies/reddit-clone-network-policy.yaml
  - k8s/network-policies/reddit-infra-network-policy.yaml
  - k8s/secrets/README.md
  - k8s/services/auth-deployment.yaml
  - k8s/services/auth-hpa.yaml
  - k8s/services/auth-service.yaml
  - k8s/services/frontend-deployment.yaml
  - k8s/services/frontend-hpa.yaml
  - k8s/services/frontend-service.yaml
  - k8s/services/messaging-deployment.yaml
  - k8s/services/messaging-hpa.yaml
  - k8s/services/messaging-service.yaml
  - k8s/services/posts-deployment.yaml
  - k8s/services/posts-hpa.yaml
  - k8s/services/posts-service.yaml
  - k8s/services/search-deployment.yaml
  - k8s/services/search-hpa.yaml
  - k8s/services/search-service.yaml
  - k8s/traefik/values.yaml
  - traefik/dynamic.yml
  - traefik/traefik.yml
findings:
  critical: 7
  warning: 7
  info: 5
  total: 19
status: issues_found
---

# Phase 8: Code Review Report

**Reviewed:** 2026-05-11T09:18:37Z
**Depth:** standard
**Files Reviewed:** 35
**Status:** issues_found

## Summary

Reviewed all Kubernetes manifests and Traefik configuration for the API gateway and Kubernetes deployment phase. The scope covers: StatefulSets for all infrastructure components (Elasticsearch, Kafka, MinIO, four PostgreSQL instances, Redis), IngressRoutes for all services, the JWT middleware, NetworkPolicies for both namespaces, service Deployments with HPAs, and both Docker Compose and Kubernetes Traefik configurations.

The manifest set is structurally coherent — namespaces are defined, secrets are referenced rather than inlined, all services have matching Deployments and Services, and the gRPC port assignments are consistent. However, there are several critical security and correctness defects:

- The auth IngressRoute split (public vs. protected) is structurally ambiguous and relies on Traefik implicit priority calculation rather than explicit values.
- No Egress NetworkPolicies exist, leaving all pods free to exfiltrate data outbound.
- The Traefik API dashboard is exposed in insecure mode in the Docker Compose config.
- The MinIO StatefulSet uses a mutable `latest` image tag on production stateful storage.
- The Elasticsearch container requests 256Mi but immediately allocates a 512Mi JVM heap, guaranteeing OOMKill under memory pressure.
- The `/api/users` public IngressRoute exposes all HTTP methods (including mutations) without JWT, not just reads.
- The NetworkPolicy gRPC ingress rule allows the frontend pod to directly call internal gRPC services.

---

## Critical Issues

### CR-01: Traefik Dashboard Exposed in Insecure Mode

**File:** `traefik/traefik.yml:5`
**Issue:** `api: insecure: true` exposes the Traefik dashboard on port 8080 with no authentication. In a Docker Compose or cluster environment, anyone who can reach the Traefik container can view all active routes, middleware configuration, service backends, and the JWT middleware plugin configuration. This is the Docker Compose static config — it should not have insecure mode enabled even for local development, because it exposes the full routing table including all auth-bypass decisions made by IngressRoutes.
**Fix:**
```yaml
api:
  dashboard: true
  insecure: false
# Access dashboard only via a router with BasicAuth middleware,
# or remove the api block entirely for non-dev deployments.
```

---

### CR-02: No Egress NetworkPolicy — Pods Can Exfiltrate Data Freely

**File:** `k8s/network-policies/reddit-clone-network-policy.yaml:8-34`, `k8s/network-policies/reddit-infra-network-policy.yaml:8-19`
**Issue:** Both NetworkPolicies only define `policyTypes: [Ingress]`. There are no Egress rules defined and the `Egress` type is not included in either policy's `policyTypes`. In Kubernetes, omitting the `Egress` type from a NetworkPolicy means egress is unrestricted — pods in both namespaces can make outbound connections to any destination, including arbitrary internet endpoints. A compromised auth-service pod could exfiltrate JWT secrets, database credentials, or user PII to an external attacker-controlled host with no network-level restriction.
**Fix:**
```yaml
# In reddit-clone-network-policy.yaml
spec:
  policyTypes:
  - Ingress
  - Egress
  egress:
  # Allow DNS resolution
  - ports:
    - protocol: UDP
      port: 53
  # Allow calls to reddit-infra (databases, cache, queue)
  - to:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: reddit-infra
  # Allow inter-service gRPC within reddit-clone
  - to:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: reddit-clone
    ports:
    - protocol: TCP
      port: 50051
    - protocol: TCP
      port: 50052
    - protocol: TCP
      port: 50053
    - protocol: TCP
      port: 50054
```

---

### CR-03: Elasticsearch Container Requests 256Mi but JVM Heap is 512Mi — Guaranteed OOMKill

**File:** `k8s/infra/elasticsearch-statefulset.yaml:27-37`
**Issue:** `ES_JAVA_OPTS: "-Xms512m -Xmx512m"` sets the JVM to immediately allocate 512Mi for the heap at startup. The container's `resources.requests.memory` is only `256Mi`. Kubernetes uses requests for scheduling — the scheduler will place this pod on a node with only 256Mi available. At startup, the JVM immediately commits 512Mi, causing the container to consume roughly 700-800Mi (heap + off-heap + OS overhead) and be OOMKilled. The pod enters a CrashLoopBackOff that is not recoverable without increasing the node's available memory or fixing the request.
**Fix:**
```yaml
resources:
  requests:
    cpu: "500m"
    memory: "768Mi"   # Must be >= Xms + off-heap overhead (~200-300Mi)
  limits:
    cpu: "1000m"
    memory: "1Gi"     # Keep limit; matches Xmx + overhead
env:
- name: ES_JAVA_OPTS
  value: "-Xms512m -Xmx512m"
```

---

### CR-04: MinIO StatefulSet Uses Mutable `latest` Tag on Stateful Storage

**File:** `k8s/infra/minio-statefulset.yaml:21`
**Issue:** `image: minio/minio:latest` is a mutable tag. When the StatefulSet pod is rescheduled (node failure, rolling restart), the pulled image may be a different MinIO version than the original pod. MinIO's on-disk data format is version-specific — running a newer MinIO binary against data written by an older version can corrupt the bucket metadata or fail to read objects. CLAUDE.md specifies `RELEASE.2025-09-07T16-13-09Z` as the pinned version, but the manifest uses `latest`.
**Fix:**
```yaml
image: minio/minio:RELEASE.2025-09-07T16-13-09Z
```

---

### CR-05: Auth IngressRoute Public/Protected Split Relies on Implicit Priority — Route Ambiguity

**File:** `k8s/ingress/ingressroute-auth.yaml:1-36`
**Issue:** Two IngressRoutes share the `web` entrypoint in the `reddit-clone` namespace. The `auth-public` route matches `PathPrefix('/api/auth/login') || PathPrefix('/api/auth/register')` without JWT. The `auth-protected` route matches `PathPrefix('/api/auth')` with JWT middleware. Neither route specifies an explicit `priority:` field. Traefik v3 computes automatic priority as the character length of the rule string. `PathPrefix('/api/auth')` has length 22; the combined public rule is much longer, so public routes win for login/register. However, a future addition of a single-path rule like `PathPrefix('/api/auth/me')` (length 24) would also win over `PathPrefix('/api/auth')` (length 22), silently bypassing JWT for new protected endpoints. More critically, if Traefik behavior changes between versions, all auth-protected endpoints could become unprotected without any manifest change. Explicit priorities are required for security-critical routing.
**Fix:**
```yaml
# auth-public IngressRoute
routes:
- match: PathPrefix(`/api/auth/login`) || PathPrefix(`/api/auth/register`)
  kind: Rule
  priority: 100        # Explicitly higher — wins for login/register
  services:
  - name: auth-service
    port: 8080

# auth-protected IngressRoute
routes:
- match: PathPrefix(`/api/auth`)
  kind: Rule
  priority: 10         # Explicitly lower — catches remaining /api/auth/* paths
  middlewares:
  - name: jwt-auth
    namespace: traefik
  services:
  - name: auth-service
    port: 8080
```

---

### CR-06: `/api/users` Public IngressRoute Exposes All HTTP Methods Without JWT

**File:** `k8s/ingress/ingressroute-users-public.yaml:11-18`
**Issue:** The `users-public` IngressRoute routes ALL requests matching `PathPrefix('/api/users')` to `posts-service` with no JWT middleware and no HTTP method restriction. The intent documented in the comment is to allow public read access to user profiles. However, the route rule `PathPrefix('/api/users')` also matches `POST /api/users`, `PUT /api/users/{id}`, and `DELETE /api/users/{id}` — all mutation operations — without any token validation at the gateway layer. If `posts-service` handles any user mutations at `/api/users/*` paths (e.g., profile updates, ban endpoints), those endpoints are entirely unauthenticated from the gateway perspective. Authentication then depends entirely on the service-level implementation with no defense-in-depth.
**Fix:**
```yaml
routes:
- match: PathPrefix(`/api/users`) && Method(`GET`, `HEAD`, `OPTIONS`)
  kind: Rule
  priority: 20
  services:
  - name: posts-service
    port: 8080
# Add a separate protected route for mutations:
- match: PathPrefix(`/api/users`) && !Method(`GET`, `HEAD`, `OPTIONS`)
  kind: Rule
  priority: 25
  middlewares:
  - name: jwt-auth
    namespace: traefik
  services:
  - name: posts-service
    port: 8080
```

---

### CR-07: gRPC NetworkPolicy Uses Only `namespaceSelector` — Frontend Can Call Internal gRPC Services

**File:** `k8s/network-policies/reddit-clone-network-policy.yaml:24-34`
**Issue:** The inter-service gRPC ingress rule uses `namespaceSelector: matchLabels: kubernetes.io/metadata.name: reddit-clone` without a `podSelector`. This allows ALL pods in the `reddit-clone` namespace — including the frontend pod — to make direct gRPC connections to backend services on ports 50051-50054. The frontend is a Next.js application that should only speak HTTP to Traefik, never direct gRPC to internal services. If the frontend container is compromised (e.g., via a dependency supply chain attack), it can make arbitrary gRPC calls to auth-service, posts-service, messaging-service, and search-service without going through the gateway.
**Fix:**
```yaml
# Use podSelector to restrict gRPC access to backend services only
- from:
  - namespaceSelector:
      matchLabels:
        kubernetes.io/metadata.name: reddit-clone
    podSelector:
      matchExpressions:
      - key: app
        operator: In
        values:
        - auth-service
        - posts-service
        - messaging-service
        - search-service
  ports:
  - protocol: TCP
    port: 50051
  - protocol: TCP
    port: 50052
  - protocol: TCP
    port: 50053
  - protocol: TCP
    port: 50054
```

---

## Warnings

### WR-01: Postgres Liveness and Readiness Probes Hardcode `postgres` Username

**File:** `k8s/infra/postgres-auth-statefulset.yaml:50-56`, `k8s/infra/postgres-comments-statefulset.yaml:50-56`, `k8s/infra/postgres-messages-statefulset.yaml:50-56`, `k8s/infra/postgres-posts-statefulset.yaml:50-56`
**Issue:** All four Postgres StatefulSets use `pg_isready -U postgres -d <dbname>` for both liveness and readiness probes, with the username hardcoded to `postgres`. The actual `POSTGRES_USER` is loaded from a Secret (e.g., `postgres-auth-secret`). If an operator configures a non-`postgres` username in the secret (e.g., `auth_user`), `pg_isready -U postgres` will fail — the tool reports failure when the target role does not exist — and Kubernetes will kill and restart a healthy database pod continuously.
**Fix:**
```yaml
livenessProbe:
  exec:
    command:
    - sh
    - -c
    - pg_isready -U "$POSTGRES_USER" -d "$POSTGRES_DB"
```
The env vars `POSTGRES_USER` and `POSTGRES_DB` are already defined in the container spec and will be available in the probe shell.

---

### WR-02: Redis Has No Authentication — JWT Refresh Tokens Are Unprotected

**File:** `k8s/infra/redis-statefulset.yaml:19-44`
**Issue:** The Redis StatefulSet mounts no configuration file and passes no `--requirepass` argument. Redis starts with no password. The infra NetworkPolicy limits access to pods in `reddit-clone` namespace, but there is no application-level access control. Auth-service stores JWT refresh tokens in Redis. Any compromised pod in the `reddit-clone` namespace — including the frontend — can execute `KEYS *`, `GET <token_key>`, or `FLUSHALL` against Redis. An attacker who gains code execution in any service pod can steal or invalidate all active user sessions.
**Fix:** Mount a ConfigMap or Secret containing a `redis.conf` with `requirepass <password>`, and pass `--requirepass` or the config file path as a container arg. Add the Redis password to the `auth-db-secret` or a dedicated `redis-secret` and pass it as `REDIS_PASSWORD` env var in the auth-service deployment.

---

### WR-03: Kafka CLUSTER_ID Is Hardcoded in Manifest

**File:** `k8s/infra/kafka-statefulset.yaml:39-40`
**Issue:** `CLUSTER_ID: "4L6g3nShT-eMCtK--X86sw"` is a fixed string embedded in the manifest. If this repository is used to deploy multiple environments (dev, staging, prod), all clusters will share the same KRaft cluster ID. While this does not directly cause a split-brain with separate broker sets, it is non-idiomatic: KRaft cluster IDs are normally generated once per cluster with `kafka-storage.sh random-uuid` and are meant to be unique per logical cluster. If data directories from different deployments are ever mounted on the wrong cluster's pods (e.g., during a disaster recovery scenario where PVCs are migrated), the shared ID can cause Kafka to silently accept a foreign log directory as its own.
**Fix:** Generate a unique cluster ID per environment and inject it via a Secret rather than hardcoding it in the manifest. Document the generation command (`kafka-storage.sh random-uuid`) in the secrets README.

---

### WR-04: Elasticsearch Readiness Probe Does Not Filter Red Cluster Status

**File:** `k8s/infra/elasticsearch-statefulset.yaml:49-54`
**Issue:** The readiness probe is `httpGet path: /_cluster/health port: 9200`. Elasticsearch returns HTTP 200 for this endpoint regardless of cluster health status (`green`, `yellow`, or `red`). A `red` cluster status means at least one primary shard is unassigned — data is unavailable or partially unavailable. The pod will be marked Ready even when Elasticsearch cannot serve queries. Only the liveness probe (exec) correctly filters for green/yellow status. The readiness probe should use the endpoint's status query parameter to return a non-200 for red.
**Fix:**
```yaml
readinessProbe:
  httpGet:
    path: /_cluster/health?wait_for_status=yellow&timeout=5s
    port: 9200
  initialDelaySeconds: 30
  periodSeconds: 10
```
This causes Elasticsearch to return HTTP 408 (timeout) if the cluster does not reach at least yellow within 5s, making the readiness probe fail correctly.

---

### WR-05: `comments-db-secret` Missing from Secrets README

**File:** `k8s/secrets/README.md:22-38`
**Issue:** The README documents secrets for `auth-db-secret`, `posts-db-secret`, and `messaging-db-secret` in the `reddit-clone` namespace, but there is no `comments-db-secret`. A comments service (which would use `postgres-comments`) would need a database URL secret. The infra-side `postgres-comments-secret` is present, but the application-side secret for a comments service is absent. An operator following this README would create an incomplete set of secrets, causing any future comments service deployment to fail at startup with a missing secret reference.
**Fix:** Add to the README:
```bash
kubectl create secret generic comments-db-secret \
  --namespace reddit-clone \
  --from-literal=DB_URL="postgres://user:pass@postgres-comments.reddit-infra.svc.cluster.local:5432/comments_db?sslmode=disable"
```

---

### WR-06: Traefik NetworkPolicy Allows All Ports From Traefik Namespace

**File:** `k8s/network-policies/reddit-clone-network-policy.yaml:18-22`
**Issue:** The Traefik ingress rule allows traffic from `namespaceSelector: kubernetes.io/metadata.name: traefik` with no `ports:` restriction. This means Traefik pods can reach reddit-clone pods on any port — including gRPC ports 50051-50054. Traefik should only need to reach port 8080 (the HTTP/gRPC-gateway port). Exposing gRPC ports to the Traefik namespace is unnecessary and broadens the attack surface if the Traefik namespace is ever compromised or misconfigured to proxy gRPC directly.
**Fix:**
```yaml
- from:
  - namespaceSelector:
      matchLabels:
        kubernetes.io/metadata.name: traefik
  ports:
  - protocol: TCP
    port: 8080
```

---

### WR-07: `sslmode=disable` in All Database Connection URLs

**File:** `k8s/secrets/README.md:24-33`
**Issue:** All database URL examples use `sslmode=disable`. In a Kubernetes environment where all services run within the cluster, pod-to-pod traffic is typically unencrypted at the network layer. While the NetworkPolicy restricts which pods can reach the databases, `sslmode=disable` means database credentials and query results are transmitted in plaintext. If network traffic within the cluster is monitored (e.g., by a compromised sidecar or service mesh), credentials and data are exposed. For a portfolio project demonstrating production-readiness, this is notable — the recommended approach is `sslmode=require` with self-signed certs, or at minimum `sslmode=prefer`.
**Fix:** Change connection URL template to `sslmode=require` and configure PostgreSQL containers with SSL certificates, or at minimum document `sslmode=prefer` as the minimum acceptable value with the note that `disable` should not be used in production.

---

## Info

### IN-01: No `securityContext` on Any Container or Pod

**File:** All files under `k8s/services/` and `k8s/infra/`
**Issue:** No Deployment or StatefulSet in this phase defines a `securityContext` at either the pod or container level. Without `runAsNonRoot: true`, all containers run as root (UID 0) by default. Without `readOnlyRootFilesystem: true`, containers can write to their own filesystem. Without `allowPrivilegeEscalation: false`, container processes can gain additional privileges. Running as root increases the blast radius of any container escape or code execution vulnerability.
**Fix:** Add to each container spec:
```yaml
securityContext:
  runAsNonRoot: true
  runAsUser: 65534       # nobody
  allowPrivilegeEscalation: false
  readOnlyRootFilesystem: true
  capabilities:
    drop: ["ALL"]
```
Note: Elasticsearch and Kafka may require specific UIDs or writable filesystem paths — adjust accordingly.

---

### IN-02: MinIO Readiness Probe Uses Liveness Path

**File:** `k8s/infra/minio-statefulset.yaml:55-60`
**Issue:** Both the liveness probe and readiness probe use `path: /minio/health/live`. MinIO exposes a separate `/minio/health/ready` endpoint for readiness checks. The `/live` endpoint returns 200 as long as the process is alive, while `/ready` additionally checks that MinIO can serve requests (e.g., backend storage is accessible). Using `/live` for readiness means a MinIO pod is marked Ready even if it cannot yet serve object storage requests, causing request failures during startup.
**Fix:**
```yaml
readinessProbe:
  httpGet:
    path: /minio/health/ready
    port: 9000
  initialDelaySeconds: 10
  periodSeconds: 10
```

---

### IN-03: No `comments-service` Deployment or IngressRoute

**File:** `k8s/infra/postgres-comments-statefulset.yaml` (referenced), `k8s/services/` (absent)
**Issue:** A `postgres-comments-statefulset.yaml` is defined and a `postgres-comments-secret` appears in the README, but no `comments-service` Deployment, Service, HPA, or IngressRoute exists in the reviewed manifests. If comments are intended to be served by a separate microservice, the application manifests are incomplete and comments functionality would not be deployed. If comments are handled by another service (e.g., `posts-service`), the standalone comments Postgres instance has no corresponding connection from any application, making it dead infrastructure.

---

### IN-04: All HPAs Use Identical CPU-Only Scaling Metric

**File:** `k8s/services/auth-hpa.yaml`, `k8s/services/frontend-hpa.yaml`, `k8s/services/messaging-hpa.yaml`, `k8s/services/posts-hpa.yaml`, `k8s/services/search-hpa.yaml`
**Issue:** All five HPAs are identical: 70% CPU utilization, 1-3 replicas. Services with different workload characteristics (search is I/O-bound waiting on Elasticsearch, messaging is latency-sensitive with Redis/Kafka, auth is compute-bound with JWT signing) are scaled using the same metric. CPU-only HPA for I/O-bound services may not scale when needed, as a service can be saturated on I/O while showing low CPU.

---

### IN-05: Frontend Routes Missing from IngressRoute Set

**File:** `k8s/ingress/` (directory)
**Issue:** There is no `ingressroute-frontend.yaml` in the reviewed ingress files. The frontend Deployment and Service are defined but no IngressRoute routes browser traffic to the frontend. Without an IngressRoute, external users cannot reach the Next.js application. The frontend service exists but Traefik has no routing rule to forward traffic to it.

---

_Reviewed: 2026-05-11T09:18:37Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
