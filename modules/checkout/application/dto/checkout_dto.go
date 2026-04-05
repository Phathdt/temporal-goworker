package dto

// StartCheckoutRequest is the HTTP request body for POST /api/v1/checkout.
type StartCheckoutRequest struct {
	OrderID   string  `json:"order_id"   validate:"required"`
	UserID    string  `json:"user_id"    validate:"required"`
	ProductID string  `json:"product_id" validate:"required"`
	Amount    float64 `json:"amount"     validate:"required,gt=0"`
}

// PaymentWebhookRequest is the body of POST /api/v1/webhooks/payment.
type PaymentWebhookRequest struct {
	OrderID       string  `json:"order_id"`
	Amount        float64 `json:"amount"`
	TransactionID string  `json:"transaction_id"`
	Method        string  `json:"method"`
	Status        string  `json:"status"` // "SUCCESS" | "FAILED"
}
