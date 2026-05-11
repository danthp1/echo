# Phase 8: API Gateway + Kubernetes - Pattern Map

**Mapped:** 2026-05-11
**Files analyzed:** 31 new/modified files
**Analogs found:** 6 / 31 (all new K8s YAML has no existing analog; docker-compose.yml and namespace YAMLs are the only references)

---

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `docker-compose.yml` | config | request-response | `docker-compose.yml` (itself, partial) | self-extend |
| `traefik/traefik.yml` | config | request-response | `docker-compose.yml` Traefik block (lines 172-200) | partial-match |
| `traefik/dynamic.yml` | config | request-response | `docker-compose.yml` label block pattern | partial-match |
| `k8s/traefik/values.yaml` | config | request-response | none | no-analog |
| `k8s/middleware/jwt-middleware.yaml` | middleware | request-response | `docker-compose.yml` label pattern | partial-match |
| `k8s/secrets/jwt-secret.yaml` | config | request-response | `docker-compose.yml` environment blocks | partial-match |
| `k8s/secrets/README.md` | doc | — | none | no-analog |
| `k8s/services/auth-deployment.yaml` | deployment | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/services/auth-service.yaml` | service | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/services/auth-hpa.yaml` | autoscaler | request-response | none | no-analog |
| `k8s/services/posts-deployment.yaml` | deployment | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/services/posts-service.yaml` | service | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/services/posts-hpa.yaml` | autoscaler | request-response | none | no-analog |
| `k8s/services/search-deployment.yaml` | deployment | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/services/search-service.yaml` | service | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/services/search-hpa.yaml` | autoscaler | request-response | none | no-analog |
| `k8s/services/messaging-deployment.yaml` | deployment | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/services/messaging-service.yaml` | service | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/services/messaging-hpa.yaml` | autoscaler | request-response | none | no-analog |
| `k8s/services/frontend-deployment.yaml` | deployment | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/services/frontend-service.yaml` | service | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/services/frontend-hpa.yaml` | autoscaler | request-response | none | no-analog |
| `k8s/infra/postgres-auth-statefulset.yaml` | statefulset | CRUD | `docker-compose.yml` postgres-auth block (lines 4-20) | partial-match |
| `k8s/infra/postgres-posts-statefulset.yaml` | statefulset | CRUD | `docker-compose.yml` postgres-posts block (lines 23-39) | partial-match |
| `k8s/infra/postgres-comments-statefulset.yaml` | statefulset | CRUD | `docker-compose.yml` postgres-comments block (lines 42-58) | partial-match |
| `k8s/infra/postgres-messages-statefulset.yaml` | statefulset | CRUD | `docker-compose.yml` postgres-messages block (lines 61-77) | partial-match |
| `k8s/infra/redis-statefulset.yaml` | statefulset | CRUD | `docker-compose.yml` redis block (lines 80-93) | partial-match |
| `k8s/infra/kafka-statefulset.yaml` | statefulset | event-driven | `docker-compose.yml` kafka block (lines 94-123) | partial-match |
| `k8s/infra/elasticsearch-statefulset.yaml` | statefulset | CRUD | `docker-compose.yml` elasticsearch block (lines 126-146) | partial-match |
| `k8s/infra/minio-statefulset.yaml` | statefulset | file-I/O | `docker-compose.yml` minio block (lines 149-166) | partial-match |
| `k8s/ingress/ingressroute-auth.yaml` | ingress | request-response | `docker-compose.yml` auth-service labels (lines 228-233) | partial-match |
| `k8s/ingress/ingressroute-posts.yaml` | ingress | request-response | `docker-compose.yml` posts-service labels (lines 269-273) | partial-match |
| `k8s/ingress/ingressroute-search.yaml` | ingress | request-response | `docker-compose.yml` search-service labels (lines 300-304) | partial-match |
| `k8s/ingress/ingressroute-messaging.yaml` | ingress | request-response | `docker-compose.yml` messaging-service labels (lines 335-339) | partial-match |
| `k8s/network-policies/reddit-clone-network-policy.yaml` | network-policy | request-response | `k8s/namespaces/reddit-clone-namespace.yaml` | structural-ref |
| `k8s/network-policies/reddit-infra-network-policy.yaml` | network-policy | request-response | `k8s/namespaces/reddit-infra-namespace.yaml` | structural-ref |

---

