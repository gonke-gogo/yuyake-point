package handler

import (
	"net/http"
	"strconv"

	"yuyake-point/internal/pointcard/domain"
	"yuyake-point/internal/pointcard/usecase"
	"yuyake-point/internal/shared/httperror"
)

// PointCardHandler adapts HTTP requests to GetPointCardUsecase. It holds no
// business logic: status computation happens in PointCard.Status, not
// here.
type PointCardHandler struct {
	getPointCard *usecase.GetPointCardUsecase
}

func NewPointCardHandler(getPointCard *usecase.GetPointCardUsecase) *PointCardHandler {
	return &PointCardHandler{getPointCard: getPointCard}
}

func (h *PointCardHandler) Get(w http.ResponseWriter, r *http.Request) {
	idParam := r.PathValue("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		httperror.WriteStatus(w, http.StatusBadRequest, "id must be a number")
		return
	}

	pc, err := h.getPointCard.Execute(r.Context(), domain.VisitorID(id))
	if err != nil {
		httperror.Write(w, err)
		return
	}

	writeJSON(w, http.StatusOK, pointCardResponse{
		VisitorID:  int64(pc.VisitorID()),
		StampCount: pc.StampCount(),
		Status:     string(pc.Status()),
	})
}
