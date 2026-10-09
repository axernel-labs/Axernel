package submissionmcp

import (
	"encoding/json"
	"fmt"

	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

type toolArguments struct {
	Kind      string                      `json:"kind"`
	Value     json.RawMessage             `json:"value"`
	Questions []models.SubmissionQuestion `json:"questions"`
	Reason    string                      `json:"reason"`
}

func decodeCandidate(arguments json.RawMessage) (models.SubmissionCandidate, error) {
	var input toolArguments
	if err := json.Unmarshal(arguments, &input); err != nil {
		return models.SubmissionCandidate{}, err
	}
	switch input.Kind {
	case models.SubmissionKindResult:
		return models.SubmissionCandidate{Result: &models.ResultCandidate{Value: input.Value}}, nil
	case models.SubmissionKindNeedsInput:
		return models.SubmissionCandidate{NeedsInput: &models.NeedsInputSubmission{Questions: input.Questions}}, nil
	case models.SubmissionKindUnableToComplete:
		return models.SubmissionCandidate{UnableToComplete: &models.UnableToCompleteSubmission{Reason: input.Reason}}, nil
	default:
		return models.SubmissionCandidate{}, fmt.Errorf("unsupported submission kind %q", input.Kind)
	}
}
