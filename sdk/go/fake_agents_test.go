package axernel_test

import (
	"fmt"
	"net/http"
)

var (
	tokenOrganisation = fakeResponse{status: http.StatusOK, body: onePage(`{
		"organisation": {"id": "org-1", "name": "Acme", "createdAt": "2026-12-11T00:00:00Z", "updatedAt": "2026-12-11T00:00:00Z"},
		"role": "member"
	}`)}
	defaultAndSupportProjects = fakeResponse{
		status: http.StatusOK,
		body:   onePage(projectJSON("support-project-id", "Support") + "," + projectJSON("default-project-id", "Default")),
	}
	fastModelOnly      = fakeResponse{status: http.StatusOK, body: onePage(modelJSON("fast-model-id", "fast-model"))}
	twoModelsNamedSame = fakeResponse{
		status: http.StatusOK,
		body:   onePage(modelJSON("model-1", "same") + "," + modelJSON("model-2", "same")),
	}
	pythonEnvironmentOnly = fakeResponse{status: http.StatusOK, body: onePage(`{
		"id": "python-id", "owner": "platform", "name": "python", "description": "",
		"currentVersion": {
			"id": "python-version-id", "version": 1, "createdAt": "2026-12-11T00:00:00Z",
			"spec": {"image": "python:3.13", "resources": {"cpu": 1, "memoryMiB": 1024}}
		},
		"createdAt": "2026-12-11T00:00:00Z", "updatedAt": "2026-12-11T00:00:00Z"
	}`)}
	agentSaved = agentResponse(declaredArtifacts)
)

const declaredArtifacts = `"artifacts": [
    {"name": "notes", "fileName": "notes.md", "required": true, "mediaType": "text/markdown"}
]`

func agentResponse(artifactFields string) fakeResponse {
	return fakeResponse{status: http.StatusOK, body: fmt.Sprintf(`{
		"id": "agent-1", "projectId": "project-1", "name": "helper", "description": "Answers questions",
		"currentVersion": {
			"id": "agent-version-3", "version": 3, "configuredModelId": "model-1", "environmentVersionId": "environment-1",
			"spec": %s, "createdAt": "2026-12-11T00:00:00Z"
		},
		"createdAt": "2026-12-11T00:00:00Z", "updatedAt": "2026-12-11T00:00:00Z"
	}`, agentSpecJSON("Answer in English.", artifactFields))}
}

func updateRequestJSON(instructions, artifactFields string) string {
	return fmt.Sprintf(`{
		"baseVersion": 3, "name": "helper", "description": "Answers questions",
		"configuredModelId": "model-1", "environmentVersionId": "environment-1", "spec": %s
	}`, agentSpecJSON(instructions, artifactFields))
}

func agentSpecJSON(instructions, artifactFields string) string {
	return fmt.Sprintf(`{
		"harness": "strands",
		"instructions": %q,
		"inputSchema": {"type": "object"},
		"outputSchema": {"type": "string"},
		"modelSettings": {"maxOutputTokens": 2000},
		"skillBundles": [{"name": "writing", "version": 2}],
		"mcpConnections": [{"connectionName": "github", "allowedTools": ["search"]}],
		"environmentSecrets": [{"variable": "API_KEY", "secretId": "secret-1", "version": 4, "key": "token"}],
		%s,
		"limits": {"maxSteps": 10, "timeoutMinutes": 5}
	}`, instructions, artifactFields)
}

func projectJSON(id, name string) string {
	return fmt.Sprintf(`{
		"id": %q, "orgId": "org-1", "name": %q, "createdAt": "2026-12-11T00:00:00Z", "updatedAt": "2026-12-11T00:00:00Z"
	}`, id, name)
}

func modelJSON(id, name string) string {
	return fmt.Sprintf(`{
		"id": %q, "owner": "platform", "providerId": "provider-1", "modelId": "vendor/model", "name": %q, "spec": {},
		"createdAt": "2026-12-11T00:00:00Z", "updatedAt": "2026-12-11T00:00:00Z"
	}`, id, name)
}

func onePage(items string) string {
	return fmt.Sprintf(`{"total": 1, "page": 1, "pageSize": 100, "totalPages": 1, "items": [%s]}`, items)
}
