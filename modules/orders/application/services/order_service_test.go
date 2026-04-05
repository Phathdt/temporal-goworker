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

	"temporal-goworker/modules/orders/domain/entities"
	ordermocks "temporal-goworker/modules/orders/domain/interfaces/mocks"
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

func describeResponse(workflowID, runID string, status enums.WorkflowExecutionStatus) *workflowservice.DescribeWorkflowExecutionResponse {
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

// ── CreateOrder ────────────────────────────────────────────────────────────

func TestCreateOrder_HappyPath_SuccessfullyCreatesOrderAndExecutesWorkflow(t *testing.T) {
	mockRepo := ordermocks.NewMockOrderRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockWorkflowRun{id: "order-order-123", runID: "run-123"}

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(o *entities.Order) bool {
			return o.OrderID == "order-123" && o.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.MatchedBy(func(opts client.StartWorkflowOptions) bool {
			return opts.ID == "order-order-123"
		}), mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(o *entities.Order) bool {
			return o.OrderID == "order-123" && o.Status == "processing"
		})).
		Return(nil).Once()

	svc := NewOrderService(mockRepo, mockTC)
	result, err := svc.CreateOrder(context.Background(), "order-123", "user-456", "product-789", 99.99)

	assert.NoError(t, err)
	assert.Equal(t, "order-order-123", result.GetID())
	assert.Equal(t, "run-123", result.GetRunID())
}

func TestCreateOrder_FirstSaveFails_ReturnsErrorWithoutWorkflow(t *testing.T) {
	mockRepo := ordermocks.NewMockOrderRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	saveErr := errors.New("db unavailable")

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(o *entities.Order) bool {
			return o.Status == "pending"
		})).
		Return(saveErr).Once()

	svc := NewOrderService(mockRepo, mockTC)
	result, err := svc.CreateOrder(context.Background(), "order-123", "user-456", "product-789", 99.99)

	assert.ErrorIs(t, err, saveErr)
	assert.Nil(t, result)
}

func TestCreateOrder_WorkflowExecuteFails_ReturnsError(t *testing.T) {
	mockRepo := ordermocks.NewMockOrderRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	wfErr := errors.New("temporal unreachable")

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(o *entities.Order) bool {
			return o.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, wfErr).Once()

	svc := NewOrderService(mockRepo, mockTC)
	result, err := svc.CreateOrder(context.Background(), "order-123", "user-456", "product-789", 99.99)

	assert.ErrorIs(t, err, wfErr)
	assert.Nil(t, result)
}

func TestCreateOrder_SecondSaveFails_StillReturnsWorkflowRun(t *testing.T) {
	// The second Save (status=processing) is fire-and-forget; errors are swallowed.
	mockRepo := ordermocks.NewMockOrderRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockWorkflowRun{id: "order-order-123", runID: "run-123"}

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(o *entities.Order) bool {
			return o.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(o *entities.Order) bool {
			return o.Status == "processing"
		})).
		Return(errors.New("second save failed")).Once()

	svc := NewOrderService(mockRepo, mockTC)
	result, err := svc.CreateOrder(context.Background(), "order-123", "user-456", "product-789", 99.99)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "order-order-123", result.GetID())
}

// ── GetOrder ───────────────────────────────────────────────────────────────

func TestGetOrder_CompletedWorkflow_ReturnsStatusAndResult(t *testing.T) {
	mockRepo := ordermocks.NewMockOrderRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	order := &entities.Order{
		OrderID:   "order-123",
		ProductID: "product-789",
		Amount:    99.99,
		Status:    "processing",
	}
	mockRepo.EXPECT().FindByID(mock.Anything, "order-123").Return(order, true).Once()

	resp := describeResponse("order-order-123", "run-123", enums.WORKFLOW_EXECUTION_STATUS_COMPLETED)
	mockTC.EXPECT().DescribeWorkflowExecution(mock.Anything, "order-order-123", "").Return(resp, nil).Once()

	mockWFRun := &mockWorkflowRun{id: "order-order-123", runID: "run-123"}
	mockWFRun.On("Get", mock.Anything, mock.Anything).Return(nil).Once()
	mockTC.EXPECT().GetWorkflow(mock.Anything, "order-order-123", "run-123").Return(mockWFRun).Once()

	svc := NewOrderService(mockRepo, mockTC)
	result, err := svc.GetOrder(context.Background(), "order-123")

	assert.NoError(t, err)
	assert.Equal(t, "order-123", result["order_id"])
	assert.Equal(t, "order-order-123", result["workflow_id"])
	assert.Equal(t, "run-123", result["run_id"])
	assert.Equal(t, "Completed", result["status"])
	assert.Equal(t, "product-789", result["product_id"])
	assert.Equal(t, 99.99, result["amount"])
}