## Pattern Assignments

### `docker-compose.yml` — Modify existing (Traefik + service labels)

**Analog:** `docker-compose.yml` itself — existing Traefik block and service label blocks

**Current Traefik block** (`docker-compose.yml` lines 172-200) — shows what must change:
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
```

**Replace `command:` block and add volumes + environment + labels** — migrate from CLI flags to config file approach (required for plugin static config):
```yaml
# New Traefik service block pattern
traefik:
  image: traefik:v3.6.15
  container_name: traefik
  command:
    - "--configFile=/etc/traefik/traefik.yml"
  environment:
    - JWT_SECRET=${JWT_SECRET:-dev-secret-change-in-production}
  volumes:
    - /var/run/docker.sock:/var/run/docker.sock:ro
    - ./traefik/traefik.yml:/etc/traefik/traefik.yml:ro
    - ./traefik/dynamic.yml:/etc/traefik/dynamic.yml:ro
  labels:
    - "traefik.enable=true"
    # JWT middleware defined here (Docker provider global middleware)
    # Alternative: use dynamic.yml file provider (recommended per RESEARCH.md open question 3)
```

**Current auth-service labels** (`docker-compose.yml` lines 228-233) — shows single-router pattern that must be SPLIT:
```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.auth.rule=PathPrefix(`/api/auth`)"
  - "traefik.http.routers.auth.entrypoints=web"
  - "traefik.http.services.auth.loadbalancer.server.port=8080"
```

**Current posts-service labels** (`docker-compose.yml` lines 269-273) — shows existing routes that need extension:
```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.posts.rule=PathPrefix(`/api/posts`) || PathPrefix(`/api/communities`) || PathPrefix(`/api/votes`) || PathPrefix(`/api/users`)"
  - "traefik.http.routers.posts.entrypoints=web"
  - "traefik.http.services.posts.loadbalancer.server.port=8080"
```
NOTE: Phase 7 routes `/api/comments`, `/api/moderation`, `/api/images` must be added (D-03).

**Current search-service labels** (`docker-compose.yml` lines 300-304) — already public, stays unchanged:
```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.search.rule=PathPrefix(`/api/search`)"
  - "traefik.http.routers.search.entrypoints=web"
  - "traefik.http.services.search.loadbalancer.server.port=8080"
```

**Current messaging-service labels** (`docker-compose.yml` lines 335-339) — gets middleware added:
```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.messaging.rule=PathPrefix(`/api/messages`) || PathPrefix(`/api/notifications`)"
  - "traefik.http.routers.messaging.entrypoints=web"
  - "traefik.http.services.messaging.loadbalancer.server.port=8080"
```

---

### `traefik/traefik.yml` — New static config file

**Analog:** `docker-compose.yml` Traefik `command:` block (lines 176-183) — these CLI args map 1:1 to YAML keys

**Core pattern** (translates existing CLI flags + adds plugin):
```yaml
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
  file:
    filename: /etc/traefik/dynamic.yml
    watch: true

experimental:
  plugins:
    jwt:
      moduleName: "github.com/traefik-plugins/traefik-jwt-plugin"
      version: "v0.10.0"
```

**Key decisions:**
- Add `providers.file` alongside `providers.docker` so the JWT middleware can be defined in `dynamic.yml` (avoids Docker label escaping issues with `JwtHeaders` map — see RESEARCH.md open question 3)
- `experimental.plugins.jwt` block is REQUIRED before any middleware using `plugin.jwt` will work

---

### `traefik/dynamic.yml` — New file-provider dynamic config

**Analog:** No existing file; pattern from RESEARCH.md Pattern 1 and Code Examples

**Core pattern** (JWT middleware via file provider, bypasses Docker label escaping):
```yaml
http:
  middlewares:
    jwt-auth:
      plugin:
        jwt:
          Keys:
            - "${JWT_SECRET}"
          JwtHeaders:
            X-User-ID: user_id
          Required: true
```

**Key decisions:**
- Using file provider here (not Docker labels) avoids the A1 assumption risk about Docker label escaping of map fields
- Environment variable `${JWT_SECRET}` is expanded by Traefik from the container's environment
- This middleware is referenced as `jwt-auth@file` by service routers (not `@docker`)

---

### `k8s/traefik/values.yaml` — New Helm values

**Analog:** No existing K8s YAML beyond namespace structure; pattern from RESEARCH.md Pattern 2

**Core pattern:**
```yaml
experimental:
  plugins:
    jwt:
      moduleName: "github.com/traefik-plugins/traefik-jwt-plugin"
      version: "v0.10.0"

