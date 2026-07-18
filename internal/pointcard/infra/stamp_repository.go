package infra

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/domain/repository"
)

var _ repository.StampRepository = (*StampRepository)(nil)

// pqUniqueViolationCode is the PostgreSQL SQLSTATE for unique_violation.
// https://www.postgresql.org/docs/current/errcodes-appendix.html
const pqUniqueViolationCode = "23505"

// StampRepository is a PostgreSQL implementation of
// repository.StampRepository backed by database/sql + lib/pq.
type StampRepository struct {
	db *sql.DB
}

func NewStampRepository(db *sql.DB) *StampRepository {
	return &StampRepository{db: db}
}

func (r *StampRepository) Create(ctx context.Context, s *domain.Stamp) error {
	const query = `INSERT INTO stamps (visitor_id, event_id, stamped_at) VALUES ($1, $2, $3) RETURNING id`

	err := r.db.QueryRowContext(ctx, query, s.VisitorID, s.EventID, s.StampedAt).Scan(&s.ID)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == pqUniqueViolationCode {
			return domain.ErrDuplicateStamp
		}
		return err
	}

	return nil
}

func (r *StampRepository) ExistsByVisitorAndEvent(ctx context.Context, visitorID domain.VisitorID, eventID domain.EventID) (bool, error) {
	const query = `SELECT EXISTS (SELECT 1 FROM stamps WHERE visitor_id = $1 AND event_id = $2)`

	var exists bool
	if err := r.db.QueryRowContext(ctx, query, visitorID, eventID).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}

func (r *StampRepository) CountByVisitor(ctx context.Context, visitorID domain.VisitorID) (int, error) {
	const query = `SELECT COUNT(*) FROM stamps WHERE visitor_id = $1`

	var count int
	if err := r.db.QueryRowContext(ctx, query, visitorID).Scan(&count); err != nil {
		return 0, err
	}

	return count, nil
}
