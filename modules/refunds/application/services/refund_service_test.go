package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.temporal.io/sdk/client"

	"temporal-goworker/modules/refunds/domain/entities"
	refundmocks "temporal-goworker/modules/refunds/domain/interfaces/mocks"
	temporalmocks "temporal-goworker/pkg/temporal/mocks"
)

// mockRefundWorkflowRun is a minimal test double for client.WorkflowRun.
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

// ── CreateRefund ───────────────────────────────────────────────────────────

func TestCreateRefund_HappyPath_SuccessfullyCreatesRefundAndExecutesWorkflow(t *testing.T) {
	mockRepo := refundmocks.NewMockRefundRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockRefundWorkflowRun{id: "refund-order-123", runID: "refund-run-123"}

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(r *entities.Refund) bool {
			return r.OrderID == "order-123" && r.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.MatchedBy(func(opts client.StartWorkflowOptions) bool {
			return opts.ID == "refund-order-123"
		}), mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(r *entities.Refund) bool {
			return r.OrderID == "order-123" && r.Status == "processing"
		})).
		Return(nil).Once()

	svc := NewRefundService(mockRepo, mockTC)
	result, err := svc.CreateRefund(context.Background(), "order-123", "user-456", "Product defective", 49.99)

	assert.NoError(t, err)
	assert.Equal(t, "refund-order-123", result.GetID())
	assert.Equal(t, "refund-run-123", result.GetRunID())
}

func TestCreateRefund_FirstSaveFails_ReturnsErrorWithoutWorkflow(t *testing.T) {
	mockRepo := refundmocks.NewMockRefundRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	saveErr := errors.New("db write failed")

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(r *entities.Refund) bool {
			return r.Status == "pending"
		})).
		Return(saveErr).Once()

	svc := NewRefundService(mockRepo, mockTC)
	result, err := svc.CreateRefund(context.Background(), "order-123", "user-456", "Product defective", 49.99)

	assert.ErrorIs(t, err, saveErr)
	assert.Nil(t, result)
}

func TestCreateRefund_WorkflowExecuteFails_ReturnsError(t *testing.T) {
	mockRepo := refundmocks.NewMockRefundRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	wfErr := errors.New("refund workflow submission failed")

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(r *entities.Refund) bool {
			return r.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil, wfErr).Once()

	svc := NewRefundService(mockRepo, mockTC)
	result, err := svc.CreateRefund(context.Background(), "order-123", "user-456", "Product defective", 49.99)

	assert.ErrorIs(t, err, wfErr)
	assert.Nil(t, result)
}

func TestCreateRefund_SecondSaveFails_StillReturnsWorkflowRun(t *testing.T) {
	mockRepo := refundmocks.NewMockRefundRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockRefundWorkflowRun{id: "refund-order-123", runID: "refund-run-123"}

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(r *entities.Refund) bool {
			return r.Status == "pending"
		})).
		Return(nil).Once()

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	mockRepo.EXPECT().
		Save(mock.Anything, mock.MatchedBy(func(r *entities.Refund) bool {
			return r.Status == "processing"
		})).
		Return(errors.New("second save failed")).Once()

	svc := NewRefundService(mockRepo, mockTC)
	result, err := svc.CreateRefund(context.Background(), "order-123", "user-456", "Product defective", 49.99)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "refund-order-123", result.GetID())
}

func TestCreateRefund_VariousAmounts_CreatesRefundCorrectly(t *testing.T) {
	cases := []struct {
		name   string
		amount float64
	}{
		{"min amount", 0.01},
		{"typical amount", 99.99},
		{"large amount", 9999.99},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mockRepo := refundmocks.NewMockRefundRepository(t)
			mockTC := temporalmocks.NewMockClient(t)
			mockWFRun := &mockRefundWorkflowRun{id: "refund-order-123", runID: "refund-run-123"}

			mockRepo.EXPECT().
				Save(mock.Anything, mock.MatchedBy(func(r *entities.Refund) bool {
					return r.Status == "pending" && r.Amount == tc.amount
				})).
				Return(nil).Once()

			mockTC.EXPECT().
				ExecuteWorkflow(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
				Return(mockWFRun, nil).Once()

			mockRepo.EXPECT().
				Save(mock.Anything, mock.MatchedBy(func(r *entities.Refund) bool {
					return r.Status == "processing"
				})).
				Return(nil).Once()

			svc := NewRefundService(mockRepo, mockTC)
			result, err := svc.CreateRefund(context.Background(), "order-123", "user-456", "test reason", tc.amount)

			assert.NoError(t, err)
			assert.NotNil(t, result)
		})
	}
}

func TestCreateRefund_WorkflowIDPrefixedWithRefund(t *testing.T) {
	// Confirm the workflow ID is formatted as "refund-{orderID}".
	mockRepo := refundmocks.NewMockRefundRepository(t)
	mockTC := temporalmocks.NewMockClient(t)
	mockWFRun := &mockRefundWorkflowRun{id: "refund-order-xyz", runID: "run-xyz"}

	mockRepo.EXPECT().Save(mock.Anything, mock.Anything).Return(nil).Times(2)

	mockTC.EXPECT().
		ExecuteWorkflow(mock.Anything, mock.MatchedBy(func(opts client.StartWorkflowOptions) bool {
			return opts.ID == "refund-order-xyz"
		}), mock.Anything, mock.Anything).
		Return(mockWFRun, nil).Once()

	svc := NewRefundService(mockRepo, mockTC)
	_, err := svc.CreateRefund(context.Background(), "order-xyz", "user-1", "wrong item", 10.0)

	assert.NoError(t, err)
}