providers:
  kubernetesCRD:
    enabled: true
    allowCrossNamespace: true

ports:
  web:
    exposedPort: 80

ingressRoute:
  dashboard:
    enabled: false

deployment:
  replicas: 1
```

**Critical setting:** `allowCrossNamespace: true` — required for `IngressRoute` in `reddit-clone` to reference `Middleware` in `traefik` namespace. Without this, JWT validation is silently skipped.

---

### `k8s/middleware/jwt-middleware.yaml` — New Traefik Middleware CRD

**Analog:** `traefik/dynamic.yml` (same config, different format); namespace structure from `k8s/namespaces/reddit-clone-namespace.yaml`

**Namespace structure analog** (`k8s/namespaces/reddit-clone-namespace.yaml` lines 1-6):
```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: reddit-clone
  labels:
    name: reddit-clone
```

**Core pattern** (extend this metadata pattern to Middleware CRD):
```yaml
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

**WARNING (A2):** The `urn:k8s:secret:jwt-secret:JWT_SECRET` reference format is from Traefik Hub docs and may not be supported by the community plugin. Planner should note: if this format fails, mount the K8s Secret as an env var on the Traefik pod and use `$JWT_SECRET` as the key value. Verify against traefik-jwt-plugin v0.10.0 README.

---

### `k8s/services/auth-deployment.yaml` (and all service Deployments)

**Analog:** `docker-compose.yml` auth-service block (lines 203-233) + `k8s/namespaces/reddit-clone-namespace.yaml` for structural conventions

**Docker Compose analog for env vars and ports** (`docker-compose.yml` lines 203-233):
```yaml
auth-service:
  environment:
    DB_URL: "pgx5://postgres:postgres@postgres-auth:5432/auth_db?sslmode=disable"
    REDIS_ADDR: "redis:6379"
    JWT_SECRET: "dev-secret-change-in-production"
    GRPC_PORT: "50051"
    HTTP_PORT: "8080"
  ports:
    - "50051:50051"
    - "8081:8080"
  healthcheck:
    test: ["CMD-SHELL", "curl -sf http://localhost:8080/healthz || exit 1"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 15s
```

**K8s Deployment core pattern** (env vars become secretKeyRef, ports become containerPort, healthcheck becomes probes):
```yaml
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
```

**Per-service variation table** (copy pattern above, substituting):

| Service | name | containerPort (gRPC) | DB env var name | DB secret name | Infra refs |
|---|---|---|---|---|---|
| auth | auth-service | 50051 | DB_URL | auth-db-secret | REDIS_ADDR |
| posts | posts-service | 50052 | DB_URL | posts-db-secret | REDIS_ADDR, KAFKA_BROKERS, AUTH_GRPC_ADDR, MINIO_* |
| search | search-service | 50053 | — (no DB) | — | ES_ADDR, KAFKA_BROKERS |
| messaging | messaging-service | 50054 | DB_URL | messaging-db-secret | REDIS_ADDR, KAFKA_BROKERS |
| frontend | frontend | — | — | — | NEXT_PUBLIC_API_URL |

**Infra service DNS pattern** (in K8s, cross-namespace DNS is `<service>.<namespace>.svc.cluster.local`):
- Redis: `redis.reddit-infra.svc.cluster.local:6379`
- Kafka: `kafka.reddit-infra.svc.cluster.local:19092`
- Elasticsearch: `elasticsearch.reddit-infra.svc.cluster.local:9200`
- MinIO: `minio.reddit-infra.svc.cluster.local:9000`
- Auth gRPC: `auth-service.reddit-clone.svc.cluster.local:50051`

---

### `k8s/services/auth-service.yaml` (and all K8s Service objects)

**Analog:** `docker-compose.yml` service ports sections; `k8s/namespaces/reddit-clone-namespace.yaml` for metadata pattern

**Core pattern** (ClusterIP Service, dual HTTP+gRPC ports):
```yaml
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
```

**Frontend variation** (only HTTP, no gRPC):
```yaml
spec:
  selector:
    app: frontend
  ports:
  - name: http
    port: 3000
    targetPort: 3000
```

---

