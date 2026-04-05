package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/client"

	"temporal-goworker/modules/shipments/domain/entities"
	shipmentmocks "temporal-goworker/modules/shipments/domain/interfaces/mocks"
	temporalmocks "temporal-goworker/pkg/temporal/mocks"
)

// mockShipmentWorkflowRun is a minimal test double for client.WorkflowRun.
type mockShipmentWorkflowRun struct {
	id    string
	runID string
	mock.Mock
}

func (m *mockShipmentWorkflowRun) GetID() string    { return m.id }
func (m *mockShipmentWorkflowRun) GetRunID() string { return m.runID }

func (m *mockShipmentWorkflowRun) Get(ctx context.Context, valuePtr interface{}) error {
	return m.Called(ctx, valuePtr).Error(0)
}

func (m *mockShipmentWorkflowRun) GetWithOptions(ctx context.Context, valuePtr interface{}, opts client.WorkflowRunGetOptions) error {
	return m.Called(ctx, valuePtr, opts).Error(0)
}

// ── CreateShipment ─────────────────────────────────────────────────────────

func TestCreateShipment_HappyPath_SuccessfullyCreatesShipmentAndExecutesWorkflow(t *testing.T) {
	mockRepo := shipmentmocks.NewMockShipmentRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockShipmentWorkflowRun{id: "shipment-order-123", runID: "ship-run-123"}

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(s *entities.Shipment) bool {
			return s.OrderID == "order-123" && s.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.MatchedBy(func(opts client.StartWorkflowOptions) bool {
			return opts.ID == "shipment-order-123"
		}), mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(s *entities.Shipment) bool {
			return s.OrderID == "order-123" && s.Status == "processing"
		})).
		Return(nil).Once()

	svc := NewShipmentService(mockRepo, mockTC)
	result, err := svc.CreateShipment(context.Background(), "order-123", "user-456", "123 Main St")

	assert.NoError(t, err)
	assert.Equal(t, "shipment-order-123", result.GetID())
	assert.Equal(t, "ship-run-123", result.GetRunID())
}

func TestCreateShipment_FirstSaveFails_ReturnsErrorWithoutWorkflow(t *testing.T) {
	mockRepo := shipmentmocks.NewMockShipmentRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	saveErr := errors.New("db unavailable")

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(s *entities.Shipment) bool {
			return s.Status == "pending"
		})).
		Return(saveErr).Once()

	svc := NewShipmentService(mockRepo, mockTC)
	result, err := svc.CreateShipment(context.Background(), "order-123", "user-456", "123 Main St")

	assert.ErrorIs(t, err, saveErr)
	assert.Nil(t, result)
}

func TestCreateShipment_WorkflowExecuteFails_ReturnsError(t *testing.T) {
	mockRepo := shipmentmocks.NewMockShipmentRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	wfErr := errors.New("shipment workflow submission failed")

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(s *entities.Shipment) bool {
			return s.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, wfErr).Once()

	svc := NewShipmentService(mockRepo, mockTC)
	result, err := svc.CreateShipment(context.Background(), "order-123", "user-456", "123 Main St")

	assert.ErrorIs(t, err, wfErr)
	assert.Nil(t, result)
}

func TestCreateShipment_SecondSaveFails_StillReturnsWorkflowRun(t *testing.T) {
	mockRepo := shipmentmocks.NewMockShipmentRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockShipmentWorkflowRun{id: "shipment-order-123", runID: "ship-run-123"}

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(s *entities.Shipment) bool {
			return s.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(s *entities.Shipment) bool {
			return s.Status == "processing"
		})).
		Return(errors.New("second save failed")).Once()

	svc := NewShipmentService(mockRepo, mockTC)
	result, err := svc.CreateShipment(context.Background(), "order-123", "user-456", "123 Main St")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "shipment-order-123", result.GetID())
}

func TestCreateShipment_VariousAddresses_CreatesShipmentCorrectly(t *testing.T) {
	cases := []struct {
		name    string
		address string
	}{
		{"simple address", "123 Main St"},
		{"full address", "123 Main St, City, State 12345"},
		{"international address", "123 Main St, London, UK SW1A 1AA"},
		{"apartment address", "456 Oak Ave, Apt 7B, New York, NY 10001"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := shipmentmocks.NewMockShipmentRepository(t)
			mockTC := temporalmocks.NewMockClient(t)
			mockWFRun := &mockShipmentWorkflowRun{id: "shipment-order-123", runID: "ship-run-123"}

			mockRepo.EXPECT().
				Save(mock.Anything, mock.MatchedBy(func(s *entities.Shipment) bool {
					return s.Status == "pending" && s.Address == tc.address
				})).
				Return(nil).Once()

			mockTC.EXPECT().
				ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return(mockWFRun, nil).Once()

			mockRepo.EXPECT().
				Save(mock.Anything, mock.MatchedBy(func(s *entities.Shipment) bool {
					return s.Status == "processing"
				})).
				Return(nil).Once()

			svc := NewShipmentService(mockRepo, mockTC)
			result, err := svc.CreateShipment(context.Background(), "order-123", "user-456", tc.address)

			assert.NoError(t, err)
			assert.NotNil(t, result)
		})
	}
}

func TestCreateShipment_PreservesEntityDataAcrossBothSaves(t *testing.T) {
	// Verifies both pending and processing saves carry the correct field values.
	mockRepo := shipmentmocks.NewMockShipmentRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockShipmentWorkflowRun{id: "shipment-order-123", runID: "ship-run-123"}

	var saved []*entities.Shipment
	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(s *entities.Shipment) bool {
			saved = append(saved, s)
			return true
		})).
		Return(nil).Times(2)

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	svc := NewShipmentService(mockRepo, mockTC)
	_, err := svc.CreateShipment(context.Background(), "order-123", "user-456", "123 Main St, City, State 12345")

	assert.NoError(t, err)
	assert.Len(t, saved, 2)

	// first save — pending, no workflow IDs yet
	assert.Equal(t, "order-123", saved[0].OrderID)
	assert.Equal(t, "user-456", saved[0].UserID)
	assert.Equal(t, "123 Main St, City, State 12345", saved[0].Address)
	assert.Equal(t, "pending", saved[0].Status)

	// second save — processing, workflow IDs populated
	assert.Equal(t, "order-123", saved[1].OrderID)
	assert.Equal(t, "processing", saved[1].Status)
	assert.Equal(t, "shipment-order-123", saved[1].WorkflowID)
	assert.Equal(t, "ship-run-123", saved[1].RunID)
}

func TestCreateShipment_WorkflowIDPrefixedWithShipment(t *testing.T) {
	// Confirm the workflow ID is formatted as "shipment-{orderID}".
	mockRepo := shipmentmocks.NewMockShipmentRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockShipmentWorkflowRun{id: "shipment-order-xyz", runID: "run-xyz"}

	mockRepo.EXPECT().Save(mock.Anything, mock.Anything).Return(nil).Times(2)

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.MatchedBy(func(opts client.StartWorkflowOptions) bool {
			return opts.ID == "shipment-order-xyz"
		}), mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	svc := NewShipmentService(mockRepo, mockTC)
	_, err := svc.CreateShipment(context.Background(), "order-xyz", "user-1", "1 Test Rd")

	assert.NoError(t, err)
}
