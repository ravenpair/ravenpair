.PHONY: build run test lint migrate-up migrate-down gen-proto docker-up docker-down clean

# Binary output
BIN := bin/ravenpair
MAIN := ./cmd/ravenpair

# Migration settings
MIGRATE := migrate
DB_URL ?= postgres://ravenpair:secret@localhost:5432/ravenpair?sslmode=disable
MIGRATIONS_DIR := migrations

build:
	@echo "Building..."
	@mkdir -p bin
	go build -ldflags="-s -w" -o $(BIN) $(MAIN)

run: build
	$(BIN) serve --config config/config.yaml

test:
	go test ./... -race -count=1

lint:
	golangci-lint run ./...

migrate-up:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(DB_URL)" up

migrate-down:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(DB_URL)" down 1

migrate-reset:
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(DB_URL)" drop -f
	$(MIGRATE) -path $(MIGRATIONS_DIR) -database "$(DB_URL)" up

gen-proto:
	./scripts/gen-proto.sh

docker-up:
	docker compose -f docker/docker-compose.yml up -d

docker-down:
	docker compose -f docker/docker-compose.yml down

docker-logs:
	docker compose -f docker/docker-compose.yml logs -f

clean:
	rm -rf bin/
	rm -rf api/gen/

config-init:
	$(BIN) config init

tidy:
	go mod tidy

.DEFAULT_GOAL := build
