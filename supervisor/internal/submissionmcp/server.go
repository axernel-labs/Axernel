package submissionmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	toolName              = "submit_response"
	serverName            = "axernel-submission"
	serverVersion         = "0.1.0"
	submissionDescription = "\n" +
		"\tSubmit the turn outcome. Use result when the requested work is complete; value must match the " +
		"output schema.\n" +
		"\tUse needs_input when required caller information is missing, or unable_to_complete when the " +
		"requested work cannot be completed.\n" +
		"\tCorrect reported validation errors and submit again within the attempt limit. After " +
		"acceptance, stop using tools and finish.\n" +
		"\t"
)

type HandlerSpec struct {
	RunID        string
	RunAttempt   int
	OutputSchema json.RawMessage
	Service      services.SubmissionService
}

type submissionTool struct {
	runID      string
	runAttempt int
	service    services.SubmissionService
}

func NewHandler(spec HandlerSpec) (http.Handler, error) {
	schema, err := buildInputSchema(spec.OutputSchema)
	if err != nil {
		return nil, err
	}
	tool := &submissionTool{runID: spec.RunID, runAttempt: spec.RunAttempt, service: spec.Service}
	server := mcp.NewServer(&mcp.Implementation{Name: serverName, Version: serverVersion}, nil)
	server.AddTool(&mcp.Tool{
		Name:        toolName,
		Description: submissionDescription,
		InputSchema: schema,
	}, tool.submit)

	return mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true},
	), nil
}

func (t *submissionTool) submit(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	candidate, err := decodeCandidate(request.Params.Arguments)
	if err != nil {
		return toolError(fmt.Errorf("decode submission: %w", err)), nil
	}
	submission, attempt, problems, err := t.service.Submit(ctx, t.runID, t.runAttempt, candidate)
	if err != nil {
		return toolError(fmt.Errorf("submit response: %w", err)), nil
	}
	return buildToolFeedback(submission, attempt, problems)
}

func toolError(err error) *mcp.CallToolResult {
	result := &mcp.CallToolResult{}
	result.SetError(err)
	return result
}
