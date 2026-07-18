package repository

import (
	"context"

	"yuyake-point/internal/pointcard/domain"
)

// EventRepository defines how a domain.Event is persisted and restored.
// Implementations must return domain.ErrEventNotFound when FindByID
// cannot find a matching record.
type EventRepository interface {
	Create(ctx context.Context, e *domain.Event) error
	FindByID(ctx context.Context, id domain.EventID) (*domain.Event, error)
}
