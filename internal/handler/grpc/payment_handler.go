package handler

import (
	"context"
	"strings"

	paymentv1 "paymentgrpc/gen/payment/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PaymentHandler struct {
	paymentv1.UnimplementedPaymentServiceServer

	createPayment     CreatePaymentUseCase
	getPayment        GetPaymentUseCase
	listPayments      ListPaymentsUseCase
	getPaymentHistory GetPaymentHistoryUseCase
}

func NewPaymentHandler(
	createPayment CreatePaymentUseCase,
	getPayment GetPaymentUseCase,
	listPayments ListPaymentsUseCase,
	getPaymentHistory GetPaymentHistoryUseCase,
) *PaymentHandler {

	return &PaymentHandler{
		createPayment:     createPayment,
		getPayment:        getPayment,
		listPayments:      listPayments,
		getPaymentHistory: getPaymentHistory,
	}
}

func (h *PaymentHandler) CreatePayment(
	ctx context.Context,
	req *paymentv1.CreatePaymentRequest,
) (*paymentv1.PaymentResponse, error) {

	if req == nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"request is required",
		)
	}

	orderID := strings.TrimSpace(req.OrderId)
	paymentMethod := strings.TrimSpace(req.PaymentMethod)

	if orderID == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"order id is required",
		)
	}

	if paymentMethod == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"payment method is required",
		)
	}

	payment, err := h.createPayment.Execute(
		ctx,
		orderID,
		req.Amount,
		paymentMethod,
	)
	if err != nil {
		return nil, mapGRPCError(ctx, err)
	}

	if payment == nil {
		return nil, status.Error(
			codes.Internal,
			"internal server error",
		)
	}

	return &paymentv1.PaymentResponse{
		Payment: paymentToProto(payment),
	}, nil
}

func (h *PaymentHandler) GetPayment(
	ctx context.Context,
	req *paymentv1.GetPaymentRequest,
) (*paymentv1.PaymentResponse, error) {

	if req == nil || strings.TrimSpace(req.Id) == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"payment id is required",
		)
	}

	payment, err := h.getPayment.Execute(
		ctx,
		strings.TrimSpace(req.Id),
	)
	if err != nil {
		return nil, mapGRPCError(ctx, err)
	}

	if payment == nil {
		return nil, status.Error(
			codes.Internal,
			"internal server error",
		)
	}

	return &paymentv1.PaymentResponse{
		Payment: paymentToProto(payment),
	}, nil
}

func (h *PaymentHandler) ListPayments(
	ctx context.Context,
	_ *paymentv1.ListPaymentRequest,
) (*paymentv1.ListPaymentsResponse, error) {

	payments, err := h.listPayments.Execute(ctx)
	if err != nil {
		return nil, mapGRPCError(ctx, err)
	}

	response := &paymentv1.ListPaymentsResponse{
		Payments: make(
			[]*paymentv1.Payment,
			0,
			len(payments),
		),
	}

	for _, payment := range payments {
		if payment == nil {
			continue
		}

		response.Payments = append(
			response.Payments,
			paymentToProto(payment),
		)
	}

	return response, nil
}

func (h *PaymentHandler) GetPaymentHistory(
	ctx context.Context,
	req *paymentv1.GetPaymentHistoryRequest,
) (*paymentv1.GetPaymentHistoryResponse, error) {

	if req == nil || strings.TrimSpace(req.PaymentId) == "" {
		return nil, status.Error(
			codes.InvalidArgument,
			"payment id is required",
		)
	}

	history, err := h.getPaymentHistory.Execute(
		ctx,
		strings.TrimSpace(req.PaymentId),
	)
	if err != nil {
		return nil, mapGRPCError(ctx, err)
	}

	response := &paymentv1.GetPaymentHistoryResponse{
		History: make(
			[]*paymentv1.PaymentHistoryItem,
			0,
			len(history),
		),
	}

	for _, item := range history {
		if item == nil {
			continue
		}

		response.History = append(
			response.History,
			paymentHistoryToProto(item),
		)
	}

	return response, nil
}
