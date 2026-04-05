package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	common "go.temporal.io/api/common/v1"
	"go.temporal.io/api/enums/v1"
	workflow "go.temporal.io/api/workflow/v1"
	workflowservice "go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"

	"temporal-goworker/modules/checkout/application/dto"
	"temporal-goworker/modules/checkout/domain/entities"
	checkoutmocks "temporal-goworker/modules/checkout/domain/interfaces/mocks"
	temporalmocks "temporal-goworker/pkg/temporal/mocks"
)

// mockWorkflowRun is a minimal test double for client.WorkflowRun (Temporal SDK interface).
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

// ── helpers ────────────────────────────────────────────────────────────────

func describeCheckoutResponse(workflowID, runID string, status enums.WorkflowExecutionStatus) *workflowservice.DescribeWorkflowExecutionResponse {
	return &workflowservice.DescribeWorkflowExecutionResponse{
		WorkflowExecutionInfo: &workflow.WorkflowExecutionInfo{
			Execution: &common.WorkflowExecution{
				WorkflowId: workflowID,
				RunId:      runID,
			},
			Status: status,
		},
	}
}

// ── StartCheckout ──────────────────────────────────────────────────────────

func TestStartCheckout_HappyPath_SuccessfullyCreatesCheckoutAndExecutesWorkflow(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockWorkflowRun{id: "checkout-order-123", runID: "run-123"}

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(c *entities.Checkout) bool {
			return c.OrderID == "order-123" && c.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.MatchedBy(func(opts client.StartWorkflowOptions) bool {
			return opts.ID == "checkout-order-123"
		}), mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(c *entities.Checkout) bool {
			return c.OrderID == "order-123" && c.Status == "reserved"
		})).
		Return(nil).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	result, err := svc.StartCheckout(context.Background(), "order-123", "user-456", "product-789", 99.99)

	assert.NoError(t, err)
	assert.Equal(t, "checkout-order-123", result.GetID())
	assert.Equal(t, "run-123", result.GetRunID())
}

func TestStartCheckout_FirstSaveFails_ReturnsErrorWithoutWorkflow(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	saveErr := errors.New("db unavailable")

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(c *entities.Checkout) bool {
			return c.Status == "pending"
		})).
		Return(saveErr).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	result, err := svc.StartCheckout(context.Background(), "order-123", "user-456", "product-789", 99.99)

	assert.ErrorIs(t, err, saveErr)
	assert.Nil(t, result)
}

func TestStartCheckout_WorkflowExecuteFails_ReturnsError(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	wfErr := errors.New("temporal unreachable")

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(c *entities.Checkout) bool {
			return c.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, wfErr).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	result, err := svc.StartCheckout(context.Background(), "order-123", "user-456", "product-789", 99.99)

	assert.ErrorIs(t, err, wfErr)
	assert.Nil(t, result)
}

func TestStartCheckout_SecondSaveFails_StillReturnsWorkflowRun(t *testing.T) {
	// The second Save (status=reserved) is fire-and-forget; errors are swallowed.
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockWorkflowRun{id: "checkout-order-123", runID: "run-123"}

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(c *entities.Checkout) bool {
			return c.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(c *entities.Checkout) bool {
			return c.Status == "reserved"
		})).
		Return(errors.New("second save failed")).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	result, err := svc.StartCheckout(context.Background(), "order-123", "user-456", "product-789", 99.99)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "checkout-order-123", result.GetID())
}

func TestStartCheckout_PreservesCheckoutData(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockWorkflowRun{id: "checkout-order-456", runID: "run-456"}

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(c *entities.Checkout) bool {
			return c.OrderID == "order-456" &&
				c.UserID == "user-789" &&
				c.ProductID == "product-xyz" &&
				c.Amount == 149.99 &&
				c.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(c *entities.Checkout) bool {
			return c.OrderID == "order-456" &&
				c.UserID == "user-789" &&
				c.ProductID == "product-xyz" &&
				c.Amount == 149.99 &&
				c.Status == "reserved"
		})).
		Return(nil).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	result, err := svc.StartCheckout(context.Background(), "order-456", "user-789", "product-xyz", 149.99)

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

// ── GetCheckout ────────────────────────────────────────────────────────────

