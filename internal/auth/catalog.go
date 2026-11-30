package auth

import (
	"fmt"
	"strings"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
)

type Resource string

const (
	ResourceModelProviders          Resource = "model_providers"
	ResourceConfiguredModels        Resource = "configured_models"
	ResourceEnvironments            Resource = "agent_environments"
	ResourceAgents                  Resource = "agents"
	ResourceSessions                Resource = "sessions"
	ResourceRuns                    Resource = "runs"
	ResourceArtifacts               Resource = "artifacts"
	ResourceFiles                   Resource = "files"
	ResourceSkillBundles            Resource = "skill_bundles"
	ResourceComputeProviders        Resource = "compute_providers"
	ResourceMCPConnections          Resource = "mcp_connections"
	ResourceMCPAuthorizations       Resource = "mcp_authorizations"
	ResourceProjects                Resource = "projects"
	ResourceUsage                   Resource = "usage"
	ResourceSecrets                 Resource = "secrets"
	ResourceProjectMemberships      Resource = "project_memberships"
	ResourceOrganisations           Resource = "organisations"
	ResourceOrganisationInvitations Resource = "organisation_invitations"
	ResourceOrganisationMemberships Resource = "organisation_memberships"
	ResourcePersonalTokens          Resource = "personal_tokens"
	ResourceAPITokens               Resource = "api_tokens"
	ResourceServiceAccounts         Resource = "service_accounts"
)

type Action string

const (
	actionList              Action = "list"
	actionRead              Action = "read"
	actionCreate            Action = "create"
	actionWrite             Action = "write"
	actionDelete            Action = "delete"
	actionExecute           Action = "execute"
	actionDownload          Action = "download"
	actionAttach            Action = "attach"
	actionClose             Action = "close"
	actionReadCost          Action = "read_cost"
	actionReadAudit         Action = "read_audit"
	actionResend            Action = "resend"
	actionRevoke            Action = "revoke"
	actionDisable           Action = "disable"
	actionEnable            Action = "enable"
	actionAssignProjectRole Action = "assign_project_role"
	actionIssueToken        Action = "issue_token"
	actionListTokens        Action = "list_tokens"
	actionRevokeToken       Action = "revoke_token"
)

type Permission struct {
	Resource Resource `json:"resource"`
	Action   Action   `json:"action"`
}

func (permission Permission) String() string {
	return string(permission.Resource) + ":" + string(permission.Action)
}

func ParsePermission(value string) (Permission, error) {
	resource, action, found := strings.Cut(value, ":")
	if !found || resource == "" || action == "" {
		return Permission{}, apperrors.InvalidRequest(fmt.Sprintf("Grant %q must look like resource:action.", value))
	}
	return Permission{Resource: Resource(resource), Action: Action(action)}, nil
}

var (
	ProjectList   = Permission{ResourceProjects, actionList}
	ProjectRead   = Permission{ResourceProjects, actionRead}
	ProjectCreate = Permission{ResourceProjects, actionCreate}
	ProjectWrite  = Permission{ResourceProjects, actionWrite}
)

var (
	AgentList   = Permission{ResourceAgents, actionList}
	AgentRead   = Permission{ResourceAgents, actionRead}
	AgentCreate = Permission{ResourceAgents, actionCreate}
	AgentWrite  = Permission{ResourceAgents, actionWrite}
)

var (
	SessionList   = Permission{ResourceSessions, actionList}
	SessionRead   = Permission{ResourceSessions, actionRead}
	SessionCreate = Permission{ResourceSessions, actionCreate}
	SessionClose  = Permission{ResourceSessions, actionClose}
)

var (
	RunList      = Permission{ResourceRuns, actionList}
	RunRead      = Permission{ResourceRuns, actionRead}
	RunReadCost  = Permission{ResourceRuns, actionReadCost}
	RunCreate    = Permission{ResourceRuns, actionCreate}
	RunCancel    = Permission{ResourceRuns, actionWrite}
	RunReadAudit = Permission{ResourceRuns, actionReadAudit}
)

var (
	FileList     = Permission{ResourceFiles, actionList}
	FileRead     = Permission{ResourceFiles, actionRead}
	FileCreate   = Permission{ResourceFiles, actionCreate}
	FileDownload = Permission{ResourceFiles, actionDownload}
	FileAttach   = Permission{ResourceFiles, actionAttach}
)

var (
	ArtifactRead     = Permission{ResourceArtifacts, actionRead}
	ArtifactDownload = Permission{ResourceArtifacts, actionDownload}
)

var UsageRead = Permission{ResourceUsage, actionRead}

var (
	EnvironmentList   = Permission{ResourceEnvironments, actionList}
	EnvironmentRead   = Permission{ResourceEnvironments, actionRead}
	EnvironmentCreate = Permission{ResourceEnvironments, actionCreate}
	EnvironmentWrite  = Permission{ResourceEnvironments, actionWrite}
)

var (
	MCPConnectionList    = Permission{ResourceMCPConnections, actionList}
	MCPConnectionRead    = Permission{ResourceMCPConnections, actionRead}
	MCPConnectionCreate  = Permission{ResourceMCPConnections, actionCreate}
	MCPConnectionExecute = Permission{ResourceMCPConnections, actionExecute}
)

