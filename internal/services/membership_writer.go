package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/logger"
)

type MembershipWriter interface {
	AddOrganisationMember(
		ctx context.Context, organisationID, userID string, role auth.OrganisationRole,
	) (*models.OrganisationMembership, error)
	AddProjectMember(
		ctx context.Context, organisationID, projectID, userID string, role auth.ProjectRole,
	) (*models.ProjectMembership, error)
	ChangeOrganisationRole(
		ctx context.Context, organisationID, userID string, role auth.OrganisationRole,
	) (*models.OrganisationMembership, error)
	RemoveOrganisationMember(ctx context.Context, organisationID, userID string) error
	ChangeProjectRole(ctx context.Context, projectID, userID string, role auth.ProjectRole) (*models.ProjectMembership, error)
	RemoveProjectMember(ctx context.Context, projectID, userID string) error
}

type RoleBindings interface {
	BindRole(ctx context.Context, principal auth.Principal, role auth.RoleID, scope auth.Scope) error
	UnbindRole(ctx context.Context, principal auth.Principal, role auth.RoleID, scope auth.Scope) error
	RefreshPolicies() error
}

type MembershipWriterSpec struct {
	Organisations           stores.OrganisationStore
	OrganisationMemberships stores.OrganisationMembershipStore
	ProjectMemberships      stores.ProjectMembershipStore
	APITokens               stores.APITokenStore
	RoleBindings            RoleBindings
	AtomicExecutor          stores.AtomicExecutor
	Logger                  logger.Logger
}

type membershipWriter struct {
	organisations           stores.OrganisationStore
	organisationMemberships stores.OrganisationMembershipStore
	projectMemberships      stores.ProjectMembershipStore
	apiTokens               stores.APITokenStore
	roleBindings            RoleBindings
	atomicExecutor          stores.AtomicExecutor
	logger                  logger.Logger
}

func NewMembershipWriter(spec MembershipWriterSpec) MembershipWriter {
	return &membershipWriter{
		organisations:           spec.Organisations,
		organisationMemberships: spec.OrganisationMemberships,
		projectMemberships:      spec.ProjectMemberships,
		apiTokens:               spec.APITokens,
		roleBindings:            spec.RoleBindings,
		atomicExecutor:          spec.AtomicExecutor,
		logger:                  spec.Logger,
	}
}