### `k8s/services/auth-hpa.yaml` (and all HPA objects)

**Analog:** No codebase analog — pure K8s resource. Pattern from RESEARCH.md Pattern 3 / Code Examples.

**Core pattern** (autoscaling/v2 — do NOT use v1):
```yaml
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

**Frontend HPA** — same pattern, different resource limits (D-07: cpu=1000m, memory=512Mi).

---

### `k8s/infra/postgres-auth-statefulset.yaml` (and all PostgreSQL StatefulSets)

**Analog:** `docker-compose.yml` postgres-auth block (lines 4-20) — same image, DB name, healthcheck command

**Docker Compose analog** (`docker-compose.yml` lines 4-20):
```yaml
postgres-auth:
  image: postgres:17-bookworm
  container_name: postgres-auth
  environment:
    POSTGRES_DB: auth_db
    POSTGRES_USER: postgres
    POSTGRES_PASSWORD: postgres
  ports:
    - "5436:5432"
  volumes:
    - postgres_auth_data:/var/lib/postgresql/data
  healthcheck:
    test: ["CMD-SHELL", "pg_isready -U postgres -d auth_db"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 10s
```

**K8s StatefulSet core pattern** (same image/command, Secret for credentials, PVC instead of named volume, headless Service):
```yaml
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
  clusterIP: None
  selector:
    app: postgres-auth
  ports:
  - port: 5432
    targetPort: 5432
```

**CRITICAL:** `clusterIP: None` (headless service) is required for StatefulSets. Do NOT use a regular ClusterIP Service for infra StatefulSets.

**Per-PostgreSQL variation table:**

| StatefulSet name | POSTGRES_DB | Secret name | Storage |
|---|---|---|---|
| postgres-auth | auth_db | postgres-auth-secret | 5Gi |
| postgres-posts | posts_db | postgres-posts-secret | 5Gi |
| postgres-comments | comments_db | postgres-comments-secret | 5Gi |
| postgres-messages | messaging_db | postgres-messages-secret | 5Gi |

---

### `k8s/infra/redis-statefulset.yaml`

**Analog:** `docker-compose.yml` redis block (lines 80-93)

**Docker Compose analog** (`docker-compose.yml` lines 80-93):
```yaml
redis:
  image: redis:8.6
  ports:
    - "6379:6379"
  volumes:
    - redis_data:/data
  healthcheck:
    test: ["CMD", "redis-cli", "ping"]
    interval: 10s
    timeout: 5s
    retries: 5
    start_period: 5s
```

**K8s adaptation notes:**
- Image: `redis:8.6` (same)
- mountPath: `/data` (same as docker volume mount path)
- No environment variables needed for basic Redis
- Liveness probe: `exec: command: ["redis-cli", "ping"]`
- PVC: 1Gi, `storageClassName: standard` (D-09)
- Headless Service on port 6379

---

### `k8s/infra/kafka-statefulset.yaml`

**Analog:** `docker-compose.yml` kafka block (lines 94-123) — provides the full KRaft environment variables

**Docker Compose analog** (`docker-compose.yml` lines 94-123):
```yaml
kafka:
  image: apache/kafka:4.0.2
  hostname: kafka
  environment:
    KAFKA_NODE_ID: 1
    KAFKA_LISTENER_SECURITY_PROTOCOL_MAP: 'CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT,PLAINTEXT_HOST:PLAINTEXT'
    KAFKA_ADVERTISED_LISTENERS: 'PLAINTEXT_HOST://localhost:9092,PLAINTEXT://kafka:19092'
    KAFKA_PROCESS_ROLES: 'broker,controller'
    KAFKA_CONTROLLER_QUORUM_VOTERS: '1@kafka:29093'
    KAFKA_LISTENERS: 'CONTROLLER://:29093,PLAINTEXT_HOST://:9092,PLAINTEXT://:19092'
    KAFKA_INTER_BROKER_LISTENER_NAME: 'PLAINTEXT'
    KAFKA_CONTROLLER_LISTENER_NAMES: 'CONTROLLER'
    CLUSTER_ID: '4L6g3nShT-eMCtK--X86sw'
    KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
    KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS: 0
    KAFKA_TRANSACTION_STATE_LOG_MIN_ISR: 1
    KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR: 1
    KAFKA_LOG_DIRS: '/tmp/kraft-combined-logs'
  healthcheck:
    test: ["CMD-SHELL", "/opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --list"]
    interval: 15s
    timeout: 10s
    retries: 5
    start_period: 30s
```

**K8s adaptation notes (CRITICAL — Pitfall 6):**
- `replicas: 1` only (D-08). Single node KRaft is valid for portfolio demo.
- `KAFKA_ADVERTISED_LISTENERS` must use pod's stable DNS: `PLAINTEXT_HOST://kafka-0.kafka.reddit-infra.svc.cluster.local:9092,PLAINTEXT://kafka-0.kafka.reddit-infra.svc.cluster.local:19092`
- `KAFKA_LOG_DIRS` should use the PVC mountPath, not `/tmp`: change to `/var/kafka/data`
- PVC: 5Gi, `storageClassName: standard` (D-09)
- Headless Service exposing ports 9092 (external), 19092 (internal), 29093 (controller)

---

### `k8s/infra/elasticsearch-statefulset.yaml`

**Analog:** `docker-compose.yml` elasticsearch block (lines 126-146)

**Docker Compose analog** (`docker-compose.yml` lines 126-146):
```yaml
elasticsearch:
  image: elasticsearch:8.19.15
  environment:
    - discovery.type=single-node
    - xpack.security.enabled=false
    - ES_JAVA_OPTS=-Xms512m -Xmx512m
  ports:
    - "9200:9200"
    - "9300:9300"
  volumes:
    - elasticsearch_data:/usr/share/elasticsearch/data
  healthcheck:
    test: ["CMD-SHELL", "curl -s http://localhost:9200/_cluster/health | grep -q '\"status\":\"green\"\\|\"status\":\"yellow\"'"]
    interval: 20s
    timeout: 10s
    retries: 10
    start_period: 60s
```

**K8s adaptation notes:**
- mountPath: `/usr/share/elasticsearch/data` (matches docker volume target)
- Keep same environment variables verbatim
- PVC: 10Gi, `storageClassName: standard` (D-09)
- Headless Service on ports 9200 (HTTP) and 9300 (transport)
- `start_period` equivalent: use `initialDelaySeconds: 60` on liveness probe

---

### `k8s/infra/minio-statefulset.yaml`

**Analog:** `docker-compose.yml` minio block (lines 149-166)

**Docker Compose analog** (`docker-compose.yml` lines 149-166):
```yaml
minio:
  image: minio/minio:latest
  command: server /data --console-address ":9001"
  environment:
    MINIO_ROOT_USER: minioadmin
    MINIO_ROOT_PASSWORD: minioadmin
  ports:
    - "9000:9000"
    - "9001:9001"
  volumes:
    - minio_data:/data
  healthcheck:
    test: ["CMD-SHELL", "curl -f http://localhost:9000/minio/health/live"]
    interval: 15s
    timeout: 10s
    retries: 5
    start_period: 20s
```

**K8s adaptation notes:**
- `command: ["server", "/data", "--console-address", ":9001"]` (array form for K8s `args:`)
- mountPath: `/data` (matches docker volume target)
- MINIO_ROOT_USER/PASSWORD go into a K8s Secret (`minio-secret`)
- PVC: 20Gi, `storageClassName: standard` (D-09)
- Headless Service on ports 9000 (API) and 9001 (console)

---

### `k8s/ingress/ingressroute-auth.yaml`

**Analog:** `docker-compose.yml` auth-service labels (lines 228-233) — same routing rules, different format

**Docker Compose routing analog** (`docker-compose.yml` lines 228-233):
```yaml
labels:
  - "traefik.enable=true"
  - "traefik.http.routers.auth.rule=PathPrefix(`/api/auth`)"
  - "traefik.http.routers.auth.entrypoints=web"
  - "traefik.http.services.auth.loadbalancer.server.port=8080"
```

**K8s IngressRoute pattern** (MUST split into public + protected per CONTEXT.md D-01, specifics section):
```yaml
# Public routes — no middleware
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
---
# Protected routes — JWT required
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

**Priority rule:** `PathPrefix('/api/auth/login')` (longer expression) wins over `PathPrefix('/api/auth')` by Traefik's default length-based priority. No explicit `priority:` field needed.

---

### `k8s/ingress/ingressroute-posts.yaml`

**Analog:** `docker-compose.yml` posts-service labels (lines 269-273) — extends with Phase 7 routes

**Docker Compose routing analog** (`docker-compose.yml` lines 269-273):
```yaml
labels:
  - "traefik.http.routers.posts.rule=PathPrefix(`/api/posts`) || PathPrefix(`/api/communities`) || PathPrefix(`/api/votes`) || PathPrefix(`/api/users`)"
```

**K8s IngressRoute pattern** (all posts routes are protected; `/api/users` route resolved as protected — see RESEARCH.md open question 1):
```yaml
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

---

### `k8s/ingress/ingressroute-search.yaml`

**Analog:** `docker-compose.yml` search-service labels (lines 300-304) — public, no middleware

**K8s IngressRoute pattern:**
```yaml
apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: search-public
  namespace: reddit-clone
spec:
  entryPoints:
    - web
  routes:
  - match: PathPrefix(`/api/search`)
    kind: Rule
    services:
    - name: search-service
      port: 8080
```

---

### `k8s/ingress/ingressroute-messaging.yaml`

**Analog:** `docker-compose.yml` messaging-service labels (lines 335-339) — protected routes

**K8s IngressRoute pattern:**
```yaml
apiVersion: traefik.io/v1alpha1
kind: IngressRoute
metadata:
  name: messaging-protected
  namespace: reddit-clone
spec:
  entryPoints:
    - web
  routes:
  - match: PathPrefix(`/api/messages`) || PathPrefix(`/api/notifications`)
    kind: Rule
    middlewares:
    - name: jwt-auth
      namespace: traefik
    services:
    - name: messaging-service
      port: 8080
```

---

### `k8s/network-policies/reddit-clone-network-policy.yaml`

**Analog:** `k8s/namespaces/reddit-clone-namespace.yaml` (lines 1-6) — metadata structure only

**Namespace structure analog:**
```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: reddit-clone
  labels:
    name: reddit-clone
```

**NetworkPolicy core pattern:**
```yaml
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
  # Allow HTTP from Traefik namespace
  - from:
    - namespaceSelector:
        matchLabels:
          kubernetes.io/metadata.name: traefik
  # Allow inter-service gRPC within reddit-clone namespace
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

**NOTE:** `kubernetes.io/metadata.name` is auto-assigned by K8s 1.21+ to all namespaces. No manual namespace labeling is needed.

---

### `k8s/network-policies/reddit-infra-network-policy.yaml`

**Analog:** `k8s/namespaces/reddit-infra-namespace.yaml` — metadata structure

**NetworkPolicy core pattern:**
```yaml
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

---

## Shared Patterns

### Namespace convention
**Source:** `k8s/namespaces/reddit-clone-namespace.yaml` lines 1-6, `k8s/namespaces/reddit-infra-namespace.yaml` lines 1-6
**Apply to:** ALL K8s manifest files
```yaml
metadata:
  name: <resource-name>
  namespace: <reddit-clone | reddit-infra | traefik>
  labels:
    name: <resource-name>    # project uses label = same as name
```

### Secret reference pattern (env vars from K8s Secrets)
**Source:** `docker-compose.yml` environment blocks; K8s equivalent is secretKeyRef
**Apply to:** All Deployment and StatefulSet files with sensitive config
```yaml
env:
- name: DB_URL
  valueFrom:
    secretKeyRef:
      name: <service>-db-secret
      key: DB_URL
- name: JWT_SECRET
  valueFrom:
    secretKeyRef:
      name: jwt-secret
      key: JWT_SECRET
```

### Health probe pattern (Docker → K8s translation)
**Source:** `docker-compose.yml` healthcheck blocks for all services
**Apply to:** All Deployment containers (services); adapted for StatefulSets (infra)

For Go HTTP services (auth, posts, search, messaging — all use `/healthz` per docker-compose):
```yaml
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
```

For PostgreSQL (exec probe — matches `pg_isready` in docker-compose):
```yaml
livenessProbe:
  exec:
    command: ["pg_isready", "-U", "postgres", "-d", "<db_name>"]
  initialDelaySeconds: 30
  periodSeconds: 10
```

For Redis (exec probe — matches `redis-cli ping` in docker-compose):
```yaml
livenessProbe:
  exec:
    command: ["redis-cli", "ping"]
  initialDelaySeconds: 10
  periodSeconds: 10
```

### JWT claim names
**Source:** `services/auth/internal/token/jwt.go` lines 12-17 (VERIFIED from codebase)
**Apply to:** `traefik/dynamic.yml`, `k8s/middleware/jwt-middleware.yaml`
```go
type AuthClaims struct {
    UserID   string `json:"user_id"`    // THIS is what JwtHeaders must map, NOT "sub"
    Email    string `json:"email"`
    Username string `json:"username"`
    jwt.RegisteredClaims
}
```
The `JwtHeaders` config MUST use `user_id` (not `sub`):
```yaml
JwtHeaders:
  X-User-ID: user_id   # correct
# X-User-ID: sub       # WRONG — empty header, auth fails silently
```

### Resource sizing — backend services (D-06)
**Apply to:** All Deployment files in `reddit-clone` namespace (auth, posts, search, messaging)
```yaml
resources:
  requests:
    cpu: "100m"
    memory: "128Mi"
  limits:
    cpu: "500m"
    memory: "256Mi"
```

### Resource sizing — frontend (D-07)
**Apply to:** `k8s/services/frontend-deployment.yaml`
```yaml
resources:
  requests:
    cpu: "200m"
    memory: "256Mi"
  limits:
    cpu: "1000m"
    memory: "512Mi"
```

### Resource sizing — infra StatefulSets (D-08, D-09)
**Apply to:** All StatefulSet files in `reddit-infra` namespace
```yaml
resources:
  requests:
    cpu: "250m"
    memory: "256Mi"
  limits:
    cpu: "1000m"
    memory: "1Gi"
```

### StatefulSet PVC storage class and access mode (D-09)
**Apply to:** All `volumeClaimTemplates` in infra StatefulSets
```yaml
volumeClaimTemplates:
- metadata:
    name: data
  spec:
    accessModes: ["ReadWriteOnce"]
    storageClassName: standard     # works with minikube, kind, most managed K8s
    resources:
      requests:
        storage: <5Gi | 1Gi | 5Gi | 10Gi | 20Gi>
```

### Cross-namespace middleware reference (IngressRoute → Middleware)
**Apply to:** All protected `IngressRoute` files
**Required by:** `allowCrossNamespace: true` in Helm values
```yaml
middlewares:
- name: jwt-auth
  namespace: traefik    # explicit namespace required for cross-namespace ref
```

---

## No Analog Found

Files with no close match in the codebase (planner uses RESEARCH.md patterns):

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `k8s/traefik/values.yaml` | config | request-response | No Helm values files exist in the project; first K8s Helm deployment |
| `k8s/services/*-hpa.yaml` | autoscaler | request-response | No HPA resources exist yet; autoscaling/v2 is purely new |
| `k8s/secrets/README.md` | doc | — | Documentation file only |
| `traefik/traefik.yml` | config | request-response | No static Traefik config file exists; was using CLI flags in docker-compose.yml |
| `traefik/dynamic.yml` | config | request-response | No Traefik file provider config exists; first use of file provider |

---

## Assumption Flags for Planner

These items from RESEARCH.md carry elevated risk and should be called out explicitly in the plan:

| Flag | Affected Files | Risk | Mitigation |
|------|----------------|------|------------|
| **A1 — Docker label format for plugin JwtHeaders** | `docker-compose.yml` Traefik labels | Medium — hyphens in label key may need escaping | Use `traefik/dynamic.yml` file provider for middleware definition instead of Docker labels; referenced as `@file` not `@docker` |
| **A2 — K8s secret URN format in plugin** | `k8s/middleware/jwt-middleware.yaml` | Medium — `urn:k8s:secret:` may be Hub-only | Mount JWT secret as env var on Traefik pod via Helm `env:` value; use `${JWT_SECRET}` string directly in Keys array |
| **A3 — Kafka single-node KRaft** | `k8s/infra/kafka-statefulset.yaml` | Low (single replica per D-08) | `replicas: 1` sidesteps per-pod node ID derivation; fine for portfolio demo |
| **A4 — storageClassName: standard** | All infra StatefulSets | Low (minikube/kind target per 08-RESEARCH.md) | Verify with `kubectl get storageclass` before applying; `standard` is default in minikube |

---

## Metadata

**Analog search scope:** `/docker-compose.yml`, `/k8s/namespaces/`, `services/auth/internal/token/jwt.go`, `services/auth/internal/config/config.go`
**Files scanned:** 8
**Pattern extraction date:** 2026-05-11
