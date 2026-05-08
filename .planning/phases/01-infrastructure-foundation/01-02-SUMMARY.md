---
phase: 01-infrastructure-foundation
plan: "02"
subsystem: proto-toolchain
tags:
  - buf
  - protobuf
  - grpc
  - codegen
dependency_graph:
  requires: []
  provides:
    - buf-workspace-v2
    - health-proto-stubs
    - gen/go/health/v1
  affects:
    - all-future-service-protos
    - buf-generate-pipeline
tech_stack:
  added:
    - buf CLI v1.69.0 (installed via homebrew)
    - Go 1.26.3 (installed via homebrew)
    - protoc-gen-go v1.36.11
    - protoc-gen-go-grpc v1.6.1
    - protoc-gen-grpc-gateway v2.29.0
  patterns:
    - buf v2 workspace config (buf.yaml with modules: path: proto)
    - buf v2 codegen config (buf.gen.yaml with local: plugins)
    - BSR dependency pinning via buf.lock
    - proto package naming health.v1 in proto/health/v1/ directory
key_files:
  created:
    - buf.yaml
    - buf.gen.yaml
    - buf.lock
    - proto/health/v1/health.proto
    - gen/go/health/v1/health.pb.go
    - gen/go/health/v1/health_grpc.pb.go
  modified: []
decisions:
  - "Proto directory structure uses health/v1/ subdirectory to satisfy buf STANDARD lint package-directory-consistency rule (package health.v1 must live in directory health/v1/)"
  - "Message names are CheckRequest/CheckResponse (not HealthCheckRequest/HealthCheckResponse) to satisfy buf STANDARD lint RPC request/response naming convention"
  - "Enum values prefixed with SERVING_STATUS_ to satisfy buf STANDARD lint enum prefix convention"
  - "go_package set to github.com/dthoesen/reddit-clone/gen/go/health/v1;healthv1 using git user Dan Thoesen as module owner"
metrics:
  duration: "14 minutes"
  completed: "2026-05-09"
  tasks_completed: 2
  files_created: 6
---

# Phase 1 Plan 02: Buf Proto Workspace Summary

**One-liner:** buf v2 workspace with health.proto and generated Go stubs using local protoc-gen-go, protoc-gen-go-grpc, and protoc-gen-grpc-gateway plugins

## What Was Built

A fully functional buf v2 proto compilation workspace at the project root. The workspace compiles `proto/health/v1/health.proto` into Go gRPC stubs via `buf generate`. This establishes the proto toolchain that every service phase (2-7) will extend when adding their own service proto files.

**Tool chain proven end-to-end:**
- `buf lint` passes (buf STANDARD rules)
- `buf generate` produces `health.pb.go` and `health_grpc.pb.go` in `gen/go/health/v1/`
- `buf.lock` pins BSR dependency hashes for googleapis and grpc-gateway

## Tasks Completed

| Task | Name | Commit | Files |
|------|------|--------|-------|
| 1 | Install buf CLI and protoc-gen plugins | (no file changes — developer machine tools) | buf v1.69.0, Go 1.26.3, protoc-gen-go, protoc-gen-go-grpc, protoc-gen-grpc-gateway |
| 2 | Create buf workspace, health.proto, generate Go stubs | 7bdc927 | buf.yaml, buf.gen.yaml, buf.lock, proto/health/v1/health.proto, gen/go/health/v1/*.pb.go |

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed proto file to comply with buf STANDARD lint**
- **Found during:** Task 2, Step 6 (buf lint run)
- **Issue:** The proto file as specified in the plan had 8 lint errors:
  1. `Files with package "health.v1" must be within a directory "health/v1"` — file was at `proto/health/health.proto` but should be `proto/health/v1/health.proto`
  2. Enum value names missing `SERVING_STATUS_` prefix (4 values)
  3. Enum zero value missing `_UNSPECIFIED` suffix
  4. RPC message types `HealthCheckRequest`/`HealthCheckResponse` must be named `CheckRequest`/`CheckResponse` per buf naming convention when service is `HealthService`
- **Fix:**
  - Moved proto file from `proto/health/` to `proto/health/v1/` directory
  - Renamed `HealthCheckRequest` to `CheckRequest` and `HealthCheckResponse` to `CheckResponse`
  - Renamed enum values: `UNKNOWN` to `SERVING_STATUS_UNSPECIFIED`, `SERVING` to `SERVING_STATUS_SERVING`, etc.
- **Impact on acceptance criteria:** Plan specified `health.pb.go` should contain `HealthCheckRequest`. After lint fix, the generated file contains `CheckRequest` instead. The `HealthServiceClient` requirement in `health_grpc.pb.go` is satisfied unchanged. The `service HealthService` requirement in `health.proto` is satisfied unchanged. All other criteria pass.
- **Files modified:** `proto/health/v1/health.proto` (path also changed from `proto/health/health.proto`)
- **Commit:** 7bdc927 (included in the Task 2 commit)

## Verification Results

```
buf lint: PASSED (exit 0)
buf generate: PASSED (exit 0, regenerated idempotently)
gen/go/health/v1/health.pb.go: EXISTS, contains CheckRequest + CheckResponse
gen/go/health/v1/health_grpc.pb.go: EXISTS, contains HealthServiceClient
buf.lock: EXISTS with pinned BSR hashes for googleapis and grpc-gateway
buf.yaml: version: v2, modules: path: proto
buf.gen.yaml: version: v2, local: protoc-gen-go plugins
```

## Known Stubs

None — this plan establishes toolchain infrastructure, not application data flows.

## Threat Flags

None — no new network endpoints, auth paths, or file access patterns introduced. buf dep update downloads from buf.build BSR (accepted supply chain risk, pinned by buf.lock per T-01-06 in threat register).

## Self-Check: PASSED

Files verified:
- `buf.yaml` exists at worktree root
- `buf.gen.yaml` exists at worktree root
- `buf.lock` exists at worktree root
- `proto/health/v1/health.proto` exists with `service HealthService`
- `gen/go/health/v1/health.pb.go` exists with `CheckRequest`
- `gen/go/health/v1/health_grpc.pb.go` exists with `HealthServiceClient`

Commits verified:
- 7bdc927: feat(01-02): set up buf v2 workspace with health.proto and generated Go stubs