func (w *membershipWriter) AddOrganisationMember(
	ctx context.Context, organisationID, userID string, role auth.OrganisationRole,
) (*models.OrganisationMembership, error) {
	if !role.IsValid() {
		return nil, apperrors.InvalidRequest(fmt.Sprintf("Unknown organisation role %q.", role))
	}

	membership := &models.OrganisationMembership{OrganisationID: organisationID, UserID: userID, Role: role}
	err := w.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := w.organisationMemberships.Create(txCtx, membership); err != nil {
			return err
		}
		err := w.roleBindings.BindRole(txCtx, userPrincipal(userID), role.RoleID(), auth.OrganisationScope(organisationID))
		if err != nil {
			return err
		}
		w.refreshPoliciesAfterCommit(txCtx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return membership, nil
}

func (w *membershipWriter) AddProjectMember(
	ctx context.Context, organisationID, projectID, userID string, role auth.ProjectRole,
) (*models.ProjectMembership, error) {
	if !role.IsValid() {
		return nil, apperrors.InvalidRequest(fmt.Sprintf("Unknown project role %q.", role))
	}

	membership := &models.ProjectMembership{OrgID: organisationID, ProjectID: projectID, UserID: userID, Role: role}
	err := w.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := w.requireOrganisationMember(txCtx, organisationID, userID); err != nil {
			return err
		}
		if err := w.projectMemberships.Create(txCtx, membership); err != nil {
			return err
		}
		err := w.roleBindings.BindRole(txCtx, userPrincipal(userID), role.RoleID(), auth.ProjectScope(projectID))
		if err != nil {
			return err
		}
		w.refreshPoliciesAfterCommit(txCtx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return membership, nil
}

func (w *membershipWriter) ChangeOrganisationRole(
	ctx context.Context, organisationID, userID string, role auth.OrganisationRole,
) (*models.OrganisationMembership, error) {
	if !role.IsValid() {
		return nil, apperrors.InvalidRequest(fmt.Sprintf("Unknown organisation role %q.", role))
	}
	var membership *models.OrganisationMembership
	err := w.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		membership, err = w.lockedOrganisationMembership(txCtx, organisationID, userID)
		if err != nil || membership.Role == role {
			return err
		}
		if err := w.requireAnotherAdmin(txCtx, membership); err != nil {
			return err
		}
		if err := w.organisationMemberships.UpdateRole(txCtx, organisationID, userID, role); err != nil {
			return err
		}
		principal, scope := userPrincipal(userID), auth.OrganisationScope(organisationID)
		if err := w.roleBindings.UnbindRole(txCtx, principal, membership.Role.RoleID(), scope); err != nil {
			return err
		}
		if err := w.roleBindings.BindRole(txCtx, principal, role.RoleID(), scope); err != nil {
			return err
		}
		membership.Role = role
		w.refreshPoliciesAfterCommit(txCtx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return membership, nil
}

func (w *membershipWriter) RemoveOrganisationMember(ctx context.Context, organisationID, userID string) error {
	return w.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		membership, err := w.lockedOrganisationMembership(txCtx, organisationID, userID)
		if err != nil {
			return err
		}
		if err := w.requireAnotherAdmin(txCtx, membership); err != nil {
			return err
		}
		principal := userPrincipal(userID)
		projectMemberships, err := w.projectMemberships.ListForUserInOrganisation(txCtx, organisationID, userID)
		if err != nil {
			return err
		}
		for _, projectMembership := range projectMemberships {
			if err := w.projectMemberships.Delete(txCtx, projectMembership.ProjectID, userID); err != nil {
				return err
			}
			projectScope := auth.ProjectScope(projectMembership.ProjectID)
			if err := w.roleBindings.UnbindRole(txCtx, principal, projectMembership.Role.RoleID(), projectScope); err != nil {
				return err
			}
		}
		if err := w.organisationMemberships.Delete(txCtx, organisationID, userID); err != nil {
			return err
		}
		if err := w.apiTokens.RevokeAllForOwner(txCtx, organisationID, userID, time.Now().UTC()); err != nil {
			return err
		}
		organisationScope := auth.OrganisationScope(organisationID)
		if err := w.roleBindings.UnbindRole(txCtx, principal, membership.Role.RoleID(), organisationScope); err != nil {
			return err
		}
		w.refreshPoliciesAfterCommit(txCtx)
		return nil
	})
}

func (w *membershipWriter) ChangeProjectRole(
	ctx context.Context, projectID, userID string, role auth.ProjectRole,
) (*models.ProjectMembership, error) {
	if !role.IsValid() {
		return nil, apperrors.InvalidRequest(fmt.Sprintf("Unknown project role %q.", role))
	}
	var membership *models.ProjectMembership
	err := w.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		var err error
		membership, err = w.projectMemberships.GetForUpdate(txCtx, projectID, userID)
		if err != nil || membership.Role == role {
			return err
		}
		if err := w.projectMemberships.UpdateRole(txCtx, projectID, userID, role); err != nil {
			return err
		}
		principal, scope := userPrincipal(userID), auth.ProjectScope(projectID)
		if err := w.roleBindings.UnbindRole(txCtx, principal, membership.Role.RoleID(), scope); err != nil {
			return err
		}
		if err := w.roleBindings.BindRole(txCtx, principal, role.RoleID(), scope); err != nil {
			return err
		}
		membership.Role = role
		w.refreshPoliciesAfterCommit(txCtx)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return membership, nil
}

func (w *membershipWriter) RemoveProjectMember(ctx context.Context, projectID, userID string) error {
	return w.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		membership, err := w.projectMemberships.GetForUpdate(txCtx, projectID, userID)
		if err != nil {
			return err
		}
		if err := w.projectMemberships.Delete(txCtx, projectID, userID); err != nil {
			return err
		}
		scope := auth.ProjectScope(projectID)
		if err := w.roleBindings.UnbindRole(txCtx, userPrincipal(userID), membership.Role.RoleID(), scope); err != nil {
			return err
		}
		w.refreshPoliciesAfterCommit(txCtx)
		return nil
	})
}

func (w *membershipWriter) lockedOrganisationMembership(
	ctx context.Context, organisationID, userID string,
) (*models.OrganisationMembership, error) {
	if _, err := w.organisations.GetForUpdate(ctx, organisationID); err != nil {
		return nil, err
	}
	return w.organisationMemberships.Get(ctx, organisationID, userID)
}

func (w *membershipWriter) requireAnotherAdmin(ctx context.Context, membership *models.OrganisationMembership) error {
	if membership.Role != auth.OrganisationRoleAdmin {
		return nil
	}
	admins, err := w.organisationMemberships.CountByRole(ctx, membership.OrganisationID, auth.OrganisationRoleAdmin)
	if err != nil {
		return err
	}
	if admins <= 1 {
		return apperrors.LastOrganisationAdmin()
	}
	return nil
}

func (w *membershipWriter) requireOrganisationMember(ctx context.Context, organisationID, userID string) error {
	_, err := w.organisationMemberships.Get(ctx, organisationID, userID)
	if apperrors.IsNotFound(err) {
		return apperrors.InvalidRequest(fmt.Sprintf(
			"User %q is not a member of organisation %q.", userID, organisationID,
		))
	}
	return err
}

func (w *membershipWriter) refreshPoliciesAfterCommit(ctx context.Context) {
	db.OnPostCommit(ctx, func() {
		if err := w.roleBindings.RefreshPolicies(); err != nil {
			w.logger.Warn(ctx, "refresh policies after membership change: %v", err)
		}
	})
}

func userPrincipal(userID string) auth.Principal {
	return auth.Principal{Kind: auth.PrincipalKindUser, ID: userID}
}