func TestGetOrder_RunningWorkflow_SkipsGetWorkflow(t *testing.T) {
	// GetWorkflow must NOT be called when the workflow is still running.
	mockRepo := ordermocks.NewMockOrderRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	mockRepo.EXPECT().FindByID(mock.Anything, "order-123").Return(nil, false).Once()

	resp := describeResponse("order-order-123", "run-123", enums.WORKFLOW_EXECUTION_STATUS_RUNNING)
	mockTC.EXPECT().DescribeWorkflowExecution(mock.Anything, "order-order-123", "").Return(resp, nil).Once()

	svc := NewOrderService(mockRepo, mockTC)
	result, err := svc.GetOrder(context.Background(), "order-123")

	assert.NoError(t, err)
	assert.Equal(t, "order-123", result["order_id"])
	assert.Equal(t, "Running", result["status"])
	// product_id and amount absent when repo has no record
	assert.NotContains(t, result, "product_id")
	assert.NotContains(t, result, "amount")
}

func TestGetOrder_OrderNotInRepo_ReturnsWorkflowInfoOnly(t *testing.T) {
	mockRepo := ordermocks.NewMockOrderRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	mockRepo.EXPECT().FindByID(mock.Anything, "order-123").Return(nil, false).Once()

	resp := describeResponse("order-order-123", "run-abc", enums.WORKFLOW_EXECUTION_STATUS_COMPLETED)
	mockTC.EXPECT().DescribeWorkflowExecution(mock.Anything, "order-order-123", "").Return(resp, nil).Once()

	mockWFRun := &mockWorkflowRun{id: "order-order-123", runID: "run-abc"}
	mockWFRun.On("Get", mock.Anything, mock.Anything).Return(nil).Once()
	mockTC.EXPECT().GetWorkflow(mock.Anything, "order-order-123", "run-abc").Return(mockWFRun).Once()

	svc := NewOrderService(mockRepo, mockTC)
	result, err := svc.GetOrder(context.Background(), "order-123")

	assert.NoError(t, err)
	assert.Equal(t, "order-123", result["order_id"])
	assert.NotContains(t, result, "product_id")
	assert.NotContains(t, result, "amount")
}

func TestGetOrder_DescribeFails_ReturnsError(t *testing.T) {
	mockRepo := ordermocks.NewMockOrderRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	describeErr := errors.New("workflow not found")

	mockRepo.EXPECT().FindByID(mock.Anything, "order-123").Return(nil, false).Once()
	mockTC.EXPECT().DescribeWorkflowExecution(mock.Anything, "order-order-123", "").Return(nil, describeErr).Once()

	svc := NewOrderService(mockRepo, mockTC)
	result, err := svc.GetOrder(context.Background(), "order-123")

	assert.ErrorIs(t, err, describeErr)
	assert.Nil(t, result)
}

func TestGetOrder_GetWorkflowResultFails_ReturnsResultWithoutWorkflowOutput(t *testing.T) {
	// run.Get failing is swallowed; result key "result" simply absent.
	mockRepo := ordermocks.NewMockOrderRepository(t)
	mockTC := temporalmocks.NewMockClient(t)

	mockRepo.EXPECT().FindByID(mock.Anything, "order-123").Return(nil, false).Once()

	resp := describeResponse("order-order-123", "run-123", enums.WORKFLOW_EXECUTION_STATUS_COMPLETED)
	mockTC.EXPECT().DescribeWorkflowExecution(mock.Anything, "order-order-123", "").Return(resp, nil).Once()

	mockWFRun := &mockWorkflowRun{id: "order-order-123", runID: "run-123"}
	mockWFRun.On("Get", mock.Anything, mock.Anything).Return(errors.New("decode error")).Once()
	mockTC.EXPECT().GetWorkflow(mock.Anything, "order-order-123", "run-123").Return(mockWFRun).Once()

	svc := NewOrderService(mockRepo, mockTC)
	result, err := svc.GetOrder(context.Background(), "order-123")

	assert.NoError(t, err)
	assert.NotContains(t, result, "result")
}
