package handler_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/handler"
	"yuyake-point/internal/pointcard/usecase"
)

func setupStampHandler(t *testing.T) (*handler.StampHandler, *fakeVisitorRepository, *fakeEventRepository) {
	t.Helper()

	visitorRepo := newFakeVisitorRepository()
	eventRepo := newFakeEventRepository()
	stampRepo := newFakeStampRepository()
	h := handler.NewStampHandler(usecase.NewAddStampUsecase(visitorRepo, eventRepo, stampRepo))

	return h, visitorRepo, eventRepo
}

func TestStampHandler_Add(t *testing.T) {
	t.Run("returns 201 for a new stamp", func(t *testing.T) {
		h, visitorRepo, eventRepo := setupStampHandler(t)
		ctx := context.Background()

		visitor, _ := domain.NewVisitor("Taro")
		_ = visitorRepo.Create(ctx, visitor)
		event, _ := domain.NewEvent("7月開催", mustDate(2026, 7, 12))
		_ = eventRepo.Create(ctx, event)

		req := httptest.NewRequest(http.MethodPost, "/stamps", bytes.NewBufferString(
			fmt.Sprintf(`{"visitor_id":%d,"event_id":%d}`, visitor.ID, event.ID),
		))
		rec := httptest.NewRecorder()

		h.Add(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusCreated, rec.Body.String())
		}
	})

	t.Run("returns 409 for a duplicate stamp", func(t *testing.T) {
		h, visitorRepo, eventRepo := setupStampHandler(t)
		ctx := context.Background()

		visitor, _ := domain.NewVisitor("Taro")
		_ = visitorRepo.Create(ctx, visitor)
		event, _ := domain.NewEvent("7月開催", mustDate(2026, 7, 12))
		_ = eventRepo.Create(ctx, event)

		body := fmt.Sprintf(`{"visitor_id":%d,"event_id":%d}`, visitor.ID, event.ID)
		h.Add(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/stamps", bytes.NewBufferString(body)))

		rec := httptest.NewRecorder()
		h.Add(rec, httptest.NewRequest(http.MethodPost, "/stamps", bytes.NewBufferString(body)))

		if rec.Code != http.StatusConflict {
			t.Errorf("status = %d, want %d, body=%s", rec.Code, http.StatusConflict, rec.Body.String())
		}
	})

	t.Run("returns 404 when the visitor does not exist", func(t *testing.T) {
		h, _, eventRepo := setupStampHandler(t)
		ctx := context.Background()

		event, _ := domain.NewEvent("7月開催", mustDate(2026, 7, 12))
		_ = eventRepo.Create(ctx, event)

		req := httptest.NewRequest(http.MethodPost, "/stamps", bytes.NewBufferString(
			fmt.Sprintf(`{"visitor_id":999,"event_id":%d}`, event.ID),
		))
		rec := httptest.NewRecorder()

		h.Add(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d, body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
	})

	t.Run("returns 404 when the event does not exist", func(t *testing.T) {
		h, visitorRepo, _ := setupStampHandler(t)
		ctx := context.Background()

		visitor, _ := domain.NewVisitor("Taro")
		_ = visitorRepo.Create(ctx, visitor)

		req := httptest.NewRequest(http.MethodPost, "/stamps", bytes.NewBufferString(
			fmt.Sprintf(`{"visitor_id":%d,"event_id":999}`, visitor.ID),
		))
		rec := httptest.NewRecorder()

		h.Add(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d, body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
	})

	t.Run("returns 400 for malformed JSON", func(t *testing.T) {
		h, _, _ := setupStampHandler(t)

		req := httptest.NewRequest(http.MethodPost, "/stamps", bytes.NewBufferString(`{`))
		rec := httptest.NewRecorder()

		h.Add(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
}
