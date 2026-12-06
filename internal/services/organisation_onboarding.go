package services

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

const DefaultProjectName = "Default"

type OrganisationOnboarding interface {
	CreateOrganisationWithAdmin(
		ctx context.Context, input CreateOrganisationWithAdminInput,
	) (*OnboardedOrganisation, error)
}

type CreateOrganisationWithAdminInput struct {
	OrganisationName string
	AdminName        string
	AdminEmail       string
	AdminPassword    *string
	ProjectName      string
}

type OnboardedOrganisation struct {
	Organisation *models.Organisation
	Admin        *models.User
	Project      *models.Project
}

type OrganisationOnboardingSpec struct {
	Users          stores.UserStore
	Organisations  stores.OrganisationStore
	Projects       stores.ProjectStore
	Memberships    MembershipWriter
	AtomicExecutor stores.AtomicExecutor
}

type organisationOnboarding struct {
	users          stores.UserStore
	organisations  stores.OrganisationStore
	projects       stores.ProjectStore
	memberships    MembershipWriter
	atomicExecutor stores.AtomicExecutor
}

func NewOrganisationOnboarding(spec OrganisationOnboardingSpec) OrganisationOnboarding {
	return &organisationOnboarding{
		users:          spec.Users,
		organisations:  spec.Organisations,
		projects:       spec.Projects,
		memberships:    spec.Memberships,
		atomicExecutor: spec.AtomicExecutor,
	}
}

func (o *organisationOnboarding) CreateOrganisationWithAdmin(
	ctx context.Context, input CreateOrganisationWithAdminInput,
) (*OnboardedOrganisation, error) {
	admin, err := newUser(input.AdminName, input.AdminEmail, input.AdminPassword)
	if err != nil {
		return nil, err
	}
	organisationName, err := requireName("Organisation", input.OrganisationName)
	if err != nil {
		return nil, err
	}
	projectName, err := requireName("Project", input.ProjectName)
	if err != nil {
		return nil, err
	}

	onboarded := &OnboardedOrganisation{
		Organisation: &models.Organisation{Name: organisationName},
		Admin:        admin,
	}
	err = o.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := o.users.Create(txCtx, admin); err != nil {
			return err
		}
		if err := o.organisations.Create(txCtx, onboarded.Organisation); err != nil {
			return err
		}
		_, err := o.memberships.AddOrganisationMember(
			txCtx, onboarded.Organisation.ID, admin.ID, auth.OrganisationRoleAdmin,
		)
		if err != nil {
			return err
		}
		onboarded.Project = &models.Project{OrgID: onboarded.Organisation.ID, Name: projectName}
		return o.projects.Create(txCtx, onboarded.Project)
	})
	if err != nil {
		return nil, err
	}
	return onboarded, nil
}

func newUser(name, email string, password *string) (*models.User, error) {
	name, err := requireName("User", name)
	if err != nil {
		return nil, err
	}
	address, err := mail.ParseAddress(strings.TrimSpace(email))
	if err != nil || address.Name != "" {
		return nil, apperrors.InvalidRequest(fmt.Sprintf("Invalid email address %q.", email))
	}
	user := &models.User{Name: name, Email: strings.ToLower(address.Address)}
	if password != nil {
		passwordHash, err := auth.HashPassword(*password)
		if err != nil {
			return nil, err
		}
		user.PasswordHash = &passwordHash
	}
	return user, nil
}

func requireName(kind, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperrors.InvalidRequest(kind + " name is required.")
	}
	return name, nil
}
