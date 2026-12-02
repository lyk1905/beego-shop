APP_NAME := beego-shop
BIN_DIR := bin

.PHONY: help build run vet test test-race clean docker-build compose-up compose-down bootstrap

help:
	@echo "Available targets:"
	@echo "  make build         Build standalone binary into $(BIN_DIR)/$(APP_NAME)"
	@echo "  make run           Run storefront using environment configuration"
	@echo "  make vet           Run go vet ./..."
	@echo "  make test          Run go test ./..."
	@echo "  make test-race     Run go test -v -race ./..."
	@echo "  make docker-build  Build Docker image $(APP_NAME):latest"
	@echo "  make compose-up    Start Directus + $(APP_NAME) with Docker Compose"
	@echo "  make compose-down  Stop Docker Compose services"
	@echo "  make bootstrap     Initialize Directus collections and seed sample data"
	@echo "  make clean         Remove build artifacts"

build:
	@mkdir -p $(BIN_DIR)
	go build -trimpath -ldflags="-s -w" -o $(BIN_DIR)/$(APP_NAME) .

run:
	go run .

vet:
	go vet ./...

test:
	go test ./...

test-race:
	go test -v -race ./...

docker-build:
	docker build -t $(APP_NAME):latest .

compose-up:
	docker compose up -d --build

compose-down:
	docker compose down

bootstrap:
	./directus/bootstrap.sh

clean:
	rm -rf $(BIN_DIR) coverage.out coverage.html
