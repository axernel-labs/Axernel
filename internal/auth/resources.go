package auth

type Resource string

const (
	ResourceModelProviders   Resource = "model_providers"
	ResourceConfiguredModels Resource = "configured_models"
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
