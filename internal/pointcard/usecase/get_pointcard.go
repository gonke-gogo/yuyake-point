package usecase

import (
	"context"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/domain/repository"
)

type GetPointCardUsecase struct {
	visitorRepo repository.VisitorRepository
	stampRepo   repository.StampRepository
}

func NewGetPointCardUsecase(visitorRepo repository.VisitorRepository, stampRepo repository.StampRepository) *GetPointCardUsecase {
	return &GetPointCardUsecase{
		visitorRepo: visitorRepo,
		stampRepo:   stampRepo,
	}
}

func (u *GetPointCardUsecase) Execute(ctx context.Context, visitorID domain.VisitorID) (*domain.PointCard, error) {
	if _, err := u.visitorRepo.FindByID(ctx, visitorID); err != nil {
		return nil, err
	}

	count, err := u.stampRepo.CountByVisitor(ctx, visitorID)
	if err != nil {
		return nil, err
	}

	pc := domain.NewPointCard(visitorID, count)
	return &pc, nil
}
