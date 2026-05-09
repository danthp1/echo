---
phase: 03-posts-service-communities
plan: "01"
subsystem: posts-service
tags: [grpc, protobuf, postgresql, kafka, docker-compose, migrations]
dependency_graph:
  requires:
    - "02-04: Auth service fully tested (testcontainers pattern)"
    - "01-01: Docker Compose infrastructure (postgres-posts, kafka, redis)"
  provides:
    - "CommunitiesService gRPC stubs for Plans 02, 03, 04"
    - "PostsService + VotesService gRPC stubs for Plans 02, 03, 04"
    - "SQL schema: 5 tables (communities, community_members, community_moderators, posts, votes)"
    - "posts-service Docker Compose entry with correct dependencies"
  affects:
    - go.work (adds ./services/posts)
    - docker-compose.yml (adds posts-service block)
    - Makefile (adds build-posts, test-posts, test-posts-integration targets)
tech_stack:
  added:
    - "google.golang.org/grpc@v1.81.0"
    - "github.com/grpc-ecosystem/grpc-gateway/v2@v2.29.0"
    - "github.com/jackc/pgx/v5@v5.9.2"
    - "github.com/golang-migrate/migrate/v4@v4.19.1"
    - "github.com/segmentio/kafka-go@v0.4.51"
    - "github.com/redis/go-redis/v9@v9.19.0"
    - "go.uber.org/zap@v1.28.0"
    - "github.com/go-playground/validator/v10@v10.30.2"
    - "github.com/testcontainers/testcontainers-go@v0.42.0"
  patterns:
    - "embed.FS for SQL migrations (mirroring auth service)"
    - "go workspace (go.work) with multi-module setup"
    - "buf STANDARD lint: enum values prefixed + _UNSPECIFIED zero values"
    - "Kafka fire-and-forget producer (RequireOne acks, LeastBytes balancer)"
key_files:
  created:
    - proto/communities/v1/communities.proto
    - proto/posts/v1/posts.proto
    - gen/go/communities/v1/communities.pb.go
    - gen/go/communities/v1/communities_grpc.pb.go
    - gen/go/communities/v1/communities.pb.gw.go
    - gen/go/posts/v1/posts.pb.go
    - gen/go/posts/v1/posts_grpc.pb.go
    - gen/go/posts/v1/posts.pb.gw.go
    - services/posts/go.mod
    - services/posts/go.sum
    - services/posts/Dockerfile
    - services/posts/migrations/fs.go
    - services/posts/migrations/000001_create_communities.up.sql
    - services/posts/migrations/000001_create_communities.down.sql
    - services/posts/migrations/000002_create_posts.up.sql
    - services/posts/migrations/000002_create_posts.down.sql
    - services/posts/migrations/000003_create_votes.up.sql
    - services/posts/migrations/000003_create_votes.down.sql
    - services/posts/internal/migrate/migrate.go
    - services/posts/internal/config/config.go
    - services/posts/internal/events/producer.go
    - services/posts/internal/testutil/containers.go
    - services/posts/internal/repository/community_repository_test.go
    - services/posts/internal/repository/post_repository_test.go
    - services/posts/internal/repository/vote_repository_test.go
    - services/posts/internal/service/communities_service_test.go
    - services/posts/internal/service/posts_service_test.go
    - services/posts/internal/service/votes_service_test.go
  modified:
    - go.work (added ./services/posts)
    - docker-compose.yml (added posts-service block)
    - Makefile (added build-posts, test-posts, test-posts-integration; updated .PHONY)
decisions:
  - "Enum values prefixed per buf STANDARD rules (POST_TYPE_, SORT_ORDER_, etc.) — required for buf lint to pass; plan used short names (TEXT, LINK) that violate protobuf naming conventions"
  - "go.work updated in Task 0 (not Task 2) to unblock go test -short verification — prerequisite ordering deviation, functionally equivalent"
  - "JWT library excluded from posts service go.mod — posts service trusts X-User-ID header set by Traefik (T-03-01 accepted risk, locked down in Phase 8)"
metrics:
  duration: "~6 minutes"
  completed_date: "2026-05-09"
  tasks_completed: 4
  files_created: 29
  files_modified: 3
---

# Phase 3 Plan 01: Posts Service Foundation Summary

Communities and Posts proto definitions generated, posts service Go module initialized with full dependency stack, SQL migrations defining 5 tables (communities, community_members, community_moderators, posts, votes), Dockerfile, Docker Compose entry with Kafka dependency, and Makefile targets.

