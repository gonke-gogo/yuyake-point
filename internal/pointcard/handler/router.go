package handler

import (
	"encoding/json"
	"net/http"
)

// NewRouter wires the pointcard feature's HTTP routes onto a fresh
// http.ServeMux (Go 1.22+ pattern matching, no external router library).
// It performs no business logic itself: each route is mapped straight to
// the handler method that owns it.
func NewRouter(
	visitorHandler *VisitorHandler,
	eventHandler *EventHandler,
	stampHandler *StampHandler,
	pointCardHandler *PointCardHandler,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /visitors", visitorHandler.Register)
	mux.HandleFunc("POST /events", eventHandler.Register)
	mux.HandleFunc("POST /stamps", stampHandler.Add)
	mux.HandleFunc("GET /visitors/{id}/point-card", pointCardHandler.Get)

	return mux
}

// writeJSON encodes body as JSON with the given status code. Shared by all
// handlers in this package to keep the JSON response shape consistent.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
