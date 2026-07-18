package domain

import "time"

type StampID int64

type Stamp struct {
	ID        StampID
	VisitorID VisitorID
	EventID   EventID
	StampedAt time.Time
}

func NewStamp(visitorID VisitorID, eventID EventID, stampedAt time.Time) *Stamp {
	return &Stamp{
		VisitorID: visitorID,
		EventID:   eventID,
		StampedAt: stampedAt,
	}
}
