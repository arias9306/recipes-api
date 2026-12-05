.PHONY: start start-sqlite start-memory start-pg db-up db-down test test-pg sqlc sqlc-vet sqlc-explain vet-db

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

# Throwaway recipes_vet database, rebuilt from schema.sql so it always matches.
vet-db: db-up
	docker compose exec -T postgres psql -q -U recipes -d recipes -c 'DROP DATABASE IF EXISTS recipes_vet' -c 'CREATE DATABASE recipes_vet'
	docker compose exec -T postgres psql -q -U recipes -d recipes_vet -v ON_ERROR_STOP=1 < internal/store/pg/schema/schema.sql

# Runs the sqlc vet rules in sqlc.yml (EXPLAIN on every Postgres query); fails on a violation.
sqlc-vet: vet-db
	$(SQLC) vet

# Prints the EXPLAIN plan of every Postgres query. Needs the `debug` rule in sqlc.yml, which
# makes vet run EXPLAIN on every query. The leading - keeps going if a rule fails, since the
# plans are what we want here.
sqlc-explain: vet-db
	-SQLCDEBUG=dumpexplain=1 $(SQLC) vet
