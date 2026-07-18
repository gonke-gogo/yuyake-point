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

func TestVisitorHandler_Register(t *testing.T) {
	t.Run("returns 201 and the created visitor", func(t *testing.T) {
		visitorRepo := newFakeVisitorRepository()
		h := handler.NewVisitorHandler(usecase.NewRegisterVisitorUsecase(visitorRepo))

		req := httptest.NewRequest(http.MethodPost, "/visitors", bytes.NewBufferString(`{"name":"吉田"}`))
		rec := httptest.NewRecorder()

		h.Register(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusCreated, rec.Body.String())
		}

		var got struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if got.ID == 0 {
			t.Errorf("ID = 0, want non-zero")
		}
		if got.Name != "吉田" {
			t.Errorf("Name = %q, want %q", got.Name, "吉田")
		}
	})

	t.Run("returns 400 for malformed JSON", func(t *testing.T) {
		h := handler.NewVisitorHandler(usecase.NewRegisterVisitorUsecase(newFakeVisitorRepository()))

		req := httptest.NewRequest(http.MethodPost, "/visitors", bytes.NewBufferString(`{`))
		rec := httptest.NewRecorder()

		h.Register(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("returns 400 when name is empty", func(t *testing.T) {
		h := handler.NewVisitorHandler(usecase.NewRegisterVisitorUsecase(newFakeVisitorRepository()))

		req := httptest.NewRequest(http.MethodPost, "/visitors", bytes.NewBufferString(`{"name":""}`))
		rec := httptest.NewRecorder()

		h.Register(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})
}
