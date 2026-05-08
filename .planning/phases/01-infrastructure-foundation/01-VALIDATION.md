---
phase: "01"
phase-slug: infrastructure-foundation
date: 2026-05-09
---

# Phase 1 Validation Strategy

## Test Framework

| Property | Value |
|----------|-------|
| Framework | None (infrastructure-only phase — no Go tests) |
| Config file | N/A |
| Quick run command | `docker compose ps` |
| Full suite command | `make dev-up && docker compose ps && buf generate && kubectl apply --dry-run=client -f k8s/namespaces/` |

## Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command |
|--------|----------|-----------|-------------------|
| INFRA-01 | `docker compose up` starts all containers | smoke | `docker compose up -d --wait && docker compose ps` |
| INFRA-02 | PostgreSQL x4 all pass healthchecks | smoke | `docker compose ps postgres-auth postgres-posts postgres-comments postgres-messages` |
| INFRA-03 | Redis passes healthcheck | smoke | `docker compose exec redis redis-cli ping` |
| INFRA-04 | Kafka passes healthcheck (KRaft, no Zookeeper) | smoke | `docker compose exec kafka /opt/kafka/bin/kafka-topics.sh --bootstrap-server localhost:9092 --list` |
| INFRA-05 | Elasticsearch cluster health green/yellow | smoke | `curl -s http://localhost:9200/_cluster/health \| python3 -c "import json,sys; d=json.load(sys.stdin); print(d['status'])"` |
| INFRA-07 | `buf generate` compiles health.proto without errors | smoke | `buf generate 2>&1 \| grep -c ERROR` (must be 0) |
| INFRA-10 | MinIO passes healthcheck | smoke | `curl -f http://localhost:9000/minio/health/live` |
| SC-3 | No backend service ports exposed to host | smoke | `grep -c "ports:" docker-compose.yml` (only Traefik and infra containers should have ports) |
| SC-4 | K8s namespace manifests apply cleanly | smoke | `kubectl apply --dry-run=client -f k8s/namespaces/` |
| SC-5 | `make dev-up` and `make proto` targets exist | smoke | `make --dry-run dev-up && make --dry-run proto` |

## Sampling Rate

- **Per task commit:** `docker compose ps` (containers healthy check)
- **Per wave merge:** Full suite: `make dev-up && docker compose ps && buf generate && kubectl apply --dry-run=client -f k8s/namespaces/`
- **Phase gate:** All 5 ROADMAP success criteria verified before `/gsd-verify-work`

## Wave 0 Coverage Gaps (files that must exist before tests pass)

- [ ] `docker-compose.yml` — covers INFRA-01, INFRA-02, INFRA-03, INFRA-04, INFRA-05, INFRA-10
- [ ] `proto/health/health.proto` — covers INFRA-07 (buf generate smoke test)
- [ ] `buf.yaml` + `buf.gen.yaml` — required for `buf generate`
- [ ] `Makefile` — covers SC-5
- [ ] `k8s/namespaces/reddit-clone-namespace.yaml` + `reddit-infra-namespace.yaml` — covers SC-4
