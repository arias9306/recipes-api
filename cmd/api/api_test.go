package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/arias9306/recipes-api/internal/repository/memory"
	"github.com/arias9306/recipes-api/internal/repository/pg"
	"github.com/arias9306/recipes-api/internal/repository/pg/pgtest"
	"github.com/arias9306/recipes-api/internal/repository/sqlite"
)

// TestRoutes checks the error -> status code mapping end to end, on both repositories.
func TestRoutes(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) {
		conn, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		testRoutes(t, routes(sqlite.NewRecipeRepository(conn), sqlite.NewIngredientRepository(conn)))
	})
	t.Run("memory", func(t *testing.T) {
		ings := memory.NewIngredientRepository()
		testRoutes(t, routes(memory.NewRecipeRepository(ings), ings))
	})
	t.Run("pg", func(t *testing.T) {
		pool := pgtest.Open(t)
		testRoutes(t, routes(pg.NewRecipeRepository(pool), pg.NewIngredientRepository(pool)))
	})
}

func testRoutes(t *testing.T, h http.Handler) {
	srv := httptest.NewServer(h)
	defer srv.Close()

	cases := []struct {
		name, method, path, body string
		want                     int
	}{
		{"create ingredient", http.MethodPost, "/api/v1/ingredients/", `{"name":"salt"}`, http.StatusCreated},
		{"duplicate name", http.MethodPost, "/api/v1/ingredients/", `{"name":"salt"}`, http.StatusBadRequest},
		{"empty name", http.MethodPost, "/api/v1/ingredients/", `{"name":" "}`, http.StatusBadRequest},
		{"bad json", http.MethodPost, "/api/v1/recipes/", `{`, http.StatusBadRequest},
		{"bad uuid", http.MethodGet, "/api/v1/recipes/nope/", "", http.StatusBadRequest},
		{"unknown recipe", http.MethodGet, "/api/v1/recipes/0190a1b2-0000-7000-8000-000000000000/", "", http.StatusNotFound},
		{"unknown recipe ingredients", http.MethodGet, "/api/v1/recipes/0190a1b2-0000-7000-8000-000000000000/ingredients", "", http.StatusNotFound},
		{"delete unknown", http.MethodDelete, "/api/v1/recipes/0190a1b2-0000-7000-8000-000000000000/", "", http.StatusNotFound},
	}
	for _, c := range cases {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, strings.NewReader(c.body))
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != c.want {
			t.Errorf("%s: status = %d, want %d", c.name, res.StatusCode, c.want)
		}
	}
}
