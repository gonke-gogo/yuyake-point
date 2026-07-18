package usecase

import (
	"context"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/domain/repository"
)

type RegisterVisitorUsecase struct {
	visitorRepo repository.VisitorRepository
}

func NewRegisterVisitorUsecase(visitorRepo repository.VisitorRepository) *RegisterVisitorUsecase {
	return &RegisterVisitorUsecase{visitorRepo: visitorRepo}
}

type RegisterVisitorInput struct {
	Name string
}

func (u *RegisterVisitorUsecase) Execute(ctx context.Context, in RegisterVisitorInput) (*domain.Visitor, error) {
	v, err := domain.NewVisitor(in.Name)
	if err != nil {
		return nil, err
	}

	if err := u.visitorRepo.Create(ctx, v); err != nil {
		return nil, err
	}

	return v, nil
}
