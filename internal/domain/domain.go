// Package domain holds entities, business rules and repository contracts.
// It imports nothing from the other layers.
package domain

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound = errors.New("not found")
	ErrInvalid  = errors.New("invalid")
)

type Ingredient struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func NewIngredient(name string) (Ingredient, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Ingredient{}, fmt.Errorf("%w: name is required", ErrInvalid)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Ingredient{}, err
	}
	return Ingredient{ID: id, Name: name}, nil
}

type RecipeIngredient struct {
	IngredientID uuid.UUID `json:"ingredient_id"`
	Quantity     string    `json:"quantity"`
}

// RecipeIngredientDetail is an ingredient as used in one recipe: its name plus the quantity.
type RecipeIngredientDetail struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Quantity string    `json:"quantity"`
}

type Recipe struct {
	ID          uuid.UUID          `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Ingredients []RecipeIngredient `json:"ingredients"`
	CreatedAt   time.Time          `json:"created_at"` // set on create, never changed
}

// Validate enforces the recipe invariants; services call it before saving.
func (r *Recipe) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalid)
	}
	if r.Ingredients == nil {
		r.Ingredients = []RecipeIngredient{}
	}
	seen := make(map[uuid.UUID]bool, len(r.Ingredients))
	for _, ri := range r.Ingredients {
		if seen[ri.IngredientID] {
			return fmt.Errorf("%w: ingredient %s listed twice", ErrInvalid, ri.IngredientID)
		}
		seen[ri.IngredientID] = true
	}
	return nil
}

// Repository contracts live in the domain; implementations live in internal/repository.

type RecipeRepository interface {
	Create(ctx context.Context, r Recipe) error
	Get(ctx context.Context, id uuid.UUID) (Recipe, error)
	List(ctx context.Context) ([]Recipe, error)
	Update(ctx context.Context, r Recipe) error
	Delete(ctx context.Context, id uuid.UUID) error
	Ingredients(ctx context.Context, id uuid.UUID) ([]RecipeIngredientDetail, error)
}

type IngredientRepository interface {
	Create(ctx context.Context, i Ingredient) error
	Get(ctx context.Context, id uuid.UUID) (Ingredient, error)
	List(ctx context.Context) ([]Ingredient, error)
}
