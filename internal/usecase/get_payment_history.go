package usecase

import (
	"context"
	"paymentgrpc/internal/domain"
	"paymentgrpc/internal/repository"
)

type GetPaymentHistoryUseCase struct {
	repository repository.PaymentHistoryRepository
}

func NewGetPaymentHistoryUseCase(
	repository repository.PaymentHistoryRepository,
) *GetPaymentHistoryUseCase {
	return &GetPaymentHistoryUseCase{
		repository: repository,
	}
}

func (uc *GetPaymentHistoryUseCase) Execute(
	ctx context.Context,
	paymentID string,
) ([]*domain.PaymentHistory, error) {

	history, err := uc.repository.FindByPaymentID(ctx, paymentID)
	if err != nil {
		return nil, err
	}

	return history, nil
}
