package entities

import "time"

// Checkout represents a checkout session linking an order to its workflow execution.
type Checkout struct {
	OrderID    string
	UserID     string
	ProductID  string
	Amount     float64
	Status     string // pending | reserved | paid | confirmed | delivered | timeout | failed
	WorkflowID string
	RunID      string
}

// PaymentInfo carries payment details for charging the customer.
type PaymentInfo struct {
	OrderID       string
	Amount        float64
	TransactionID string
	Method        string
}

// DeliveryInfo carries delivery confirmation details.
type DeliveryInfo struct {
	OrderID        string
	TrackingNumber string
	DeliveredAt    time.Time
}
