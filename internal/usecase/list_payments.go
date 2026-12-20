package usecase

import (
	"context"
	"paymentgrpc/internal/domain"
	"paymentgrpc/internal/repository"
)

type ListPaymentsUseCase struct {
	repository repository.PaymentRepository
}

func NewListPaymentsUseCase(
	repository repository.PaymentRepository,
) *ListPaymentsUseCase {
	return &ListPaymentsUseCase{
		repository: repository,
	}
}

func (uc *ListPaymentsUseCase) Execute(
	ctx context.Context,
) ([]*domain.Payment, error) {

	payments, err := uc.repository.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	return payments, nil
}
