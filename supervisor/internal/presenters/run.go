package presenters

import (
	"encoding/json"
	"errors"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
)

func PresentRun(run models.Run) (api.Run, error) {
	spec, err := presentSpec(run.Spec)
	if err != nil {
		return api.Run{}, err
	}
	return api.Run{
		RunId: run.ID, Spec: spec,
		Status: api.RunStatus{
			Phase: string(run.Status.Phase), SessionId: run.Status.SessionID,
			StartedAt: run.Status.StartedAt, Submissions: []api.SubmissionAttempt{},
		},
	}, nil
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
	mcpServers := make(map[string]api.MCPServer, len(source.MCPServers))
	for name, server := range source.MCPServers {
		presented, err := presentMCPServer(server)
		if err != nil {
			return api.RunSpec{}, err
		}
		mcpServers[name] = presented
	}
	environmentCredentials := make(map[string]api.CredentialReference, len(source.EnvironmentCredentials))
	for name, ref := range source.EnvironmentCredentials {
		environmentCredentials[name] = api.CredentialReference{CredentialRef: ref.CredentialRef}
	}
	spec := api.RunSpec{
		SessionId: source.SessionID, Input: input,
		Agent: api.AgentSpec{Instructions: source.Agent.Instructions, OutputSchema: outputSchema},
		Model: api.ModelSpec{
			BaseUrl: source.Model.BaseURL, ModelId: source.Model.ModelID,
			CredentialRef: source.Model.CredentialRef, ContextWindowLimit: source.Model.ContextWindowLimit,
			MaxOutputTokens: source.Model.MaxOutputTokens,
		},
		McpServers: &mcpServers, EnvironmentCredentials: &environmentCredentials,
		Limits: api.RunLimits{MaxSteps: source.Limits.MaxSteps, DeadlineAt: source.Limits.DeadlineAt},
	}
	for _, skill := range source.Agent.Skills {
		spec.Agent.Skills = append(spec.Agent.Skills, api.SelectedSkill{
			Name: skill.Name, Archive: api.SkillArchive{RelativePath: skill.Archive.RelativePath, Sha256: skill.Archive.SHA256},
		})
	}
	for _, tool := range source.Agent.EnvironmentTools {
		spec.Agent.EnvironmentTools = append(spec.Agent.EnvironmentTools, api.EnvironmentTool{Name: tool.Name, Description: tool.Description})
	}
	for _, artifact := range source.Artifacts {
		spec.Artifacts = append(spec.Artifacts, api.ArtifactRequirement{
			Name: artifact.Name, FileName: artifact.FileName, Required: artifact.Required, MediaType: artifact.MediaType,
		})
	}
	return spec, nil
}

func presentInput(source models.RunInput) (api.RunInput, error) {
	attachments := make([]api.PreparedAttachment, 0, len(source.Attachments))
	for _, item := range source.Attachments {
		attachments = append(attachments, api.PreparedAttachment{
			Name: item.Name, RelativePath: item.RelativePath, MediaType: item.MediaType,
			SizeBytes: item.SizeBytes, Sha256: item.SHA256, Description: item.Description,
		})
	}
	if source.Reply != nil {
		reply := api.Reply{ToRunId: source.Reply.ToRunID}
		for _, answer := range source.Reply.Answers {
			reply.Answers = append(reply.Answers, api.ReplyAnswer{QuestionId: answer.QuestionID, Value: answer.Value})
		}
		return api.ReplyInputAsRunInput(&api.ReplyInput{Reply: reply, Attachments: attachments}), nil
	}
	var data any
	if err := json.Unmarshal(source.Data, &data); err != nil {
		return api.RunInput{}, err
	}
	return api.DataInputAsRunInput(&api.DataInput{Data: data, Attachments: attachments}), nil
}

func presentCredentialReferences(values map[string]models.CredentialReference) map[string]api.CredentialReference {
	result := make(map[string]api.CredentialReference, len(values))
	for name, ref := range values {
		result[name] = api.CredentialReference{CredentialRef: ref.CredentialRef}
	}
	return result
}

func presentMCPServer(source models.MCPServer) (api.MCPServer, error) {
	if (source.Remote == nil) == (source.Stdio == nil) {
		return api.MCPServer{}, errors.New("stored MCP server must have exactly one transport variant")
	}
	if source.Stdio != nil {
		stdio := source.Stdio
		environment := presentCredentialReferences(stdio.Environment)
		return api.StdioMCPServerAsMCPServer(&api.StdioMCPServer{
			Transport: stdio.Transport, Executable: stdio.Executable, Args: stdio.Args,
			Environment: &environment, ContinueOnError: stdio.ContinueOnError,
		}), nil
	}
	remote := source.Remote
	headers := presentCredentialReferences(remote.Headers)
	return api.RemoteMCPServerAsMCPServer(&api.RemoteMCPServer{
		Transport: remote.Transport, Url: remote.URL, Headers: &headers, ContinueOnError: remote.ContinueOnError,
	}), nil
}
