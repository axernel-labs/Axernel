package models

import "encoding/json"

const (
	SubmissionKindResult           = "result"
	SubmissionKindNeedsInput       = "needs_input"
	SubmissionKindUnableToComplete = "unable_to_complete"
)

type SubmissionCandidate struct {
	Result           *ResultCandidate
	NeedsInput       *NeedsInputSubmission
	UnableToComplete *UnableToCompleteSubmission
}

// ResultCandidate is supplied by the agent through the submission MCP.
type ResultCandidate struct {
	Value json.RawMessage `json:"value"`
}

// AcceptedResult combines validated agent output with supervisor-verified files.
type AcceptedResult struct {
	Value             json.RawMessage    `json:"value"`
	VerifiedArtifacts []VerifiedArtifact `json:"verifiedArtifacts"`
}

type VerifiedArtifact struct {
	Name      string `json:"name"`
	FileName  string `json:"fileName"`
	MediaType string `json:"mediaType,omitempty"`
}

type NeedsInputSubmission struct {
	Questions []SubmissionQuestion `json:"questions"`
}

type SubmissionQuestion struct {
	ID     string `json:"id"`
	Prompt string `json:"prompt"`
}

type UnableToCompleteSubmission struct {
	Reason string `json:"reason"`
}

// The submission service populates exactly one variant.
type AcceptedSubmission struct {
	Result           *AcceptedResult             `json:"result,omitempty"`
	NeedsInput       *NeedsInputSubmission       `json:"needsInput,omitempty"`
	UnableToComplete *UnableToCompleteSubmission `json:"unableToComplete,omitempty"`
}

// RunSubmission stores the accepted outcome for one runner execution.
type RunSubmission struct {
	ID         int64
	RunID      string
	RunAttempt int
	Submission AcceptedSubmission
}
