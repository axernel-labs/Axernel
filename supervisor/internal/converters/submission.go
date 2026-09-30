package converters

import (
	"encoding/json"
	"errors"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

var ErrInvalidSubmissionCandidate = errors.New("invalid submission candidate")

func ToSubmissionCandidate(source api.SubmissionCandidate) (models.SubmissionCandidate, error) {
	var candidate models.SubmissionCandidate
	variants := 0
	if result := source.ResultCandidate; result != nil {
		if result.Kind != models.SubmissionKindResult {
			return candidate, ErrInvalidSubmissionCandidate
		}
		value, err := json.Marshal(result.Value)
		if err != nil {
			return candidate, err
		}
		candidate.Result = &models.ResultCandidate{Value: value}
		variants++
	}
	if input := source.NeedsInputCandidate; input != nil {
		if input.Kind != models.SubmissionKindNeedsInput {
			return candidate, ErrInvalidSubmissionCandidate
		}
		questions := make([]models.SubmissionQuestion, 0, len(input.Questions))
		for _, question := range input.Questions {
			questions = append(questions, models.SubmissionQuestion{ID: question.Id, Prompt: question.Prompt})
		}
		candidate.NeedsInput = &models.NeedsInputSubmission{Questions: questions}
		variants++
	}
	if unable := source.UnableToCompleteCandidate; unable != nil {
		if unable.Kind != models.SubmissionKindUnableToComplete {
			return candidate, ErrInvalidSubmissionCandidate
		}
		candidate.UnableToComplete = &models.UnableToCompleteSubmission{Reason: unable.Reason}
		variants++
	}
	if variants != 1 {
		return models.SubmissionCandidate{}, ErrInvalidSubmissionCandidate
	}
	return candidate, nil
}
