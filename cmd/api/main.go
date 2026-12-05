package main

import (
	"cmp"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/arias9306/recipes-api/internal/domain"
	"github.com/arias9306/recipes-api/internal/repository/memory"
	"github.com/arias9306/recipes-api/internal/repository/pg"
	"github.com/arias9306/recipes-api/internal/repository/sqlite"
)

var (
	recipes     domain.RecipeRepository
	ingredients domain.IngredientRepository
)

func main() {

	repo := cmp.Or(os.Getenv("REPOSITORY"), "sqlite")

	switch repo {
	case "memory":
		ings := memory.NewIngredientRepository()
		recipes, ingredients = memory.NewRecipeRepository(ings), ings
	case "sqlite":
		conn, err := sqlite.Open("recipes.db")
		if err != nil {
			log.Fatal(err)
		}
		defer conn.Close()
		recipes, ingredients = sqlite.NewRecipeRepository(conn), sqlite.NewIngredientRepository(conn)
	case "pg":
		url := os.Getenv("DATABASE_URL")
		if url == "" {
			log.Fatal("REPOSITORY=pg needs DATABASE_URL, e.g. postgres://user:pass@localhost:5432/recipes")
		}
		pool, err := pg.Open(context.Background(), url)
		if err != nil {
			log.Fatal(err)
		}
		defer pool.Close()
		recipes, ingredients = pg.NewRecipeRepository(pool), pg.NewIngredientRepository(pool)
	default:
		log.Fatalf("REPOSITORY=%q: want sqlite, pg or memory", repo)
	}

	log.Println("repository:", repo)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           routes(recipes, ingredients),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Println("listening on", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down")

	// Give in-flight requests up to 10s to finish.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal("forced shutdown: ", err)
	}
	log.Println("server stopped")
}