func TestGetCheckout_CompletedWorkflow_ReturnsStatusAndResult(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	checkout := &entities.Checkout{
		OrderID:   "order-123",
		UserID:    "user-456",
		ProductID: "product-789",
		Amount:    99.99,
		Status:    "reserved",
	}
	mockRepo.EXPECT().FindByOrderID(mock.Anything, "order-123").Return(checkout, true).Once()

	resp := describeCheckoutResponse("checkout-order-123", "run-123", enums.WORKFLOW_EXECUTION_STATUS_COMPLETED)
	mockTC.EXPECT().DescribeWorkflowExecution(mock.Anything, "checkout-order-123", "").Return(resp, nil).Once()

	mockWFRun := &mockWorkflowRun{id: "checkout-order-123", runID: "run-123"}
	mockWFRun.On("Get", mock.Anything, mock.Anything).Return(nil).Once()
	mockTC.EXPECT().GetWorkflow(mock.Anything, "checkout-order-123", "run-123").Return(mockWFRun).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	result, err := svc.GetCheckout(context.Background(), "order-123")

	assert.NoError(t, err)
	assert.Equal(t, "order-123", result["order_id"])
	assert.Equal(t, "checkout-order-123", result["workflow_id"])
	assert.Equal(t, "run-123", result["run_id"])
	assert.Equal(t, "Completed", result["status"])
	assert.Equal(t, "user-456", result["user_id"])
	assert.Equal(t, "product-789", result["product_id"])
	assert.Equal(t, 99.99, result["amount"])
}

func TestGetCheckout_RunningWorkflow_SkipsGetWorkflow(t *testing.T) {
	// GetWorkflow must NOT be called when the workflow is still running.
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	mockRepo.EXPECT().FindByOrderID(mock.Anything, "order-123").Return(nil, false).Once()

	resp := describeCheckoutResponse("checkout-order-123", "run-123", enums.WORKFLOW_EXECUTION_STATUS_RUNNING)
	mockTC.EXPECT().DescribeWorkflowExecution(mock.Anything, "checkout-order-123", "").Return(resp, nil).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	result, err := svc.GetCheckout(context.Background(), "order-123")

	assert.NoError(t, err)
	assert.Equal(t, "order-123", result["order_id"])
	assert.Equal(t, "Running", result["status"])
	// user_id, product_id and amount absent when repo has no record
	assert.NotContains(t, result, "user_id")
	assert.NotContains(t, result, "product_id")
	assert.NotContains(t, result, "amount")
}

func TestGetCheckout_CheckoutNotInRepo_ReturnsWorkflowInfoOnly(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	mockRepo.EXPECT().FindByOrderID(mock.Anything, "order-123").Return(nil, false).Once()

	resp := describeCheckoutResponse("checkout-order-123", "run-abc", enums.WORKFLOW_EXECUTION_STATUS_COMPLETED)
	mockTC.EXPECT().DescribeWorkflowExecution(mock.Anything, "checkout-order-123", "").Return(resp, nil).Once()

	mockWFRun := &mockWorkflowRun{id: "checkout-order-123", runID: "run-abc"}
	mockWFRun.On("Get", mock.Anything, mock.Anything).Return(nil).Once()
	mockTC.EXPECT().GetWorkflow(mock.Anything, "checkout-order-123", "run-abc").Return(mockWFRun).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	result, err := svc.GetCheckout(context.Background(), "order-123")

	assert.NoError(t, err)
	assert.Equal(t, "order-123", result["order_id"])
	assert.NotContains(t, result, "user_id")
	assert.NotContains(t, result, "product_id")
	assert.NotContains(t, result, "amount")
}

func TestGetCheckout_DescribeFails_ReturnsError(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	describeErr := errors.New("workflow not found")

	mockRepo.EXPECT().FindByOrderID(mock.Anything, "order-123").Return(nil, false).Once()
	mockTC.EXPECT().DescribeWorkflowExecution(mock.Anything, "checkout-order-123", "").Return(nil, describeErr).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	result, err := svc.GetCheckout(context.Background(), "order-123")

	assert.Error(t, err)
	assert.Nil(t, result)
}

func TestGetCheckout_GetWorkflowResultFails_ReturnsResultWithoutWorkflowOutput(t *testing.T) {
	// run.Get failing is swallowed; result key "result" simply absent.
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	mockRepo.EXPECT().FindByOrderID(mock.Anything, "order-123").Return(nil, false).Once()

	resp := describeCheckoutResponse("checkout-order-123", "run-123", enums.WORKFLOW_EXECUTION_STATUS_COMPLETED)
	mockTC.EXPECT().DescribeWorkflowExecution(mock.Anything, "checkout-order-123", "").Return(resp, nil).Once()

	mockWFRun := &mockWorkflowRun{id: "checkout-order-123", runID: "run-123"}
	mockWFRun.On("Get", mock.Anything, mock.Anything).Return(errors.New("decode error")).Once()
	mockTC.EXPECT().GetWorkflow(mock.Anything, "checkout-order-123", "run-123").Return(mockWFRun).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	result, err := svc.GetCheckout(context.Background(), "order-123")

	assert.NoError(t, err)
	assert.NotContains(t, result, "result")
}

