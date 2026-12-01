package domain

import (
	"time"
	"uuid"
)

type Jobs struct {
	ID           uuid.UUID
	Type         string
	Payload      map[string]any
	Status       string //maybe change this to an enum later
	RetryCount   int8
	CreatedAt    time.Time
	UpdatedAt    *time.Time
	ErrorMessage *string
}
