# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-05-08)

**Project code:** REDDIT
**Core value:** Eine vollständig funktionsfähige Reddit-Alternative die lokal per Docker demonstriert und auf Kubernetes deployed werden kann — mit einem unverwechselbaren Midcentury-Print-Look der es von jedem anderen Klon unterscheidet.
**Current focus:** Phase 1 — Infrastructure Foundation

## Current Position

Phase: 1 of 9 (Infrastructure Foundation)
Plan: 0 of TBD in current phase
Status: Ready to plan
Last activity: 2026-05-08 — Roadmap created; all 57 v1 requirements mapped across 9 phases

Progress: [░░░░░░░░░░] 0%

## Performance Metrics

**Velocity:**
- Total plans completed: 0
- Average duration: —
- Total execution time: 0 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| — | — | — | — |

**Recent Trend:**
- Last 5 plans: —
- Trend: —

*Updated after each plan completion*

## Accumulated Context

### Decisions

Decisions are logged in PROJECT.md Key Decisions table.
Recent decisions affecting current work:

- Roadmap: Architecture build order is strictly enforced — Auth must ship before Posts/Comments/Messaging integration tests are possible
- Roadmap: INFRA requirements split — Docker Compose scaffold in Phase 1, K8s manifests in Phase 8
- Roadmap: AUTH-05 (JWT gateway validation) assigned to Phase 8 (API Gateway) not Phase 2
- Roadmap: Phases 5, 6, 7 all depend on Phase 4 but are independent of each other

### Critical Pitfalls to Avoid (from research)

- **Phase 3**: Add `PRIMARY KEY (user_id, post_id)` + `ON CONFLICT DO UPDATE` for vote idempotency; store `hot_score` as a DB column with index — never compute on read
- **Phase 5**: Disable Elasticsearch `dynamic: true` before first index write; use `FetchMessage`/`CommitMessages` (not auto-commit) in Kafka consumers
- **Phase 8**: Apply Kubernetes `NetworkPolicy` restricting service ingress to Traefik namespace only

### Pending Todos

None yet.

### Blockers/Concerns

None yet.

## Deferred Items

| Category | Item | Status | Deferred At |
|----------|------|--------|-------------|
| *(none)* | | | |

## Session Continuity

Last session: 2026-05-09
Stopped at: Phase 1 context gathered — ready to plan Phase 1
Resume file: .planning/phases/01-infrastructure-foundation/01-CONTEXT.md
