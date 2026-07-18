package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/usecase"
)

func TestRegisterEventUsecase_Execute(t *testing.T) {
	t.Run("registers an event", func(t *testing.T) {
		repo := newFakeEventRepository()
		u := usecase.NewRegisterEventUsecase(repo)
		date := time.Date(2026, 7, 12, 0, 0, 0, 0, time.UTC)

		got, err := u.Execute(context.Background(), usecase.RegisterEventInput{Name: "7月開催", EventDate: date})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.ID == 0 {
			t.Errorf("expected an assigned ID, got 0")
		}
		if got.Name != "7月開催" {
			t.Errorf("Name = %q, want %q", got.Name, "7月開催")
		}
		if !got.EventDate.Equal(date) {
			t.Errorf("EventDate = %v, want %v", got.EventDate, date)
		}
	})

	t.Run("rejects an empty name", func(t *testing.T) {
		repo := newFakeEventRepository()
		u := usecase.NewRegisterEventUsecase(repo)

		_, err := u.Execute(context.Background(), usecase.RegisterEventInput{Name: "", EventDate: time.Now()})
		if !errors.Is(err, domain.ErrEventNameRequired) {
			t.Errorf("err = %v, want %v", err, domain.ErrEventNameRequired)
		}
	})

	t.Run("rejects a zero event date", func(t *testing.T) {
		repo := newFakeEventRepository()
		u := usecase.NewRegisterEventUsecase(repo)

		_, err := u.Execute(context.Background(), usecase.RegisterEventInput{Name: "7月開催", EventDate: time.Time{}})
		if !errors.Is(err, domain.ErrEventDateRequired) {
			t.Errorf("err = %v, want %v", err, domain.ErrEventDateRequired)
		}
	})
}
