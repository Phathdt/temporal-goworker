// Package temporal provides a shared interface that wraps the Temporal SDK client.
// Services depend on this interface rather than the concrete SDK type, enabling
// clean unit testing without a live Temporal server.
package temporal

import (
	"context"

	workflowservice "go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"
)

// Client is the subset of go.temporal.io/sdk/client.Client used across services.
// The real client.Client satisfies this interface, so main.go can pass it as-is.
type Client interface {
	// ExecuteWorkflow starts a workflow and returns a handle to the run.
	ExecuteWorkflow(ctx context.Context, options client.StartWorkflowOptions, workflow interface{}, args ...interface{}) (client.WorkflowRun, error)

	// DescribeWorkflowExecution returns execution metadata for a running or
	// completed workflow (status, run-id, etc.).
	DescribeWorkflowExecution(ctx context.Context, workflowID, runID string) (*workflowservice.DescribeWorkflowExecutionResponse, error)

	// GetWorkflow returns a handle that can be used to retrieve the workflow result.
	GetWorkflow(ctx context.Context, workflowID string, runID string) client.WorkflowRun

	// SignalWorkflow sends a named signal with an optional payload to a running workflow.
	SignalWorkflow(ctx context.Context, workflowID, runID, signalName string, arg interface{}) error
}
