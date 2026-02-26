package domain

import "errors"

var (
	ErrInvalidOrder   = errors.New("invalid order")
	ErrOrderNotFound  = errors.New("order not found")
	ErrInvalidTransition = errors.New("invalid order status transition")
)
