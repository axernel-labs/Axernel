package policy

import (
	"strings"
	"testing"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestDefaultPolicies(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Default role policies")
}

var _ = Describe("Default role policies", func() {
	It("emits exactly the permissions in the agreed role matrix", func() {
		viewer := `projects:read agents:list agents:read sessions:list sessions:read
			runs:list runs:read runs:read_cost files:list files:read artifacts:read artifacts:download
			agent_environments:list agent_environments:read mcp_authorizations:list mcp_authorizations:read`
		runner := viewer + ` sessions:create sessions:close runs:create runs:write
			files:create files:download files:attach usage:read mcp_connections:execute mcp_authorizations:execute`
		editor := runner + ` agents:create agents:write agent_environments:create agent_environments:write
			secrets:list secrets:read secrets:execute`
		projectAdmin := editor + ` projects:write runs:read_audit
			mcp_authorizations:create mcp_authorizations:write mcp_authorizations:delete
			secrets:create secrets:write secrets:delete
			project_memberships:list project_memberships:create project_memberships:write project_memberships:delete`
		member := `organisations:read projects:list projects:read configured_models:list configured_models:read
			compute_providers:list compute_providers:read mcp_connections:list mcp_connections:read
			skill_bundles:list skill_bundles:read files:list files:read
			personal_tokens:list personal_tokens:create personal_tokens:write personal_tokens:revoke`
		orgAdmin := member + ` usage:read organisations:write projects:create
			organisation_invitations:list organisation_invitations:create
			organisation_invitations:resend organisation_invitations:delete
			organisation_memberships:list organisation_memberships:create
			organisation_memberships:write organisation_memberships:delete
			configured_models:create configured_models:write configured_models:delete
			model_providers:list model_providers:read model_providers:create model_providers:write model_providers:delete
			compute_providers:create compute_providers:write mcp_connections:create skill_bundles:create skill_bundles:write
			files:create files:download api_tokens:list api_tokens:revoke
			service_accounts:list service_accounts:read service_accounts:create service_accounts:write
			service_accounts:disable service_accounts:enable service_accounts:assign_project_role
			service_accounts:issue_token service_accounts:list_tokens service_accounts:revoke_token`

		want := map[auth.RoleID][]auth.Permission{}
		for role, permissions := range map[auth.RoleID]string{
			"project_viewer":       viewer,
			"project_agent_runner": runner,
			"project_editor":       editor,
			"project_admin":        projectAdmin,
			"org_member":           member,
			"org_admin":            orgAdmin,
		} {
			for _, permission := range strings.Fields(permissions) {
				resource, action, _ := strings.Cut(permission, ":")
				want[role] = append(want[role], auth.Permission{Resource: auth.Resource(resource), Action: auth.Action(action)})
			}
		}

		defaults := Defaults().Roles
		Expect(defaults).To(HaveLen(len(want)))
		for _, role := range defaults {
			Expect(role.Permissions).To(ConsistOf(want[role.Role]), "permissions of %s", role.Role)
		}
	})
})
