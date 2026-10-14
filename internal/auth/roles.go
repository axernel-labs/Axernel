package auth

type OrganisationRole string

const (
	OrganisationRoleAdmin  OrganisationRole = "admin"
	OrganisationRoleMember OrganisationRole = "member"
)

type ProjectRole string

const (
	ProjectRoleAdmin  ProjectRole = "admin"
	ProjectRoleEditor ProjectRole = "editor"
	ProjectRoleRunner ProjectRole = "runner"
	ProjectRoleViewer ProjectRole = "viewer"
)
