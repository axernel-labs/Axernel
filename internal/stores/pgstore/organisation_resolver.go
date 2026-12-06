package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
)

type OrganisationResolverSpec struct {
	SessionFactory db.SessionFactory
}

type organisationResolver struct {
	sessionFactory db.SessionFactory
}

func NewOrganisationResolver(spec OrganisationResolverSpec) auth.OrganisationResolver {
	return &organisationResolver{
		sessionFactory: spec.SessionFactory,
	}
}

func (r *organisationResolver) OrganisationID(ctx context.Context, projectID string) (string, error) {
	database := r.sessionFactory.New(ctx)
	var project models.Project
	err := database.Select("org_id").
		Where("id = ?", projectID).
		First(&project).Error
	if err != nil {
		return "", translateDatabaseError("get project organisation", err)
	}
	return project.OrgID, nil
}
