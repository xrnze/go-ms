.PHONY: help up up-single down down-single build build-single test benchmark benchmark-single clean

help:
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:' Makefile | grep -v 'help' | sed 's/:.*//' | xargs -I {} echo "  make {}"

up:
	docker compose up --build -d

up-single:
	docker compose -f docker-compose.single.yml up --build -d

down:
	docker compose down

down-single:
	docker compose -f docker-compose.single.yml down

build:
	docker compose build

build-single:
	docker compose -f docker-compose.single.yml build

test:
	cd app && go test ./...

benchmark:
	cd benchmarks && BASE_URL=http://localhost:8080 ./run-benchmark.sh

clean:
	docker compose down -v
	docker compose -f docker-compose.single.yml down -v
