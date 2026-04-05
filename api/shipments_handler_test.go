package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/client"
	shipmentsdto "temporal-goworker/modules/shipments/application/dto"
	"temporal-goworker/modules/shipments/domain/interfaces/mocks"
	"temporal-goworker/pkg/logger"
)

// mockShipmentWorkflowRun is a test double for client.WorkflowRun.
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

func TestShipmentsHandler_ShipOrder_Success(t *testing.T) {
	// Setup
	mockShipmentSvc := mocks.NewMockShipmentService(t)
	mockLogger := logger.New("plain", "error")

	// Mock WorkflowRun
	mockWFRun := &mockShipmentWorkflowRun{id: "workflow-ship-123", runID: "run-ship-456"}

	req := shipmentsdto.CreateShipmentRequest{
		UserID:  "user-1",
		Address: "123 Main St, Boston, MA",
	}

	mockShipmentSvc.On("CreateShipment", mock.Anything, "order-1", "user-1", "123 Main St, Boston, MA").
		Return(mockWFRun, nil)

	// Create fiber app and handler
	app := fiber.New()
	handler := NewShipmentsHandler(mockLogger, mockShipmentSvc)
	handler.RegisterRoutes(app)

	// Request
	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders/order-1/ship", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusAccepted, resp.StatusCode)

	// Verify response body
	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, "workflow-ship-123", respBody["workflow_id"])
	assert.Equal(t, "run-ship-456", respBody["run_id"])
	assert.Equal(t, "order-1", respBody["order_id"])
	assert.Equal(t, "processing", respBody["status"])

	mockShipmentSvc.AssertExpectations(t)
}

func TestShipmentsHandler_ShipOrder_BadJSON(t *testing.T) {
	mockShipmentSvc := mocks.NewMockShipmentService(t)
	mockLogger := logger.New("plain", "error")

	app := fiber.New()
	handler := NewShipmentsHandler(mockLogger, mockShipmentSvc)
	handler.RegisterRoutes(app)

	httpReq := httptest.NewRequest("POST", "/api/v1/orders/order-1/ship", bytes.NewReader([]byte(`{invalid json}`)))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NotNil(t, respBody["error"])
}

func TestShipmentsHandler_ShipOrder_ValidationError(t *testing.T) {
	mockShipmentSvc := mocks.NewMockShipmentService(t)
	mockLogger := logger.New("plain", "error")

	app := fiber.New()
	handler := NewShipmentsHandler(mockLogger, mockShipmentSvc)
	handler.RegisterRoutes(app)

	// Missing required field (address)
	req := map[string]interface{}{
		"user_id": "user-1",
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders/order-1/ship", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NotNil(t, respBody["error"])
}

func TestShipmentsHandler_ShipOrder_ServiceError(t *testing.T) {
	mockShipmentSvc := mocks.NewMockShipmentService(t)
	mockLogger := logger.New("plain", "error")

	mockShipmentSvc.On("CreateShipment", mock.Anything, "order-1", "user-1", "123 Main St, Boston, MA").
		Return(nil, errors.New("shipment workflow failed"))

	app := fiber.New()
	handler := NewShipmentsHandler(mockLogger, mockShipmentSvc)
	handler.RegisterRoutes(app)

	req := shipmentsdto.CreateShipmentRequest{
		UserID:  "user-1",
		Address: "123 Main St, Boston, MA",
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders/order-1/ship", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, "shipment workflow failed", respBody["error"])

	mockShipmentSvc.AssertExpectations(t)
}

func TestShipmentsHandler_ShipOrder_MissingUserID(t *testing.T) {
	mockShipmentSvc := mocks.NewMockShipmentService(t)
	mockLogger := logger.New("plain", "error")

	app := fiber.New()
	handler := NewShipmentsHandler(mockLogger, mockShipmentSvc)
	handler.RegisterRoutes(app)

	// Missing required field (user_id)
	req := map[string]interface{}{
		"address": "123 Main St, Boston, MA",
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders/order-1/ship", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NotNil(t, respBody["error"])
}
