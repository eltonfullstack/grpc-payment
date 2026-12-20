package handler

import (
	"context"

	"paymentgrpc/internal/domain"
)

type CreatePaymentUseCase interface {
	Execute(
		ctx context.Context,
		orderID string,
		amount int64,
		paymentMethod string,
	) (*domain.Payment, error)
}

type GetPaymentUseCase interface {
	Execute(
		ctx context.Context,
		id string,
	) (*domain.Payment, error)
}

type ListPaymentsUseCase interface {
	Execute(
		ctx context.Context,
	) ([]*domain.Payment, error)
}

type GetPaymentHistoryUseCase interface {
	Execute(
		ctx context.Context,
		paymentID string,
	) ([]*domain.PaymentHistory, error)
}
