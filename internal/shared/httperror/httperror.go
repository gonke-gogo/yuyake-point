package httperror

import (
	"encoding/json"
	"errors"
	"net/http"

	"yuyake-point/internal/pointcard/domain"
)

type body struct {
	Error string `json:"error"`
}

// StatusFor maps a domain/usecase error to the HTTP status code that best
// represents it. Unrecognized errors map to 500.
func StatusFor(err error) int {
	switch {
	case errors.Is(err, domain.ErrVisitorNotFound), errors.Is(err, domain.ErrEventNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrDuplicateStamp):
		return http.StatusConflict
	case errors.Is(err, domain.ErrVisitorNameRequired),
		errors.Is(err, domain.ErrEventNameRequired),
		errors.Is(err, domain.ErrEventDateRequired):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// Write resolves err's HTTP status via StatusFor and writes it as a JSON
// error body.
func Write(w http.ResponseWriter, err error) {
	WriteStatus(w, StatusFor(err), err.Error())
}

// WriteStatus writes message as a JSON error body with an explicit status,
// for failures that have no associated domain/usecase error (e.g. malformed
// request JSON).
func WriteStatus(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body{Error: message})
}
