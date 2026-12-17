-include .env
export
APP := ./cmd/api
MIGRATIONS := migrations
GOOSE_DRIVER := postgres
GOOSE_DBSTRING :=  host=$(DB_HOST) port=$(DB_PORT) user=$(DB_USERNAME) password=$(DB_PASSWORD) dbname=$(DB_NAME) sslmode=$(DB_SSLMODE)

run:
	go run $(APP)

build:
	go build -o bin/api $(APP)

test:
	go test -p 1 ./...

vet:
	go vet ./...

tidy:
	go mod tidy

up:
	docker compose up -d --build

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

migrate-status:
	goose -dir $(MIGRATIONS) status

migrate-up:
	goose -dir $(MIGRATIONS) up

migrate-down:
	goose -dir $(MIGRATIONS) down

migrate-create:
	@test -n "$(name)" || (echo "usage: make migrate-create name=xxx" && exit 1)
	goose -s -dir $(MIGRATIONS) create $(name) sql

lint:
	golangci-lint run ./...

docker-build:
	docker build -t booking-api:dev .

swag:
	swag fmt
	swag init -g cmd/api/main.go -o docs

.PHONY: run build test vet tidy up db-up db-down migrate-status migrate-up migrate-down migrate-create lint docker-build swag
