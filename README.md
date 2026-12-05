# Recipes API

A small REST API for recipes and their ingredients, written in Go.
Storage is pluggable: SQLite (default), PostgreSQL, or in memory, picked at startup.

- HTTP: [chi](https://github.com/go-chi/chi)
- SQL: [sqlc](https://sqlc.dev) generates type-safe Go from plain `.sql` files
- Drivers: `modernc.org/sqlite` (pure Go, no cgo), `pgx/v5` for PostgreSQL
- Ids: UUID v7 (`github.com/google/uuid`), so they sort by creation time

## Requirements

- Go 1.27+
- Docker with Compose, only for PostgreSQL
- sqlc is not installed separately: `make sqlc` runs a pinned version (v1.31.1) through `go run`

## Quick start

```bash
make start          # SQLite, data in ./recipes.db
make start-memory   # in memory, data is lost on stop
make start-pg       # starts PostgreSQL in Docker, then the API on it
```

The API listens on `:8080`.

```bash
curl -X POST localhost:8080/api/v1/ingredients -d '{"name":"basil"}'
# {"id":"01a245af-f598-7b43-af91-f1e273cfd07c","name":"basil"}

curl -X POST localhost:8080/api/v1/recipes \
  -d '{"name":"pesto","ingredients":[{"ingredient_id":"01a245af-f598-7b43-af91-f1e273cfd07c","quantity":"1 bunch"}]}'
```

## Configuration

| Variable | Values | Default | Used by |
|---|---|---|---|
| `REPOSITORY` | `sqlite`, `pg`, `memory` | `sqlite` | the API; any other value stops it at startup |
| `DATABASE_URL` | PostgreSQL URL | none (required with `pg`) | the API |
| `TEST_DATABASE_URL` | PostgreSQL URL | none (PostgreSQL tests are skipped) | `go test` |

The make targets fill in `DATABASE_URL` for the Compose database
(`postgres://recipes:recipes@localhost:5432/recipes?sslmode=disable`).
Point them elsewhere with `make start-pg DATABASE_URL='postgres://...'`.
The SQLite file is always `recipes.db` in the working directory.

## API

All routes are under `/api/v1`. Bodies are JSON, at most 1 MB.

| Method | Path | Does | Success |
|---|---|---|---|
| `POST` | `/recipes` | Create a recipe | `201` with the recipe |
| `GET` | `/recipes` | List all recipes, oldest first | `200` |
| `GET` | `/recipes/{id}` | Get one recipe | `200` |
| `PUT` | `/recipes/{id}` | Replace name, description and ingredient list | `200` with the stored recipe |
| `DELETE` | `/recipes/{id}` | Delete a recipe and its ingredient links | `204` |
| `GET` | `/recipes/{id}/ingredients` | The recipe's ingredients with names and quantities | `200` |
| `POST` | `/ingredients` | Create an ingredient (`{"name": "..."}`) | `201` |
| `GET` | `/ingredients` | List all ingredients | `200` |

A recipe:

```json
{
  "id": "01a245af-f5a5-73fc-ae0a-84d7d577e475",
  "name": "pesto",
  "description": "",
  "ingredients": [{ "ingredient_id": "01a245af-f598-7b43-af91-f1e273cfd07c", "quantity": "1 bunch" }],
  "created_at": "2026-12-05T10:15:43.845521Z"
}
```

The server sets `id` and `created_at`; values sent by the client are ignored.
On update the id comes from the URL, and `created_at` never changes.

Rules: names are required (surrounding spaces are trimmed), ingredient names are unique,
every ingredient in a recipe must exist, and a recipe can't list the same ingredient twice.

Errors are `{"error": "..."}`:

| Status | When |
|---|---|
| `400` | invalid JSON, invalid `{id}`, or a broken rule above |
| `404` | the recipe doesn't exist |
| `500` | anything else; the client sees only `internal error`, the server logs the cause |

## Project layout

```
cmd/api/                  main.go (config, server, shutdown), api.go (routes and wiring)
internal/handler/         HTTP: decode JSON, call a service, map errors to status codes
internal/service/         use cases and rules that need a repository
internal/domain/          entities, validation, errors, repository interfaces (no I/O)
internal/repository/
  sqlite/ pg/ memory/     the three implementations of the domain interfaces
  pg/pgtest/              test helper: a fresh PostgreSQL schema per test
internal/store/
  sqlite/ pg/             per engine: schema/ (embedded schema.sql), queries/, db/ (generated)
```

Imports point inward: `handler` → `service` → `domain`, and the repositories implement
interfaces declared in `domain`. `domain` never imports the other layers.

## Tests

```bash
make test      # all tests; PostgreSQL tests are skipped
make test-pg   # starts PostgreSQL in Docker and runs everything
```

The HTTP and service tests run the same checks against all three repositories, so they
must behave the same. Each SQLite test uses a temporary file; each PostgreSQL test gets
its own schema, dropped afterwards.

## Working with SQL (sqlc)

The SQL lives in `internal/store/<engine>/schema/schema.sql` and `.../queries/*.sql`.
After changing either, regenerate the Go code:

```bash
make sqlc
```

Never edit `internal/store/*/db/`: it is overwritten on every run.
SQLite and PostgreSQL have separate files (`?` vs `$1` placeholders, `TEXT` vs `UUID` ids),
so a change usually has to be made in both, plus the matching repository in
`internal/repository/`.

### Checking PostgreSQL queries

```bash
make sqlc-vet       # fails if a query can't be prepared or its plan reads a whole table
make sqlc-explain   # prints the EXPLAIN plan of every query
```

Both run against a throwaway `recipes_vet` database, rebuilt from `schema.sql` each time.
The rules are in `sqlc.yml`. A query that reads a whole table on purpose opts out with a
comment, the reason on the line above:

```sql
-- name: GetAllIngredients :many
-- Lists every row on purpose, so the Seq Scan is expected.
-- @sqlc-vet-disable postgresql-no-seq-scan
SELECT * FROM ingredients;
```

Plans come from empty tables (EXPLAIN without ANALYZE), so treat them as an early warning,
not a benchmark. `make sqlc-explain` relies on the `debug` rule in `sqlc.yml`.
`SearchRecipesByName` is a deliberately slow example query that `sqlc-vet` flags; the API
doesn't use it.

## Database changes

There are no migrations. The schema uses `CREATE TABLE IF NOT EXISTS`, so changing a table
does not update an existing database. In development, reset it:

```bash
rm recipes.db                                   # SQLite
docker compose down -v && docker compose up -d  # PostgreSQL (deletes its data)
```
