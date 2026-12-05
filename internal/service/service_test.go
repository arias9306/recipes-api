package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/arias9306/recipes-api/internal/domain"
	"github.com/arias9306/recipes-api/internal/repository/memory"
	"github.com/arias9306/recipes-api/internal/repository/pg"
	"github.com/arias9306/recipes-api/internal/repository/pg/pgtest"
	"github.com/arias9306/recipes-api/internal/repository/sqlite"
	"github.com/arias9306/recipes-api/internal/service"
)

// Both implementations must pass the same test, so REPOSITORY=memory behaves like sqlite.
func TestRecipeService(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) {
		conn, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		testRecipeService(t, sqlite.NewRecipeRepository(conn), sqlite.NewIngredientRepository(conn))
	})
	t.Run("memory", func(t *testing.T) {
		ings := memory.NewIngredientRepository()
		testRecipeService(t, memory.NewRecipeRepository(ings), ings)
	})
	t.Run("pg", func(t *testing.T) {
		pool := pgtest.Open(t)
		testRecipeService(t, pg.NewRecipeRepository(pool), pg.NewIngredientRepository(pool))
	})
}

func testRecipeService(t *testing.T, recipeRepo domain.RecipeRepository, ingRepo domain.IngredientRepository) {
	ctx := context.Background()
	ings := service.NewIngredientService(ingRepo)
	recipes := service.NewRecipeService(recipeRepo, ingRepo)

	salt, err := ings.Create(ctx, "salt")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ings.Create(ctx, "salt"); !errors.Is(err, domain.ErrInvalid) {
		t.Errorf("duplicate ingredient name: err = %v, want ErrInvalid", err)
	}

	r, err := recipes.Create(ctx, domain.Recipe{Name: "soup", Ingredients: []domain.RecipeIngredient{{IngredientID: salt.ID, Quantity: "1 tsp"}}})
	if err != nil {
		t.Fatal(err)
	}
	if r.CreatedAt.IsZero() {
		t.Fatal("Create: created_at not set")
	}
	if got, err := recipes.Get(ctx, r.ID); err != nil || !got.CreatedAt.Equal(r.CreatedAt) {
		t.Fatalf("Get: created_at = %v, %v; want %v", got.CreatedAt, err, r.CreatedAt)
	}
	r2, err := recipes.Create(ctx, domain.Recipe{Name: "salad"})
	if err != nil {
		t.Fatal(err)
	}
	if all, err := recipes.List(ctx); err != nil || len(all) != 2 || all[0].ID != r.ID || all[1].ID != r2.ID {
		t.Fatalf("List = %+v, %v; want soup then salad", all, err)
	}

	// An update that sends another created_at must not change the stored one.
	upd := r
	upd.Name, upd.CreatedAt = "stew", time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if got, err := recipes.Update(ctx, upd); err != nil || got.Name != "stew" || !got.CreatedAt.Equal(r.CreatedAt) {
		t.Fatalf("Update = %+v, %v; want name stew and created_at %v", got, err, r.CreatedAt)
	}
	got, err := recipes.Ingredients(ctx, r.ID)
	if err != nil || len(got) != 1 || got[0].Name != "salt" || got[0].Quantity != "1 tsp" {
		t.Fatalf("Ingredients = %v, %v", got, err)
	}

	cases := map[string]domain.Recipe{
		"empty name":         {Name: " "},
		"unknown ingredient": {Name: "x", Ingredients: []domain.RecipeIngredient{{IngredientID: uuid.Must(uuid.NewV7())}}},
		"duplicate":          {Name: "x", Ingredients: []domain.RecipeIngredient{{IngredientID: salt.ID}, {IngredientID: salt.ID}}},
	}
	for name, in := range cases {
		if _, err := recipes.Create(ctx, in); !errors.Is(err, domain.ErrInvalid) {
			t.Errorf("%s: err = %v, want ErrInvalid", name, err)
		}
	}

	if _, err := recipes.Update(ctx, domain.Recipe{ID: uuid.Must(uuid.NewV7()), Name: "x"}); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("update missing: err = %v, want ErrNotFound", err)
	}
	if err := recipes.Delete(ctx, r.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := recipes.Get(ctx, r.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("get deleted: err = %v, want ErrNotFound", err)
	}
}
