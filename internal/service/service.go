// Package service holds the use cases. It depends only on domain.
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/arias9306/recipes-api/internal/domain"
)

type IngredientService struct {
	repo domain.IngredientRepository
}

func NewIngredientService(repo domain.IngredientRepository) *IngredientService {
	return &IngredientService{repo: repo}
}

func (s *IngredientService) Create(ctx context.Context, name string) (domain.Ingredient, error) {
	i, err := domain.NewIngredient(name)
	if err != nil {
		return domain.Ingredient{}, err
	}
	return i, s.repo.Create(ctx, i)
}

func (s *IngredientService) List(ctx context.Context) ([]domain.Ingredient, error) {
	return s.repo.List(ctx)
}

type RecipeService struct {
	recipes     domain.RecipeRepository
	ingredients domain.IngredientRepository
}

func NewRecipeService(recipes domain.RecipeRepository, ingredients domain.IngredientRepository) *RecipeService {
	return &RecipeService{recipes: recipes, ingredients: ingredients}
}

func (s *RecipeService) Create(ctx context.Context, r domain.Recipe) (domain.Recipe, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return domain.Recipe{}, err
	}
	r.ID = id
	// Microseconds: the finest unit Postgres stores, so Create and a later Get return the same value.
	r.CreatedAt = time.Now().UTC().Truncate(time.Microsecond)
	if err := s.check(ctx, &r); err != nil {
		return domain.Recipe{}, err
	}
	return r, s.recipes.Create(ctx, r)
}

func (s *RecipeService) Get(ctx context.Context, id uuid.UUID) (domain.Recipe, error) {
	return s.recipes.Get(ctx, id)
}

func (s *RecipeService) List(ctx context.Context) ([]domain.Recipe, error) {
	return s.recipes.List(ctx)
}

func (s *RecipeService) Update(ctx context.Context, r domain.Recipe) (domain.Recipe, error) {
	if err := s.check(ctx, &r); err != nil {
		return domain.Recipe{}, err
	}
	if err := s.recipes.Update(ctx, r); err != nil {
		return domain.Recipe{}, err
	}
	// Read back so the response carries the stored created_at, not whatever the client sent.
	return s.recipes.Get(ctx, r.ID)
}

func (s *RecipeService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.recipes.Delete(ctx, id)
}

func (s *RecipeService) Ingredients(ctx context.Context, id uuid.UUID) ([]domain.RecipeIngredientDetail, error) {
	// The JOIN returns no rows for an unknown recipe, so check it exists to answer 404.
	if _, err := s.recipes.Get(ctx, id); err != nil {
		return nil, err
	}
	return s.recipes.Ingredients(ctx, id)
}

// check runs the domain rules plus the cross-aggregate rule that every ingredient must exist.
func (s *RecipeService) check(ctx context.Context, r *domain.Recipe) error {
	if err := r.Validate(); err != nil {
		return err
	}
	for _, ri := range r.Ingredients {
		if _, err := s.ingredients.Get(ctx, ri.IngredientID); err != nil {
			return fmt.Errorf("%w: ingredient %s: %w", domain.ErrInvalid, ri.IngredientID, err)
		}
	}
	return nil
}
