package handler

import (
	paymentv1 "paymentgrpc/gen/payment/v1"
	"paymentgrpc/internal/domain"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func paymentToProto(
	payment *domain.Payment,
) *paymentv1.Payment {

	if payment == nil {
		return nil
	}

	return &paymentv1.Payment{
		Id:            payment.ID,
		OrderId:       payment.OrderID,
		Amount:        payment.Amount,
		PaymentMethod: string(payment.PaymentMethod),
		Status:        string(payment.Status),
		CreatedAt:     timestamppb.New(payment.CreatedAt),
		UpdatedAt:     timestamppb.New(payment.UpdatedAt),
	}
}

func paymentHistoryToProto(
	item *domain.PaymentHistory,
) *paymentv1.PaymentHistoryItem {

	if item == nil {
		return nil
	}

	return &paymentv1.PaymentHistoryItem{
		Id:        item.ID,
		PaymentId: item.PaymentID,
		Event:     item.Event,
		Status:    string(item.Status),
		CreatedAt: timestamppb.New(item.CreatedAt),
	}
}
