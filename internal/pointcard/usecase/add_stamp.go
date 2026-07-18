package usecase

import (
	"context"
	"time"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/domain/repository"
)

type AddStampUsecase struct {
	visitorRepo repository.VisitorRepository
	eventRepo   repository.EventRepository
	stampRepo   repository.StampRepository
}

func NewAddStampUsecase(visitorRepo repository.VisitorRepository, eventRepo repository.EventRepository, stampRepo repository.StampRepository) *AddStampUsecase {
	return &AddStampUsecase{
		visitorRepo: visitorRepo,
		eventRepo:   eventRepo,
		stampRepo:   stampRepo,
	}
}

type AddStampInput struct {
	VisitorID domain.VisitorID
	EventID   domain.EventID
}

func (u *AddStampUsecase) Execute(ctx context.Context, in AddStampInput) (*domain.Stamp, error) {
	if _, err := u.visitorRepo.FindByID(ctx, in.VisitorID); err != nil {
		return nil, err
	}
	if _, err := u.eventRepo.FindByID(ctx, in.EventID); err != nil {
		return nil, err
	}

	// Application-level check for a fast, friendly error. The final line of
	// defense against double stamping is the DB unique constraint, enforced
	// by StampRepository.Create.
	exists, err := u.stampRepo.ExistsByVisitorAndEvent(ctx, in.VisitorID, in.EventID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrDuplicateStamp
	}

	stamp := domain.NewStamp(in.VisitorID, in.EventID, time.Now())
	if err := u.stampRepo.Create(ctx, stamp); err != nil {
		return nil, err
	}

	return stamp, nil
}
