# Hanichi — common tasks. Run `make help`.
SHELL := /bin/bash
export CGO_ENABLED := 0

SQLC_IMAGE := sqlc/sqlc:1.31.1
DEV_COMPOSE := docker compose -f deploy/docker-compose.dev.yml
PROD_COMPOSE := docker compose -f deploy/docker-compose.yml --env-file .env

.PHONY: help setup gen gen-go gen-sql gen-web db-up db-down dev dev-backend dev-worker dev-frontend fonts check test up down logs

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[1m%-14s\033[0m %s\n", $$1, $$2}'

setup: ## Install deps and git hooks (gitleaks pre-commit)
	git config core.hooksPath .githooks
	cd frontend && pnpm install
	cd backend && go mod download
	@test -f .env || (cp .env.example .env && echo "created .env from .env.example")

gen: gen-sql gen-go gen-web ## Regenerate all code from api/openapi.yaml and SQL

gen-go: ## Go server from api/openapi.yaml (oapi-codegen)
	cd backend && go generate ./internal/api/

gen-sql: ## Go DB layer from SQL (sqlc, via Docker)
	docker run --rm -v "$(CURDIR)/backend":/src -w /src $(SQLC_IMAGE) generate

gen-web: ## Frontend client from api/openapi.yaml (orval)
	cd frontend && pnpm gen

db-up: ## Start the dev Postgres
	$(DEV_COMPOSE) up -d --wait

db-down: ## Stop the dev Postgres
	$(DEV_COMPOSE) down

dev: db-up ## Run backend + worker + frontend locally (http://localhost:5173)
	$(MAKE) -j3 dev-backend dev-worker dev-frontend

dev-backend:
	set -a; source .env; set +a; cd backend && go run ./cmd/server

# Background jobs: source ingestion (needs pdftotext for PDFs: brew install poppler), project titles and the level test.
dev-worker:
	set -a; source .env; set +a; cd backend && go run ./cmd/worker

dev-frontend:
	cd frontend && pnpm dev

fonts: ## Copy licensed Pelak fonts for local dev (PELAK_FONT_DIR in .env)
	@set -a; source .env; set +a; \
	test -n "$$PELAK_FONT_DIR" || (echo "set PELAK_FONT_DIR in .env" && exit 1); \
	mkdir -p frontend/public/webfont/pelak && cp "$$PELAK_FONT_DIR"/PelakFA-*.ttf frontend/public/webfont/pelak/ && \
	echo "copied Pelak fonts (git-ignored)"; \
	if [ -n "$$LICENSED_FONTS_DIR" ]; then mkdir -p frontend/public/webfont/licensed && \
	cp -R "$$LICENSED_FONTS_DIR"/. frontend/public/webfont/licensed/ && rm -rf frontend/public/webfont/licensed/pelak && \
	echo "copied licensed fonts (git-ignored)"; fi

test: ## Run backend tests
	cd backend && go test ./...

check: ## Lint, typecheck, test, and verify generated code is up to date
	cd backend && go vet ./... && go test ./...
	cd frontend && pnpm check
	$(MAKE) gen
	git diff --exit-code -- backend/internal/api backend/internal/db/sqlc frontend/app/modules/API/Proxy \
		|| (echo "generated code is stale: run make gen and commit" && exit 1)

up: ## Build and start the self-hosted stack
	$(PROD_COMPOSE) up -d --build

down: ## Stop the self-hosted stack
	$(PROD_COMPOSE) down

logs: ## Follow stack logs
	$(PROD_COMPOSE) logs -f
