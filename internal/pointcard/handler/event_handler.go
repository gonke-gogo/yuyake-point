package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"yuyake-point/internal/pointcard/usecase"
	"yuyake-point/internal/shared/httperror"
)

// eventDateLayout is the wire format for event_date, matching the DATE
// column in the events table.
const eventDateLayout = "2006-01-02"

// EventHandler adapts HTTP requests to RegisterEventUsecase. It holds no
// business logic: it only decodes/encodes JSON and maps errors to statuses.
type EventHandler struct {
	registerEvent *usecase.RegisterEventUsecase
}

func NewEventHandler(registerEvent *usecase.RegisterEventUsecase) *EventHandler {
	return &EventHandler{registerEvent: registerEvent}
}

func (h *EventHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httperror.WriteStatus(w, http.StatusBadRequest, "invalid request body")
		return
	}

	eventDate, err := time.Parse(eventDateLayout, req.EventDate)
	if err != nil {
		httperror.WriteStatus(w, http.StatusBadRequest, "event_date must be in YYYY-MM-DD format")
		return
	}

	e, err := h.registerEvent.Execute(r.Context(), usecase.RegisterEventInput{
		Name:      req.Name,
		EventDate: eventDate,
	})
	if err != nil {
		httperror.Write(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, eventResponse{
		ID:        int64(e.ID),
		Name:      e.Name,
		EventDate: e.EventDate.Format(eventDateLayout),
	})
}
