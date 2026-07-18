package usecase_test

import (
	"context"
	"errors"
	"testing"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/usecase"
)

func setupAddStampUsecase(t *testing.T) (*usecase.AddStampUsecase, *fakeVisitorRepository, *fakeEventRepository, *fakeStampRepository) {
	t.Helper()

	visitorRepo := newFakeVisitorRepository()
	eventRepo := newFakeEventRepository()
	stampRepo := newFakeStampRepository()
	u := usecase.NewAddStampUsecase(visitorRepo, eventRepo, stampRepo)

	return u, visitorRepo, eventRepo, stampRepo
}

func TestAddStampUsecase_Execute(t *testing.T) {
	t.Run("adds a stamp for a valid visitor and event", func(t *testing.T) {
		u, visitorRepo, eventRepo, _ := setupAddStampUsecase(t)
		ctx := context.Background()

		visitor, _ := domain.NewVisitor("Taro")
		_ = visitorRepo.Create(ctx, visitor)
		event, _ := domain.NewEvent("7月開催", mustDate(2026, 7, 12))
		_ = eventRepo.Create(ctx, event)

		got, err := u.Execute(ctx, usecase.AddStampInput{VisitorID: visitor.ID, EventID: event.ID})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.VisitorID != visitor.ID || got.EventID != event.ID {
			t.Errorf("stamp = %+v, want VisitorID=%v EventID=%v", got, visitor.ID, event.ID)
		}
	})

	t.Run("rejects a duplicate stamp for the same visitor and event", func(t *testing.T) {
		u, visitorRepo, eventRepo, _ := setupAddStampUsecase(t)
		ctx := context.Background()

		visitor, _ := domain.NewVisitor("Taro")
		_ = visitorRepo.Create(ctx, visitor)
		event, _ := domain.NewEvent("7月開催", mustDate(2026, 7, 12))
		_ = eventRepo.Create(ctx, event)

		if _, err := u.Execute(ctx, usecase.AddStampInput{VisitorID: visitor.ID, EventID: event.ID}); err != nil {
			t.Fatalf("unexpected error on first stamp: %v", err)
		}

		_, err := u.Execute(ctx, usecase.AddStampInput{VisitorID: visitor.ID, EventID: event.ID})
		if !errors.Is(err, domain.ErrDuplicateStamp) {
			t.Errorf("err = %v, want %v", err, domain.ErrDuplicateStamp)
		}
	})

	t.Run("allows the same visitor to stamp a different event", func(t *testing.T) {
		u, visitorRepo, eventRepo, _ := setupAddStampUsecase(t)
		ctx := context.Background()

		visitor, _ := domain.NewVisitor("Taro")
		_ = visitorRepo.Create(ctx, visitor)
		event1, _ := domain.NewEvent("7月開催", mustDate(2026, 7, 12))
		_ = eventRepo.Create(ctx, event1)
		event2, _ := domain.NewEvent("8月開催", mustDate(2026, 8, 9))
		_ = eventRepo.Create(ctx, event2)

		if _, err := u.Execute(ctx, usecase.AddStampInput{VisitorID: visitor.ID, EventID: event1.ID}); err != nil {
			t.Fatalf("unexpected error stamping event1: %v", err)
		}
		if _, err := u.Execute(ctx, usecase.AddStampInput{VisitorID: visitor.ID, EventID: event2.ID}); err != nil {
			t.Fatalf("unexpected error stamping event2: %v", err)
		}
	})

	t.Run("returns an error when the visitor does not exist", func(t *testing.T) {
		u, _, eventRepo, _ := setupAddStampUsecase(t)
		ctx := context.Background()

		event, _ := domain.NewEvent("7月開催", mustDate(2026, 7, 12))
		_ = eventRepo.Create(ctx, event)

		_, err := u.Execute(ctx, usecase.AddStampInput{VisitorID: domain.VisitorID(999), EventID: event.ID})
		if !errors.Is(err, domain.ErrVisitorNotFound) {
			t.Errorf("err = %v, want %v", err, domain.ErrVisitorNotFound)
		}
	})

	t.Run("returns an error when the event does not exist", func(t *testing.T) {
		u, visitorRepo, _, _ := setupAddStampUsecase(t)
		ctx := context.Background()

		visitor, _ := domain.NewVisitor("Taro")
		_ = visitorRepo.Create(ctx, visitor)

		_, err := u.Execute(ctx, usecase.AddStampInput{VisitorID: visitor.ID, EventID: domain.EventID(999)})
		if !errors.Is(err, domain.ErrEventNotFound) {
			t.Errorf("err = %v, want %v", err, domain.ErrEventNotFound)
		}
	})
}
