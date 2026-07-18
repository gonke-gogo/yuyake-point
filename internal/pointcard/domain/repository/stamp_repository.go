package repository

import (
	"context"

	"yuyake-point/internal/pointcard/domain"
)

// StampRepository defines how a domain.Stamp is persisted and queried.
// Implementations must return domain.ErrDuplicateStamp when Create violates
// the (visitor_id, event_id) unique constraint.
type StampRepository interface {
	Create(ctx context.Context, s *domain.Stamp) error
	ExistsByVisitorAndEvent(ctx context.Context, visitorID domain.VisitorID, eventID domain.EventID) (bool, error)
	CountByVisitor(ctx context.Context, visitorID domain.VisitorID) (int, error)
}
