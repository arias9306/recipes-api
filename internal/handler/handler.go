// Package handler is the HTTP layer (the "controllers"): decode, call a service, encode.
package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/arias9306/recipes-api/internal/domain"
	"github.com/arias9306/recipes-api/internal/service"
)

type RecipeHandler struct{ svc *service.RecipeService }

func NewRecipeHandler(svc *service.RecipeService) *RecipeHandler { return &RecipeHandler{svc: svc} }

func (h *RecipeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in domain.Recipe
	if !decode(w, r, &in) {
		return
	}
	out, err := h.svc.Create(r.Context(), in)
	respond(w, http.StatusCreated, out, err)
}

func (h *RecipeHandler) List(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.List(r.Context())
	respond(w, http.StatusOK, out, err)
}

func (h *RecipeHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r)
	if !ok {
		return
	}
	out, err := h.svc.Get(r.Context(), id)
	respond(w, http.StatusOK, out, err)
}

func (h *RecipeHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r)
	if !ok {
		return
	}
	var in domain.Recipe
	if !decode(w, r, &in) {
		return
	}
	in.ID = id // the URL is the source of truth for the id
	out, err := h.svc.Update(r.Context(), in)
	respond(w, http.StatusOK, out, err)
}

func (h *RecipeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r)
	if !ok {
		return
	}
	respond(w, http.StatusNoContent, nil, h.svc.Delete(r.Context(), id))
}

func (h *RecipeHandler) Ingredients(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r)
	if !ok {
		return
	}
	out, err := h.svc.Ingredients(r.Context(), id)
	respond(w, http.StatusOK, out, err)
}

type IngredientHandler struct{ svc *service.IngredientService }

func NewIngredientHandler(svc *service.IngredientService) *IngredientHandler {
	return &IngredientHandler{svc: svc}
}

func (h *IngredientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &in) {
		return
	}
	out, err := h.svc.Create(r.Context(), in.Name)
	respond(w, http.StatusCreated, out, err)
}

func (h *IngredientHandler) List(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.List(r.Context())
	respond(w, http.StatusOK, out, err)
}

func idParam(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "uuid"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid uuid"})
		return id, false
	}
	return id, true
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return false
	}
	return true
}

// respond maps domain errors to HTTP status codes in one place.
func respond(w http.ResponseWriter, status int, v any, err error) {
	switch {
	case err == nil && status == http.StatusNoContent:
		w.WriteHeader(status)
	case err == nil:
		writeJSON(w, status, v)
	case errors.Is(err, domain.ErrInvalid):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	default:
		log.Printf("internal error: %v", err) // the client only sees "internal error"
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
