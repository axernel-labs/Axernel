package auth

const (
	casbinOrganisationAdmin           = "org_admin"
	casbinOrganisationMember          = "org_member"
	allResources             Resource = "*"
	allActions               Action   = "*"
)

type rolePolicy struct {
	Role     string
	Resource Resource
	Action   Action
}

func builtInPolicies() []rolePolicy {
	return []rolePolicy{
		{
			Role:     casbinOrganisationAdmin,
			Resource: allResources,
			Action:   allActions,
		},
		{
			Role:     casbinOrganisationMember,
			Resource: ResourceConfiguredModels,
			Action:   ActionRead,
		},
		{
			Role:     casbinOrganisationMember,
			Resource: ResourceConfiguredModels,
			Action:   ActionList,
		},
	}
}
