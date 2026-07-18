package infra

import (
	"context"
	"database/sql"
	"errors"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/domain/repository"
)

var _ repository.VisitorRepository = (*VisitorRepository)(nil)

// VisitorRepository is a PostgreSQL implementation of
// repository.VisitorRepository backed by database/sql + lib/pq.
type VisitorRepository struct {
	db *sql.DB
}

func NewVisitorRepository(db *sql.DB) *VisitorRepository {
	return &VisitorRepository{db: db}
}

func (r *VisitorRepository) Create(ctx context.Context, v *domain.Visitor) error {
	const query = `INSERT INTO visitors (name) VALUES ($1) RETURNING id`

	return r.db.QueryRowContext(ctx, query, v.Name).Scan(&v.ID)
}

func (r *VisitorRepository) FindByID(ctx context.Context, id domain.VisitorID) (*domain.Visitor, error) {
	const query = `SELECT id, name FROM visitors WHERE id = $1`

	var v domain.Visitor
	err := r.db.QueryRowContext(ctx, query, id).Scan(&v.ID, &v.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrVisitorNotFound
	}
	if err != nil {
		return nil, err
	}

	return &v, nil
}
