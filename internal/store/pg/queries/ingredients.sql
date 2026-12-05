-- name: GetAllIngredients :many
SELECT * FROM ingredients;

-- name: GetIngredient :one
SELECT * FROM ingredients WHERE id = $1;

-- name: CreateIngredient :exec
INSERT INTO ingredients (id, name) VALUES ($1, $2);
