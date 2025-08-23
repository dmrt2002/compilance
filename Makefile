.PHONY: build run test clean migration-create migration-up migration-down migration-step-up migration-step-down migration-status swagger swagger-ui help docker migrate

# App info
APP_NAME=github.com/ZethicTech/bank-VSync-backend

# Build and run settings
GO=$(shell which go)
GOFLAGS=-v
BUILD_DIR=./build
ENV_FILE=.env

# Database configuration (loaded from .env file)
DB_HOST := 127.0.0.1
DB_PORT := 3307
DB_USER ?= $(shell grep DB_USER $(ENV_FILE) | cut -d '=' -f2 | tr -d '\r')
DB_PASS ?= $(shell grep DB_PASSWORD $(ENV_FILE) | cut -d '=' -f2 | tr -d '\r')
DB_NAME ?= $(shell grep DB_NAME $(ENV_FILE) | cut -d '=' -f2 | tr -d '\r')
DB_SSL_MODE ?= $(shell grep DB_SSL_MODE $(ENV_FILE) | cut -d '=' -f2 | tr -d '\r')

# Migration settings
GOOSE=goose
MIGRATION_DIR=./migrations/versions

# Set default command
.DEFAULT_GOAL := help

DB_CONTAINER_NAME=mysql-dev
DB_BACKUP_DIR=./backups
DB_BACKUP_FILE=$(DB_BACKUP_DIR)/dump_$(shell date +"%Y%m%d_%H%M%S").sql

backup-db: ## Backup MySQL database to ./backups folder
	@echo "\033[1;34m=== Backing up MySQL database ===\033[0m"
	@mkdir -p $(DB_BACKUP_DIR)
	@docker exec $(DB_CONTAINER_NAME) sh -c 'exec mysqldump -u$(DB_USER) -p$$MYSQL_ROOT_PASSWORD $(DB_NAME)' > $(DB_BACKUP_FILE)
	@echo "\033[1;32m=== Backup saved to $(DB_BACKUP_FILE) ===\033[0m"

