.PHONY: dev-up down proto proto-update logs ps install-tools help

## Primary targets (required by Phase 1 success criteria)

dev-up: ## Start all infra containers (blocks until healthchecks pass)
	docker compose up -d --wait

proto: ## Generate Go stubs from proto files
	buf generate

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
