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
	refundsdto "temporal-goworker/modules/refunds/application/dto"
	"temporal-goworker/modules/refunds/domain/interfaces/mocks"
	"temporal-goworker/pkg/logger"
)

// mockRefundWorkflowRun is a test double for client.WorkflowRun.
type mockRefundWorkflowRun struct {
	id    string
	runID string
	mock.Mock
}

func (m *mockRefundWorkflowRun) GetID() string    { return m.id }
func (m *mockRefundWorkflowRun) GetRunID() string { return m.runID }

func (m *mockRefundWorkflowRun) Get(ctx context.Context, valuePtr interface{}) error {
	return m.Called(ctx, valuePtr).Error(0)
}

func (m *mockRefundWorkflowRun) GetWithOptions(ctx context.Context, valuePtr interface{}, opts client.WorkflowRunGetOptions) error {
	return m.Called(ctx, valuePtr, opts).Error(0)
}

func TestRefundsHandler_RefundOrder_Success(t *testing.T) {
	// Setup
	mockRefundSvc := mocks.NewMockRefundService(t)
	mockLogger := logger.New("plain", "error")

	// Mock WorkflowRun
	mockWFRun := &mockRefundWorkflowRun{id: "workflow-refund-123", runID: "run-refund-456"}

	req := refundsdto.CreateRefundRequest{
		UserID: "user-1",
		Amount: 50.00,
		Reason: "quality issue",
	}

	mockRefundSvc.On("CreateRefund", mock.Anything, "order-1", "user-1", "quality issue", 50.00).
		Return(mockWFRun, nil)

	// Create fiber app and handler
	app := fiber.New()
	handler := NewRefundsHandler(mockLogger, mockRefundSvc)
	handler.RegisterRoutes(app)

	// Request
	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders/order-1/refund", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusAccepted, resp.StatusCode)

	// Verify response body
	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, "workflow-refund-123", respBody["workflow_id"])
	assert.Equal(t, "run-refund-456", respBody["run_id"])
	assert.Equal(t, "order-1", respBody["order_id"])
	assert.Equal(t, "processing", respBody["status"])

	mockRefundSvc.AssertExpectations(t)
}

func TestRefundsHandler_RefundOrder_BadJSON(t *testing.T) {
	mockRefundSvc := mocks.NewMockRefundService(t)
	mockLogger := logger.New("plain", "error")

	app := fiber.New()
	handler := NewRefundsHandler(mockLogger, mockRefundSvc)
	handler.RegisterRoutes(app)

	httpReq := httptest.NewRequest("POST", "/api/v1/orders/order-1/refund", bytes.NewReader([]byte(`{invalid json}`)))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NotNil(t, respBody["error"])
}

func TestRefundsHandler_RefundOrder_ValidationError(t *testing.T) {
	mockRefundSvc := mocks.NewMockRefundService(t)
	mockLogger := logger.New("plain", "error")

	app := fiber.New()
	handler := NewRefundsHandler(mockLogger, mockRefundSvc)
	handler.RegisterRoutes(app)

	// Missing required field (user_id)
	req := map[string]interface{}{
		"amount": 50.00,
		"reason": "quality issue",
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders/order-1/refund", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NotNil(t, respBody["error"])
}

func TestRefundsHandler_RefundOrder_ServiceError(t *testing.T) {
	mockRefundSvc := mocks.NewMockRefundService(t)
	mockLogger := logger.New("plain", "error")

	mockRefundSvc.On("CreateRefund", mock.Anything, "order-1", "user-1", "quality issue", 50.00).
		Return(nil, errors.New("refund workflow failed"))

	app := fiber.New()
	handler := NewRefundsHandler(mockLogger, mockRefundSvc)
	handler.RegisterRoutes(app)

	req := refundsdto.CreateRefundRequest{
		UserID: "user-1",
		Amount: 50.00,
		Reason: "quality issue",
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders/order-1/refund", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, "refund workflow failed", respBody["error"])

	mockRefundSvc.AssertExpectations(t)
}

func TestRefundsHandler_RefundOrder_InvalidAmount(t *testing.T) {
	mockRefundSvc := mocks.NewMockRefundService(t)
	mockLogger := logger.New("plain", "error")

	app := fiber.New()
	handler := NewRefundsHandler(mockLogger, mockRefundSvc)
	handler.RegisterRoutes(app)

	// Amount must be > 0
	req := map[string]interface{}{
		"user_id": "user-1",
		"amount":  -10.00,
		"reason":  "quality issue",
	}

	body, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/api/v1/orders/order-1/refund", bytes.NewReader(body))
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(httpReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.NotNil(t, respBody["error"])
}
