---
phase: 8
slug: api-gateway-kubernetes
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-05-11
---

# Phase 8 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | bash/curl smoke tests + kubectl dry-run + docker compose validation |
| **Config file** | none — validation is infra/config-file based |
| **Quick run command** | `docker compose config --quiet && echo "OK"` |
| **Full suite command** | `docker compose config && kubectl apply --dry-run=client -f k8s/` |
| **Estimated runtime** | ~10 seconds |

---

## Sampling Rate

- **After every task commit:** Run `docker compose config --quiet && echo "OK"`
- **After every plan wave:** Run `docker compose config && kubectl apply --dry-run=client -f k8s/`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 30 seconds

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 8-01-01 | 01 | 1 | INFRA-06 | — | JWT middleware on all protected routes | config-check | `docker compose config \| grep jwt` | ✅ | ⬜ pending |
| 8-01-02 | 01 | 1 | INFRA-06 | — | Public routes have no middleware | config-check | `docker compose config \| grep -v middlewares` | ✅ | ⬜ pending |
| 8-01-03 | 01 | 1 | AUTH-05 | — | X-User-ID header forwarded | config-check | `grep -r "X-User-ID" docker-compose.yml` | ✅ | ⬜ pending |
| 8-02-01 | 02 | 1 | INFRA-08 | — | K8s Deployment manifests exist | file-exists | `ls k8s/services/*.yaml \| wc -l` | ✅ | ⬜ pending |
| 8-02-02 | 02 | 1 | INFRA-08 | — | K8s HPA manifests exist | file-exists | `ls k8s/services/*-hpa.yaml 2>/dev/null \| wc -l` | ✅ | ⬜ pending |
| 8-02-03 | 02 | 1 | INFRA-08 | — | K8s dry-run passes | dry-run | `kubectl apply --dry-run=client -f k8s/services/` | ✅ | ⬜ pending |
| 8-03-01 | 03 | 1 | INFRA-09 | — | Infra StatefulSets exist | file-exists | `ls k8s/infra/*.yaml \| wc -l` | ✅ | ⬜ pending |
| 8-03-02 | 03 | 1 | INFRA-09 | — | PVC manifests exist per infra component | file-exists | `ls k8s/infra/*-pvc.yaml 2>/dev/null \| wc -l` | ✅ | ⬜ pending |
| 8-04-01 | 04 | 2 | INFRA-09 | T-8-01 | NetworkPolicy restricts to Traefik namespace | dry-run | `kubectl apply --dry-run=client -f k8s/network-policies/` | ✅ | ⬜ pending |
| 8-04-02 | 04 | 2 | INFRA-08 | — | IngressRoute CRDs created | file-exists | `ls k8s/ingress/*.yaml \| wc -l` | ✅ | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- No test framework installation needed — validation uses docker compose config, kubectl dry-run, and grep checks on generated YAML files.

*Existing infrastructure covers all phase requirements via config validation.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| JWT returns 401 on protected routes without token | INFRA-06, AUTH-05 | Requires running Docker Compose stack | `curl -s -o /dev/null -w "%{http_code}" http://localhost/api/posts/` should return 401 |
| JWT forwards X-User-ID on valid token | AUTH-05 | Requires running auth service to get token | Obtain JWT from `/api/auth/login`, use in Authorization header, verify downstream service receives X-User-ID header |
| Public routes accessible without JWT | INFRA-06 | Requires running stack | `curl http://localhost/api/auth/login` returns non-401 |
| K8s cluster deployment | INFRA-08, INFRA-09 | Requires local K8s cluster (kind/minikube) | `kubectl apply -f k8s/` succeeds; pods reach Running state |

---

## Validation Architecture

This phase is primarily infrastructure/configuration — there is no application business logic to unit test. Validation relies on:
1. **Static validation:** `docker compose config` for YAML correctness; `kubectl apply --dry-run=client` for manifest correctness
2. **Smoke tests:** curl-based HTTP status code checks against running stack
3. **File existence checks:** ensure all required manifest files are created

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
