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
	ordersdto "temporal-goworker/modules/orders/application/dto"
	"temporal-goworker/modules/orders/domain/interfaces/mocks"
	"temporal-goworker/pkg/logger"
)

// mockWorkflowRun is a minimal test double for client.WorkflowRun.
type mockWorkflowRun struct {
	id    string
	runID string
	mock.Mock
}

func (m *mockWorkflowRun) GetID() string    { return m.id }
func (m *mockWorkflowRun) GetRunID() string { return m.runID }

func (m *mockWorkflowRun) Get(ctx context.Context, valuePtr interface{}) error {
	return m.Called(ctx, valuePtr).Error(0)
}

func (m *mockWorkflowRun) GetWithOptions(ctx context.Context, valuePtr interface{}, opts client.WorkflowRunGetOptions) error {
	return m.Called(ctx, valuePtr, opts).Error(0)
}

func TestOrdersHandler_CreateOrder_Success(t *testing.T) {
	// Setup
	mockOrderSvc := mocks.NewMockOrderService(t)
	mockLogger := logger.New("plain", "error")

	// Mock WorkflowRun
	mockWFRun := &mockWorkflowRun{id: "workflow-123", runID: "run-456"}

	req := ordersdto.CreateOrderRequest{
		OrderID:   "order-1",
		UserID:    "user-1",
		ProductID: "prod-1",
		Amount:    99.99,
	}

	mockOrderSvc.On("CreateOrder", mock.Anything, "order-1", "user-1", "prod-1", 99.99).
		Return(mockWFRun, nil)

	// Create fiber app and handler
	app := fiber.New()
	handler := NewOrdersHandler(mockLogger, mockOrderSvc)
	handler.RegisterRoutes(app)

	// Request
	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusAccepted, resp.StatusCode)

	// Verify response body
	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, "workflow-123", respBody["workflow_id"])
	assert.Equal(t, "run-456", respBody["run_id"])
	assert.Equal(t, "order-1", respBody["order_id"])
	assert.Equal(t, "processing", respBody["status"])

	mockOrderSvc.AssertExpectations(t)
}

func TestOrdersHandler_CreateOrder_BadJSON(t *testing.T) {
	mockOrderSvc := mocks.NewMockOrderService(t)
	mockLogger := logger.New("plain", "error")

	app := fiber.New()
	handler := NewOrdersHandler(mockLogger, mockOrderSvc)
	handler.RegisterRoutes(app)

	httpReq := httptest.NewRequest("POST", "/api/v1/orders", bytes.NewReader([]byte(`{invalid json}`)))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NotNil(t, respBody["error"])
}

func TestOrdersHandler_CreateOrder_ValidationError(t *testing.T) {
	mockOrderSvc := mocks.NewMockOrderService(t)
	mockLogger := logger.New("plain", "error")

	app := fiber.New()
	handler := NewOrdersHandler(mockLogger, mockOrderSvc)
	handler.RegisterRoutes(app)

	// Missing required field (order_id)
	req := map[string]interface{}{
		"user_id":    "user-1",
		"product_id": "prod-1",
		"amount":     99.99,
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NotNil(t, respBody["error"])
}

func TestOrdersHandler_CreateOrder_ServiceError(t *testing.T) {
	mockOrderSvc := mocks.NewMockOrderService(t)
	mockLogger := logger.New("plain", "error")

	mockOrderSvc.On("CreateOrder", mock.Anything, "order-1", "user-1", "prod-1", 99.99).
		Return(nil, errors.New("workflow execution failed"))

	app := fiber.New()
	handler := NewOrdersHandler(mockLogger, mockOrderSvc)
	handler.RegisterRoutes(app)

	req := ordersdto.CreateOrderRequest{
		OrderID:   "order-1",
		UserID:    "user-1",
		ProductID: "prod-1",
		Amount:    99.99,
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, "workflow execution failed", respBody["error"])

	mockOrderSvc.AssertExpectations(t)
}

func TestOrdersHandler_GetOrder_Found(t *testing.T) {
	mockOrderSvc := mocks.NewMockOrderService(t)
	mockLogger := logger.New("plain", "error")

	orderData := map[string]any{
		"order_id": "order-1",
		"status":   "completed",
		"amount":   99.99,
	}

	mockOrderSvc.On("GetOrder", mock.Anything, "order-1").
		Return(orderData, nil)

	app := fiber.New()
	handler := NewOrdersHandler(mockLogger, mockOrderSvc)
	handler.RegisterRoutes(app)

	httpReq := httptest.NewRequest("GET", "/api/v1/orders/order-1", nil)

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, "order-1", respBody["order_id"])
	assert.Equal(t, "completed", respBody["status"])

	mockOrderSvc.AssertExpectations(t)
}

func TestOrdersHandler_GetOrder_NotFound(t *testing.T) {
	mockOrderSvc := mocks.NewMockOrderService(t)
	mockLogger := logger.New("plain", "error")

	mockOrderSvc.On("GetOrder", mock.Anything, "order-999").
		Return(nil, errors.New("order not found in db"))

	app := fiber.New()
	handler := NewOrdersHandler(mockLogger, mockOrderSvc)
	handler.RegisterRoutes(app)

	httpReq := httptest.NewRequest("GET", "/api/v1/orders/order-999", nil)

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, "order not found", respBody["error"])

	mockOrderSvc.AssertExpectations(t)
}
