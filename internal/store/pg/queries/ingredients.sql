-- name: GetAllIngredients :many
-- Lists every row on purpose, so the Seq Scan is expected.
-- @sqlc-vet-disable postgresql-no-seq-scan
SELECT * FROM ingredients;

-- name: GetIngredient :one
SELECT * FROM ingredients WHERE id = $1;

-- name: CreateIngredient :exec
INSERT INTO ingredients (id, name) VALUES ($1, $2);
