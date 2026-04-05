package dto

type CreateRefundRequest struct {
	OrderID string  `json:"order_id" validate:"required"`
	UserID  string  `json:"user_id"  validate:"required"`
	Amount  float64 `json:"amount"   validate:"required,gt=0"`
	Reason  string  `json:"reason"`
}

type CreateRefundResponse struct {
	WorkflowID string `json:"workflow_id"`
	RunID      string `json:"run_id"`
	OrderID    string `json:"order_id"`
	Status     string `json:"status"`
}
