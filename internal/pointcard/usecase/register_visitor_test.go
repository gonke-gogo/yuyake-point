package usecase_test

import (
	"context"
	"errors"
	"testing"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/usecase"
)

func TestRegisterVisitorUsecase_Execute(t *testing.T) {
	t.Run("registers a visitor", func(t *testing.T) {
		repo := newFakeVisitorRepository()
		u := usecase.NewRegisterVisitorUsecase(repo)

		got, err := u.Execute(context.Background(), usecase.RegisterVisitorInput{Name: "Taro"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.ID == 0 {
			t.Errorf("expected an assigned ID, got 0")
		}
		if got.Name != "Taro" {
			t.Errorf("Name = %q, want %q", got.Name, "Taro")
		}

		stored, err := repo.FindByID(context.Background(), got.ID)
		if err != nil {
			t.Fatalf("unexpected error finding stored visitor: %v", err)
		}
		if stored.Name != "Taro" {
			t.Errorf("stored Name = %q, want %q", stored.Name, "Taro")
		}
	})

	t.Run("rejects an empty name", func(t *testing.T) {
		repo := newFakeVisitorRepository()
		u := usecase.NewRegisterVisitorUsecase(repo)

		_, err := u.Execute(context.Background(), usecase.RegisterVisitorInput{Name: ""})
		if !errors.Is(err, domain.ErrVisitorNameRequired) {
			t.Errorf("err = %v, want %v", err, domain.ErrVisitorNameRequired)
		}
	})
}
