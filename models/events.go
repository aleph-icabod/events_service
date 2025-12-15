package models

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	Id          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	StartTime   time.Time  `json:"start_time"`
	EndTime     time.Time  `json:"end_time"`
	CreatedAt   *time.Time `json:"created_at"`
}

var ErrNotFound = errors.New("not found")
var ErrBadRequest = errors.New("bad request")

func (e Event) Validate() error {
	if e.Title == "" {
		return fmt.Errorf("%w:title is required", ErrBadRequest)
	}

	if len(e.Title) > 100 {
		return fmt.Errorf("%w:title must be less than 100 characters", ErrBadRequest)
	}

	if e.StartTime.After(e.EndTime) || e.StartTime.Equal(e.EndTime) {
		return fmt.Errorf("%w:start time must be before end time", ErrBadRequest)
	}

	return nil
}