## Tasks Completed

| Task | Name | Commit | Key Files |
|------|------|--------|-----------|
| 0 | Wave 0 test stubs + module skeleton | acecfd8 | services/posts/go.mod, 7 test stub files |
| 1 | Proto definitions + buf generate | c7bf641 | proto/communities/v1/communities.proto, proto/posts/v1/posts.proto, 6 generated .pb.go files |
| 2 | Go module + migrations + config + events + Dockerfile | 892aff5 | go.mod (full deps), 6 migration files, config.go, producer.go, Dockerfile |
| 3 | Docker Compose entry + Makefile targets | 550cd68 | docker-compose.yml (posts-service block), Makefile (3 new targets) |

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed buf STANDARD lint failures in posts.proto**
- **Found during:** Task 1
- **Issue:** Plan specified enum values without required prefixes (TEXT, LINK, IMAGE, HOT, NEW, etc.) — buf STANDARD lint requires enum values be prefixed with the enum type name and zero values must end in _UNSPECIFIED
- **Fix:** Renamed all enum values to comply with buf STANDARD: POST_TYPE_UNSPECIFIED=0, POST_TYPE_TEXT=1, POST_TYPE_LINK=2, POST_TYPE_IMAGE=3; SORT_ORDER_UNSPECIFIED=0, etc.
- **Files modified:** proto/posts/v1/posts.proto
- **Commit:** c7bf641

**2. [Rule 3 - Blocking] Updated go.work in Task 0 rather than Task 2**
- **Found during:** Task 0 verification
- **Issue:** `go test ./... -short` required services/posts in go.work — without it, the workspace resolver returned an error preventing test execution
- **Fix:** Added `./services/posts` to go.work during Task 0 before the dependency setup in Task 2
- **Files modified:** go.work
- **Commit:** acecfd8

## Verification Results

1. `buf lint` exits 0 — both proto files pass STANDARD rules
2. `buf generate` exits 0 — produces .pb.go, _grpc.pb.go, .pb.gw.go for communities/v1 and posts/v1
3. `go build ./internal/...` exits 0 — all packages compile
4. `go test ./... -short` exits 0 — 1 package tested (service stubs), 4 packages with no test files
5. `grep -q "./services/posts" go.work` confirms workspace inclusion
6. `docker compose config --quiet` exits 0 — YAML syntax valid
7. All 6 migration files present with correct DDL

## Known Stubs

| File | Stub | Reason |
|------|------|--------|
| services/posts/internal/repository/community_repository_test.go | All tests call t.Skip() | Integration tests — implemented in Plan 04 |
| services/posts/internal/repository/post_repository_test.go | All tests call t.Skip() | Integration tests — implemented in Plan 04 |
| services/posts/internal/repository/vote_repository_test.go | All tests call t.Skip() | Integration tests — implemented in Plan 04 |
| services/posts/internal/service/communities_service_test.go | Test calls t.Skip() | Service unit test — implemented in Plan 04 |
| services/posts/internal/service/posts_service_test.go | Tests call t.Skip() | Service unit tests — implemented in Plan 04 |
| services/posts/internal/service/votes_service_test.go | Test calls t.Skip() | Service unit test — implemented in Plan 04 |

Note: These stubs are intentional. Plans 02 and 03 implement the actual repository/service code; Plan 04 fills in the tests. The stubs compile clean under `go test -short`.

## Threat Surface Scan

No new threat surface beyond what is documented in the plan's `<threat_model>` section. The SQL migrations enforce T-03-02 (parameterized queries via pgx — no string concat) and T-03-03 (PRIMARY KEY (user_id, post_id) for vote idempotency). T-03-01 (X-User-ID spoofing) is an accepted dev-phase risk documented for Phase 8 resolution.

## Self-Check: PASSED

Files verified present:
- proto/communities/v1/communities.proto: FOUND
- proto/posts/v1/posts.proto: FOUND
- gen/go/communities/v1/communities.pb.go: FOUND
- gen/go/posts/v1/posts.pb.go: FOUND
- services/posts/go.mod: FOUND
- services/posts/migrations/000003_create_votes.up.sql: FOUND
- docker-compose.yml (posts-service): FOUND
- Makefile (build-posts target): FOUND

Commits verified:
- acecfd8: Wave 0 test stubs
- c7bf641: Proto definitions + generated stubs
- 892aff5: Go module + migrations + config + events + Dockerfile
- 550cd68: Docker Compose + Makefile
