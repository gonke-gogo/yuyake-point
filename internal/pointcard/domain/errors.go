package domain

import "errors"

var (
	ErrVisitorNameRequired = errors.New("visitor name is required")
	ErrEventNameRequired   = errors.New("event name is required")
	ErrEventDateRequired   = errors.New("event date is required")
	ErrVisitorNotFound     = errors.New("visitor not found")
	ErrEventNotFound       = errors.New("event not found")
	ErrDuplicateStamp      = errors.New("stamp already exists for this visitor and event")
)
