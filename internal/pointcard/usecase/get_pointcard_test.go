package usecase_test

import (
	"context"
	"errors"
	"testing"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/usecase"
)

func TestGetPointCardUsecase_Execute(t *testing.T) {
	t.Run("builds a point card from the stamp count", func(t *testing.T) {
		visitorRepo := newFakeVisitorRepository()
		stampRepo := newFakeStampRepository()
		u := usecase.NewGetPointCardUsecase(visitorRepo, stampRepo)
		ctx := context.Background()

		visitor, _ := domain.NewVisitor("Taro")
		_ = visitorRepo.Create(ctx, visitor)
		for i := 0; i < 6; i++ {
			_ = stampRepo.Create(ctx, domain.NewStamp(visitor.ID, domain.EventID(i+1), mustDate(2026, 7, 1)))
		}

		got, err := u.Execute(ctx, visitor.ID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.StampCount() != 6 {
			t.Errorf("StampCount() = %d, want %d", got.StampCount(), 6)
		}
		if got.Status() != domain.StatusSupporter {
			t.Errorf("Status() = %v, want %v", got.Status(), domain.StatusSupporter)
		}
	})

	t.Run("returns beginner status with zero stamps", func(t *testing.T) {
		visitorRepo := newFakeVisitorRepository()
		stampRepo := newFakeStampRepository()
		u := usecase.NewGetPointCardUsecase(visitorRepo, stampRepo)
		ctx := context.Background()

		visitor, _ := domain.NewVisitor("Hanako")
		_ = visitorRepo.Create(ctx, visitor)

		got, err := u.Execute(ctx, visitor.ID)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.StampCount() != 0 {
			t.Errorf("StampCount() = %d, want %d", got.StampCount(), 0)
		}
		if got.Status() != domain.StatusBeginner {
			t.Errorf("Status() = %v, want %v", got.Status(), domain.StatusBeginner)
		}
	})

	t.Run("returns an error when the visitor does not exist", func(t *testing.T) {
		visitorRepo := newFakeVisitorRepository()
		stampRepo := newFakeStampRepository()
		u := usecase.NewGetPointCardUsecase(visitorRepo, stampRepo)

		_, err := u.Execute(context.Background(), domain.VisitorID(999))
		if !errors.Is(err, domain.ErrVisitorNotFound) {
			t.Errorf("err = %v, want %v", err, domain.ErrVisitorNotFound)
		}
	})
}
