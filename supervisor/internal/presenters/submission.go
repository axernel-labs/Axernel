package presenters

import (
	"encoding/json"
	"fmt"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/services"
)

func PresentSubmissionState(run models.Run, submission *models.AcceptedSubmission) (api.SubmissionState, error) {
	var outputSchema map[string]any
	if err := json.Unmarshal(run.Spec.Agent.OutputSchema, &outputSchema); err != nil {
		return api.SubmissionState{}, fmt.Errorf("decode output schema for run %s: %w", run.ID, err)
	}
	response := api.SubmissionState{
		OutputSchema: outputSchema, MaxAttempts: services.MaxSubmissionAttempts,
		SubmissionAttempts: int32(run.Status.SubmissionAttempts),
	}
	if submission != nil {
		accepted := PresentAcceptedSubmission(*submission)
		response.Submission = &accepted
	}
	return response, nil
}

func PresentSubmissionFeedback(submission *models.AcceptedSubmission, attempt int, problems []string) api.SubmissionFeedback {
	feedback := api.SubmissionFeedback{
		Attempt: int32(attempt), Accepted: submission != nil,
		Errors:            append([]string{}, problems...),
		AttemptsRemaining: int32(max(0, services.MaxSubmissionAttempts-attempt)),
	}
	if submission != nil {
		accepted := PresentAcceptedSubmission(*submission)
		feedback.Submission = &accepted
	}
	return feedback
}

func PresentAcceptedSubmission(source models.AcceptedSubmission) api.AcceptedSubmission {
	switch {
	case source.Result != nil:
		artifacts := make([]api.VerifiedArtifact, 0, len(source.Result.VerifiedArtifacts))
		for _, file := range source.Result.VerifiedArtifacts {
			artifact := api.VerifiedArtifact{Name: file.Name, FileName: file.FileName}
			if file.MediaType != "" {
				mediaType := file.MediaType
				artifact.MediaType = &mediaType
			}
			artifacts = append(artifacts, artifact)
		}
		return api.AcceptedResultAsAcceptedSubmission(&api.AcceptedResult{
			Kind: models.SubmissionKindResult,
			// Keep the JSON value intact, including null and large numbers.
			Value: source.Result.Value, Artifacts: artifacts,
		})
	case source.NeedsInput != nil:
		questions := make([]api.Question, 0, len(source.NeedsInput.Questions))
		for _, question := range source.NeedsInput.Questions {
			questions = append(questions, api.Question{Id: question.ID, Prompt: question.Prompt})
		}
		return api.NeedsInputCandidateAsAcceptedSubmission(&api.NeedsInputCandidate{
			Kind: models.SubmissionKindNeedsInput, Questions: questions,
		})
	case source.UnableToComplete != nil:
		return api.UnableToCompleteCandidateAsAcceptedSubmission(&api.UnableToCompleteCandidate{
			Kind: models.SubmissionKindUnableToComplete, Reason: source.UnableToComplete.Reason,
		})
	default:
		return api.AcceptedSubmission{}
	}
}