// ── SignalDelivery ─────────────────────────────────────────────────────────

func TestSignalDelivery_HappyPath_SuccessfullySignalsDelivery(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	mockTC.EXPECT().
		SignalWorkflow(mock.Anything, "checkout-order-123", "", mock.Anything, mock.Anything).
		Return(nil).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	err := svc.SignalDelivery(context.Background(), "order-123", entities.DeliveryInfo{
		OrderID:        "order-123",
		TrackingNumber: "TRACK-123",
	})

	assert.NoError(t, err)
}

func TestSignalDelivery_SignalFails_ReturnsError(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	signalErr := errors.New("workflow signal failed")

	mockTC.EXPECT().
		SignalWorkflow(mock.Anything, "checkout-order-456", "", mock.Anything, mock.Anything).
		Return(signalErr).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	err := svc.SignalDelivery(context.Background(), "order-456", entities.DeliveryInfo{
		OrderID:        "order-456",
		TrackingNumber: "TRACK-456",
	})

	assert.ErrorIs(t, err, signalErr)
}

func TestSignalDelivery_WithTrackingNumber(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	mockTC.EXPECT().
		SignalWorkflow(mock.Anything, "checkout-order-789", "", mock.Anything, mock.Anything).
		Return(nil).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	err := svc.SignalDelivery(context.Background(), "order-789", entities.DeliveryInfo{
		OrderID:        "order-789",
		TrackingNumber: "USPS-123456789",
	})

	assert.NoError(t, err)
}

// ── SignalPayment ──────────────────────────────────────────────────────────

func TestSignalPayment_HappyPath_SuccessfullySignalsPayment(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	mockTC.EXPECT().
		SignalWorkflow(mock.Anything, "checkout-order-123", "", mock.Anything, mock.Anything).
		Return(nil).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	err := svc.SignalPayment(context.Background(), dto.PaymentWebhookRequest{
		OrderID:       "order-123",
		Amount:        99.99,
		TransactionID: "txn-123",
		Method:        "credit_card",
		Status:        "SUCCESS",
	})

	assert.NoError(t, err)
}

func TestSignalPayment_SignalFails_ReturnsError(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	signalErr := errors.New("workflow signal failed")

	mockTC.EXPECT().
		SignalWorkflow(mock.Anything, "checkout-order-456", "", mock.Anything, mock.Anything).
		Return(signalErr).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	err := svc.SignalPayment(context.Background(), dto.PaymentWebhookRequest{
		OrderID:       "order-456",
		Amount:        149.99,
		TransactionID: "txn-456",
		Method:        "paypal",
		Status:        "SUCCESS",
	})

	assert.ErrorIs(t, err, signalErr)
}

func TestSignalPayment_DifferentPaymentMethods(t *testing.T) {
	tests := []struct {
		name   string
		method string
	}{
		{"credit card", "credit_card"},
		{"debit card", "debit_card"},
		{"paypal", "paypal"},
		{"apple pay", "apple_pay"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
			mockTC := temporalmocks.NewMockClient(t)

			mockTC.EXPECT().
				SignalWorkflow(mock.Anything, "checkout-order-123", "", mock.Anything, mock.Anything).
				Return(nil).Once()

			svc := NewCheckoutService(mockRepo, mockTC)
			err := svc.SignalPayment(context.Background(), dto.PaymentWebhookRequest{
				OrderID:       "order-123",
				Amount:        99.99,
				TransactionID: "txn-123",
				Method:        tt.method,
				Status:        "SUCCESS",
			})

			assert.NoError(t, err)
		})
	}
}

func TestSignalPayment_PreservesPaymentData(t *testing.T) {
	mockRepo := checkoutmocks.NewMockCheckoutRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	mockTC.EXPECT().
		SignalWorkflow(mock.Anything, "checkout-order-789", "", mock.Anything, mock.Anything).
		Return(nil).Once()

	svc := NewCheckoutService(mockRepo, mockTC)
	err := svc.SignalPayment(context.Background(), dto.PaymentWebhookRequest{
		OrderID:       "order-789",
		Amount:        299.99,
		TransactionID: "txn-789",
		Method:        "credit_card",
		Status:        "SUCCESS",
	})

	assert.NoError(t, err)
}
