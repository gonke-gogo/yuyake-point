-include .env
export

.PHONY: up down migrate run build vet test check

up: ## Start PostgreSQL (docker-compose)
	docker compose up -d

down: ## Stop PostgreSQL
	docker compose down

migrate: ## Apply migrations/0001_init.sql via psql
	psql "$(DATABASE_URL)" -f migrations/0001_init.sql

run: ## Run the API server
	go run ./cmd/api

build:
	go build ./...

vet:
	go vet ./...

test:
	go test ./...

check: build vet test
