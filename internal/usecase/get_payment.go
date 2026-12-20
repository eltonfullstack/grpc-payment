package usecase

import (
	"context"
	"fmt"
	"paymentgrpc/internal/domain"
	"paymentgrpc/internal/repository"
)

type GetPaymentUseCase struct {
	repository repository.PaymentRepository
}

func NewGetPaymentUseCase(
	repository repository.PaymentRepository,
) *GetPaymentUseCase {
	return &GetPaymentUseCase{
		repository: repository,
	}
}

func (uc *GetPaymentUseCase) Execute(
	ctx context.Context,
	id string,
) (*domain.Payment, error) {
	payment, err := uc.repository.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get payment: %w", err)
	}

	return payment, nil
}
