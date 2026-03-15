.PHONY: help run build test test-v lint tidy proto proto-lint infra infra-down infra-logs up down logs

BINARY     := rentflow
SERVER_PKG := rentflow/backend/cmd/server
BUF_DIR    := backend

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-18s %s\n", $$1, $$2}'

# Backend

run: ## Run backend (go run)
	go run $(SERVER_PKG)

build: ## Build backend binary
	go build -o $(BINARY) $(SERVER_PKG)

test: ## Run all tests
	go test ./...

test-v: ## Run all tests (verbose)
	go test -v ./...

lint: ## Run golangci-lint
	golangci-lint run ./...

tidy: ## Tidy go modules
	go mod tidy

# Protobuf

proto: ## Generate protobuf / grpc-gateway code (buf)
	cd $(BUF_DIR) && buf generate

proto-lint: ## Lint proto files
	cd $(BUF_DIR) && buf lint

# Infrastructure

infra: ## Start Postgres + Redis
	docker compose up -d postgres redis

infra-down: ## Stop and remove all containers
	docker compose down

infra-logs: ## Tail infra container logs
	docker compose logs -f postgres redis

# Full stack

up: ## Build and start full stack
	docker compose up -d --build

down: ## Stop full stack
	docker compose down

logs: ## Tail all container logs
	docker compose logs -f
