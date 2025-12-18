.PHONY: help build run test clean docker-build docker-run swagger

# Variables
BINARY_NAME=mercadosur-api
DOCKER_IMAGE=mercadosur-api:latest
GO=go
GOFLAGS=-v

help: ## Muestra esta ayuda
	@echo "Uso: make [target]"
	@echo ""
	@echo "Targets disponibles:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Construye la aplicación
	@echo "Building $(BINARY_NAME)..."
	$(GO) build $(GOFLAGS) -o $(BINARY_NAME) ./cmd/api-server

run: ## Ejecuta la aplicación
	@echo "Running $(BINARY_NAME)..."
	./$(BINARY_NAME)

dev: ## Ejecuta en modo desarrollo con hot reload (requiere air)
	@echo "Running in development mode..."
	air -c .air.toml

test: ## Ejecuta los tests
	@echo "Running tests..."
	$(GO) test $(GOFLAGS) ./...

test-coverage: ## Ejecuta tests con cobertura
	@echo "Running tests with coverage..."
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-unit: ## Ejecuta solo tests unitarios
	@echo "Running unit tests..."
	$(GO) test $(GOFLAGS) -short ./...

test-integration: ## Ejecuta tests de integración
	@echo "Running integration tests..."
	$(GO) test $(GOFLAGS) -run Integration ./...

lint: ## Ejecuta el linter
	@echo "Running linter..."
	golangci-lint run

fmt: ## Formatea el código
	@echo "Formatting code..."
	$(GO) fmt ./...

vet: ## Ejecuta go vet
	@echo "Running go vet..."
	$(GO) vet ./...

clean: ## Limpia los archivos generados
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html
	rm -rf dist/

deps: ## Descarga las dependencias
	@echo "Downloading dependencies..."
	$(GO) mod download

deps-update: ## Actualiza las dependencias
	@echo "Updating dependencies..."
	$(GO) mod tidy
	$(GO) mod verify

swagger: ## Genera la documentación Swagger
	@echo "Generating Swagger docs..."
	swag init -g cmd/api-server/main.go -o docs

docker-build: ## Construye la imagen Docker
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

docker-run: ## Ejecuta el contenedor Docker
	@echo "Running Docker container..."
	docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE)

docker-compose-up: ## Levanta el entorno con Docker Compose
	@echo "Starting Docker Compose..."
	docker-compose up -d

docker-compose-down: ## Detiene el entorno de Docker Compose
	@echo "Stopping Docker Compose..."
	docker-compose down

db-migrate: ## Ejecuta migraciones de base de datos (requiere herramienta de migración)
	@echo "Running database migrations..."
	# Aquí iría el comando para ejecutar migraciones

security-scan: ## Ejecuta análisis de seguridad
	@echo "Running security scan..."
	gosec ./...

benchmark: ## Ejecuta benchmarks
	@echo "Running benchmarks..."
	$(GO) test -bench=. -benchmem ./...

install-tools: ## Instala herramientas de desarrollo
	@echo "Installing development tools..."
	$(GO) install github.com/cosmtrek/air@latest
	$(GO) install github.com/swaggo/swag/cmd/swag@latest
	$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	$(GO) install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest

all: deps fmt vet lint test build ## Ejecuta todas las tareas de CI