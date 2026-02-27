include .env
export

simple-parser-run:
	go run cmd/simpleParser/main.go

simple-parser-build:
	go build -o .bin/simpleParser  cmd/simpleParser/main.go

simple-parser-start:
	.bin/simpleParser

simple-parser-deploy:
	docker compose up --build

simple-parser-undeploy:
	docker compose down

postgres-deploy:
	docker compose up -d pg_service

postgres-undeploy:
	docker compose up -d pg_service

postgres-migrate-up:
	migrate -path migrations -database "postgres://${PG_USER_NAME}:${PG_USER_PASSWORD}@localhost:${PG_PORT}/${PG_DB}?sslmode=disable" up

postgres-migrate-down:
	migrate -path migrations -database "postgres://${PG_USER_NAME}:${PG_USER_PASSWORD}@localhost:${PG_PORT}/${PG_DB}?sslmode=disable" down
