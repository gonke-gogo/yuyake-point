package usecase

import (
	"context"
	"time"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/domain/repository"
)

type RegisterEventUsecase struct {
	eventRepo repository.EventRepository
}

func NewRegisterEventUsecase(eventRepo repository.EventRepository) *RegisterEventUsecase {
	return &RegisterEventUsecase{eventRepo: eventRepo}
}

type RegisterEventInput struct {
	Name      string
	EventDate time.Time
}

func (u *RegisterEventUsecase) Execute(ctx context.Context, in RegisterEventInput) (*domain.Event, error) {
	e, err := domain.NewEvent(in.Name, in.EventDate)
	if err != nil {
		return nil, err
	}

	if err := u.eventRepo.Create(ctx, e); err != nil {
		return nil, err
	}

	return e, nil
}
