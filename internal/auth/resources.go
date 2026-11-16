package auth

type Resource string

const (
	ResourceModelProviders    Resource = "model_providers"
	ResourceConfiguredModels  Resource = "configured_models"
	ResourceEnvironments      Resource = "environments"
	ResourceAgents            Resource = "agents"
	ResourceSessions          Resource = "sessions"
	ResourceRuns              Resource = "runs"
	ResourceArtifacts         Resource = "artifacts"
	ResourceFiles             Resource = "files"
	ResourceSkillBundles      Resource = "skill_bundles"
	ResourceComputeProviders  Resource = "compute_providers"
	ResourceMCPConnections    Resource = "mcp_connections"
	ResourceMCPAuthorizations Resource = "mcp_authorizations"
)

type Action string

const (
	ActionCreate  Action = "create"
	ActionRead    Action = "read"
	ActionList    Action = "list"
	ActionWrite   Action = "write"
	ActionDelete  Action = "delete"
	ActionExecute Action = "execute"
)

type ResourceAccess struct {
	All bool
	IDs []string
}
