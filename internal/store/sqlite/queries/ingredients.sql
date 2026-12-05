-- name: GetAllIngredients :many
SELECT * FROM ingredients;

-- name: GetIngredient :one
SELECT * FROM ingredients WHERE id = ?;

-- name: CreateIngredient :exec
INSERT INTO ingredients (id, name) VALUES (?, ?);
