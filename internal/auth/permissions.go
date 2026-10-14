package auth

import "context"

type ScopeKind string

const (
	ScopeOrganisation ScopeKind = "organisation"
	ScopeProject      ScopeKind = "project"
)

type Scope struct {
	Kind ScopeKind
	ID   string
}

func OrganisationScope(orgID string) Scope {
	return Scope{
		Kind: ScopeOrganisation,
		ID:   orgID,
	}
}

func ProjectScope(projectID string) Scope {
	return Scope{
		Kind: ScopeProject,
		ID:   projectID,
	}
}

type PermissionService interface {
	Check(ctx context.Context, scope Scope, resource Resource, resourceID string, action Action) error
	ListAccess(ctx context.Context, scope Scope, resource Resource) (ResourceAccess, error)
	CheckPlatformResourceAccess(ctx context.Context, resource Resource, action Action) error
}
