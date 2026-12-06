package auth

type RoleID string

type OrganisationRole string

const (
	OrganisationRoleAdmin  OrganisationRole = "admin"
	OrganisationRoleMember OrganisationRole = "member"
)

type ProjectRole string

const (
	ProjectRoleAdmin       ProjectRole = "admin"
	ProjectRoleEditor      ProjectRole = "editor"
	ProjectRoleAgentRunner ProjectRole = "agent_runner"
	ProjectRoleViewer      ProjectRole = "viewer"
)

func (r OrganisationRole) RoleID() RoleID {
	return RoleID("org_" + string(r))
}

func (r ProjectRole) RoleID() RoleID {
	return RoleID("project_" + string(r))
}

func (r OrganisationRole) IsValid() bool {
	switch r {
	case OrganisationRoleAdmin, OrganisationRoleMember:
		return true
	default:
		return false
	}
}

func (r ProjectRole) IsValid() bool {
	switch r {
	case ProjectRoleAdmin, ProjectRoleEditor, ProjectRoleAgentRunner, ProjectRoleViewer:
		return true
	default:
		return false
	}
}
