package services

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type ProjectService interface {
	Create(ctx context.Context, organisationID, name string) (*models.Project, error)
	List(ctx context.Context, organisationID string, params stores.ListParams) (*stores.PaginatedResult[models.Project], error)
	Get(ctx context.Context, projectID string) (*models.Project, error)
	GetUsage(ctx context.Context, projectID string, filter stores.ProjectUsageFilter) (*models.ProjectUsage, error)
	Rename(ctx context.Context, projectID, name string) (*models.Project, error)
}

type ProjectServiceSpec struct {
	Projects          stores.ProjectStore
	RunUsage          stores.RunUsageStore
	PermissionService auth.PermissionService
}

type projectService struct {
	projects    stores.ProjectStore
	runUsage    stores.RunUsageStore
	permissions auth.PermissionService
}

func NewProjectService(spec ProjectServiceSpec) ProjectService {
	return &projectService{
		projects:    spec.Projects,
		runUsage:    spec.RunUsage,
		permissions: spec.PermissionService,
	}
}

func (s *projectService) Create(ctx context.Context, organisationID, name string) (*models.Project, error) {
	if err := s.permissions.Check(ctx, auth.OrganisationScope(organisationID), "", auth.ProjectCreate); err != nil {
		return nil, err
	}
	name, err := requireName("Project", name)
	if err != nil {
		return nil, err
	}
	project := &models.Project{OrgID: organisationID, Name: name}
	if err := s.projects.Create(ctx, project); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *projectService) List(
	ctx context.Context, organisationID string, params stores.ListParams,
) (*stores.PaginatedResult[models.Project], error) {
	access, err := s.permissions.ListAccess(ctx, auth.OrganisationScope(organisationID), auth.ResourceProjects)
	if err != nil {
		return nil, err
	}
	return s.projects.List(ctx, organisationID, access, params)
}

func (s *projectService) Get(ctx context.Context, projectID string) (*models.Project, error) {
	project, err := s.projects.Get(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if err := s.permissions.Check(ctx, auth.OrganisationScope(project.OrgID), project.ID, auth.ProjectRead); err != nil {
		return nil, err
	}
	return project, nil
}

func (s *projectService) GetUsage(
	ctx context.Context, projectID string, filter stores.ProjectUsageFilter,
) (*models.ProjectUsage, error) {
	if err := s.permissions.Check(ctx, auth.ProjectScope(projectID), "", auth.UsageRead); err != nil {
		return nil, err
	}
	if filter.From != nil && filter.To != nil && !filter.From.Before(*filter.To) {
		return nil, apperrors.InvalidRequest("The end date must be later than the start date.")
	}

	totals, err := s.runUsage.SummarizeForProject(ctx, projectID, filter)
	if err != nil {
		return nil, err
	}
	days, err := s.runUsage.SummarizeForProjectByDay(ctx, projectID, filter)
	if err != nil {
		return nil, err
	}
	agents, err := s.runUsage.SummarizeForProjectByAgent(ctx, projectID, filter)
	if err != nil {
		return nil, err
	}
	sessions, err := s.runUsage.TopSessionsByUsage(ctx, projectID, filter)
	if err != nil {
		return nil, err
	}

	return &models.ProjectUsage{
		Totals:   *totals,
		ByDay:    days,
		ByAgent:  agents,
		Sessions: sessions,
	}, nil
}

func (s *projectService) Rename(ctx context.Context, projectID, name string) (*models.Project, error) {
	project, err := s.projects.Get(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if err := s.permissions.Check(ctx, auth.ProjectScope(project.ID), project.ID, auth.ProjectWrite); err != nil {
		return nil, err
	}
	name, err = requireName("Project", name)
	if err != nil {
		return nil, err
	}
	if err := s.projects.UpdateName(ctx, project, name); err != nil {
		return nil, err
	}
	return project, nil
}
