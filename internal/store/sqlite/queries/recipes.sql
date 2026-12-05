-- name: GetAllRecipes :many
-- id breaks ties: UUID v7 ids sort in creation order.
SELECT * FROM recipes ORDER BY created_at, id;

-- name: GetRecipe :one
SELECT * FROM recipes WHERE id = ?;

-- name: CreateRecipe :exec
INSERT INTO recipes (id, name, description, created_at) VALUES (?, ?, ?, ?);

-- name: UpdateRecipe :execrows
UPDATE recipes SET name = ?, description = ? WHERE id = ?;

-- name: DeleteRecipe :execrows
DELETE FROM recipes WHERE id = ?;

-- name: GetRecipeIngredients :many
SELECT * FROM recipe_ingredients WHERE recipe_id = ?;

-- name: GetAllRecipeIngredients :many
SELECT * FROM recipe_ingredients;

-- name: AddRecipeIngredient :exec
INSERT INTO recipe_ingredients (recipe_id, ingredient_id, quantity) VALUES (?, ?, ?);

-- name: DeleteRecipeIngredients :exec
DELETE FROM recipe_ingredients WHERE recipe_id = ?;

-- name: GetRecipeIngredientDetails :many
-- sqlc.embed(ingredients) puts the whole ingredients row in the result as a db.Ingredient
-- field, instead of copying its columns one by one into the row struct.
SELECT sqlc.embed(ingredients), recipe_ingredients.quantity
FROM recipe_ingredients
JOIN ingredients ON ingredients.id = recipe_ingredients.ingredient_id
WHERE recipe_ingredients.recipe_id = ?;
