package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
)

const defaultsVersion = 6

type RolePermissions struct {
	Role        auth.RoleID
	Permissions []auth.Permission
}

type RoleDefaults struct {
	Version int
	Roles   []RolePermissions
}

func Defaults() RoleDefaults {
	return RoleDefaults{
		Version: defaultsVersion,
		Roles:   slices.Concat(defaultOrganisationRoles(), defaultProjectRoles()),
	}
}

func (defaults RoleDefaults) SHA256() string {
	var grants []string
	for _, role := range defaults.Roles {
		for _, permission := range role.Permissions {
			grants = append(grants, string(role.Role)+" "+permission.String())
		}
	}
	slices.Sort(grants)
	sum := sha256.Sum256([]byte(strings.Join(slices.Compact(grants), "\n")))
	return hex.EncodeToString(sum[:])
}

func defaultOrganisationRoles() []RolePermissions {
	member := []auth.Permission{
		auth.OrganisationRead,
		auth.ProjectList, auth.ProjectRead,
		auth.ConfiguredModelList, auth.ConfiguredModelRead,
		auth.ComputeProviderList, auth.ComputeProviderRead,
		auth.MCPConnectionList, auth.MCPConnectionRead,
		auth.SkillBundleList, auth.SkillBundleRead,
		auth.FileList, auth.FileRead,
		auth.PersonalTokenList, auth.PersonalTokenCreate, auth.PersonalTokenWrite, auth.PersonalTokenRevoke,
	}
	admin := slices.Concat(member, []auth.Permission{
		auth.UsageRead,
		auth.OrganisationWrite,
		auth.ProjectCreate,
		auth.OrganisationInvitationList, auth.OrganisationInvitationCreate,
		auth.OrganisationInvitationResend, auth.OrganisationInvitationDelete,
		auth.OrganisationMembershipList, auth.OrganisationMembershipCreate,
		auth.OrganisationMembershipWrite, auth.OrganisationMembershipDelete,
		auth.ConfiguredModelCreate, auth.ConfiguredModelWrite, auth.ConfiguredModelDelete,
		auth.ModelProviderList, auth.ModelProviderRead, auth.ModelProviderCreate,
		auth.ModelProviderWrite, auth.ModelProviderDelete,
		auth.ComputeProviderCreate, auth.ComputeProviderWrite,
		auth.MCPConnectionCreate,
		auth.SkillBundleCreate, auth.SkillBundleWrite,
		auth.FileCreate, auth.FileDownload,
		auth.APITokenList, auth.APITokenRevoke,
		auth.ServiceAccountList, auth.ServiceAccountRead, auth.ServiceAccountCreate, auth.ServiceAccountWrite,
		auth.ServiceAccountDisable, auth.ServiceAccountEnable, auth.ServiceAccountAssignProjectRole,
		auth.ServiceAccountIssueToken, auth.ServiceAccountListTokens, auth.ServiceAccountRevokeToken,
	})

	return []RolePermissions{
		{Role: auth.OrganisationRoleMember.RoleID(), Permissions: member},
		{Role: auth.OrganisationRoleAdmin.RoleID(), Permissions: admin},
	}
}

func defaultProjectRoles() []RolePermissions {
	viewer := []auth.Permission{
		auth.ProjectRead,
		auth.AgentList, auth.AgentRead,
		auth.SessionList, auth.SessionRead,
		auth.RunList, auth.RunRead, auth.RunReadCost,
		auth.FileList, auth.FileRead,
		auth.ArtifactRead, auth.ArtifactDownload,
		auth.EnvironmentList, auth.EnvironmentRead,
		auth.MCPAuthorizationList, auth.MCPAuthorizationRead,
	}
	agentRunner := slices.Concat(viewer, []auth.Permission{
		auth.SessionCreate, auth.SessionClose,
		auth.RunCreate, auth.RunCancel,
		auth.FileCreate, auth.FileDownload, auth.FileAttach,
		auth.UsageRead,
		auth.MCPConnectionExecute,
		auth.MCPAuthorizationExecute,
	})
	editor := slices.Concat(agentRunner, []auth.Permission{
		auth.AgentCreate, auth.AgentWrite,
		auth.EnvironmentCreate, auth.EnvironmentWrite,
		auth.SecretList, auth.SecretRead, auth.SecretExecute,
	})
	admin := slices.Concat(editor, []auth.Permission{
		auth.ProjectWrite,
		auth.RunReadAudit,
		auth.MCPAuthorizationCreate, auth.MCPAuthorizationWrite, auth.MCPAuthorizationDelete,
		auth.SecretCreate, auth.SecretWrite, auth.SecretDelete,
		auth.ProjectMembershipList, auth.ProjectMembershipCreate, auth.ProjectMembershipWrite, auth.ProjectMembershipDelete,
	})

	return []RolePermissions{
		{Role: auth.ProjectRoleViewer.RoleID(), Permissions: viewer},
		{Role: auth.ProjectRoleAgentRunner.RoleID(), Permissions: agentRunner},
		{Role: auth.ProjectRoleEditor.RoleID(), Permissions: editor},
		{Role: auth.ProjectRoleAdmin.RoleID(), Permissions: admin},
	}
}
