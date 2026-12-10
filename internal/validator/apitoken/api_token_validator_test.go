package apitoken_test

import (
	"context"
	"testing"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/mocks"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/validator/apitoken"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
)

func TestAPITokenValidator(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "API Token Validator")
}

var _ = Describe("API token grant validation", func() {
	owner := auth.Principal{Kind: auth.PrincipalKindUser, ID: "approved-user"}
	scope := auth.OrganisationScope("acme")
	token := models.APIToken{
		Name:               "Axernel CLI",
		OwnerUserID:        owner.ID,
		OrgID:              scope.ID,
		OrganisationGrants: []auth.Permission{auth.ProjectList},
	}

	It("rejects a token with no owner even when it requests no grants", func() {
		validator := apitoken.NewAPITokenValidator(apitoken.APITokenValidatorSpec{})

		Expect(validator.Validate(context.Background(), models.APIToken{
			Name: "Axernel CLI",
		})).To(MatchError("Token owner is required."))
	})

	It("validates the owner's grants without a signed-in request", func() {
		ctx := context.Background()
		permissions := mocks.NewMockPermissionService(gomock.NewController(GinkgoT()))
		permissions.EXPECT().RoleAllowsForPrincipal(ctx, owner, scope, auth.ProjectList).Return(true, nil)
		validator := apitoken.NewAPITokenValidator(apitoken.APITokenValidatorSpec{PermissionService: permissions})

		Expect(validator.Validate(ctx, token)).To(Succeed())
	})

	It("rejects a grant the owner lacks when another user is signed in", func() {
		ctx := auth.WithIdentity(context.Background(), auth.Identity{
			Principal:  auth.Principal{Kind: auth.PrincipalKindUser, ID: "other-user"},
			AuthMethod: auth.AuthMethodSession,
		})
		permissions := mocks.NewMockPermissionService(gomock.NewController(GinkgoT()))
		permissions.EXPECT().RoleAllowsForPrincipal(ctx, owner, scope, auth.ProjectList).Return(false, nil)
		validator := apitoken.NewAPITokenValidator(apitoken.APITokenValidatorSpec{PermissionService: permissions})

		Expect(validator.Validate(ctx, token)).To(MatchError("projects:list cannot be granted to this token."))
	})
})
