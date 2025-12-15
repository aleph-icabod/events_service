package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"events/models"
)

type EventsService interface {
	Create(ctx context.Context, event models.Event) (*models.Event, error)
	List(ctx context.Context) ([]*models.Event, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Event, error)
}

type Events struct {
	s EventsService
}

func NewEvents(s EventsService) *Events {
	return &Events{s}
}

func (h Events) Create(w http.ResponseWriter, r *http.Request) {
	var input models.Event
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		_ = writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	ctx := r.Context()
	created, err := h.s.Create(ctx, input)
	if err != nil {
		if errors.Is(err, models.ErrBadRequest) {
			_ = writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}

		_ = writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	_ = writeJSON(w, http.StatusCreated, created)
}

func (h Events) List(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	list, err := h.s.List(ctx)
	if err != nil {
		_ = writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	_ = writeJSON(w, http.StatusOK, list)
}

func (h Events) GetById(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := mux.Vars(r)["id"]

	eventId, err := uuid.Parse(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid id"})
		return
	}

	event, err := h.s.GetByID(ctx, eventId)
	if err != nil {
		if errors.Is(err, models.ErrNotFound) {
			_ = writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
			return
		}

		_ = writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}

	_ = writeJSON(w, http.StatusOK, event)
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(data)
}
