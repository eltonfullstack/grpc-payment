package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string
type PaymentMethod string

const (
	PaymentPending  PaymentStatus = "PENDING"
	PaymentApproved PaymentStatus = "APPROVED"
	PaymentRejected PaymentStatus = "REJECTED"
)

const (
	PaymentPIX        PaymentMethod = "PIX"
	PaymentCreditCard PaymentMethod = "CREDIT_CARD"
)

type Payment struct {
	ID            string
	OrderID       string
	Amount        int64
	PaymentMethod PaymentMethod
	Status        PaymentStatus
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func NewPayment(
	orderID string,
	amount int64,
	paymentMethod string,
) (*Payment, error) {

	orderID = strings.TrimSpace(orderID)

	if orderID == "" {
		return nil, ErrInvalidOrderID
	}

	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	method := PaymentMethod(
		strings.ToUpper(strings.TrimSpace(paymentMethod)),
	)

	if method != PaymentPIX && method != PaymentCreditCard {
		return nil, ErrInvalidPaymentMethod
	}

	now := time.Now().UTC()

	return &Payment{
		ID:            uuid.NewString(),
		OrderID:       orderID,
		Amount:        amount,
		PaymentMethod: method,
		Status:        PaymentPending,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}
