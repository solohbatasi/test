GOOSE_VERSION ?= v3.24.3
SQLC_VERSION ?= v1.29.0
GOLANGCI_LINT_VERSION ?= v2.1.6
MIGRATION_NAME ?= change

.PHONY: run build test vet lint fmt migration-create migration-up migration-down sqlc-generate

run:
	go run ./cmd/api

build:
	go build ./cmd/api

test:
	go test -race ./...

vet:
	go vet ./...

lint:
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run

fmt:
	gofmt -w ./cmd ./internal

migration-create:
	go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION) -dir migrations create $(MIGRATION_NAME) sql

migration-up:
	go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION) -dir migrations postgres "$(DATABASE_URL)" up

migration-down:
	go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION) -dir migrations postgres "$(DATABASE_URL)" down

sqlc-generate:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION) generate
