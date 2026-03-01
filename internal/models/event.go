package models

import (
	"fmt"
	"time"
)

type Event struct {
	Time        time.Time `json:"time"`
	UUID        string    `json:"uuid"`
	ID          int64     `json:"id"`
	Active      bool      `json:"active"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	Description string    `json:"description"`
	Credits     float64   `json:"credits"`
}

// GetBatchKey returns the interval key for this event
func (e *Event) GetBatchKey(interval time.Duration) string {
	truncated := e.Time.Truncate(interval)
	return truncated.Format("2006-01-02T15-04-05")
}

func (e *Event) String() string {
	return fmt.Sprintf("Event{Time: %s, UUID: %s, ID: %d, Active: %t, Email: %s}",
		e.Time.Format(time.RFC3339), e.UUID, e.ID, e.Active, e.Email)
}
