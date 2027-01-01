package converters

import (
	"encoding/json"

	api "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
)

func ToRunAssignment(body api.AssignRunRequest) (models.RunAssignment, error) {
	spec, err := runSpecParameters(body.Spec)
	if err != nil {
		return models.RunAssignment{}, err
	}
	return models.RunAssignment{Spec: spec, Credentials: body.Credentials}, nil
}

func runSpecParameters(source api.RunSpec) (models.RunSpec, error) {
	input, err := inputParameters(source.Input)
	if err != nil {
		return models.RunSpec{}, err
	}
	outputSchema, err := json.Marshal(source.Agent.OutputSchema)
	if err != nil {
		return models.RunSpec{}, err
	}
	spec := models.RunSpec{
		CaptureCheckpointArchive: source.CaptureCheckpointArchive,
		SessionID:                source.SessionId,
		Input:                    input,
		Agent: models.AgentSpec{
			Runner:       models.AgentRunner(source.Agent.Runner),
			BuiltinTools: source.Agent.BuiltinTools,
			Instructions: source.Agent.Instructions,
			OutputSchema: outputSchema,
		},
		Model: models.ModelSpec{
			BaseURL: source.Model.BaseUrl, ModelID: source.Model.ModelId,
			CredentialRef:      source.Model.CredentialRef,
			ContextWindowLimit: source.Model.ContextWindowLimit,
			MaxOutputTokens:    source.Model.MaxOutputTokens,
		},
		EnvironmentCredentials: make(map[string]models.CredentialReference, len(source.GetEnvironmentCredentials())),
		Limits:                 models.RunLimits{MaxSteps: source.Limits.MaxSteps, DeadlineAt: source.Limits.DeadlineAt.UTC()},
	}
	for _, skill := range source.Agent.Skills {
		var selected models.SkillSource
		if source := skill.ArchiveSkillSource; source != nil {
			selected.Archive = &models.SkillArchive{
				Path: source.Archive.Path, SHA256: source.Archive.GetSha256(),
			}
		}
		if source := skill.RepositorySkillSource; source != nil {
			selected.Git = &models.GitSkillSource{
				URL: source.Git.Url, Ref: source.Git.Ref, Path: source.Git.GetPath(),
			}
		}
		spec.Agent.Skills = append(spec.Agent.Skills, selected)
	}
	for _, tool := range source.Agent.EnvironmentTools {
		spec.Agent.EnvironmentTools = append(
			spec.Agent.EnvironmentTools,
			models.EnvironmentTool{Name: tool.Name, Description: tool.Description},
		)
	}
	if gateway := source.McpGateway; gateway != nil {
		spec.MCPGateway = &models.MCPGateway{URL: gateway.Url, CredentialRef: gateway.CredentialRef}
	}
	for name, ref := range source.GetEnvironmentCredentials() {
		spec.EnvironmentCredentials[name] = models.CredentialReference{CredentialRef: ref.CredentialRef}
	}
	if policy := source.DynamicArtifacts; policy != nil {
		spec.DynamicArtifacts = &models.DynamicArtifactPolicy{
			MinFiles: policy.MinFiles,
			MaxFiles: policy.MaxFiles,
		}
	}

	for _, artifact := range source.Artifacts {
		spec.Artifacts = append(spec.Artifacts, models.ArtifactRequirement{
			Name: artifact.Name, FileName: artifact.FileName,
			Required: artifact.Required, MediaType: artifact.MediaType,
		})
	}
	return spec, nil
}

func inputParameters(source api.RunInput) (models.RunInput, error) {
	input := models.RunInput{}
	if source.DataInput != nil {
		data, err := json.Marshal(source.DataInput.Data)
		if err != nil {
			return models.RunInput{}, err
		}
		input.Data = data
		input.SessionAttachments = attachmentParameters(source.DataInput.SessionAttachments)
		input.Attachments = attachmentParameters(source.DataInput.Attachments)
	}
	if source.ReplyInput != nil {
		reply := source.ReplyInput.Reply
		input.Reply = &models.Reply{ToRunID: reply.ToRunId}
		for _, answer := range reply.Answers {
			input.Reply.Answers = append(
				input.Reply.Answers,
				models.ReplyAnswer{QuestionID: answer.QuestionId, Value: answer.Value},
			)
		}
		input.SessionAttachments = attachmentParameters(source.ReplyInput.SessionAttachments)
		input.Attachments = attachmentParameters(source.ReplyInput.Attachments)
	}
	return input, nil
}

func attachmentParameters(values []api.PreparedAttachment) []models.PreparedAttachment {
	result := make([]models.PreparedAttachment, 0, len(values))
	for _, value := range values {
		result = append(result, models.PreparedAttachment{
			Name: value.Name, Path: value.Path, MediaType: value.MediaType,
			SizeBytes: value.SizeBytes, SHA256: value.Sha256, Description: value.Description,
		})
	}
	return result
}
