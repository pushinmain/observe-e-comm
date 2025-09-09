DB_URL=postgresql://postgres:postgres@localhost:5432/users?sslmode=disable

run:
	go run cmd/auth/main.go --config=./config/local.yaml
	
run-userdb:
	docker run --name users-db -p 5432:5432 -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -d postgres:15-alpine

create-userdb:
	docker exec -it users-db createdb --username=postgres --owner=postgres users

drop-userdb:
	docker exec -it users-db dropdb --username=postgres users

migrateup:
	migrate -path ./db/migrations -database "$(DB_URL)" -verbose up

migratedown:
	migrate -path ./db/migrations -database "$(DB_URL)" -verbose down 

gopsql: 
	docker exec -it users-db psql -U postgres -d users

.PHONY: run-userdb create-userdb drop-userdb migrateup migratedown gopsql