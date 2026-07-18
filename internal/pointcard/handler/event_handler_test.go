package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"yuyake-point/internal/pointcard/handler"
	"yuyake-point/internal/pointcard/usecase"
)

func TestEventHandler_Register(t *testing.T) {
	t.Run("returns 201 and the created event", func(t *testing.T) {
		h := handler.NewEventHandler(usecase.NewRegisterEventUsecase(newFakeEventRepository()))

		req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(
			`{"name":"夕焼けマルシェ 第1回","event_date":"2026-07-08"}`,
		))
		rec := httptest.NewRecorder()

		h.Register(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusCreated, rec.Body.String())
		}

		var got struct {
			ID        int64  `json:"id"`
			Name      string `json:"name"`
			EventDate string `json:"event_date"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if got.ID == 0 {
			t.Errorf("ID = 0, want non-zero")
		}
		if got.EventDate != "2026-07-08" {
			t.Errorf("EventDate = %q, want %q", got.EventDate, "2026-07-08")
		}
	})

	t.Run("returns 400 for malformed JSON", func(t *testing.T) {
		h := handler.NewEventHandler(usecase.NewRegisterEventUsecase(newFakeEventRepository()))

		req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(`{`))
		rec := httptest.NewRecorder()

		h.Register(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 for an unparsable event_date", func(t *testing.T) {
		h := handler.NewEventHandler(usecase.NewRegisterEventUsecase(newFakeEventRepository()))

		req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(
			`{"name":"夕焼けマルシェ 第1回","event_date":"2026/07/08"}`,
		))
		rec := httptest.NewRecorder()

		h.Register(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 when name is empty", func(t *testing.T) {
		h := handler.NewEventHandler(usecase.NewRegisterEventUsecase(newFakeEventRepository()))

		req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(
			`{"name":"","event_date":"2026-07-08"}`,
		))
		rec := httptest.NewRecorder()

		h.Register(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
}
