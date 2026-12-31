.PHONY: help api tui refresh build test db-up db-down migrate-up migrate-down migrate-status migrate-create fmt vet lint lint-fix tidy clean

BINARY := bin/api
PKG := ./cmd/api

-include .env
export

MIGRATIONS_DIR ?= migrations
DATABASE_URL ?= postgres://plutus:plutus@localhost:5432/plutus?sslmode=disable
GOOSE_VERSION ?= v3.29.0
GOOSE_TAGS ?= no_mysql no_mssql no_azuresql no_clickhouse no_sqlite3 no_libsql no_vertica no_ydb
API_URL ?= http://localhost:8080
GOOSE ?= go run -tags "$(GOOSE_TAGS)" github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION)

help: 
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-8s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

server:
	go run $(PKG)

tui:
	go run ./cmd/tui

refresh: ## Force the running API to reload asset prices past the Redis cache
	@curl -fsS -X POST "$(API_URL)/symbols/refresh" > /dev/null && echo "asset prices refreshed on $(API_URL)"

build:
	go build -o $(BINARY) $(PKG)

test:
	go test ./...

db-up:
	docker compose up -d db redis

db-down:
	docker compose down

migrate-up:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

migrate-down:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down

migrate-status:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" status

migrate-create:
	@test -n "$(name)" || { echo "usage: make migrate-create name=<name>"; exit 1; }
	$(GOOSE) -dir $(MIGRATIONS_DIR) -s create $(name) sql

fmt:
	gofmt -w .

vet:
	go vet ./...

lint:
	golangci-lint run ./...

lint-fix:
	golangci-lint run --fix ./...

tidy:
	go mod tidy

clean:
	rm -rf bin
