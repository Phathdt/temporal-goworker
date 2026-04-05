package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"temporal-goworker/modules/refunds/domain/entities"
)

func TestRefundRepository_Save(t *testing.T) {
	tests := []struct {
		name    string
		refunds []*entities.Refund
		wantErr bool
	}{
		{
			name: "save single refund",
			refunds: []*entities.Refund{
				{
					OrderID: "order-1",
					UserID:  "user-1",
					Amount:  99.99,
					Reason:  "defective",
					Status:  "pending",
				},
			},
			wantErr: false,
		},
		{
			name: "save multiple refunds",
			refunds: []*entities.Refund{
				{
					OrderID: "order-1",
					UserID:  "user-1",
					Amount:  99.99,
					Reason:  "defective",
					Status:  "pending",
				},
				{
					OrderID: "order-2",
					UserID:  "user-2",
					Amount:  49.99,
					Reason:  "changed mind",
					Status:  "pending",
				},
			},
			wantErr: false,
		},
		{
			name: "save refund with workflow info",
			refunds: []*entities.Refund{
				{
					OrderID:    "order-1",
					UserID:     "user-1",
					Amount:     99.99,
					Reason:     "defective",
					Status:     "processing",
					WorkflowID: "refund-order-1",
					RunID:      "run-456",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewRefundRepository()
			ctx := context.Background()

			for _, refund := range tt.refunds {
				err := repo.Save(ctx, refund)
				if tt.wantErr {
					assert.Error(t, err)
				} else {
					require.NoError(t, err)
				}
			}
		})
	}
}

func TestRefundRepository_FindByOrderID(t *testing.T) {
	tests := []struct {
		name         string
		setupRefunds []*entities.Refund
		orderID      string
		wantFound    bool
		wantRefund   *entities.Refund
	}{
		{
			name: "find existing refund",
			setupRefunds: []*entities.Refund{
				{
					OrderID: "order-1",
					UserID:  "user-1",
					Amount:  99.99,
					Reason:  "defective",
					Status:  "pending",
				},
			},
			orderID:   "order-1",
			wantFound: true,
			wantRefund: &entities.Refund{
				OrderID: "order-1",
				UserID:  "user-1",
				Amount:  99.99,
				Reason:  "defective",
				Status:  "pending",
			},
		},
		{
			name: "find non-existent refund",
			setupRefunds: []*entities.Refund{
				{
					OrderID: "order-1",
					UserID:  "user-1",
					Amount:  99.99,
					Reason:  "defective",
					Status:  "pending",
				},
			},
			orderID:    "order-999",
			wantFound:  false,
			wantRefund: nil,
		},
		{
			name:         "find from empty repository",
			setupRefunds: nil,
			orderID:      "order-1",
			wantFound:    false,
			wantRefund:   nil,
		},
		{
			name: "find refund with workflow info",
			setupRefunds: []*entities.Refund{
				{
					OrderID:    "order-1",
					UserID:     "user-1",
					Amount:     99.99,
					Reason:     "defective",
					Status:     "processing",
					WorkflowID: "refund-order-1",
					RunID:      "run-456",
				},
			},
			orderID:   "order-1",
			wantFound: true,
			wantRefund: &entities.Refund{
				OrderID:    "order-1",
				UserID:     "user-1",
				Amount:     99.99,
				Reason:     "defective",
				Status:     "processing",
				WorkflowID: "refund-order-1",
				RunID:      "run-456",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewRefundRepository()
			ctx := context.Background()

			for _, refund := range tt.setupRefunds {
				_ = repo.Save(ctx, refund)
			}

			refund, found := repo.FindByOrderID(ctx, tt.orderID)

			assert.Equal(t, tt.wantFound, found)
			assert.Equal(t, tt.wantRefund, refund)
		})
	}
}

func TestRefundRepository_SaveAndUpdate(t *testing.T) {
	repo := NewRefundRepository()
	ctx := context.Background()

	refund1 := &entities.Refund{
		OrderID: "order-1",
		UserID:  "user-1",
		Amount:  99.99,
		Reason:  "defective",
		Status:  "pending",
	}

	err := repo.Save(ctx, refund1)
	require.NoError(t, err)

	found, ok := repo.FindByOrderID(ctx, "order-1")
	require.True(t, ok)
	assert.Equal(t, "pending", found.Status)

	// Update the refund
	updatedRefund := &entities.Refund{
		OrderID:    "order-1",
		UserID:     "user-1",
		Amount:     99.99,
		Reason:     "defective",
		Status:     "processing",
		WorkflowID: "refund-order-1",
		RunID:      "run-456",
	}

	err = repo.Save(ctx, updatedRefund)
	require.NoError(t, err)

	found, ok = repo.FindByOrderID(ctx, "order-1")
	require.True(t, ok)
	assert.Equal(t, "processing", found.Status)
	assert.Equal(t, "refund-order-1", found.WorkflowID)
	assert.Equal(t, "run-456", found.RunID)
}

func TestRefundRepository_ConcurrentSave(t *testing.T) {
	repo := NewRefundRepository()
	ctx := context.Background()

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			refund := &entities.Refund{
				OrderID: "order-" + string(rune(id)),
				UserID:  "user-" + string(rune(id)),
				Amount:  float64(id) * 10.0,
				Reason:  "defective",
				Status:  "pending",
			}
			_ = repo.Save(ctx, refund)
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all refunds are saved
	for i := 0; i < 10; i++ {
		_, found := repo.FindByOrderID(ctx, "order-"+string(rune(i)))
		assert.True(t, found, "refund for order-%d should be found", i)
	}
}

func TestRefundRepository_MultipleOrdersWithDifferentReasons(t *testing.T) {
	repo := NewRefundRepository()
	ctx := context.Background()

	reasons := []string{"defective", "changed mind", "late delivery", "damaged"}

	for i, reason := range reasons {
		orderID := "order-" + string(rune(i))
		refund := &entities.Refund{
			OrderID: orderID,
			UserID:  "user-" + string(rune(i)),
			Amount:  99.99,
			Reason:  reason,
			Status:  "pending",
		}
		_ = repo.Save(ctx, refund)
	}

	// Verify each refund has correct reason
	for i, expectedReason := range reasons {
		orderID := "order-" + string(rune(i))
		found, ok := repo.FindByOrderID(ctx, orderID)
		require.True(t, ok)
		assert.Equal(t, expectedReason, found.Reason)
	}
}
