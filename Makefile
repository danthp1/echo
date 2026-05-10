.PHONY: dev-up down proto proto-update logs ps install-tools build-auth test-auth test-auth-integration build-posts test-posts test-posts-integration build-search test-search test-search-integration build-messaging test-messaging test-messaging-integration help

## Primary targets (required by Phase 1 success criteria)

dev-up: ## Start all infra containers (blocks until healthchecks pass)
	docker compose up -d --wait

proto: ## Generate Go stubs from proto files
	buf generate

## Auth service targets

build-auth: ## Build auth service Docker image
	docker compose build auth-service

test-auth: ## Run auth service tests (unit only, no Docker required)
	cd services/auth && go test ./internal/... -count=1

test-auth-integration: ## Run auth service integration tests (requires Docker)
	cd services/auth && go test ./internal/... -tags=integration -count=1

## Posts service targets

build-posts: ## Build posts service Docker image
	docker compose build posts-service

test-posts: ## Run posts service tests (unit only, no Docker required)
	cd services/posts && go test ./internal/... -count=1

test-posts-integration: ## Run posts service integration tests (requires Docker)
	cd services/posts && go test ./internal/... -tags=integration -count=1

## Search service targets

build-search: ## Build search service Docker image
	docker compose build search-service

test-search: ## Run search service tests (unit only, no Docker required)
	cd services/search && go test ./internal/... -count=1

test-search-integration: ## Run search service integration tests (requires Docker)
	cd services/search && go test ./internal/... -tags=integration -count=1

## Messaging service targets

build-messaging: ## Build messaging service Docker image
	docker compose build messaging-service

test-messaging: ## Run messaging service tests (unit only, no Docker required)
	cd services/messaging && go test ./internal/... -count=1

test-messaging-integration: ## Run messaging service integration tests (requires Docker)
	cd services/messaging && go test ./internal/... -tags=integration -count=1

## Convenience targets

down: ## Stop and remove containers (volumes preserved)
	docker compose down

proto-update: ## Update BSR deps and regenerate (use when buf.yaml deps change)
	buf dep update && buf generate

logs: ## Follow all container logs
	docker compose logs -f

ps: ## Show container status
	docker compose ps

install-tools: ## Install buf CLI and protoc-gen plugins
	@echo "Installing buf CLI..."
	@command -v buf >/dev/null 2>&1 || (echo "Install buf: brew install bufbuild/buf/buf" && exit 1)
	@echo "Installing protoc-gen plugins..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	@echo "All tools installed."

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

.DEFAULT_GOAL := help
