package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/usecase"
	"yuyake-point/internal/shared/httperror"
)

// StampHandler adapts HTTP requests to AddStampUsecase. It holds no business
// logic: it only decodes/encodes JSON and maps errors to statuses. Duplicate
// stamp detection is the usecase/infra layers' responsibility.
type StampHandler struct {
	addStamp *usecase.AddStampUsecase
}

func NewStampHandler(addStamp *usecase.AddStampUsecase) *StampHandler {
	return &StampHandler{addStamp: addStamp}
}

func (h *StampHandler) Add(w http.ResponseWriter, r *http.Request) {
	var req addStampRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.WriteStatus(w, http.StatusBadRequest, "invalid request body")
		return
	}

	s, err := h.addStamp.Execute(r.Context(), usecase.AddStampInput{
		VisitorID: domain.VisitorID(req.VisitorID),
		EventID:   domain.EventID(req.EventID),
	})
	if err != nil {
		httperror.Write(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, stampResponse{
		ID:        int64(s.ID),
		VisitorID: int64(s.VisitorID),
		EventID:   int64(s.EventID),
		StampedAt: s.StampedAt.Format(time.RFC3339),
	})
}
