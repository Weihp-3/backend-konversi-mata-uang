.PHONY: help fmt vet lint test test-race swag build run docker-build docker-up docker-down clean

BINARY := bin/server
IMAGE := backend-konversi-mata-uang

help:
	@echo "Target: fmt vet lint test test-race swag build run docker-build docker-up docker-down clean"

fmt:
	gofmt -w cmd internal docs

vet:
	go vet ./...

lint:
	golangci-lint run ./...

test:
	go test ./...

test-race:
	go test -race ./...

swag:
	go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g cmd/server/main.go -o docs --parseDependency --parseInternal --parseDepth 2

build:
	go build -o $(BINARY) ./cmd/server

run:
	go run ./cmd/server

docker-build:
	docker build -t $(IMAGE):local .

docker-up:
	docker compose -f deployments/docker-compose.yml up -d --build

docker-down:
	docker compose -f deployments/docker-compose.yml down

clean:
	go clean
	rm -rf bin coverage.out
