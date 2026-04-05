package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"temporal-goworker/modules/orders/domain/entities"
)

func TestOrderRepository_Save(t *testing.T) {
	tests := []struct {
		name    string
		orders  []*entities.Order
		wantErr bool
	}{
		{
			name: "save single order",
			orders: []*entities.Order{
				{
					OrderID:   "order-1",
					UserID:    "user-1",
					Amount:    99.99,
					ProductID: "prod-1",
					Status:    "pending",
				},
			},
			wantErr: false,
		},
		{
			name: "save multiple orders",
			orders: []*entities.Order{
				{
					OrderID:   "order-1",
					UserID:    "user-1",
					Amount:    99.99,
					ProductID: "prod-1",
					Status:    "pending",
				},
				{
					OrderID:   "order-2",
					UserID:    "user-2",
					Amount:    49.99,
					ProductID: "prod-2",
					Status:    "pending",
				},
				{
					OrderID:   "order-3",
					UserID:    "user-1",
					Amount:    199.99,
					ProductID: "prod-3",
					Status:    "pending",
				},
			},
			wantErr: false,
		},
		{
			name: "save order with workflow info",
			orders: []*entities.Order{
				{
					OrderID:    "order-1",
					UserID:     "user-1",
					Amount:     99.99,
					ProductID:  "prod-1",
					Status:     "processing",
					WorkflowID: "order-order-1",
					RunID:      "run-123",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewOrderRepository()
			ctx := context.Background()

			for _, order := range tt.orders {
				err := repo.Save(ctx, order)
				if tt.wantErr {
					assert.Error(t, err)
				} else {
					require.NoError(t, err)
				}
			}
		})
	}
}

func TestOrderRepository_FindByID(t *testing.T) {
	tests := []struct {
		name        string
		setupOrders []*entities.Order
		orderID     string
		wantFound   bool
		wantOrder   *entities.Order
	}{
		{
			name: "find existing order",
			setupOrders: []*entities.Order{
				{
					OrderID:   "order-1",
					UserID:    "user-1",
					Amount:    99.99,
					ProductID: "prod-1",
					Status:    "pending",
				},
			},
			orderID:   "order-1",
			wantFound: true,
			wantOrder: &entities.Order{
				OrderID:   "order-1",
				UserID:    "user-1",
				Amount:    99.99,
				ProductID: "prod-1",
				Status:    "pending",
			},
		},
		{
			name: "find non-existent order",
			setupOrders: []*entities.Order{
				{
					OrderID:   "order-1",
					UserID:    "user-1",
					Amount:    99.99,
					ProductID: "prod-1",
					Status:    "pending",
				},
			},
			orderID:   "order-999",
			wantFound: false,
			wantOrder: nil,
		},
		{
			name:        "find from empty repository",
			setupOrders: nil,
			orderID:     "order-1",
			wantFound:   false,
			wantOrder:   nil,
		},
		{
			name: "find order with workflow info",
			setupOrders: []*entities.Order{
				{
					OrderID:    "order-1",
					UserID:     "user-1",
					Amount:     99.99,
					ProductID:  "prod-1",
					Status:     "processing",
					WorkflowID: "order-order-1",
					RunID:      "run-123",
				},
			},
			orderID:   "order-1",
			wantFound: true,
			wantOrder: &entities.Order{
				OrderID:    "order-1",
				UserID:     "user-1",
				Amount:     99.99,
				ProductID:  "prod-1",
				Status:     "processing",
				WorkflowID: "order-order-1",
				RunID:      "run-123",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewOrderRepository()
			ctx := context.Background()

			for _, order := range tt.setupOrders {
				_ = repo.Save(ctx, order)
			}

			order, found := repo.FindByID(ctx, tt.orderID)

			assert.Equal(t, tt.wantFound, found)
			assert.Equal(t, tt.wantOrder, order)
		})
	}
}

func TestOrderRepository_SaveAndUpdate(t *testing.T) {
	repo := NewOrderRepository()
	ctx := context.Background()

	order1 := &entities.Order{
		OrderID:   "order-1",
		UserID:    "user-1",
		Amount:    99.99,
		ProductID: "prod-1",
		Status:    "pending",
	}

	err := repo.Save(ctx, order1)
	require.NoError(t, err)

	found, ok := repo.FindByID(ctx, "order-1")
	require.True(t, ok)
	assert.Equal(t, "pending", found.Status)

	// Update the order
	updatedOrder := &entities.Order{
		OrderID:    "order-1",
		UserID:     "user-1",
		Amount:     99.99,
		ProductID:  "prod-1",
		Status:     "processing",
		WorkflowID: "order-order-1",
		RunID:      "run-123",
	}

	err = repo.Save(ctx, updatedOrder)
	require.NoError(t, err)

	found, ok = repo.FindByID(ctx, "order-1")
	require.True(t, ok)
	assert.Equal(t, "processing", found.Status)
	assert.Equal(t, "order-order-1", found.WorkflowID)
	assert.Equal(t, "run-123", found.RunID)
}

func TestOrderRepository_ConcurrentSave(t *testing.T) {
	repo := NewOrderRepository()
	ctx := context.Background()

	// Test concurrent saves don't cause issues
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			order := &entities.Order{
				OrderID:   "order-" + string(rune(id)),
				UserID:    "user-" + string(rune(id)),
				Amount:    float64(id) * 10.0,
				ProductID: "prod-" + string(rune(id)),
				Status:    "pending",
			}
			_ = repo.Save(ctx, order)
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all orders are saved
	for i := 0; i < 10; i++ {
		_, found := repo.FindByID(ctx, "order-"+string(rune(i)))
		assert.True(t, found, "order-%d should be found", i)
	}
}
