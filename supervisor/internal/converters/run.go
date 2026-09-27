package converters

import (
	"encoding/json"
	"errors"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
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
		SessionID: source.SessionId,
		Input:     input,
		Agent:     models.AgentSpec{Instructions: source.Agent.Instructions, OutputSchema: outputSchema},
		Model: models.ModelSpec{
			BaseURL: source.Model.BaseUrl, ModelID: source.Model.ModelId,
			CredentialRef:      source.Model.CredentialRef,
			ContextWindowLimit: source.Model.ContextWindowLimit,
			MaxOutputTokens:    source.Model.MaxOutputTokens,
		},
		MCPServers:             make(map[string]models.MCPServer, len(source.GetMcpServers())),
		EnvironmentCredentials: make(map[string]models.CredentialReference, len(source.GetEnvironmentCredentials())),
		Limits:                 models.RunLimits{MaxSteps: source.Limits.MaxSteps, DeadlineAt: source.Limits.DeadlineAt.UTC()},
	}
	for _, skill := range source.Agent.Skills {
		spec.Agent.Skills = append(spec.Agent.Skills, models.SelectedSkill{
			Name:    skill.Name,
			Archive: models.SkillArchive{RelativePath: skill.Archive.RelativePath, SHA256: skill.Archive.Sha256},
		})
	}
	for _, tool := range source.Agent.EnvironmentTools {
		spec.Agent.EnvironmentTools = append(spec.Agent.EnvironmentTools, models.EnvironmentTool{Name: tool.Name, Description: tool.Description})
	}
	for name, server := range source.GetMcpServers() {
		converted, err := mcpServerParameters(server)
		if err != nil {
			return models.RunSpec{}, err
		}
		spec.MCPServers[name] = converted
	}
	for name, ref := range source.GetEnvironmentCredentials() {
		spec.EnvironmentCredentials[name] = models.CredentialReference{CredentialRef: ref.CredentialRef}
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
		input.Attachments = attachmentParameters(source.DataInput.Attachments)
	}
	if source.ReplyInput != nil {
		reply := source.ReplyInput.Reply
		input.Reply = &models.Reply{ToRunID: reply.ToRunId}
		for _, answer := range reply.Answers {
			input.Reply.Answers = append(input.Reply.Answers, models.ReplyAnswer{QuestionID: answer.QuestionId, Value: answer.Value})
		}
		input.Attachments = attachmentParameters(source.ReplyInput.Attachments)
	}
	return input, nil
}

func attachmentParameters(values []api.PreparedAttachment) []models.PreparedAttachment {
	result := make([]models.PreparedAttachment, 0, len(values))
	for _, value := range values {
		result = append(result, models.PreparedAttachment{
			Name: value.Name, RelativePath: value.RelativePath, MediaType: value.MediaType,
			SizeBytes: value.SizeBytes, SHA256: value.Sha256, Description: value.Description,
		})
	}
	return result
}

func credentialReferences(values map[string]api.CredentialReference) map[string]models.CredentialReference {
	result := make(map[string]models.CredentialReference, len(values))
	for name, value := range values {
		result[name] = models.CredentialReference{CredentialRef: value.CredentialRef}
	}
	return result
}

func mcpServerParameters(source api.MCPServer) (models.MCPServer, error) {
	if (source.RemoteMCPServer == nil) == (source.StdioMCPServer == nil) {
		return models.MCPServer{}, errors.New("MCP server must have exactly one transport variant")
	}
	if remote := source.RemoteMCPServer; remote != nil {
		return models.MCPServer{
			Remote: &models.RemoteMCPServer{
				Transport: remote.Transport, URL: remote.Url,
				Headers: credentialReferences(remote.GetHeaders()), ContinueOnError: remote.ContinueOnError,
			},
		}, nil
	}
	stdio := source.StdioMCPServer
	return models.MCPServer{
		Stdio: &models.StdioMCPServer{
			Transport: stdio.Transport, Executable: stdio.Executable, Args: stdio.Args,
			Environment: credentialReferences(stdio.GetEnvironment()), ContinueOnError: stdio.ContinueOnError,
		},
	}, nil
}
