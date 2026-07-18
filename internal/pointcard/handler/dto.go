package handler

// Request/response DTOs for the pointcard HTTP API. These types only carry
// JSON shape; converting them to/from usecase input/output happens in each
// handler function.

type registerVisitorRequest struct {
	Name string `json:"name"`
}

type visitorResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type registerEventRequest struct {
	Name      string `json:"name"`
	EventDate string `json:"event_date"` // YYYY-MM-DD
}

type eventResponse struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	EventDate string `json:"event_date"`
}

type addStampRequest struct {
	VisitorID int64 `json:"visitor_id"`
	EventID   int64 `json:"event_id"`
}

type stampResponse struct {
	ID        int64  `json:"id"`
	VisitorID int64  `json:"visitor_id"`
	EventID   int64  `json:"event_id"`
	StampedAt string `json:"stamped_at"`
}

type pointCardResponse struct {
	VisitorID  int64  `json:"visitor_id"`
	StampCount int    `json:"stamp_count"`
	Status     string `json:"status"`
}
