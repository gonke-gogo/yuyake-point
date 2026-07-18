package repository

import (
	"context"

	"yuyake-point/internal/pointcard/domain"
)

// VisitorRepository defines how a domain.Visitor is persisted and restored.
// Implementations must return domain.ErrVisitorNotFound when FindByID
// cannot find a matching record.
type VisitorRepository interface {
	Create(ctx context.Context, v *domain.Visitor) error
	FindByID(ctx context.Context, id domain.VisitorID) (*domain.Visitor, error)
}
