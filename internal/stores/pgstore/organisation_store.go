package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"gorm.io/gorm/clause"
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

func (s *organisationStore) Get(ctx context.Context, id string) (*models.Organisation, error) {
	database := s.sessionFactory.New(ctx)
	var organisation models.Organisation
	if err := database.Where("id = ?", id).First(&organisation).Error; err != nil {
		return nil, translateDatabaseError("get organisation", err)
	}
	return &organisation, nil
}

func (s *organisationStore) List(
	ctx context.Context, params stores.ListParams,
) (*stores.PaginatedResult[models.Organisation], error) {
	database := s.sessionFactory.New(ctx)
	query := database.Model(&models.Organisation{}).Order("created_at ASC, id ASC")
	return paginate[models.Organisation](query, params)
}

func (s *organisationStore) GetForUpdate(ctx context.Context, id string) (*models.Organisation, error) {
	database := s.sessionFactory.New(ctx)
	var organisation models.Organisation
	err := database.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).First(&organisation).Error
	if err != nil {
		return nil, translateDatabaseError("lock organisation", err)
	}
	return &organisation, nil
}
