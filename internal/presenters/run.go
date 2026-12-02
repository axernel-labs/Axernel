package presenters

import (
	api "github.com/Stackdome/Axernel-Strands/apis/backend"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/services"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func PresentRun(run models.Run, usage *models.RunUsage) api.Run {
	return api.Run{
		Id:                      run.ID,
		CancellationRequestedAt: run.CancellationRequestedAt,
		SessionId:               run.SessionID,
		Spec: api.RunSpec{
			Input:          presentRunInput(run.Spec.Input),
			TimeoutMinutes: run.Spec.TimeoutMinutes,
		},
		Status:    presentRunStatus(run.Status),
		Usage:     presentRunUsage(usage),
		CreatedAt: run.CreatedAt,
		UpdatedAt: run.UpdatedAt,
	}
}

func PresentRunList(result *stores.PaginatedResult[services.RunWithUsage]) api.RunList {
	items := make([]api.Run, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, PresentRun(item.Run, item.Usage))
	}
	return api.RunList{
		Items:      items,
		Total:      result.Total,
		Page:       int32(result.Page),
		PageSize:   int32(result.PageSize),
		TotalPages: int32(result.TotalPages),
	}
}

func presentRunInput(input models.RunInput) api.RunInput {
	var presented api.RunInput

	if input.Data != nil {
		presented.RunDataInput = &api.RunDataInput{
			Data:        input.Data,
			Attachments: presentAttachments(input.Attachments),
		}
	}
	if input.Reply != nil {
		presented.RunReplyInput = &api.RunReplyInput{
			Reply:       presentRunReply(*input.Reply),
			Attachments: presentAttachments(input.Attachments),
		}
	}

	return presented
}

func presentRunReply(reply models.RunReply) api.RunReply {
	answers := make([]api.RunReplyAnswer, 0, len(reply.Answers))
	for _, answer := range reply.Answers {
		answers = append(answers, api.RunReplyAnswer{
			QuestionId: answer.QuestionID,
			Value:      answer.Value,
		})
	}

	return api.RunReply{
		ToRunId: reply.ToRunID,
		Answers: answers,
	}
}

func presentRunStatus(status models.RunStatus) api.RunStatus {
	return api.RunStatus{
		Phase:                string(status.Phase),
		Conditions:           presentRunConditions(status.Conditions),
		Submission:           presentRunSubmission(status.Submission),
		Artifacts:            presentRunArtifacts(status.Artifacts),
		Checkpoint:           presentRunCheckpoint(status.Checkpoint),
		Failure:              presentRunFailure(status.Failure),
		ExecutionStartedAt:   status.ExecutionStartedAt,
		ExecutionCompletedAt: status.ExecutionCompletedAt,
		CompletedAt:          status.CompletedAt,
	}
}

func presentRunConditions(conditions []metav1.Condition) []api.RunCondition {
	var presented []api.RunCondition
	for _, condition := range conditions {
		converted := api.RunCondition{
			Type:               condition.Type,
			Status:             string(condition.Status),
			LastTransitionTime: condition.LastTransitionTime.Time,
			Reason:             condition.Reason,
			Message:            condition.Message,
		}
		if condition.ObservedGeneration != 0 {
			converted.ObservedGeneration = &condition.ObservedGeneration
		}
		presented = append(presented, converted)
	}

	return presented
}

func presentRunSubmission(submission *models.RunSubmission) *api.RunSubmission {
	if submission == nil {
		return nil
	}

	presented := &api.RunSubmission{}
	if submission.Result != nil {
		presented.RunResultSubmission = &api.RunResultSubmission{
			Result: api.RunResult{Value: submission.Result.Value},
		}
	}
	if submission.NeedsInput != nil {
		presented.RunNeedsInputSubmission = &api.RunNeedsInputSubmission{
			NeedsInput: api.RunNeedsInput{
				Questions: presentRunQuestions(submission.NeedsInput.Questions),
			},
		}
	}
	if submission.UnableToComplete != nil {
		presented.RunUnableToCompleteSubmission = &api.RunUnableToCompleteSubmission{
			UnableToComplete: api.RunUnableToComplete{Reason: submission.UnableToComplete.Reason},
		}
	}

	return presented
}

func presentRunQuestions(questions []models.RunQuestion) []api.RunQuestion {
	presented := make([]api.RunQuestion, 0, len(questions))
	for _, question := range questions {
		presented = append(presented, api.RunQuestion{
			Id:     question.ID,
			Prompt: question.Prompt,
		})
	}

	return presented
}

func presentRunArtifacts(artifacts []models.RunArtifact) []api.RunArtifact {
	var presented []api.RunArtifact
	for _, artifact := range artifacts {
		presented = append(presented, api.RunArtifact{
			Name:       artifact.Name,
			ArtifactId: artifact.ArtifactID,
		})
	}

	return presented
}

func presentRunCheckpoint(checkpoint *models.RunCheckpoint) *api.RunCheckpoint {
	if checkpoint == nil {
		return nil
	}

	return &api.RunCheckpoint{SizeBytes: checkpoint.SizeBytes}
}

func presentRunFailure(failure *models.RunFailure) *api.RunFailure {
	if failure == nil {
		return nil
	}

	return &api.RunFailure{Code: failure.Code, Message: failure.Message}
}
