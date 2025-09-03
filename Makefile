.PHONY: help build run test clean docker-up docker-down

# Colores para output
GREEN=\033[0;32m
YELLOW=\033[1;33m
NC=\033[0m # No Color

help: ## Mostrar ayuda
	@echo "$(GREEN)Comandos disponibles:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-15s$(NC) %s\n", $$1, $$2}'

setup: ## Setup inicial del proyecto
	@echo "$(GREEN)🚀 Setting up project...$(NC)"
	cp .env.example .env
	go mod tidy
	@echo "$(GREEN)✅ Project setup complete$(NC)"

build: ## Build todos los servicios
	@echo "$(GREEN)🔨 Building services...$(NC)"
	go build -o bin/hotelsvc ./cmd/hotelsvc
	go build -o bin/cataloggql ./cmd/cataloggql
	@echo "$(GREEN)✅ Build complete$(NC)"

run-hotel: ## Ejecutar servicio hotel
	@echo "$(GREEN)🚀 Starting hotel service...$(NC)"
	go run ./cmd/hotelsvc

run-catalog: ## Ejecutar servicio catalog
	@echo "$(GREEN)🚀 Starting catalog service...$(NC)"
	go run ./cmd/cataloggql

test: ## Ejecutar tests
	@echo "$(GREEN)🧪 Running tests...$(NC)"
	go test -v ./...

test-coverage: ## Tests con coverage
	@echo "$(GREEN)🧪 Running tests with coverage...$(NC)"
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)📊 Coverage report: coverage.html$(NC)"

docker-up: ## Levantar con Docker Compose
	@echo "$(GREEN)🐳 Starting Docker services...$(NC)"
	docker-compose up -d --build
	@echo "$(GREEN)✅ Services running:$(NC)"
	@echo "  - PostgreSQL: localhost:5432"
	@echo "  - Redis: localhost:6379"  
	@echo "  - Hotel Service: http://localhost:8080"
	@echo "  - Catalog Service: http://localhost:8081"

docker-down: ## Bajar servicios Docker
	@echo "$(GREEN)🐳 Stopping Docker services...$(NC)"
	docker-compose down

docker-logs: ## Ver logs de Docker
	docker-compose logs -f

clean: ## Limpiar binarios
	@echo "$(GREEN)🧹 Cleaning...$(NC)"
	rm -rf bin/
	docker-compose down --volumes --rmi local
	@echo "$(GREEN)✅ Clean complete$(NC)"

mod-tidy: ## Limpiar módulos Go
	go mod tidy
	go mod verify