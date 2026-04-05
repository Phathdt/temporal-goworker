package domain

import "errors"

var (
	ErrCheckoutNotFound = errors.New("checkout not found")
	ErrPaymentFailed    = errors.New("payment failed")
	ErrInventoryGone    = errors.New("inventory no longer available")
)
