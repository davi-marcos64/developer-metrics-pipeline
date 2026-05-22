.PHONY: up down logs seed test build

up:
	docker compose up --build

down:
	docker compose down -v

logs:
	docker compose logs -f processor aggregator localstack

seed:
	bash scripts/seed.sh

test:
	cd services/processor && go test ./...
	cd services/aggregator && go test ./...

build:
	cd services/processor && go build ./cmd
	cd services/aggregator && go build ./cmd
