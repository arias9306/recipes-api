-- name: GetAllRecipes :many
-- Lists every row on purpose, so the Seq Scan is expected.
-- @sqlc-vet-disable postgresql-no-seq-scan
-- id breaks ties: UUID v7 ids sort in creation order.
SELECT * FROM recipes ORDER BY created_at, id;

-- name: GetRecipe :one
SELECT * FROM recipes WHERE id = $1;

-- name: CreateRecipe :exec
INSERT INTO recipes (id, name, description, created_at) VALUES ($1, $2, $3, $4);

-- name: UpdateRecipe :execrows
UPDATE recipes SET name = $2, description = $3 WHERE id = $1;

-- name: DeleteRecipe :execrows
DELETE FROM recipes WHERE id = $1;

-- name: GetRecipeIngredients :many
SELECT * FROM recipe_ingredients WHERE recipe_id = $1;

-- name: GetAllRecipeIngredients :many
-- Lists every row on purpose, so the Seq Scan is expected.
-- @sqlc-vet-disable postgresql-no-seq-scan
SELECT * FROM recipe_ingredients;

-- name: AddRecipeIngredient :exec
INSERT INTO recipe_ingredients (recipe_id, ingredient_id, quantity) VALUES ($1, $2, $3);

-- name: DeleteRecipeIngredients :exec
DELETE FROM recipe_ingredients WHERE recipe_id = $1;

-- name: GetRecipeIngredientDetails :many
-- sqlc.embed(ingredients) puts the whole ingredients row in the result as a db.Ingredient
-- field, instead of copying its columns one by one into the row struct.
SELECT sqlc.embed(ingredients), recipe_ingredients.quantity
FROM recipe_ingredients
JOIN ingredients ON ingredients.id = recipe_ingredients.ingredient_id
WHERE recipe_ingredients.recipe_id = $1;

-- name: SearchRecipesByName :many
-- Deliberately slow, to try `make sqlc-vet`: a pattern that starts with '%' can't use an
-- index, so Postgres reads every row (Seq Scan). The no-seq-scan rule should flag it.
SELECT * FROM recipes
WHERE name ILIKE '%' || sqlc.arg(query)::text || '%'
ORDER BY created_at, id;
