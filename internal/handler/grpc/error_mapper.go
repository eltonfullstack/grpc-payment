package handler

import (
	"context"
	"errors"
	"log/slog"

	"paymentgrpc/internal/domain"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func mapGRPCError(
	ctx context.Context,
	err error,
) error {

	switch {
	case errors.Is(err, domain.ErrInvalidOrderID),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrInvalidPaymentMethod):

		return status.Error(
			codes.InvalidArgument,
			err.Error(),
		)

	case errors.Is(err, domain.ErrPaymentNotFound),
		errors.Is(err, domain.ErrPaymentHistoryNotFound):

		return status.Error(
			codes.NotFound,
			err.Error(),
		)

	case errors.Is(err, context.Canceled):

		return status.Error(
			codes.Canceled,
			"request canceled",
		)

	case errors.Is(err, context.DeadlineExceeded):

		return status.Error(
			codes.DeadlineExceeded,
			"request deadline exceeded",
		)

	default:
		slog.ErrorContext(
			ctx,
			"grpc request failed",
			"error", err,
		)

		return status.Error(
			codes.Internal,
			"internal server error",
		)
	}
}
