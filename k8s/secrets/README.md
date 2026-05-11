# Kubernetes Secrets

These secrets must be created before deploying the application.
Secret YAML files are NOT committed to git.

## Required Secrets

### traefik namespace

```bash
kubectl create secret generic jwt-secret \
  --namespace traefik \
  --from-literal=JWT_SECRET="your-production-secret-here"
```

### reddit-clone namespace

```bash
kubectl create secret generic jwt-secret \
  --namespace reddit-clone \
  --from-literal=JWT_SECRET="your-production-secret-here"

kubectl create secret generic auth-db-secret \
  --namespace reddit-clone \
  --from-literal=DB_URL="postgres://user:pass@postgres-auth.reddit-infra.svc.cluster.local:5432/auth_db?sslmode=disable"

kubectl create secret generic posts-db-secret \
  --namespace reddit-clone \
  --from-literal=DB_URL="postgres://user:pass@postgres-posts.reddit-infra.svc.cluster.local:5432/posts_db?sslmode=disable"

kubectl create secret generic messaging-db-secret \
  --namespace reddit-clone \
  --from-literal=DB_URL="postgres://user:pass@postgres-messages.reddit-infra.svc.cluster.local:5432/messaging_db?sslmode=disable"

kubectl create secret generic minio-secret \
  --namespace reddit-clone \
  --from-literal=MINIO_ACCESS_KEY="minioadmin" \
  --from-literal=MINIO_SECRET_KEY="minioadmin"
```

### reddit-infra namespace

```bash
kubectl create secret generic postgres-auth-secret \
  --namespace reddit-infra \
  --from-literal=POSTGRES_USER="postgres" \
  --from-literal=POSTGRES_PASSWORD="your-db-password"

kubectl create secret generic postgres-posts-secret \
  --namespace reddit-infra \
  --from-literal=POSTGRES_USER="postgres" \
  --from-literal=POSTGRES_PASSWORD="your-db-password"

kubectl create secret generic postgres-comments-secret \
  --namespace reddit-infra \
  --from-literal=POSTGRES_USER="postgres" \
  --from-literal=POSTGRES_PASSWORD="your-db-password"

kubectl create secret generic postgres-messages-secret \
  --namespace reddit-infra \
  --from-literal=POSTGRES_USER="postgres" \
  --from-literal=POSTGRES_PASSWORD="your-db-password"

kubectl create secret generic minio-secret \
  --namespace reddit-infra \
  --from-literal=MINIO_ROOT_USER="minioadmin" \
  --from-literal=MINIO_ROOT_PASSWORD="your-minio-password"
```

## Development (Local)

For local development with minikube/kind, use the placeholder values shown above.
For production, use a secrets management tool (e.g., external-secrets-operator, sealed-secrets).

## Notes

- The JWT secret must be identical in both the `traefik` namespace (for the Traefik JWT plugin) and the `reddit-clone` namespace (for the auth service deployment).
- The Traefik pod mounts `jwt-secret` in the `traefik` namespace as the `JWT_SECRET` environment variable, which the JWT middleware plugin reads at startup.
- Database URLs use the Kubernetes DNS pattern: `<service-name>.<namespace>.svc.cluster.local`.
