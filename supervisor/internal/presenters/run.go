package presenters

import (
	"encoding/json"
	"time"

	api "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
)

func PresentRunDetails(details models.RunDetails) (api.Run, error) {
	response, err := PresentRun(details.Run)
	if err != nil {
		return api.Run{}, err
	}
	if details.Submission != nil {
		submission := PresentAcceptedSubmission(*details.Submission)
		response.Status.Submission = &submission
	}
	return response, nil
}

func PresentRun(run models.Run) (api.Run, error) {
	spec, err := presentSpec(run.Spec)
	if err != nil {
		return api.Run{}, err
	}
	conditions := make([]api.RunCondition, 0, len(run.Status.Conditions))
	var checkpoint *api.RunCheckpoint
	if run.Status.Checkpoint != nil {
		checkpoint = &api.RunCheckpoint{Path: run.Status.Checkpoint.Path, SizeBytes: run.Status.Checkpoint.SizeBytes}
	}
	var failure *api.SupervisorRunFailure
	if run.Status.IsConditionTrue(models.RunFailedCondition) && run.Status.Failure != nil {
		failure = &api.SupervisorRunFailure{Code: string(run.Status.Failure.Code), Message: run.Status.Failure.Message}
	}
	var startedAt *time.Time
	if run.Status.IsConditionTrue(models.RunExecutionStartedCondition) {
		startedAt = run.Status.StartedAt
	}
	for _, condition := range run.Status.Conditions {
		conditions = append(conditions, api.RunCondition{
			Type: api.RunConditionType(condition.Type), Status: api.RunConditionStatus(condition.Status),
			ObservedRunAttempt: int32(condition.ObservedRunAttempt),
			LastTransitionTime: condition.LastTransitionTime,
			Reason:             condition.Reason, Message: condition.Message,
		})
	}
	return api.Run{
		RunId: run.ID, Spec: spec,
		Status: api.RunStatus{
			CancellationRequestedAt: run.Status.CancellationRequestedAt,
			Checkpoint:              checkpoint,
			Phase:                   presentRunPhase(run.Status), RunAttempt: int32(run.Status.RunAttempt),
			Conditions: conditions, SessionId: run.Status.SessionID, Failure: failure,
			StartedAt: startedAt, SubmissionAttempts: int32(run.Status.SubmissionAttempts),
		},
	}, nil
}

func presentRunPhase(status models.RunStatus) string {
	switch {
	case status.IsConditionTrue(models.RunFailedCondition):
		return "failed"
	case status.IsConditionTrue(models.RunInterruptedCondition):
		return "interrupted"
	case status.IsConditionTrue(models.RunCancelledCondition):
		return "cancelled"
	case status.IsConditionTrue(models.RunCompletedCondition):
		return "completed"
	case status.IsConditionTrue(models.RunExecutionStartedCondition):
		return "running"
	default:
		return "preparing"
	}
}

func presentSpec(source models.RunSpec) (api.RunSpec, error) {
	input, err := presentInput(source.Input)
	if err != nil {
		return api.RunSpec{}, err
	}
	var outputSchema map[string]interface{}
	if err := json.Unmarshal(source.Agent.OutputSchema, &outputSchema); err != nil {
		return api.RunSpec{}, err
	}
	environmentCredentials := make(map[string]api.CredentialReference, len(source.EnvironmentCredentials))
	for name, ref := range source.EnvironmentCredentials {
		environmentCredentials[name] = api.CredentialReference{CredentialRef: ref.CredentialRef}
	}
	spec := api.RunSpec{
		CaptureCheckpointArchive: source.CaptureCheckpointArchive,
		SessionId:                source.SessionID, Input: input,
		Agent: api.AgentSpec{
			Runner:       string(source.Agent.Runner),
			BuiltinTools: source.Agent.BuiltinTools,
			Instructions: source.Agent.Instructions,
			OutputSchema: outputSchema,
		},
		Model: api.ModelSpec{
			BaseUrl: source.Model.BaseURL, ModelId: source.Model.ModelID,
			CredentialRef: source.Model.CredentialRef, ContextWindowLimit: source.Model.ContextWindowLimit,
			MaxOutputTokens: source.Model.MaxOutputTokens,
		},
		EnvironmentCredentials: &environmentCredentials,
		Limits:                 api.RunLimits{MaxSteps: source.Limits.MaxSteps, DeadlineAt: source.Limits.DeadlineAt},
	}
	if gateway := source.MCPGateway; gateway != nil {
		spec.McpGateway = &api.MCPGateway{Url: gateway.URL, CredentialRef: gateway.CredentialRef}
	}
	for _, skill := range source.Agent.Skills {
		var selected api.SkillSource
		if archive := skill.Archive; archive != nil {
			selected.ArchiveSkillSource = &api.ArchiveSkillSource{
				Archive: api.SkillArchive{Path: archive.Path},
			}
			if archive.SHA256 != "" {
				selected.ArchiveSkillSource.Archive.Sha256 = &archive.SHA256
			}
		}
		if git := skill.Git; git != nil {
			source := api.GitSkillSource{Url: git.URL, Ref: git.Ref}
			if git.Path != "" {
				source.Path = &git.Path
			}
			selected.RepositorySkillSource = &api.RepositorySkillSource{Git: source}
		}
		spec.Agent.Skills = append(spec.Agent.Skills, selected)
	}
	for _, tool := range source.Agent.EnvironmentTools {
		spec.Agent.EnvironmentTools = append(
			spec.Agent.EnvironmentTools,
			api.EnvironmentTool{Name: tool.Name, Description: tool.Description},
		)
	}
	if policy := source.DynamicArtifacts; policy != nil {
		spec.DynamicArtifacts = &api.DynamicArtifactPolicy{
			MinFiles: policy.MinFiles,
			MaxFiles: policy.MaxFiles,
		}
	}

	for _, artifact := range source.Artifacts {
		spec.Artifacts = append(spec.Artifacts, api.ArtifactRequirement{
			Name: artifact.Name, FileName: artifact.FileName, Required: artifact.Required, MediaType: artifact.MediaType,
		})
	}
	return spec, nil
}

func presentInput(source models.RunInput) (api.RunInput, error) {
	sessionAttachments := presentAttachments(source.SessionAttachments)
	attachments := presentAttachments(source.Attachments)
	if source.Reply != nil {
		reply := api.Reply{ToRunId: source.Reply.ToRunID}
		for _, answer := range source.Reply.Answers {
			reply.Answers = append(reply.Answers, api.ReplyAnswer{QuestionId: answer.QuestionID, Value: answer.Value})
		}
		return api.ReplyInputAsRunInput(&api.ReplyInput{
			Reply: reply, SessionAttachments: sessionAttachments, Attachments: attachments,
		}), nil
	}
	var data any
	if err := json.Unmarshal(source.Data, &data); err != nil {
		return api.RunInput{}, err
	}
	return api.DataInputAsRunInput(&api.DataInput{
		Data: data, SessionAttachments: sessionAttachments, Attachments: attachments,
	}), nil
}

func presentAttachments(items []models.PreparedAttachment) []api.PreparedAttachment {
	if len(items) == 0 {
		return nil
	}
	presented := make([]api.PreparedAttachment, 0, len(items))
	for _, item := range items {
		presented = append(presented, api.PreparedAttachment{
			Name: item.Name, Path: item.Path, MediaType: item.MediaType,
			SizeBytes: item.SizeBytes, Sha256: item.SHA256, Description: item.Description,
		})
	}
	return presented
}
