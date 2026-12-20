package domain

import (
	"time"

	"github.com/google/uuid"
)

type PaymentHistory struct {
	ID        string
	PaymentID string
	Event     string
	Status    PaymentStatus
	CreatedAt time.Time
}

func NewPaymentHistory(
	paymentID string,
	event string,
	status PaymentStatus,
) *PaymentHistory {
	return &PaymentHistory{
		ID:        uuid.NewString(),
		PaymentID: paymentID,
		Event:     event,
		Status:    status,
		CreatedAt: time.Now().UTC(),
	}
}
