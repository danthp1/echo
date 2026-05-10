---
phase: 07-moderation-media
plan: 03
subsystem: posts-service
tags: [image-upload, minio, multipart, media, posts]
dependency_graph:
  requires: ["07-01"]
  provides: ["image-upload-handler", "minio-client-init", "docker-compose-minio-wiring"]
  affects: ["posts-service", "docker-compose"]
tech_stack:
  added: ["github.com/minio/minio-go/v7@v7.1.0"]
  patterns: ["multipart-file-upload", "minio-object-storage", "http-mux-grpc-gateway-wrap"]
key_files:
  created:
    - services/posts/internal/service/image_upload.go
  modified:
    - services/posts/cmd/server/main.go
    - services/posts/go.mod
    - services/posts/go.sum
    - docker-compose.yml
decisions:
  - "Used http.NewServeMux to wrap gwmux rather than modifying gwmux directly, keeping upload path clean and grpc-gateway unchanged"
  - "MIME type validation uses header Content-Type from multipart form part, not sniffed — T-7-03 threat mitigation"
  - "Bucket policy set to public-read via IAM JSON policy on bucket creation, enabling direct image URL access"
metrics:
  duration: "4 minutes"
  completed_date: "2026-05-10"
  tasks_completed: 2
  files_created: 1
  files_modified: 4
---

# Phase 07 Plan 03: Image Upload Handler (MinIO) Summary

## One-liner

Multipart image upload handler with MIME allowlist + 10 MB cap, MinIO PutObject integration, bucket auto-creation with public-read policy, and HTTP mux wrapping grpc-gateway.

## What Was Built

**Task 1: Image upload handler + minio-go dependency**
- Created `services/posts/internal/service/image_upload.go` — net/http multipart handler
- MIME allowlist: `image/jpeg`, `image/png`, `image/gif`, `image/webp` (T-7-03 mitigation)
- 10 MB cap via `ParseMultipartForm(10 << 20)` (T-7-03 mitigation)
- Auth via `X-User-Id` header (forwarded by Traefik)
- Membership check (`IsMember`) + ban check (`IsBanned`) before upload (T-7-02 mitigation)
- MinIO `PutObject` upload with UUID-generated object key preserving file extension
- Post creation via `postRepo.CreatePost(... "image")` followed by `postRepo.UpdateImageURL`
- JSON 201 response with `post_id` and `image_url`
- Added `github.com/minio/minio-go/v7@v7.1.0` to posts service go.mod

**Task 2: MinIO wiring in main.go + docker-compose**
- Added `minio-go/v7` and `minio-go/v7/pkg/credentials` imports to main.go
- MinIO client initialized after Redis using `credentials.NewStaticV4` (HTTP, not TLS)
- `BucketExists` check on startup; if missing: `MakeBucket` + `SetBucketPolicy` (public-read IAM JSON)
- Replaced `httpServer.Handler = gwmux` with `http.NewServeMux` wrapping:
  - `/api/posts/upload` → `service.ImageUploadHandler`
  - `/` → `gwmux` (grpc-gateway fallthrough)
- Added to posts-service in docker-compose.yml:
  - `MINIO_ENDPOINT: "minio:9000"`
  - `MINIO_ACCESS_KEY: "minioadmin"`
  - `MINIO_SECRET_KEY: "minioadmin"`
  - `MINIO_BUCKET: "posts-images"`
  - `minio: condition: service_healthy` in depends_on

## Commits

| Task | Commit | Description |
|------|--------|-------------|
| 1 | 8c96565 | feat(07-03): add image upload handler with MinIO integration |
| 2 | 766884b | feat(07-03): wire MinIO client in main.go, register upload handler, update compose |

## Verification Results

- `go build ./...` in services/posts: PASSED
- `docker compose config --quiet`: PASSED
- All acceptance criteria checked via grep: PASSED

## Deviations from Plan

None — plan executed exactly as written.

## Known Stubs

None — all data flows are wired end-to-end (MinIO PutObject → imageURL → PostRepository.UpdateImageURL).

## Threat Flags

No new threat surface introduced beyond what the plan's threat model specifies. T-7-03 (MIME allowlist + size cap) and T-7-02 (ban check before upload) are both implemented as required.

## Self-Check: PASSED

| Item | Status |
|------|--------|
| services/posts/internal/service/image_upload.go | FOUND |
| services/posts/cmd/server/main.go | FOUND |
| .planning/phases/07-moderation-media/07-03-SUMMARY.md | FOUND |
| Commit 8c96565 (Task 1) | FOUND |
| Commit 766884b (Task 2) | FOUND |
