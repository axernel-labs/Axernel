package services

import (
	"context"
	"fmt"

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
}

type RoleBindings interface {
	BindRole(ctx context.Context, principal auth.Principal, role auth.RoleID, scope auth.Scope) error
	RefreshPolicies() error
}

type MembershipWriterSpec struct {
	OrganisationMemberships stores.OrganisationMembershipStore
	ProjectMemberships      stores.ProjectMembershipStore
	RoleBindings            RoleBindings
	AtomicExecutor          stores.AtomicExecutor
	Logger                  logger.Logger
}

type membershipWriter struct {
	organisationMemberships stores.OrganisationMembershipStore
	projectMemberships      stores.ProjectMembershipStore
	roleBindings            RoleBindings
	atomicExecutor          stores.AtomicExecutor
	logger                  logger.Logger
}

func NewMembershipWriter(spec MembershipWriterSpec) MembershipWriter {
	return &membershipWriter{
		organisationMemberships: spec.OrganisationMemberships,
		projectMemberships:      spec.ProjectMemberships,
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
