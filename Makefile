# Showkhun IoT platform — developer workflow shortcuts.

BACKEND_DIR := backend
COMPOSE_FILE := infra/docker-compose.yml
COMPOSE := docker compose -f $(COMPOSE_FILE)

.DEFAULT_GOAL := help

.PHONY: help up down logs ps run build tidy test vet fmt config

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

up: ## Start the infrastructure stack (MongoDB, Mosquitto, InfluxDB, Telegraf)
	$(COMPOSE) up -d

down: ## Stop and remove the infrastructure stack
	$(COMPOSE) down

logs: ## Tail logs from the infrastructure stack
	$(COMPOSE) logs -f

ps: ## Show the status of the infrastructure containers
	$(COMPOSE) ps

config: ## Validate and render the docker compose configuration
	$(COMPOSE) config

run: ## Run the backend API server locally
	cd $(BACKEND_DIR) && go run ./cmd/server

build: ## Compile the backend
	cd $(BACKEND_DIR) && go build ./...

tidy: ## Tidy backend Go module dependencies
	cd $(BACKEND_DIR) && go mod tidy

test: ## Run backend tests
	cd $(BACKEND_DIR) && go test ./...

vet: ## Run go vet on the backend
	cd $(BACKEND_DIR) && go vet ./...

fmt: ## Format backend Go code
	cd $(BACKEND_DIR) && go fmt ./...
