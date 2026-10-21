package pgstore

import (
	"context"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	gormadapter "github.com/casbin/gorm-adapter/v3"
)

const groupingPolicy = "g"

type RoleAssignmentStoreSpec struct {
	SessionFactory db.SessionFactory
}

type roleAssignmentStore struct {
	sessionFactory db.SessionFactory
}

func NewRoleAssignmentStore(ctx context.Context, spec RoleAssignmentStoreSpec) (stores.RoleAssignmentStore, error) {
	database := spec.SessionFactory.New(ctx)
	if _, err := gormadapter.NewAdapterByDB(database); err != nil {
		return nil, translateDatabaseError("initialize Casbin policy table", err)
	}
	return &roleAssignmentStore{
		sessionFactory: spec.SessionFactory,
	}, nil
}

func (s *roleAssignmentStore) Add(ctx context.Context, userID, role, domain string) error {
	adapter, err := s.adapterForContext(ctx)
	if err != nil {
		return err
	}

	err = adapter.AddPolicyCtx(ctx, groupingPolicy, groupingPolicy, []string{userID, role, domain})
	if err != nil {
		return translateDatabaseError("add role assignment", err)
	}
	return nil
}

func (s *roleAssignmentStore) Remove(ctx context.Context, userID, role, domain string) error {
	adapter, err := s.adapterForContext(ctx)
	if err != nil {
		return err
	}

	err = adapter.RemovePolicyCtx(ctx, groupingPolicy, groupingPolicy, []string{userID, role, domain})
	if err != nil {
		return translateDatabaseError("remove role assignment", err)
	}
	return nil
}

func (s *roleAssignmentStore) adapterForContext(ctx context.Context) (*gormadapter.Adapter, error) {
	database := s.sessionFactory.New(ctx)
	gormadapter.TurnOffAutoMigrate(database)

	adapter, err := gormadapter.NewAdapterByDB(database)
	if err != nil {
		return nil, translateDatabaseError("initialize role assignment adapter", err)
	}
	return adapter, nil
}
