package repository

import (
	"context"
	"paymentgrpc/internal/domain"
)

type PaymentHistoryRepository interface {
	Create(ctx context.Context, paymentHistory *domain.PaymentHistory) error
	FindByPaymentID(ctx context.Context, paymentID string) ([]*domain.PaymentHistory, error)
}
