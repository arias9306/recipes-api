.PHONY: start start-sqlite start-memory start-pg db-up db-down test test-pg sqlc

SQLC := go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1

# Matches docker-compose.yml; override with: make start-pg DATABASE_URL=...
DATABASE_URL ?= postgres://recipes:recipes@localhost:5432/recipes?sslmode=disable

start: start-sqlite

start-sqlite:
	REPOSITORY=sqlite go run ./cmd/api

start-memory:
	REPOSITORY=memory go run ./cmd/api

start-pg: db-up
	REPOSITORY=pg DATABASE_URL='$(DATABASE_URL)' go run ./cmd/api

# Starts the compose Postgres and waits until it accepts connections.
db-up:
	docker compose up -d --wait

db-down:
	docker compose down

# Postgres tests are skipped here; test-pg runs them too.
test:
	go test ./...

test-pg: db-up
	TEST_DATABASE_URL='$(DATABASE_URL)' go test ./...

sqlc:
	$(SQLC) generate
