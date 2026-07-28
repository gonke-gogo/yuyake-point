package domain

import "errors"

var (
	ErrVisitorNameRequired = errors.New("visitor name is required")
	ErrEventNameRequired   = errors.New("event name is required")
	ErrEventDateRequired   = errors.New("event date is required")
	ErrVisitorNotFound     = errors.New("visitor not found")
	ErrEventNotFound       = errors.New("event not found")
	ErrDuplicateStamp      = errors.New("stamp already exists for this visitor and event")
	ErrInvalidVisitorID    = errors.New("visitor id must not be zero")
	ErrInvalidStampCount   = errors.New("stamp count must not be negative")
)
