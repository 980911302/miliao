ROOT_DIR    = $(shell pwd)
NAMESPACE   = "default"
DEPLOY_NAME = "miliao-server"
DOCKER_NAME = "miliao-server"

include ./hack/hack-cli.mk
include ./hack/hack.mk

ENV_FILE := ../deploy/.env

.PHONY: gen
gen:
	@gf gen ctrl
	@gf gen service

.PHONY: gen-dao
gen-dao:
	@set -a; [ -f $(ENV_FILE) ] && . $(ENV_FILE); set +a; \
	gf gen dao -l "pgsql:$${POSTGRES_USER}:$${POSTGRES_PASSWORD}@tcp(127.0.0.1:$${POSTGRES_PORT:-5432})/$${POSTGRES_DB}"

.PHONY: migrate-up
migrate-up:
	@set -a; [ -f $(ENV_FILE) ] && . $(ENV_FILE); set +a; \
	GOOSE_DRIVER=postgres GOOSE_DBSTRING="postgres://$${POSTGRES_USER}:$${POSTGRES_PASSWORD}@127.0.0.1:$${POSTGRES_PORT:-5432}/$${POSTGRES_DB}?sslmode=disable" goose -dir migrations up

.PHONY: migrate-down
migrate-down:
	@set -a; [ -f $(ENV_FILE) ] && . $(ENV_FILE); set +a; \
	GOOSE_DRIVER=postgres GOOSE_DBSTRING="postgres://$${POSTGRES_USER}:$${POSTGRES_PASSWORD}@127.0.0.1:$${POSTGRES_PORT:-5432}/$${POSTGRES_DB}?sslmode=disable" goose -dir migrations down

.PHONY: openapi
openapi:
	@go run . openapi -out ../contracts/openapi.json

.PHONY: lint
lint:
	@golangci-lint run ./...

.PHONY: test
test:
	@go test -race ./...

.PHONY: check
check: gen lint test
	@go build ./...
