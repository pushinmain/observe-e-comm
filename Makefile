# GoTravel - Microservices Travel Booking System
# Makefile for deployment and management

.PHONY: help build up down logs clean test proto lint

# Default target
help: ## Show this help message
	@echo "GoTravel - Microservices Travel Booking System"
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Build all services
build: ## Build all Docker images
	@echo "Building all services..."
	docker-compose build

# Start all services
up: ## Start all services
	@echo "Starting GoTravel services..."
	docker-compose up -d
	@echo "Services started! Check status with 'make status'"

# Start with API Gateway
up-gateway: ## Start all services including API Gateway
	@echo "Starting GoTravel services with API Gateway..."
	docker-compose --profile gateway up -d
	@echo "Services started! Check status with 'make status'"

# Stop all services
down: ## Stop all services
	@echo "Stopping GoTravel services..."
	docker-compose down

# Stop and remove volumes
clean: ## Stop services and remove volumes (WARNING: This will delete all data)
	@echo "Stopping services and removing volumes..."
	docker-compose down -v
	docker system prune -f

# Show service logs
logs: ## Show logs for all services
	docker-compose logs -f

# Show logs for specific service
logs-auth: ## Show logs for auth service
	docker-compose logs -f auth-service

logs-ticket: ## Show logs for ticket service
	docker-compose logs -f ticket-service

logs-db: ## Show logs for databases
	docker-compose logs -f auth-db ticket-db

# Show service status
status: ## Show status of all services
	@echo "Service Status:"
	@echo "==============="
	docker-compose ps

# Health check
health: ## Check health of all services
	@echo "Health Check:"
	@echo "============="
	@echo "Auth Service:"
	@curl -s http://localhost:8080/health || echo "Auth service not responding"
	@echo -e "\nTicket Service:"
	@curl -s http://localhost:8081/health || echo "Ticket service not responding"
	@echo -e "\nAPI Gateway:"
	@curl -s http://localhost:8082/health || echo "API Gateway not responding"

# Generate protobuf files
proto: ## Generate protobuf files
	@echo "Generating protobuf files..."
	cd pkg/protos && make gen

# Run tests
test: ## Run tests for all services
	@echo "Running tests..."
	cd services/auth && go test ./...
	cd services/ticket && go test ./...

# Lint code
lint: ## Run linter on all services
	@echo "Running linter..."
	cd services/auth && golangci-lint run
	cd services/ticket && golangci-lint run

# Database operations
db-migrate-auth: ## Run auth database migrations
	@echo "Running auth database migrations..."
	docker-compose exec auth-db psql -U gotravel -d gotravel_auth -f /docker-entrypoint-initdb.d/001_init_users_table.up.sql

db-migrate-ticket: ## Run ticket database migrations
	@echo "Running ticket database migrations..."
	docker-compose exec ticket-db psql -U gotravel -d gotravel_tickets -f /docker-entrypoint-initdb.d/001_init_tickets_table.up.sql
	docker-compose exec ticket-db psql -U gotravel -d gotravel_tickets -f /docker-entrypoint-initdb.d/002_insert_mock_data.up.sql

# Development helpers
dev-setup: ## Setup development environment
	@echo "Setting up development environment..."
	@echo "1. Starting databases..."
	docker-compose up -d auth-db ticket-db
	@echo "2. Waiting for databases to be ready..."
	@sleep 10
	@echo "3. Running migrations..."
	$(MAKE) db-migrate-auth
	$(MAKE) db-migrate-ticket
	@echo "Development environment ready!"

# Quick start for beta testing
beta-start: ## Quick start for beta testing
	@echo "Starting GoTravel for beta testing..."
	$(MAKE) build
	$(MAKE) up
	@sleep 15
	$(MAKE) health
	@echo ""
	@echo "🎉 GoTravel is ready for beta testing!"
	@echo ""
	@echo "Service URLs:"
	@echo "  Auth Service:    http://localhost:8080"
	@echo "  Ticket Service:  http://localhost:8081"
	@echo "  API Gateway:     http://localhost:8082 (if enabled)"
	@echo ""
	@echo "Database URLs:"
	@echo "  Auth DB:         localhost:5432"
	@echo "  Ticket DB:       localhost:5433"
	@echo ""
	@echo "Use 'make logs' to see service logs"
	@echo "Use 'make status' to check service status"