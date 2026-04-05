package entities

type Order struct {
	OrderID    string
	UserID     string
	Amount     float64
	ProductID  string
	Status     string
	WorkflowID string
	RunID      string
}
