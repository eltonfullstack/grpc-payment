package usecase

import (
	"context"
	"fmt"
	"paymentgrpc/internal/domain"
	"paymentgrpc/internal/repository"
)

type CreatePaymentUseCase struct {
	paymentRepository repository.PaymentRepository
	historyRepository repository.PaymentHistoryRepository
}

func NewCreatePaymentUseCase(
	paymentRepository repository.PaymentRepository,
	historyRepository repository.PaymentHistoryRepository,
) *CreatePaymentUseCase {
	return &CreatePaymentUseCase{
		paymentRepository: paymentRepository,
		historyRepository: historyRepository,
	}
}

func (uc *CreatePaymentUseCase) Execute(
	ctx context.Context,
	orderID string,
	amount int64,
	paymentMethod string,
) (*domain.Payment, error) {

	payment, err := domain.NewPayment(
		orderID,
		amount,
		paymentMethod,
	)

	if err != nil {
		return nil, err
	}

	if err := uc.paymentRepository.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("create payment: %w", err)
	}

	history := domain.NewPaymentHistory(
		payment.ID,
		"PAYMENT_CREATED",
		payment.Status,
	)

	if err := uc.historyRepository.Create(ctx, history); err != nil {
		return nil, fmt.Errorf("create payment history: %w", err)
	}

	return payment, nil
}
