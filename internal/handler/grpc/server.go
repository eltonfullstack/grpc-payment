package handler

import (
	paymentv1 "paymentgrpc/gen/payment/v1"

	"google.golang.org/grpc"
)

func NewServer(
	paymentHandler *PaymentHandler,
	opts ...grpc.ServerOption,
) *grpc.Server {
	server := grpc.NewServer(opts...)

	paymentv1.RegisterPaymentServiceServer(
		server,
		paymentHandler,
	)

	return server
}
