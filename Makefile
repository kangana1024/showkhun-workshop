# Showkhun IoT platform — developer workflow shortcuts.

BACKEND_DIR := backend
COMPOSE_FILE := infra/docker-compose.yml
COMPOSE := docker compose -f $(COMPOSE_FILE)

.DEFAULT_GOAL := help

.PHONY: help up down logs ps run build tidy test vet fmt config seed-admin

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

# Bootstrap the first admin account. Provide credentials inline, e.g.:
#   make seed-admin ADMIN_EMAIL=admin@you.dev ADMIN_PASSWORD='a-strong-password'
# Requires APP_AUTH_JWT_SECRET to be set (in backend/.env or the environment).
# The server seeds the admin on startup when the users collection is empty (a
# no-op otherwise), then serves normally — stop it with Ctrl-C once you see the
# "seeded initial admin user" log line.
ADMIN_EMAIL ?=
ADMIN_USERNAME ?= admin
ADMIN_PASSWORD ?=
seed-admin: ## Bootstrap the first admin user (ADMIN_EMAIL=.. ADMIN_PASSWORD=..)
	@if [ -z "$(ADMIN_EMAIL)" ] || [ -z "$(ADMIN_PASSWORD)" ]; then \
		echo "Usage: make seed-admin ADMIN_EMAIL=you@example.com ADMIN_PASSWORD='strong-pass'"; \
		exit 1; \
	fi
	cd $(BACKEND_DIR) && \
		APP_AUTH_SEED_ADMIN_EMAIL='$(ADMIN_EMAIL)' \
		APP_AUTH_SEED_ADMIN_USERNAME='$(ADMIN_USERNAME)' \
		APP_AUTH_SEED_ADMIN_PASSWORD='$(ADMIN_PASSWORD)' \
		go run ./cmd/server