restore-db: ## Restore latest MySQL backup
	@echo "\033[1;34m=== Restoring MySQL database from latest backup ===\033[0m"
	@BACKUP_FILE=$$(ls -t $(DB_BACKUP_DIR)/*.sql | head -n 1); \
	if [ -z "$$BACKUP_FILE" ]; then \
		echo "\033[1;31mNo backup file found in $(DB_BACKUP_DIR)\033[0m"; \
		exit 1; \
	fi; \
	echo "Using backup file: $$BACKUP_FILE"; \
	docker exec -i $(DB_CONTAINER_NAME) sh -c 'exec mysql -u$(DB_USER) -p$$MYSQL_ROOT_PASSWORD $(DB_NAME)' < $$BACKUP_FILE; \
	echo "\033[1;32m=== Restore completed successfully ===\033[0m"

help: ## Display available commands
	@echo "\033[1;34m=== Available commands ===\033[0m"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-25s\033[0m %s\n", $$1, $$2}'


test: ## Run Go unit tests
	@echo "\033[1;34m=== Running tests ===\033[0m"
	@$(GO) test -v ./... | sed 's/^/  /'
	@echo "\033[1;32m=== Tests completed ===\033[0m"

clean: ## Clean up build artifacts and Go cache
	@echo "\033[1;34m=== Cleaning build files ===\033[0m"
	@echo "  Removing build directory..."
	@rm -rf $(BUILD_DIR)
	@echo "  Cleaning Go cache..."
	@$(GO) clean
	@echo "\033[1;32m=== Clean completed ===\033[0m"

check-goose: ## Ensure goose migration tool is installed
	@command -v $(GOOSE) >/dev/null 2>&1 || { \
		echo "\033[1;31m=== Error: Goose tool not found ===\033[0m"; \
		echo "  Install with: \033[1;33mgo install github.com/pressly/goose/v3/cmd/goose@latest\033[0m"; \
		exit 1; \
	}

# Define a variable for goose DB URL (localhost for dev)
DB_URL_LOCAL =  $(DB_USER):$(DB_PASS)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)?parseTime=true

migration-create: check-goose ## Create a new migration (prompts for name)
	@echo "\033[1;34m=== Creating new migration ===\033[0m"
	@mkdir -p $(MIGRATION_DIR)
	@read -p "  Enter migration name: " name; \
	if [ -z "$$name" ]; then \
		echo "  \033[1;31mError: Migration name is required.\033[0m"; \
		exit 1; \
	fi; \
	$(GOOSE) -dir $(MIGRATION_DIR) create $$name sql

migration-up: check-goose ## Run all up migrations
	@echo "\033[1;34m=== Running migrations up ===\033[0m"
	@$(GOOSE) -dir $(MIGRATION_DIR) mysql "$(DB_URL_LOCAL)" up

migration-down: check-goose ## Rollback the last migration
	@echo "\033[1;34m=== Rolling back migration ===\033[0m"
	@$(GOOSE) -dir $(MIGRATION_DIR) mysql "$(DB_URL_LOCAL)" down

migration-status: check-goose ## Show the current migration status
	@echo "\033[1;34m=== Migration status ===\033[0m"
	@$(GOOSE) -dir $(MIGRATION_DIR) mysql "$(DB_URL_LOCAL)" status

migration-step-up: check-goose ## Step up N migrations
	@echo "\033[1;34m=== Stepping up migrations ===\033[0m"
	@read -p "Enter number of migrations to step up: " steps; \
	if [ -z "$$steps" ]; then \
		echo "Error: Number of steps is required."; \
		exit 1; \
	fi; \
	for i in $$(seq 1 $$steps); do \
		$(GOOSE) -dir $(MIGRATION_DIR) mysql "$(DB_URL_LOCAL)" up; \
	done

migration-step-down: check-goose ## Step down N migrations
	@echo "\033[1;34m=== Stepping down migrations ===\033[0m"
	@read -p "Enter number of migrations to step down: " steps; \
	if [ -z "$$steps" ]; then \
		echo "Error: Number of steps is required."; \
		exit 1; \
	fi; \
	for i in $$(seq 1 $$steps); do \
		$(GOOSE) -dir $(MIGRATION_DIR) mysql "$(DB_URL_LOCAL)" down; \
	done

migration-version: check-goose ## Print current DB version
	@echo "\033[1;34m=== Current DB Version ===\033[0m"
	@$(GOOSE) -dir $(MIGRATION_DIR) mysql "$(DB_URL_LOCAL)" version

migration-up-to: check-goose ## Migrate up to specific version
	@read -p "Enter version to migrate up to: " version; \
	if [ -z "$$version" ]; then \
		echo "\033[1;31mError: Migration version is required.\033[0m"; \
		exit 1; \
	fi; \
	$(GOOSE) -dir $(MIGRATION_DIR) mysql "$(DB_URL_LOCAL)" up-to $$version

migration-redo: check-goose ## Re-run the most recent migration
	@echo "\033[1;34m=== Re-running latest migration ===\033[0m"
	@$(GOOSE) -dir $(MIGRATION_DIR) mysql "$(DB_URL_LOCAL)" redo

migration-fix: check-goose ## Fix goose migration numbering
	@echo "\033[1;34m=== Fixing migration numbering ===\033[0m"
	@$(GOOSE) -dir $(MIGRATION_DIR) fix
	@echo "\033[1;32m=== Fix completed ===\033[0m"

migration-validate: check-goose ## Validate migration files for issues
	@echo "\033[1;34m=== Validating migration files ===\033[0m"
	@$(GOOSE) -dir $(MIGRATION_DIR) validate
	@echo "\033[1;32m=== Validation complete ===\033[0m"

migration-reset: check-goose ## Run full down and then up
	@echo "\033[1;34m=== Resetting migrations ===\033[0m"
	@$(GOOSE) -dir $(MIGRATION_DIR) mysql "$(DB_URL_LOCAL)" reset
	@$(GOOSE) -dir $(MIGRATION_DIR) mysql "$(DB_URL_LOCAL)" up
	@echo "\033[1;32m=== Reset completed successfully ===\033[0m"

bootstrap: ## Install development dependencies using script
	@echo "\033[1;34m=== Running bootstrap script ===\033[0m"
	@bash scripts/bootstrap.sh

docker: ## Run docker script to choose env and action (up, down, build, logs)
	@echo "\033[1;34m=== Running Docker script ===\033[0m"
	@bash scripts/docker.sh

ent-generate: ## Generate Ent schema code
	@mkdir -p ./ent/generated
	@go run entgo.io/ent/cmd/ent generate ./ent/schema --target ./ent/generated --storage sql --feature sql/upsert

ent-init: ## Create new Ent schema (prompts for name)
	@read -p "  Enter schema name: " schema; \
	if [ -z "$$schema" ]; then \
		echo "  \033[1;31mError: Schema name is required.\033[0m"; \
		exit 1; \
	fi; \
	go run entgo.io/ent/cmd/ent new $$schema

lint: ## Run GolangCI-Lint (excluding ent/ and docker/)
	@dirs=$$(find . -type f -name '*.go' \
		-not -path './docker/*' \
		-not -path './ent/*' \
		-exec dirname {} \; | sort -u); \
	golangci-lint run --config .golangci.yml $$dirs

pre-commit-run: ## Run all pre-commit hooks manually
	@pre-commit run --all-files

fmt: ## Format Go code (gci + goimports), excluding docker/ and ent/
	@bash -c 'find . \( -path ./docker -o -path ./ent \) -prune -o -name "*.go" -type f -print \
	| xargs gci write -s standard -s default -s "Prefix(github.com/ZethicTech/bank-VSync-backend)"'
	@bash -c 'FILES=$$(find . \( -path ./docker -o -path ./ent \) -prune -o -name "*.go" -type f -print); goimports -w $$FILES'

gosec-scan: ## Run gosec static analyzer
	@GO111MODULE=on gosec ./...

govulncheck-scan: ## Run govulncheck on all modules
	@$(GO) run golang.org/x/vuln/cmd/govulncheck@latest ./...

security-scan: gosec-scan govulncheck-scan ## Run both gosec and govulncheck

scaffold-module: ## Generate module skeleton with handlers/services/etc.
	@bash scripts/scaffold.sh

migrate: ## Interactive Docker migration runner (env-aware)
	@bash scripts/migrate.sh

seed: ## Run database seeder locally using Go
	@echo "\033[1;34m=== Running Seeder ===\033[0m"
	@DB_HOST=$(DB_HOST) DB_PORT=$(DB_PORT) go run cmd/seeder/main.go
	@echo "\033[1;32m=== Seeder execution completed ===\033[0m"
