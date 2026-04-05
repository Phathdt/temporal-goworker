package entities

type Refund struct {
	OrderID    string
	UserID     string
	Amount     float64
	Reason     string
	Status     string
	WorkflowID string
	RunID      string
}
