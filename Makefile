.PHONY: dev up down migrate-new migrate-up migrate-down sqlc gen tidy run

# up:
# 	docker compose up -d

# down:
# 	docker compose down -v

migrate-new:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir ./migrations create $(name) sql

migrate-up:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir ./migrations postgres "$$DB_DSN" up

migrate-down:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir ./migrations postgres "$$DB_DSN" down

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate

gen: sqlc

tidy:
	go mod tidy

DEV_ENV = .env

run:
# 	APP_ENV=dev HTTP_ADDR=:8080 DB_HOST=localhost DB_PORT=5432 DB_NAME=app DB_USER=app DB_PASS=secret DB_SSLMODE=disable DB_MAX_CONNS=10 DB_MAX_IDLE_CONNS=5 DB_MAX_CONN_LIFETIME=30m 
	go run ./cmd/api
