package dto

type CreateShipmentRequest struct {
	OrderID string `json:"order_id" validate:"required"`
	UserID  string `json:"user_id"  validate:"required"`
	Address string `json:"address"  validate:"required"`
}

type CreateShipmentResponse struct {
	WorkflowID string `json:"workflow_id"`
	RunID      string `json:"run_id"`
	OrderID    string `json:"order_id"`
	Status     string `json:"status"`
}
