package domain

import "time"

type EventID int64

type Event struct {
	ID        EventID
	Name      string
	EventDate time.Time
}

func NewEvent(name string, eventDate time.Time) (*Event, error) {
	if name == "" {
		return nil, ErrEventNameRequired
	}
	if eventDate.IsZero() {
		return nil, ErrEventDateRequired
	}
	return &Event{Name: name, EventDate: eventDate}, nil
}
