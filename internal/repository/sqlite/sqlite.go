// Package sqlite implements the domain repositories on SQLite.
// It is an adapter: it calls the sqlc-generated methods in internal/store/sqlite/db and
// maps those row types to domain types.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/arias9306/recipes-api/internal/domain"
	"github.com/arias9306/recipes-api/internal/store/sqlite/db"
	"github.com/arias9306/recipes-api/internal/store/sqlite/schema"
)

// Open opens (or creates) the database file and makes sure the tables exist.
func Open(path string) (*sql.DB, error) {
	// foreign_keys must be set per connection; putting it in the DSN applies it to every pooled one.
	conn, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	if _, err := conn.Exec(schema.SQL); err != nil {
		conn.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	return conn, nil
}

// mapErr turns SQLite errors into domain errors so services never see driver details.
func mapErr(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	var se *sqlite.Error
	if errors.As(err, &se) && se.Code()&0xff == sqlite3.SQLITE_CONSTRAINT {
		// Fixed message: the driver's text would show table and column names to clients.
		return fmt.Errorf("%w: conflicts with existing data", domain.ErrInvalid)
	}
	return err
}

// ---- Recipes ----

type RecipeRepository struct {
	conn *sql.DB
	q    *db.Queries
}

func NewRecipeRepository(conn *sql.DB) *RecipeRepository {
	return &RecipeRepository{conn: conn, q: db.New(conn)}
}

// inTx runs fn in a transaction so a recipe and its ingredient rows are saved together or not at all.
func (r *RecipeRepository) inTx(ctx context.Context, fn func(q *db.Queries) error) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op after Commit
	if err := fn(r.q.WithTx(tx)); err != nil {
		return mapErr(err)
	}
	return tx.Commit()
}

func addIngredients(ctx context.Context, q *db.Queries, rec domain.Recipe) error {
	for _, ri := range rec.Ingredients {
		err := q.AddRecipeIngredient(ctx, db.AddRecipeIngredientParams{
			RecipeID:     rec.ID,
			IngredientID: ri.IngredientID,
			Quantity:     ri.Quantity,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *RecipeRepository) Create(ctx context.Context, rec domain.Recipe) error {
	return r.inTx(ctx, func(q *db.Queries) error {
		err := q.CreateRecipe(ctx, db.CreateRecipeParams{ID: rec.ID, Name: rec.Name, Description: rec.Description, CreatedAt: rec.CreatedAt})
		if err != nil {
			return err
		}
		return addIngredients(ctx, q, rec)
	})
}

func (r *RecipeRepository) Update(ctx context.Context, rec domain.Recipe) error {
	return r.inTx(ctx, func(q *db.Queries) error {
		n, err := q.UpdateRecipe(ctx, db.UpdateRecipeParams{ID: rec.ID, Name: rec.Name, Description: rec.Description})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.ErrNotFound
		}
		// Replace the ingredient list wholesale: simpler than diffing, and it is one aggregate.
		if err := q.DeleteRecipeIngredients(ctx, rec.ID); err != nil {
			return err
		}
		return addIngredients(ctx, q, rec)
	})
}

func (r *RecipeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	n, err := r.q.DeleteRecipe(ctx, id) // recipe_ingredients rows go via ON DELETE CASCADE
	if err != nil {
		return mapErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *RecipeRepository) Get(ctx context.Context, id uuid.UUID) (domain.Recipe, error) {
	row, err := r.q.GetRecipe(ctx, id)
	if err != nil {
		return domain.Recipe{}, mapErr(err)
	}
	links, err := r.q.GetRecipeIngredients(ctx, id)
	if err != nil {
		return domain.Recipe{}, mapErr(err)
	}
	return toRecipe(row, links), nil
}

func (r *RecipeRepository) List(ctx context.Context) ([]domain.Recipe, error) {
	rows, err := r.q.GetAllRecipes(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	// One query for all links instead of one per recipe (avoids N+1).
	links, err := r.q.GetAllRecipeIngredients(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	byRecipe := make(map[uuid.UUID][]db.RecipeIngredient)
	for _, l := range links {
		byRecipe[l.RecipeID] = append(byRecipe[l.RecipeID], l)
	}
	out := make([]domain.Recipe, 0, len(rows))
	for _, row := range rows {
		out = append(out, toRecipe(row, byRecipe[row.ID]))
	}
	return out, nil
}

func (r *RecipeRepository) Ingredients(ctx context.Context, id uuid.UUID) ([]domain.RecipeIngredientDetail, error) {
	rows, err := r.q.GetRecipeIngredientDetails(ctx, id)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.RecipeIngredientDetail, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.RecipeIngredientDetail{ID: row.Ingredient.ID, Name: row.Ingredient.Name, Quantity: row.Quantity})
	}
	return out, nil
}

// toRecipe maps sqlc rows to the domain aggregate.
func toRecipe(row db.Recipe, links []db.RecipeIngredient) domain.Recipe {
	rec := domain.Recipe{ID: row.ID, Name: row.Name, Description: row.Description, CreatedAt: row.CreatedAt, Ingredients: make([]domain.RecipeIngredient, 0, len(links))}
	for _, l := range links {
		rec.Ingredients = append(rec.Ingredients, domain.RecipeIngredient{IngredientID: l.IngredientID, Quantity: l.Quantity})
	}
	return rec
}

// ---- Ingredients ----

type IngredientRepository struct{ q *db.Queries }

func NewIngredientRepository(conn *sql.DB) *IngredientRepository {
	return &IngredientRepository{q: db.New(conn)}
}

func (r *IngredientRepository) Create(ctx context.Context, i domain.Ingredient) error {
	return mapErr(r.q.CreateIngredient(ctx, db.CreateIngredientParams{ID: i.ID, Name: i.Name}))
}

func (r *IngredientRepository) Get(ctx context.Context, id uuid.UUID) (domain.Ingredient, error) {
	row, err := r.q.GetIngredient(ctx, id)
	if err != nil {
		return domain.Ingredient{}, mapErr(err)
	}
	return domain.Ingredient{ID: row.ID, Name: row.Name}, nil
}

func (r *IngredientRepository) List(ctx context.Context) ([]domain.Ingredient, error) {
	rows, err := r.q.GetAllIngredients(ctx)
	if err != nil {
		return nil, mapErr(err)
	}
	out := make([]domain.Ingredient, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Ingredient{ID: row.ID, Name: row.Name})
	}
	return out, nil
}

var (
	_ domain.RecipeRepository     = (*RecipeRepository)(nil)
	_ domain.IngredientRepository = (*IngredientRepository)(nil)
)
