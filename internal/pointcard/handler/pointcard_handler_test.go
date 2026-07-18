package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/handler"
	"yuyake-point/internal/pointcard/usecase"
)

func newPointCardRequest(id string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/visitors/"+id+"/point-card", nil)
	req.SetPathValue("id", id)
	return req
}

func TestPointCardHandler_Get(t *testing.T) {
	t.Run("returns 200 with the assembled point card", func(t *testing.T) {
		visitorRepo := newFakeVisitorRepository()
		stampRepo := newFakeStampRepository()
		h := handler.NewPointCardHandler(usecase.NewGetPointCardUsecase(visitorRepo, stampRepo))
		ctx := context.Background()

		visitor, _ := domain.NewVisitor("Taro")
		_ = visitorRepo.Create(ctx, visitor)
		for i := range 3 {
			_ = stampRepo.Create(ctx, domain.NewStamp(visitor.ID, domain.EventID(i+1), mustDate(2026, 7, 1)))
		}

		rec := httptest.NewRecorder()
		h.Get(rec, newPointCardRequest(strconv.FormatInt(int64(visitor.ID), 10)))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
		}

		var got struct {
			VisitorID  int64  `json:"visitor_id"`
			StampCount int    `json:"stamp_count"`
			Status     string `json:"status"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if got.StampCount != 3 {
			t.Errorf("StampCount = %d, want %d", got.StampCount, 3)
		}
		if got.Status != "regular" {
			t.Errorf("Status = %q, want %q", got.Status, "regular")
		}
	})

	t.Run("returns 404 when the visitor does not exist", func(t *testing.T) {
		visitorRepo := newFakeVisitorRepository()
		stampRepo := newFakeStampRepository()
		h := handler.NewPointCardHandler(usecase.NewGetPointCardUsecase(visitorRepo, stampRepo))

		rec := httptest.NewRecorder()
		h.Get(rec, newPointCardRequest("999"))

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d, body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
	})

	t.Run("returns 400 when id is not a number", func(t *testing.T) {
		visitorRepo := newFakeVisitorRepository()
		stampRepo := newFakeStampRepository()
		h := handler.NewPointCardHandler(usecase.NewGetPointCardUsecase(visitorRepo, stampRepo))

		rec := httptest.NewRecorder()
		h.Get(rec, newPointCardRequest("abc"))

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d, body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
		}
	})
}
