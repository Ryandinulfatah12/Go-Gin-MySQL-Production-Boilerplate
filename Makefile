APP_NAME ?= gin-mysql-api
CMD_API := ./cmd/api
CMD_SEED := ./cmd/seed
DIST_DIR := dist

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
BUILD_TIME ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

DB_USER ?= root
DB_PASSWORD ?= root
DB_HOST ?= 127.0.0.1
DB_PORT ?= 3306
DB_NAME ?= app_db
MIGRATION_DIR := db/migrations
MIGRATE_DSN := mysql://$(DB_USER):$(DB_PASSWORD)@tcp($(DB_HOST):$(DB_PORT))/$(DB_NAME)?multiStatements=true

LDFLAGS := -s -w -X 'main.Version=$(VERSION)' -X 'main.Commit=$(COMMIT)' -X 'main.BuildTime=$(BUILD_TIME)'

.PHONY: help
help:
	@echo "Available commands:"
	@echo "  make run"
	@echo "  make test"
	@echo "  make lint"
	@echo "  make fmt"
	@echo "  make tidy"
	@echo "  make migrate-create name=create_users_table"
	@echo "  make migrate-up"
	@echo "  make migrate-down"
	@echo "  make migrate-force version=1"
	@echo "  make seed"
	@echo "  make build-linux"
	@echo "  make build-windows"
	@echo "  make build-all"
	@echo "  make docker-build"

.PHONY: run
run:
	go run $(CMD_API)

.PHONY: test
test:
	go test -race -cover ./...

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: fmt
fmt:
	gofumpt -w .

.PHONY: tidy
tidy:
	go mod tidy

.PHONY: migrate-create
migrate-create:
	@if [ -z "$(name)" ]; then echo "usage: make migrate-create name=create_users_table"; exit 1; fi
	migrate create -ext sql -dir $(MIGRATION_DIR) -seq $(name)

.PHONY: migrate-up
migrate-up:
	migrate -path $(MIGRATION_DIR) -database "$(MIGRATE_DSN)" up

.PHONY: migrate-down
migrate-down:
	migrate -path $(MIGRATION_DIR) -database "$(MIGRATE_DSN)" down 1

.PHONY: migrate-force
migrate-force:
	@if [ -z "$(version)" ]; then echo "usage: make migrate-force version=1"; exit 1; fi
	migrate -path $(MIGRATION_DIR) -database "$(MIGRATE_DSN)" force $(version)

.PHONY: seed
seed:
	go run $(CMD_SEED)

.PHONY: build-linux
build-linux:
	mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-linux-amd64 $(CMD_API)

.PHONY: build-windows
build-windows:
	mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe $(CMD_API)

.PHONY: build-all
build-all: build-linux build-windows

.PHONY: docker-build
docker-build:
	docker build -t $(APP_NAME):$(VERSION) .

