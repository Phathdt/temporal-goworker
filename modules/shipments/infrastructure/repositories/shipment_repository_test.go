package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"temporal-goworker/modules/shipments/domain/entities"
)

func TestShipmentRepository_Save(t *testing.T) {
	tests := []struct {
		name      string
		shipments []*entities.Shipment
		wantErr   bool
	}{
		{
			name: "save single shipment",
			shipments: []*entities.Shipment{
				{
					OrderID: "order-1",
					UserID:  "user-1",
					Address: "123 Main St",
					Status:  "pending",
				},
			},
			wantErr: false,
		},
		{
			name: "save multiple shipments",
			shipments: []*entities.Shipment{
				{
					OrderID: "order-1",
					UserID:  "user-1",
					Address: "123 Main St",
					Status:  "pending",
				},
				{
					OrderID: "order-2",
					UserID:  "user-2",
					Address: "456 Oak Ave",
					Status:  "pending",
				},
			},
			wantErr: false,
		},
		{
			name: "save shipment with workflow info",
			shipments: []*entities.Shipment{
				{
					OrderID:    "order-1",
					UserID:     "user-1",
					Address:    "123 Main St",
					Status:     "processing",
					WorkflowID: "shipment-order-1",
					RunID:      "run-999",
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewShipmentRepository()
			ctx := context.Background()

			for _, shipment := range tt.shipments {
				err := repo.Save(ctx, shipment)
				if tt.wantErr {
					assert.Error(t, err)
				} else {
					require.NoError(t, err)
				}
			}
		})
	}
}

func TestShipmentRepository_FindByOrderID(t *testing.T) {
	tests := []struct {
		name           string
		setupShipments []*entities.Shipment
		orderID        string
		wantFound      bool
		wantShipment   *entities.Shipment
	}{
		{
			name: "find existing shipment",
			setupShipments: []*entities.Shipment{
				{
					OrderID: "order-1",
					UserID:  "user-1",
					Address: "123 Main St",
					Status:  "pending",
				},
			},
			orderID:   "order-1",
			wantFound: true,
			wantShipment: &entities.Shipment{
				OrderID: "order-1",
				UserID:  "user-1",
				Address: "123 Main St",
				Status:  "pending",
			},
		},
		{
			name: "find non-existent shipment",
			setupShipments: []*entities.Shipment{
				{
					OrderID: "order-1",
					UserID:  "user-1",
					Address: "123 Main St",
					Status:  "pending",
				},
			},
			orderID:      "order-999",
			wantFound:    false,
			wantShipment: nil,
		},
		{
			name:           "find from empty repository",
			setupShipments: nil,
			orderID:        "order-1",
			wantFound:      false,
			wantShipment:   nil,
		},
		{
			name: "find shipment with workflow info",
			setupShipments: []*entities.Shipment{
				{
					OrderID:    "order-1",
					UserID:     "user-1",
					Address:    "123 Main St",
					Status:     "processing",
					WorkflowID: "shipment-order-1",
					RunID:      "run-999",
				},
			},
			orderID:   "order-1",
			wantFound: true,
			wantShipment: &entities.Shipment{
				OrderID:    "order-1",
				UserID:     "user-1",
				Address:    "123 Main St",
				Status:     "processing",
				WorkflowID: "shipment-order-1",
				RunID:      "run-999",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewShipmentRepository()
			ctx := context.Background()

			for _, shipment := range tt.setupShipments {
				_ = repo.Save(ctx, shipment)
			}

			shipment, found := repo.FindByOrderID(ctx, tt.orderID)

			assert.Equal(t, tt.wantFound, found)
			assert.Equal(t, tt.wantShipment, shipment)
		})
	}
}

func TestShipmentRepository_SaveAndUpdate(t *testing.T) {
	repo := NewShipmentRepository()
	ctx := context.Background()

	shipment1 := &entities.Shipment{
		OrderID: "order-1",
		UserID:  "user-1",
		Address: "123 Main St",
		Status:  "pending",
	}

	err := repo.Save(ctx, shipment1)
	require.NoError(t, err)

	found, ok := repo.FindByOrderID(ctx, "order-1")
	require.True(t, ok)
	assert.Equal(t, "pending", found.Status)

	// Update the shipment
	updatedShipment := &entities.Shipment{
		OrderID:    "order-1",
		UserID:     "user-1",
		Address:    "123 Main St",
		Status:     "processing",
		WorkflowID: "shipment-order-1",
		RunID:      "run-999",
	}

	err = repo.Save(ctx, updatedShipment)
	require.NoError(t, err)

	found, ok = repo.FindByOrderID(ctx, "order-1")
	require.True(t, ok)
	assert.Equal(t, "processing", found.Status)
	assert.Equal(t, "shipment-order-1", found.WorkflowID)
	assert.Equal(t, "run-999", found.RunID)
}

func TestShipmentRepository_ConcurrentSave(t *testing.T) {
	repo := NewShipmentRepository()
	ctx := context.Background()

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(id int) {
			shipment := &entities.Shipment{
				OrderID: "order-" + string(rune(id)),
				UserID:  "user-" + string(rune(id)),
				Address: "Address-" + string(rune(id)),
				Status:  "pending",
			}
			_ = repo.Save(ctx, shipment)
			done <- true
		}(i)
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all shipments are saved
	for i := 0; i < 10; i++ {
		_, found := repo.FindByOrderID(ctx, "order-"+string(rune(i)))
		assert.True(t, found, "shipment for order-%d should be found", i)
	}
}

func TestShipmentRepository_WithDifferentAddresses(t *testing.T) {
	repo := NewShipmentRepository()
	ctx := context.Background()

	addresses := []string{
		"123 Main St",
		"456 Oak Ave",
		"789 Pine Rd",
		"321 Elm Blvd",
	}

	for i, address := range addresses {
		orderID := "order-" + string(rune(i))
		shipment := &entities.Shipment{
			OrderID: orderID,
			UserID:  "user-" + string(rune(i)),
			Address: address,
			Status:  "pending",
		}
		_ = repo.Save(ctx, shipment)
	}

	// Verify each shipment has correct address
	for i, expectedAddress := range addresses {
		orderID := "order-" + string(rune(i))
		found, ok := repo.FindByOrderID(ctx, orderID)
		require.True(t, ok)
		assert.Equal(t, expectedAddress, found.Address)
	}
}
