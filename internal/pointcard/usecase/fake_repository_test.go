package usecase_test

import (
	"context"
	"sync"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/domain/repository"
)

var (
	_ repository.VisitorRepository = (*fakeVisitorRepository)(nil)
	_ repository.EventRepository   = (*fakeEventRepository)(nil)
	_ repository.StampRepository   = (*fakeStampRepository)(nil)
)

// fakeVisitorRepository is an in-memory implementation of
// repository.VisitorRepository used to exercise usecases without a real DB.
type fakeVisitorRepository struct {
	mu       sync.Mutex
	visitors map[domain.VisitorID]*domain.Visitor
	nextID   int64
}

func newFakeVisitorRepository() *fakeVisitorRepository {
	return &fakeVisitorRepository{visitors: make(map[domain.VisitorID]*domain.Visitor)}
}

func (r *fakeVisitorRepository) Create(ctx context.Context, v *domain.Visitor) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextID++
	v.ID = domain.VisitorID(r.nextID)
	r.visitors[v.ID] = v
	return nil
}

func (r *fakeVisitorRepository) FindByID(ctx context.Context, id domain.VisitorID) (*domain.Visitor, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	v, ok := r.visitors[id]
	if !ok {
		return nil, domain.ErrVisitorNotFound
	}
	return v, nil
}

// fakeEventRepository is an in-memory implementation of
// repository.EventRepository used to exercise usecases without a real DB.
type fakeEventRepository struct {
	mu     sync.Mutex
	events map[domain.EventID]*domain.Event
	nextID int64
}

func newFakeEventRepository() *fakeEventRepository {
	return &fakeEventRepository{events: make(map[domain.EventID]*domain.Event)}
}

func (r *fakeEventRepository) Create(ctx context.Context, e *domain.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextID++
	e.ID = domain.EventID(r.nextID)
	r.events[e.ID] = e
	return nil
}

func (r *fakeEventRepository) FindByID(ctx context.Context, id domain.EventID) (*domain.Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	e, ok := r.events[id]
	if !ok {
		return nil, domain.ErrEventNotFound
	}
	return e, nil
}

// fakeStampRepository is an in-memory implementation of
// repository.StampRepository used to exercise usecases without a real DB. It
// also enforces the (visitor_id, event_id) uniqueness on Create, mirroring
// the DB-level constraint.
type fakeStampRepository struct {
	mu     sync.Mutex
	stamps []*domain.Stamp
	nextID int64
}

func newFakeStampRepository() *fakeStampRepository {
	return &fakeStampRepository{}
}

func (r *fakeStampRepository) Create(ctx context.Context, s *domain.Stamp) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.stamps {
		if existing.VisitorID == s.VisitorID && existing.EventID == s.EventID {
			return domain.ErrDuplicateStamp
		}
	}

	r.nextID++
	s.ID = domain.StampID(r.nextID)
	r.stamps = append(r.stamps, s)
	return nil
}

func (r *fakeStampRepository) ExistsByVisitorAndEvent(ctx context.Context, visitorID domain.VisitorID, eventID domain.EventID) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, s := range r.stamps {
		if s.VisitorID == visitorID && s.EventID == eventID {
			return true, nil
		}
	}
	return false, nil
}

func (r *fakeStampRepository) CountByVisitor(ctx context.Context, visitorID domain.VisitorID) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	count := 0
	for _, s := range r.stamps {
		if s.VisitorID == visitorID {
			count++
		}
	}
	return count, nil
}
