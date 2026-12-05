// Package memory implements the domain repositories in memory.
// Data is lost when the process stops; pick it with REPOSITORY=memory.
package memory

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/google/uuid"

	"github.com/arias9306/recipes-api/internal/domain"
)

type store[T any] struct {
	mu   sync.RWMutex
	data map[uuid.UUID]T
}

func newStore[T any]() store[T] { return store[T]{data: map[uuid.UUID]T{}} }

func (s *store[T]) get(id uuid.UUID) (T, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[id]
	if !ok {
		return v, domain.ErrNotFound
	}
	return v, nil
}

func (s *store[T]) list() []T {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.AppendSeq(make([]T, 0, len(s.data)), maps.Values(s.data))
}

// ---- Recipes ----

type RecipeRepository struct {
	s           store[domain.Recipe]
	ingredients *IngredientRepository
}

// NewRecipeRepository needs the ingredient repository to resolve names in Ingredients.
func NewRecipeRepository(ingredients *IngredientRepository) *RecipeRepository {
	return &RecipeRepository{s: newStore[domain.Recipe](), ingredients: ingredients}
}

func (r *RecipeRepository) Create(_ context.Context, v domain.Recipe) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	v.Ingredients = slices.Clone(v.Ingredients) // callers must not share the stored slice
	r.s.data[v.ID] = v
	return nil
}

func (r *RecipeRepository) Get(_ context.Context, id uuid.UUID) (domain.Recipe, error) {
	v, err := r.s.get(id)
	v.Ingredients = slices.Clone(v.Ingredients)
	return v, err
}

func (r *RecipeRepository) List(context.Context) ([]domain.Recipe, error) {
	out := r.s.list()
	for i := range out {
		out[i].Ingredients = slices.Clone(out[i].Ingredients)
	}
	// Same order as the SQL repositories: ORDER BY created_at, id.
	slices.SortFunc(out, func(a, b domain.Recipe) int {
		return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), bytes.Compare(a.ID[:], b.ID[:]))
	})
	return out, nil
}

func (r *RecipeRepository) Update(_ context.Context, v domain.Recipe) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	old, ok := r.s.data[v.ID]
	if !ok {
		return domain.ErrNotFound
	}
	v.CreatedAt = old.CreatedAt // never changed by an update, like the SQL repositories
	v.Ingredients = slices.Clone(v.Ingredients)
	r.s.data[v.ID] = v
	return nil
}

func (r *RecipeRepository) Delete(_ context.Context, id uuid.UUID) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	if _, ok := r.s.data[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.s.data, id)
	return nil
}

func (r *RecipeRepository) Ingredients(ctx context.Context, id uuid.UUID) ([]domain.RecipeIngredientDetail, error) {
	rec, err := r.s.get(id)
	if err != nil {
		return nil, err
	}
	out := make([]domain.RecipeIngredientDetail, 0, len(rec.Ingredients))
	for _, ri := range rec.Ingredients {
		i, err := r.ingredients.Get(ctx, ri.IngredientID)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.RecipeIngredientDetail{ID: i.ID, Name: i.Name, Quantity: ri.Quantity})
	}
	return out, nil
}

// ---- Ingredients ----

type IngredientRepository struct{ s store[domain.Ingredient] }

func NewIngredientRepository() *IngredientRepository {
	return &IngredientRepository{s: newStore[domain.Ingredient]()}
}

// Create rejects a duplicate name, like the UNIQUE constraint in the SQLite schema.
func (r *IngredientRepository) Create(_ context.Context, v domain.Ingredient) error {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()
	// shortcut: scans every ingredient per create; fine for dev data, add a name index if it grows.
	for _, existing := range r.s.data {
		if existing.Name == v.Name {
			return fmt.Errorf("%w: conflicts with existing data", domain.ErrInvalid)
		}
	}
	r.s.data[v.ID] = v
	return nil
}

func (r *IngredientRepository) Get(_ context.Context, id uuid.UUID) (domain.Ingredient, error) {
	return r.s.get(id)
}

func (r *IngredientRepository) List(context.Context) ([]domain.Ingredient, error) {
	return r.s.list(), nil
}

var (
	_ domain.RecipeRepository     = (*RecipeRepository)(nil)
	_ domain.IngredientRepository = (*IngredientRepository)(nil)
)
