# CVS (Crypto Volume Scanner) Makefile
# See README.md for a description of every target.

PROJECT_NAME := cvs
COMPOSE_FILE := docker-compose.yml
ENV_FILE := .env
COMPOSE := docker compose --env-file $(ENV_FILE)

API_SERVICE   := cvs-api
API_CONTAINER := cvs-api
DB_SERVICE    := cvs-postgres
DB_CONTAINER  := cvs-postgres

-include $(ENV_FILE)
export

MIGRATE_DB := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(DB_SERVICE):5432/$(POSTGRES_DB)?sslmode=disable

.DEFAULT_GOAL := help

.PHONY: help build up down restart status health logs api-logs \
        db-logs db-shell db-reset migrate-up migrate-down migrate-version \
        shell clean clean-volumes clean-all rebuild test test-unit test-integration \
        test-race test-cover lint mocks build-bin

help: ## Show this help message
	@echo Usage: make [target]
	@echo.
	@echo Targets:
	@echo   build                Build all services (Docker)
	@echo   build-bin            Build binary locally
	@echo   up                   Start all services
	@echo   down                 Stop all services
	@echo   restart              Restart all services
	@echo   status               Show service status
	@echo   health               Check service health
	@echo   logs                 Show all logs
	@echo   api-logs             Show API logs only
	@echo   db-logs              Show database logs
	@echo   db-shell             Connect to PostgreSQL shell
	@echo   db-reset             Reset database (drop and recreate schema)
	@echo   migrate-up           Apply all pending migrations
	@echo   migrate-down         Roll back last migration
	@echo   migrate-version      Show current migration version
	@echo   shell                Open shell in API container
	@echo   test                 Run all tests (unit + integration)
	@echo   test-unit            Run unit tests only
	@echo   test-integration     Run integration tests (requires PostgreSQL)
	@echo   test-race            Run tests with race detector
	@echo   test-cover           Run tests with coverage report
	@echo   lint                 Run golangci-lint
	@echo   mocks                Regenerate mocks with mockery
	@echo   clean                Stop and remove containers
	@echo   clean-volumes        Stop containers and remove volumes
	@echo   clean-all            Stop containers, remove volumes, images, orphans
	@echo   rebuild              Clean, rebuild, and start

build:
	$(COMPOSE) build

up:
	$(COMPOSE) up -d

down:
	$(COMPOSE) down

restart:
	$(COMPOSE) restart

status:
	$(COMPOSE) ps

health:
	docker exec $(DB_CONTAINER) pg_isready -U $(POSTGRES_USER) -d $(POSTGRES_DB)
	docker inspect --format="{{.State.Status}}" $(API_CONTAINER)

logs:
	$(COMPOSE) logs -f

api-logs:
	$(COMPOSE) logs -f $(API_SERVICE)

db-logs:
	$(COMPOSE) logs -f $(DB_SERVICE)

db-shell:
	$(COMPOSE) exec $(DB_SERVICE) psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

db-reset:
	$(COMPOSE) stop $(API_SERVICE)
	$(COMPOSE) exec $(DB_SERVICE) psql -U $(POSTGRES_USER) -d $(POSTGRES_DB) \
		-c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"

migrate-up:
	$(COMPOSE) --profile tools run --rm migrations \
		-path=/migrations \
		-database=$(MIGRATE_DB) \
		up

migrate-down:
	$(COMPOSE) --profile tools run --rm migrations \
		-path=/migrations \
		-database=$(MIGRATE_DB) \
		down 1

migrate-version:
	$(COMPOSE) --profile tools run --rm migrations \
		-path=/migrations \
		-database=$(MIGRATE_DB) \
		version

shell:
	$(COMPOSE) exec $(API_SERVICE) /bin/sh

test: test-unit test-integration ## Run all tests (unit + integration)

test-unit: ## Run unit tests (internal + api)
	go test ./internal/... ./api/...

test-integration: ## Run integration tests (requires PostgreSQL)
	go test ./test/integration/... -count=1

clean:
	$(COMPOSE) down --remove-orphans

clean-volumes:
	$(COMPOSE) down -v

clean-all:
	$(COMPOSE) down -v --rmi all --remove-orphans

rebuild: clean build up

build-bin: ## Build binary locally
	go build -o bin/cvs ./cmd/app

test-race: ## Run tests with race detector
	go test -race ./internal/... ./api/...

test-cover: ## Run tests with coverage report
	go test -coverprofile=coverage.out ./internal/... ./api/...
	go tool cover -html=coverage.out -o coverage.html

lint: ## Run golangci-lint
	golangci-lint run ./...

mocks: ## Regenerate mocks with mockery
	mockery
