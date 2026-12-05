-- SQLite does not enforce foreign keys unless each connection runs: PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS ingredients (
    id   TEXT PRIMARY KEY,               -- UUID string
    name TEXT NOT NULL UNIQUE CHECK (trim(name) <> '')
);

CREATE TABLE IF NOT EXISTS recipes (
    id          TEXT PRIMARY KEY,        -- UUID string
    name        TEXT NOT NULL CHECK (trim(name) <> ''),
    description TEXT NOT NULL DEFAULT '',
    -- Set by the app. DATETIME makes sqlc use time.Time; the driver stores it as text, which
    -- sorts in time order only because the service always writes UTC.
    created_at  DATETIME NOT NULL
);

-- Many-to-many between recipes and ingredients, with the quantity used.
CREATE TABLE IF NOT EXISTS recipe_ingredients (
    recipe_id     TEXT NOT NULL REFERENCES recipes (id) ON DELETE CASCADE,
    ingredient_id TEXT NOT NULL REFERENCES ingredients (id) ON DELETE RESTRICT,
    quantity      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (recipe_id, ingredient_id)
);

CREATE INDEX IF NOT EXISTS idx_recipe_ingredients_ingredient_id ON recipe_ingredients (ingredient_id);
