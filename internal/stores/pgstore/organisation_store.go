package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
)

type OrganisationStoreSpec struct {
	SessionFactory db.SessionFactory
}

type organisationStore struct {
	sessionFactory db.SessionFactory
}

func NewOrganisationStore(spec OrganisationStoreSpec) stores.OrganisationStore {
	return &organisationStore{
		sessionFactory: spec.SessionFactory,
	}
}

func (s *organisationStore) Create(ctx context.Context, organisation *models.Organisation) error {
	database := s.sessionFactory.New(ctx)
	if err := database.Create(organisation).Error; err != nil {
		return translateDatabaseError("create organisation", err)
	}
	return nil
}
