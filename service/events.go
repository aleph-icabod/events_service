package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"events/models"
)

type EventsStore interface {
	Create(ctx context.Context, event models.Event) (*models.Event, error)
	List(ctx context.Context) ([]*models.Event, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Event, error)
}

type Events struct {
	s EventsStore
}

func NewEvents(s EventsStore) *Events {
	return &Events{s}
}

func (s *Events) Create(ctx context.Context, event models.Event) (*models.Event, error) {
	err := event.Validate()
	if err != nil {
		return nil, err
	}

	created, err := s.s.Create(ctx, event)
	if err != nil {
		return nil, fmt.Errorf("could not create event: %w", err)
	}

	return created, nil
}

func (s *Events) List(ctx context.Context) ([]*models.Event, error) {
	return s.s.List(ctx)
}

func (s *Events) GetByID(ctx context.Context, id uuid.UUID) (*models.Event, error) {
	if id == uuid.Nil {
		return nil, fmt.Errorf("%w:invalid id", models.ErrBadRequest)
	}

	return s.s.GetByID(ctx, id)
}
