.PHONY: help swagger swag-install build test run docker-up docker-down tidy

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

swag-install: ## Install swag CLI
	go install github.com/swaggo/swag/cmd/swag@latest

swagger: ## Regenerate Swagger docs from annotations
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

tidy: ## Download and tidy dependencies
	go mod tidy	

build: ## Build binary to bin/server
	mkdir -p bin
	go build -ldflags="-w -s" -o bin/server ./cmd/api/main.go

test: ## Run all unit tests with coverage
	go test ./domain/... ./usecase/... ./adapter/... -v -cover -count=1

test-cover: ## Run tests and open HTML coverage report
	go test ./domain/... ./usecase/... ./adapter/... -coverprofile=coverage.out -count=1
	go tool cover -html=coverage.out

run: ## Run server locally (requires PostgreSQL running)
	go run ./cmd/api/main.go

docker-up: ## Start full stack with Docker Compose
	docker-compose up --build

docker-down: ## Stop and remove containers + volumes
	docker-compose down -v

lint: ## Run go vet
	go vet ./...
