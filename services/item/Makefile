# Database configuration
DB_URL=postgresql://postgres:postgres@localhost:5433/ticket_db?sslmode=disable

run:
	go run cmd/ticket/main.go --config=./config/local.yaml
	
run-ticketdb:
	docker run --name ticket-db -p 5433:5432 -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -d postgres:15-alpine

create-ticketdb:
	docker exec -it ticket-db createdb --username=postgres --owner=postgres ticket_db

drop-ticketdb:
	docker exec -it ticket-db dropdb --username=postgres ticket_db

migrateup:
	migrate -path ./internal/db/migrations -database "$(DB_URL)" -verbose up

migratedown:
	migrate -path ./internal/db/migrations -database "$(DB_URL)" -verbose down   

migrate-force:
	migrate -path ./internal/db/migrations -database "$(DB_URL)" -verbose force 1

reset-sequence:
	@echo "Resetting ticket ID sequence to start from 1..."
	@docker exec -it ticket-db psql -U postgres -d ticket_db -c "ALTER SEQUENCE tickets_id_seq RESTART WITH 1;" 

gopsql: 
	docker exec -it ticket-db psql -U postgres -d ticket_db

docker-build:
	docker build -t ticket-service:latest .

docker-run:
	docker run -p 8081:8081 --env-file .env ticket-service:latest

.PHONY: run run-ticketdb create-ticketdb drop-ticketdb migrateup migratedown gopsql docker-build docker-run