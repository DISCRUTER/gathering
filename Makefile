include .env
export

.PHONY: backend-fmt, backend-vet, backend-build, backend-run

# Backend commands
backend-fmt:
	@go -C backend fmt ./...

backend-vet: backend-fmt
	@go vet ./backend/...

backend-build: backend-vet
	@go build -o gathering ./backend/api

backend-run: backend-vet
	@go run ./backend/api


# Database Migrations
create-migration:
	@goose create $(ARGS) sql

migration-up:
	@goose up

migration-down:
	@goose down


# Docker commands
up:
	@docker compose up $(SERVICES)

down:
	@docker compose down

status:
	@docker compose status
