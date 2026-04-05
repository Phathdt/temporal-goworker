package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"temporal-goworker/modules/checkout/domain/entities"
)

func TestCheckoutRepository_Save(t *testing.T) {
	tests := []struct {
		name       string
		checkouts  []*entities.Checkout
		wantErr    bool
	}{
		{
			name: "save single checkout",
			checkouts: []*entities.Checkout{
				{
					OrderID:   "order-1",
					UserID:    "user-1",
					ProductID: "prod-1",
					Amount:    99.99,
					Status:    "pending",
				},
			},
			wantErr: false,
		},
		{
			name: "save multiple checkouts",
			checkouts: []*entities.Checkout{
				{
					OrderID:   "order-1",
					UserID:    "user-1",
					ProductID: "prod-1",
					Amount:    99.99,
					Status:    "pending",
				},
				{
					OrderID:   "order-2",
					UserID:    "user-2",
					ProductID: "prod-2",
					Amount:    49.99,
					Status:    "pending",
				},
				{
					OrderID:   "order-3",
					UserID:    "user-1",
					ProductID: "prod-3",
					Amount:    199.99,
					Status:    "pending",
				},
			},
			wantErr: false,
		},
		{
			name: "save checkout with workflow info",
			checkouts: []*entities.Checkout{
				{
					OrderID:    "order-1",
					UserID:     "user-1",
					ProductID:  "prod-1",
					Amount:     99.99,
					Status:     "reserved",
					WorkflowID: "checkout-order-1",
					RunID:      "run-123",
				},
			},
			wantErr: false,
		},
		{
			name: "save checkout with delivered status",
			checkouts: []*entities.Checkout{
				{
					OrderID:    "order-1",
					UserID:     "user-1",
					ProductID:  "prod-1",
					Amount:     99.99,
					Status:     "delivered",
					WorkflowID: "checkout-order-1",
					RunID:      "run-123",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewCheckoutRepository()
			ctx := context.Background()

			for _, checkout := range tt.checkouts {
				err := repo.Save(ctx, checkout)
				if tt.wantErr {
					assert.Error(t, err)
				} else {
					require.NoError(t, err)
				}
			}
		})
	}
}

func TestCheckoutRepository_FindByOrderID(t *testing.T) {
	tests := []struct {
		name            string
		setupCheckouts  []*entities.Checkout
		orderID         string
		wantFound       bool
		wantCheckout    *entities.Checkout
	}{
		{
			name: "find existing checkout",
			setupCheckouts: []*entities.Checkout{
				{
					OrderID:   "order-1",
					UserID:    "user-1",
					ProductID: "prod-1",
					Amount:    99.99,
					Status:    "pending",
				},
			},
			orderID:   "order-1",
			wantFound: true,
			wantCheckout: &entities.Checkout{
				OrderID:   "order-1",
				UserID:    "user-1",
				ProductID: "prod-1",
				Amount:    99.99,
				Status:    "pending",
			},
		},
		{
			name: "find non-existent checkout",
			setupCheckouts: []*entities.Checkout{
				{
					OrderID:   "order-1",
					UserID:    "user-1",
					ProductID: "prod-1",
					Amount:    99.99,
					Status:    "pending",
				},
			},
			orderID:   "order-999",
			wantFound: false,
		},
		{
			name:           "find from empty repository",
			setupCheckouts: nil,
			orderID:        "order-1",
			wantFound:      false,
		},
		{
			name: "find checkout with workflow info",
			setupCheckouts: []*entities.Checkout{
				{
					OrderID:    "order-1",
					UserID:     "user-1",
					ProductID:  "prod-1",
					Amount:     99.99,
					Status:     "reserved",
					WorkflowID: "checkout-order-1",
					RunID:      "run-123",
				},
			},
			orderID:   "order-1",
			wantFound: true,
			wantCheckout: &entities.Checkout{
				OrderID:    "order-1",
				UserID:     "user-1",
				ProductID:  "prod-1",
				Amount:     99.99,
				Status:     "reserved",
				WorkflowID: "checkout-order-1",
				RunID:      "run-123",
			},
		},
		{
			name: "find checkout with delivered status",
			setupCheckouts: []*entities.Checkout{
				{
					OrderID:    "order-1",
					UserID:     "user-1",
					ProductID:  "prod-1",
					Amount:     99.99,
					Status:     "delivered",
					WorkflowID: "checkout-order-1",
					RunID:      "run-123",
				},
			},
			orderID:   "order-1",
			wantFound: true,
			wantCheckout: &entities.Checkout{
				OrderID:    "order-1",
				UserID:     "user-1",
				ProductID:  "prod-1",
				Amount:     99.99,
				Status:     "delivered",
				WorkflowID: "checkout-order-1",
				RunID:      "run-123",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewCheckoutRepository()
			ctx := context.Background()

			for _, checkout := range tt.setupCheckouts {
				_ = repo.Save(ctx, checkout)
			}

			checkout, found := repo.FindByOrderID(ctx, tt.orderID)

			assert.Equal(t, tt.wantFound, found)
			assert.Equal(t, tt.wantCheckout, checkout)
		})
	}
}

func TestCheckoutRepository_SaveAndUpdate(t *testing.T) {
	repo := NewCheckoutRepository()
	ctx := context.Background()

	checkout1 := &entities.Checkout{
		OrderID:   "order-1",
		UserID:    "user-1",
		ProductID: "prod-1",
		Amount:    99.99,
		Status:    "pending",
	}

	err := repo.Save(ctx, checkout1)
	require.NoError(t, err)

	found, ok := repo.FindByOrderID(ctx, "order-1")
	require.True(t, ok)
	assert.Equal(t, "pending", found.Status)

	// Update the checkout
	updatedCheckout := &entities.Checkout{
		OrderID:    "order-1",
		UserID:     "user-1",
		ProductID:  "prod-1",
		Amount:     99.99,
		Status:     "reserved",
		WorkflowID: "checkout-order-1",
		RunID:      "run-123",
	}

	err = repo.Save(ctx, updatedCheckout)
	require.NoError(t, err)

	found, ok = repo.FindByOrderID(ctx, "order-1")
	require.True(t, ok)
	assert.Equal(t, "reserved", found.Status)
	assert.Equal(t, "checkout-order-1", found.WorkflowID)
	assert.Equal(t, "run-123", found.RunID)
}

func TestCheckoutRepository_ConcurrentSave(t *testing.T) {
	repo := NewCheckoutRepository()
	ctx := context.Background()

	// Test concurrent saves don't cause issues
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			checkout := &entities.Checkout{
				OrderID:   "order-" + string(rune(48+id)),
				UserID:    "user-" + string(rune(48+id)),
				ProductID: "prod-" + string(rune(48+id)),
				Amount:    float64(id) * 10.0,
				Status:    "pending",
			}
			_ = repo.Save(ctx, checkout)
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all checkouts are saved
	for i := 0; i < 10; i++ {
		_, found := repo.FindByOrderID(ctx, "order-"+string(rune(48+i)))
		assert.True(t, found, "order-%d should be found", i)
	}
}

func TestCheckoutRepository_UpdateExisting(t *testing.T) {
	repo := NewCheckoutRepository()
	ctx := context.Background()

	// Save initial checkout
	checkout := &entities.Checkout{
		OrderID:   "order-1",
		UserID:    "user-1",
		ProductID: "prod-1",
		Amount:    99.99,
		Status:    "pending",
	}
	err := repo.Save(ctx, checkout)
	require.NoError(t, err)

	// Update with different status
	checkout.Status = "paid"
	err = repo.Save(ctx, checkout)
	require.NoError(t, err)

	// Verify update
	found, ok := repo.FindByOrderID(ctx, "order-1")
	require.True(t, ok)
	assert.Equal(t, "paid", found.Status)
	assert.Equal(t, 99.99, found.Amount)
	assert.Equal(t, "user-1", found.UserID)
}
