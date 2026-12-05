package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/arias9306/recipes-api/internal/domain"
	"github.com/arias9306/recipes-api/internal/handler"
	"github.com/arias9306/recipes-api/internal/service"
)

// routes wires repositories -> services -> handlers. It takes the domain interfaces
// so tests can pass any implementation.
func routes(recipeRepo domain.RecipeRepository, ingredientRepo domain.IngredientRepository) http.Handler {
	recipes := handler.NewRecipeHandler(service.NewRecipeService(recipeRepo, ingredientRepo))
	ingredients := handler.NewIngredientHandler(service.NewIngredientService(ingredientRepo))

	r := chi.NewRouter()
	r.Use(middleware.Logger, middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/recipes", func(r chi.Router) {
			r.Post("/", recipes.Create)
			r.Get("/", recipes.List)
			r.Route("/{uuid}", func(r chi.Router) {
				r.Get("/", recipes.Get)
				r.Put("/", recipes.Update)
				r.Delete("/", recipes.Delete)
				r.Get("/ingredients", recipes.Ingredients)
			})
		})
		r.Route("/ingredients", func(r chi.Router) {
			r.Post("/", ingredients.Create)
			r.Get("/", ingredients.List)
		})
	})

	return r
}
