package handler

import (
	"encoding/json"
	"net/http"

	"yuyake-point/internal/pointcard/usecase"
	"yuyake-point/internal/shared/httperror"
)

// VisitorHandler adapts HTTP requests to RegisterVisitorUsecase. It holds no
// business logic: it only decodes/encodes JSON and maps errors to statuses.
type VisitorHandler struct {
	registerVisitor *usecase.RegisterVisitorUsecase
}

func NewVisitorHandler(registerVisitor *usecase.RegisterVisitorUsecase) *VisitorHandler {
	return &VisitorHandler{registerVisitor: registerVisitor}
}

func (h *VisitorHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerVisitorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.WriteStatus(w, http.StatusBadRequest, "invalid request body")
		return
	}

	v, err := h.registerVisitor.Execute(r.Context(), usecase.RegisterVisitorInput{
		Name: req.Name,
	})
	if err != nil {
		httperror.Write(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, visitorResponse{
		ID:   int64(v.ID),
		Name: v.Name,
	})
}
