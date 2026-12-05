package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/arias9306/recipes-api/internal/domain"
	"github.com/arias9306/recipes-api/internal/repository/sqlite"
)

func TestRepositories(t *testing.T) {
	ctx := context.Background()
	conn, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	recipes, ings := sqlite.NewRecipeRepository(conn), sqlite.NewIngredientRepository(conn)

	salt := domain.Ingredient{ID: uuid.Must(uuid.NewV7()), Name: "salt"}
	pepper := domain.Ingredient{ID: uuid.Must(uuid.NewV7()), Name: "pepper"}
	for _, i := range []domain.Ingredient{salt, pepper} {
		if err := ings.Create(ctx, i); err != nil {
			t.Fatal(err)
		}
	}
	if err := ings.Create(ctx, domain.Ingredient{ID: uuid.Must(uuid.NewV7()), Name: "salt"}); !errors.Is(err, domain.ErrInvalid) {
		t.Errorf("duplicate ingredient name: err = %v, want ErrInvalid", err)
	}

	rec := domain.Recipe{ID: uuid.Must(uuid.NewV7()), Name: "soup", Ingredients: []domain.RecipeIngredient{{IngredientID: salt.ID, Quantity: "1 tsp"}}}
	if err := recipes.Create(ctx, rec); err != nil {
		t.Fatal(err)
	}

	// Update replaces the ingredient list.
	rec.Name = "stew"
	rec.Ingredients = []domain.RecipeIngredient{{IngredientID: pepper.ID, Quantity: "a pinch"}}
	if err := recipes.Update(ctx, rec); err != nil {
		t.Fatal(err)
	}
	got, err := recipes.Get(ctx, rec.ID)
	if err != nil || got.Name != "stew" || len(got.Ingredients) != 1 || got.Ingredients[0].IngredientID != pepper.ID {
		t.Fatalf("Get after update = %+v, %v", got, err)
	}
	if all, err := recipes.List(ctx); err != nil || len(all) != 1 || len(all[0].Ingredients) != 1 {
		t.Fatalf("List = %+v, %v", all, err)
	}

	// A failed insert inside the transaction must not leave a half-saved recipe.
	bad := domain.Recipe{ID: uuid.Must(uuid.NewV7()), Name: "bad", Ingredients: []domain.RecipeIngredient{{IngredientID: uuid.Must(uuid.NewV7())}}}
	if err := recipes.Create(ctx, bad); !errors.Is(err, domain.ErrInvalid) {
		t.Errorf("unknown ingredient: err = %v, want ErrInvalid", err)
	}
	if _, err := recipes.Get(ctx, bad.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("rolled-back recipe exists: err = %v", err)
	}

	if err := recipes.Update(ctx, domain.Recipe{ID: uuid.Must(uuid.NewV7()), Name: "x"}); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("update missing: err = %v, want ErrNotFound", err)
	}
	if err := recipes.Delete(ctx, rec.ID); err != nil {
		t.Fatal(err)
	}
	if err := recipes.Delete(ctx, rec.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("delete twice: err = %v, want ErrNotFound", err)
	}
}