var (
	MCPAuthorizationList    = Permission{ResourceMCPAuthorizations, actionList}
	MCPAuthorizationRead    = Permission{ResourceMCPAuthorizations, actionRead}
	MCPAuthorizationCreate  = Permission{ResourceMCPAuthorizations, actionCreate}
	MCPAuthorizationWrite   = Permission{ResourceMCPAuthorizations, actionWrite}
	MCPAuthorizationDelete  = Permission{ResourceMCPAuthorizations, actionDelete}
	MCPAuthorizationExecute = Permission{ResourceMCPAuthorizations, actionExecute}
)

var (
	SecretList    = Permission{ResourceSecrets, actionList}
	SecretRead    = Permission{ResourceSecrets, actionRead}
	SecretCreate  = Permission{ResourceSecrets, actionCreate}
	SecretWrite   = Permission{ResourceSecrets, actionWrite}
	SecretDelete  = Permission{ResourceSecrets, actionDelete}
	SecretExecute = Permission{ResourceSecrets, actionExecute}
)

var (
	ProjectMembershipList   = Permission{ResourceProjectMemberships, actionList}
	ProjectMembershipCreate = Permission{ResourceProjectMemberships, actionCreate}
	ProjectMembershipWrite  = Permission{ResourceProjectMemberships, actionWrite}
	ProjectMembershipDelete = Permission{ResourceProjectMemberships, actionDelete}
)

var (
	OrganisationRead  = Permission{ResourceOrganisations, actionRead}
	OrganisationWrite = Permission{ResourceOrganisations, actionWrite}
)

var (
	OrganisationInvitationList   = Permission{ResourceOrganisationInvitations, actionList}
	OrganisationInvitationCreate = Permission{ResourceOrganisationInvitations, actionCreate}
	OrganisationInvitationResend = Permission{ResourceOrganisationInvitations, actionResend}
	OrganisationInvitationDelete = Permission{ResourceOrganisationInvitations, actionDelete}
)

var (
	OrganisationMembershipList   = Permission{ResourceOrganisationMemberships, actionList}
	OrganisationMembershipCreate = Permission{ResourceOrganisationMemberships, actionCreate}
	OrganisationMembershipWrite  = Permission{ResourceOrganisationMemberships, actionWrite}
	OrganisationMembershipDelete = Permission{ResourceOrganisationMemberships, actionDelete}
)

var (
	ConfiguredModelList   = Permission{ResourceConfiguredModels, actionList}
	ConfiguredModelRead   = Permission{ResourceConfiguredModels, actionRead}
	ConfiguredModelCreate = Permission{ResourceConfiguredModels, actionCreate}
	ConfiguredModelWrite  = Permission{ResourceConfiguredModels, actionWrite}
	ConfiguredModelDelete = Permission{ResourceConfiguredModels, actionDelete}
)

var (
	ModelProviderList   = Permission{ResourceModelProviders, actionList}
	ModelProviderRead   = Permission{ResourceModelProviders, actionRead}
	ModelProviderCreate = Permission{ResourceModelProviders, actionCreate}
	ModelProviderWrite  = Permission{ResourceModelProviders, actionWrite}
	ModelProviderDelete = Permission{ResourceModelProviders, actionDelete}
)

var (
	ComputeProviderList   = Permission{ResourceComputeProviders, actionList}
	ComputeProviderRead   = Permission{ResourceComputeProviders, actionRead}
	ComputeProviderCreate = Permission{ResourceComputeProviders, actionCreate}
	ComputeProviderWrite  = Permission{ResourceComputeProviders, actionWrite}
)

var (
	SkillBundleList   = Permission{ResourceSkillBundles, actionList}
	SkillBundleRead   = Permission{ResourceSkillBundles, actionRead}
	SkillBundleCreate = Permission{ResourceSkillBundles, actionCreate}
	SkillBundleWrite  = Permission{ResourceSkillBundles, actionWrite}
)

var (
	PersonalTokenList   = Permission{ResourcePersonalTokens, actionList}
	PersonalTokenCreate = Permission{ResourcePersonalTokens, actionCreate}
	PersonalTokenWrite  = Permission{ResourcePersonalTokens, actionWrite}
	PersonalTokenRevoke = Permission{ResourcePersonalTokens, actionRevoke}
)

var (
	APITokenList   = Permission{ResourceAPITokens, actionList}
	APITokenRevoke = Permission{ResourceAPITokens, actionRevoke}
)

var (
	ServiceAccountList              = Permission{ResourceServiceAccounts, actionList}
	ServiceAccountRead              = Permission{ResourceServiceAccounts, actionRead}
	ServiceAccountCreate            = Permission{ResourceServiceAccounts, actionCreate}
	ServiceAccountWrite             = Permission{ResourceServiceAccounts, actionWrite}
	ServiceAccountDisable           = Permission{ResourceServiceAccounts, actionDisable}
	ServiceAccountEnable            = Permission{ResourceServiceAccounts, actionEnable}
	ServiceAccountAssignProjectRole = Permission{ResourceServiceAccounts, actionAssignProjectRole}
	ServiceAccountIssueToken        = Permission{ResourceServiceAccounts, actionIssueToken}
	ServiceAccountListTokens        = Permission{ResourceServiceAccounts, actionListTokens}
	ServiceAccountRevokeToken       = Permission{ResourceServiceAccounts, actionRevokeToken}
)
