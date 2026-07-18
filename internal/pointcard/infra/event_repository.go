package infra

import (
	"context"
	"database/sql"
	"errors"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/domain/repository"
)

var _ repository.EventRepository = (*EventRepository)(nil)

// EventRepository is a PostgreSQL implementation of
// repository.EventRepository backed by database/sql + lib/pq.
type EventRepository struct {
	db *sql.DB
}

func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(ctx context.Context, e *domain.Event) error {
	const query = `INSERT INTO events (name, event_date) VALUES ($1, $2) RETURNING id`

	return r.db.QueryRowContext(ctx, query, e.Name, e.EventDate).Scan(&e.ID)
}

func (r *EventRepository) FindByID(ctx context.Context, id domain.EventID) (*domain.Event, error) {
	const query = `SELECT id, name, event_date FROM events WHERE id = $1`

	var e domain.Event
	err := r.db.QueryRowContext(ctx, query, id).Scan(&e.ID, &e.Name, &e.EventDate)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrEventNotFound
	}
	if err != nil {
		return nil, err
	}

	return &e, nil
}
