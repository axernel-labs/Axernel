package submissionmcp

import (
	"encoding/json"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type submissionFeedback struct {
	Accepted          bool     `json:"accepted"`
	Attempt           int      `json:"attempt"`
	MaxAttempts       int      `json:"maxAttempts"`
	AttemptsRemaining int      `json:"attemptsRemaining"`
	Errors            []string `json:"errors"`
	Guidance          string   `json:"guidance"`
}

func buildToolFeedback(submission *models.AcceptedSubmission, attempt int, problems []string) (*mcp.CallToolResult, error) {
	feedback := submissionFeedback{
		Accepted: submission != nil, Attempt: attempt, MaxAttempts: services.MaxSubmissionAttempts,
		AttemptsRemaining: max(0, services.MaxSubmissionAttempts-attempt),
		Errors:            append([]string{}, problems...),
	}
	switch {
	case feedback.Accepted:
		feedback.Guidance = "Response accepted. Stop using tools and finish this turn."
	case feedback.AttemptsRemaining == 0:
		feedback.Guidance = "Submission attempts exhausted. Do not retry. Finish this turn; no result was accepted."
	default:
		feedback.Guidance = "Response rejected. Fix the reported problems and submit again."
	}
	encoded, err := json.Marshal(feedback)
	if err != nil {
		return nil, err
	}
	return &mcp.CallToolResult{IsError: !feedback.Accepted, Content: []mcp.Content{&mcp.TextContent{Text: string(encoded)}}}, nil
}
