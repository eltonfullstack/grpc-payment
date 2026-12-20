package domain

import "errors"

var (
	ErrInvalidPayment         = errors.New("invalid payment")
	ErrPaymentNotFound        = errors.New("payment not found")
	ErrInvalidOrderID         = errors.New("invalid order id")
	ErrInvalidAmount          = errors.New("invalid amount")
	ErrInvalidPaymentMethod   = errors.New("invalid payment method")
	ErrPaymentHistoryNotFound = errors.New("payment history not found")
)
