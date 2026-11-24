package casbin

import (
	"context"
	"testing"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/auth/policy"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	casbinlib "github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestCasbin(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Casbin authorization")
}

type projectOrganisations map[string]string

func (organisations projectOrganisations) OrganisationID(_ context.Context, projectID string) (string, error) {
	return organisations[projectID], nil
}

var _ = Describe("Casbin authorization", func() {
	var enforcer *casbinlib.SyncedEnforcer
	var permissions auth.PermissionService
	BeforeEach(func() {
		m, err := model.NewModelFromString(casbinModel)
		Expect(err).NotTo(HaveOccurred())
		enforcer, err = casbinlib.NewSyncedEnforcer(m)
		Expect(err).NotTo(HaveOccurred())
		for _, role := range policy.Defaults().Roles {
			for _, permission := range role.Permissions {
				_, err := enforcer.AddPolicy(string(role.Role), string(permission.Resource), string(permission.Action))
				Expect(err).NotTo(HaveOccurred())
			}
		}
		permissions = auth.NewPermissionService(auth.PermissionServiceSpec{
			Policies: &Manager{enforcer: enforcer},
			OrganisationResolver: projectOrganisations{
				"evals": "acme", "staging": "acme", "beta-evals": "beta",
			},
		})
	})

	DescribeTable("assigns the effective grants in the specified project",
		func(role string, operate, edit, audit bool) {
			_, err := enforcer.AddGroupingPolicy("user:priya", role, "project:evals")
			Expect(err).NotTo(HaveOccurred())
			ctx := auth.WithIdentity(context.Background(), auth.Identity{
				Principal:  auth.Principal{Kind: auth.PrincipalKindUser, ID: "priya"},
				AuthMethod: auth.AuthMethodSession,
			})
			scope := auth.ProjectScope("evals")
			for _, resource := range []auth.Resource{auth.ResourceRuns, auth.ResourceAgents, auth.ResourceSessions} {
				access, err := permissions.ListAccess(ctx, scope, resource)
				Expect(err).NotTo(HaveOccurred(), "expected list access for %s", resource)
				Expect(access.All).To(BeTrue())
			}
			for _, check := range []struct {
				permission auth.Permission
				id         string
				allowed    bool
			}{
				{auth.RunRead, "r1", true},
				{auth.RunReadCost, "r1", true},
				{auth.RunCreate, "", operate},
				{auth.RunCancel, "r1", operate},
				{auth.RunReadAudit, "r1", audit},
				{auth.AgentRead, "a1", true},
				{auth.AgentCreate, "", edit},
				{auth.AgentWrite, "a1", edit},
				{auth.SessionRead, "s1", true},
				{auth.SessionCreate, "", operate},
				{auth.SessionClose, "s1", operate},
			} {
				err := permissions.Check(ctx, scope, check.id, check.permission)
				if check.allowed {
					Expect(err).NotTo(HaveOccurred(), "expected grant %v", check.permission)
				} else {
					Expect(apperrors.IsCode(err, apperrors.CodeForbidden)).
						To(BeTrue(), "expected denial for %v", check.permission)
				}
			}
			err = permissions.Check(ctx, auth.ProjectScope("staging"), "r1", auth.RunRead)
			Expect(apperrors.IsCode(err, apperrors.CodeForbidden)).To(BeTrue())
		},
		Entry("viewer", "project_viewer", false, false, false),
		Entry("Agent Runner", "project_agent_runner", true, false, false),
		Entry("editor", "project_editor", true, true, false),
		Entry("admin", "project_admin", true, true, true),
	)

	DescribeTable("rejects a session with an invalid principal", func(principal auth.Principal) {
		_, err := enforcer.AddGroupingPolicy("user:priya", "project_viewer", "project:evals")
		Expect(err).NotTo(HaveOccurred())
		ctx := auth.WithIdentity(context.Background(), auth.Identity{Principal: principal, AuthMethod: auth.AuthMethodSession})
		err = permissions.Check(ctx, auth.ProjectScope("evals"), "r1", auth.RunRead)
		Expect(apperrors.IsCode(err, apperrors.CodeUnauthenticated)).To(BeTrue())
	},
		Entry("missing ID", auth.Principal{Kind: auth.PrincipalKindUser}),
		Entry("missing kind", auth.Principal{ID: "priya"}),
		Entry("unsupported kind", auth.Principal{Kind: "service_account", ID: "priya"}),
	)

	It("enforces the organisation matrix and inherits project-admin permissions in that organisation", func() {
		_, err := enforcer.AddGroupingPolicy("user:priya", "org_admin", "organisation:acme")
		Expect(err).NotTo(HaveOccurred())
		ctx := auth.WithIdentity(context.Background(), auth.Identity{
			Principal:  auth.Principal{Kind: auth.PrincipalKindUser, ID: "priya"},
			AuthMethod: auth.AuthMethodSession,
		})
		Expect(permissions.Check(ctx, auth.OrganisationScope("acme"), "sa1", auth.ServiceAccountAssignProjectRole)).To(Succeed())
		Expect(permissions.Check(ctx, auth.ProjectScope("evals"), "r1", auth.RunReadAudit)).To(Succeed())
		for _, scope := range []auth.Scope{auth.OrganisationScope("acme"), auth.ProjectScope("evals")} {
			err := permissions.Check(ctx, scope, "r1", auth.Permission{Resource: auth.ResourceRuns, Action: "delete"})
			Expect(apperrors.IsCode(err, apperrors.CodeForbidden)).To(BeTrue())
		}
		err = permissions.Check(ctx, auth.ProjectScope("beta-evals"), "r1", auth.RunRead)
		Expect(apperrors.IsCode(err, apperrors.CodeForbidden)).To(BeTrue())
	})

	It("requires a browser session to manage credentials", func() {
		_, err := enforcer.AddGroupingPolicy("user:priya", "org_admin", "organisation:acme")
		Expect(err).NotTo(HaveOccurred())
		for _, list := range []auth.Permission{auth.PersonalTokenList, auth.APITokenList, auth.ServiceAccountList} {
			ctx := auth.WithIdentity(context.Background(), auth.Identity{
				Principal:  auth.Principal{Kind: auth.PrincipalKindUser, ID: "priya"},
				AuthMethod: auth.AuthMethodAPIToken,
				Token: &auth.TokenIdentity{
					ID: "cli", OrgID: "acme", OrganisationGrants: []auth.TokenGrant{auth.GrantAllIDs(list)},
				},
			})
			_, err := permissions.ListAccess(ctx, auth.OrganisationScope("acme"), list.Resource)
			Expect(apperrors.IsCode(err, apperrors.CodeForbidden)).To(BeTrue())
		}
	})

	DescribeTable("restricts an admin token to the granted action and run ID", func(role, domain string) {
		_, err := enforcer.AddGroupingPolicy("user:ana", role, domain)
		Expect(err).NotTo(HaveOccurred())
		ctx := auth.WithIdentity(context.Background(), auth.Identity{
			Principal:  auth.Principal{Kind: auth.PrincipalKindUser, ID: "ana"},
			AuthMethod: auth.AuthMethodAPIToken,
			Token: &auth.TokenIdentity{
				ID: "cli", OrgID: "acme", ProjectIDs: []string{"evals"}, ProjectGrants: []auth.TokenGrant{
					auth.GrantResourceID(auth.RunList, "r3"),
					auth.GrantResourceID(auth.RunRead, "r1"),
					auth.GrantResourceID(auth.RunList, "r1"),
					auth.GrantResourceID(auth.RunList, "r1"),
					auth.GrantResourceID(auth.RunReadAudit, "r2"),
					auth.GrantAllIDs(auth.FileList),
				},
			},
		})
		scope := auth.ProjectScope("evals")
		Expect(permissions.Check(ctx, scope, "r1", auth.RunRead)).To(Succeed())
		Expect(permissions.Check(ctx, scope, "r2", auth.RunReadAudit)).To(Succeed())
		err = permissions.Check(ctx, scope, "r1", auth.RunReadAudit)
		Expect(apperrors.IsCode(err, apperrors.CodeForbidden)).To(BeTrue())
		err = permissions.Check(ctx, scope, "r2", auth.RunRead)
		Expect(apperrors.IsCode(err, apperrors.CodeForbidden)).To(BeTrue())

		access, err := permissions.ListAccess(ctx, scope, auth.ResourceRuns)
		Expect(err).NotTo(HaveOccurred())
		Expect(access).To(Equal(auth.ResourceAccess{IDs: []string{"r1", "r3"}}))
	},
		Entry("project admin", "project_admin", "project:evals"),
		Entry("org admin", "org_admin", "organisation:acme"),
	)

	DescribeTable("requires both the role and a type-wide token grant to create a run",
		func(role string, grant auth.TokenGrant, allowed bool) {
			_, err := enforcer.AddGroupingPolicy("user:priya", role, "project:evals")
			Expect(err).NotTo(HaveOccurred())
			ctx := auth.WithIdentity(context.Background(), auth.Identity{
				Principal:  auth.Principal{Kind: auth.PrincipalKindUser, ID: "priya"},
				AuthMethod: auth.AuthMethodAPIToken,
				Token: &auth.TokenIdentity{
					ID: "cli", OrgID: "acme", ProjectIDs: []string{"evals"}, ProjectGrants: []auth.TokenGrant{grant},
				},
			})

			err = permissions.Check(ctx, auth.ProjectScope("evals"), "", auth.RunCreate)
			if allowed {
				Expect(err).NotTo(HaveOccurred())
			} else {
				Expect(apperrors.IsCode(err, apperrors.CodeForbidden)).To(BeTrue())
			}
		},
		Entry("runner with a type-wide grant", "project_agent_runner", auth.GrantAllIDs(auth.RunCreate), true),
		Entry("runner with a grant for an existing run",
			"project_agent_runner", auth.GrantResourceID(auth.RunCreate, "r1"), false),
		Entry("viewer with a type-wide grant", "project_viewer", auth.GrantAllIDs(auth.RunCreate), false),
	)

	It("restricts a token to its organisation even when the principal has roles in both", func() {
		_, err := enforcer.AddGroupingPolicy("user:priya", "project_viewer", "project:evals")
		Expect(err).NotTo(HaveOccurred())
		_, err = enforcer.AddGroupingPolicy("user:priya", "project_viewer", "project:beta-evals")
		Expect(err).NotTo(HaveOccurred())
		ctx := auth.WithIdentity(context.Background(), auth.Identity{
			Principal:  auth.Principal{Kind: auth.PrincipalKindUser, ID: "priya"},
			AuthMethod: auth.AuthMethodAPIToken,
			Token: &auth.TokenIdentity{
				ID: "cli", OrgID: "acme", ProjectIDs: []string{"evals", "beta-evals"},
				ProjectGrants: []auth.TokenGrant{auth.GrantAllIDs(auth.RunRead)},
			},
		})

		Expect(permissions.Check(ctx, auth.ProjectScope("evals"), "r1", auth.RunRead)).To(Succeed())
		err = permissions.Check(ctx, auth.ProjectScope("beta-evals"), "r2", auth.RunRead)
		Expect(apperrors.IsCode(err, apperrors.CodeForbidden)).To(BeTrue())
	})
})
