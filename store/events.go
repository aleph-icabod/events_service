package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"events/models"
)

type Event struct {
	sql *sql.DB
}

func NewEventStore(db *sql.DB) *Event {
	return &Event{db}
}

func (e *Event) Create(ctx context.Context, event models.Event) (*models.Event, error) {
	event.Id = uuid.New()
	err := e.sql.QueryRowContext(ctx, `INSERT INTO events (id,title,description,start_time,end_time,created_at)
	VALUES ($1,$2,$3,$4,$5,now()) RETURNING created_at`,
		event.Id, event.Title, event.Description, event.StartTime, event.EndTime).Scan(&event.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}

	return &event, nil
}

func (e *Event) List(ctx context.Context) ([]*models.Event, error) {
	rows, err := e.sql.QueryContext(ctx, `SELECT id,title,description,start_time,end_time,created_at 
	FROM events
	ORDER BY start_time
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to list events: %w", err)
	}

	defer rows.Close()

	list := make([]*models.Event, 0)
	for rows.Next() {
		var event models.Event
		err = rows.Scan(&event.Id, &event.Title, &event.Description, &event.StartTime, &event.EndTime, &event.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}

		list = append(list, &event)
	}

	return list, nil
}

func (e *Event) GetByID(ctx context.Context, id uuid.UUID) (*models.Event, error) {
	var event models.Event
	err := e.sql.QueryRowContext(ctx, `SELECT id,title,description,start_time,end_time,created_at 
	FROM events
	WHERE id=$1
	`, id).Scan(&event.Id, &event.Title, &event.Description, &event.StartTime, &event.EndTime, &event.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrNotFound
		}
		return nil, fmt.Errorf("failed to list events: %w", err)
	}

	return &event, nil
}
