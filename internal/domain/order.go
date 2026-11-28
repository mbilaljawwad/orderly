package domain

import (
	"time"
	"uuid"
)

type Order struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Status     string
	TotalMinor int
	CreatedAt  time.Time
}

func NewOrder(userID uuid.UUID, status string, totalMinor int) *Order {
	id := uuid.New()
	return &Order{
		ID:         id,
		UserID:     userID,
		Status:     status,
		TotalMinor: totalMinor,
		CreatedAt:  time.Now(),
	}
}
