.PHONY: build test vet dev migrate db-up db-down compose-up compose-down

build:
	go build -o bin/dalibra-api ./cmd/api

test:
	go test ./...

vet:
	go vet ./...

dev:
	go run ./cmd/api

migrate:
	go run ./cmd/migrate

db-up:
	docker compose up -d mariadb

db-down:
	docker compose down

compose-up:
	docker compose up -d --build

compose-down:
	docker compose down
