package casbin

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/auth/policy"
	"github.com/Stackdome/Axernel-Strands/internal/db"
	casbinlib "github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

//go:embed casbin_model.conf
var casbinModel string

const (
	permissionPolicy = "p"
	groupingPolicy   = "g"
)

type ManagerSpec struct {
	SessionFactory  db.SessionFactory
	RefreshInterval time.Duration
	Defaults        policy.RoleDefaults
}

type Manager struct {
	enforcer       *casbinlib.SyncedEnforcer
	sessionFactory db.SessionFactory
}

func NewManager(ctx context.Context, spec ManagerSpec) (*Manager, error) {
	if spec.RefreshInterval <= 0 {
		return nil, fmt.Errorf("policy refresh interval must be positive")
	}

	policyModel, err := model.NewModelFromString(casbinModel)
	if err != nil {
		return nil, fmt.Errorf("parse Casbin model: %w", err)
	}

	database := spec.SessionFactory.New(ctx)
	adapter, err := gormadapter.NewAdapterByDB(database)
	if err != nil {
		return nil, fmt.Errorf("initialize Casbin adapter: %w", err)
	}

	if err := seedDefaultRolePermissions(ctx, database, spec.Defaults); err != nil {
		return nil, err
	}

	enforcer, err := casbinlib.NewSyncedEnforcer(policyModel, adapter)
	if err != nil {
		return nil, fmt.Errorf("initialize Casbin enforcer: %w", err)
	}

	enforcer.StartAutoLoadPolicy(spec.RefreshInterval)

	return &Manager{enforcer: enforcer, sessionFactory: spec.SessionFactory}, nil
}

type seededRoleDefaults struct {
	ID      int
	Version int
	SHA256  string `gorm:"column:sha256"`
}

func (seededRoleDefaults) TableName() string { return "seeded_role_defaults" }

func seedDefaultRolePermissions(ctx context.Context, database *gorm.DB, defaults policy.RoleDefaults) error {
	return database.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var seeded seededRoleDefaults
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&seeded).Error; err != nil {
			return fmt.Errorf("lock seeded role defaults: %w", err)
		}

		digest := defaults.SHA256()
		switch {
		case seeded.Version > defaults.Version:
			return nil
		case seeded.Version == defaults.Version && seeded.SHA256 == digest:
			return nil
		case seeded.Version == defaults.Version:
			return fmt.Errorf("role defaults changed without bumping version %d", defaults.Version)
		}

		gormadapter.TurnOffAutoMigrate(tx)
		adapter, err := gormadapter.NewAdapterByDB(tx)
		if err != nil {
			return fmt.Errorf("open policy adapter for seeding: %w", err)
		}
		for _, role := range defaults.Roles {
			if err := replaceRolePermissions(ctx, adapter, role); err != nil {
				return err
			}
		}

		seeded.Version, seeded.SHA256 = defaults.Version, digest
		if err := tx.Save(&seeded).Error; err != nil {
			return fmt.Errorf("record seeded role defaults version %d: %w", defaults.Version, err)
		}
		return nil
	})
}

func replaceRolePermissions(ctx context.Context, adapter *gormadapter.Adapter, role policy.RolePermissions) error {
	err := adapter.RemoveFilteredPolicyCtx(ctx, permissionPolicy, permissionPolicy, 0, string(role.Role))
	if err != nil {
		return fmt.Errorf("remove default permissions for %q: %w", role.Role, err)
	}

	for _, permission := range role.Permissions {
		err := adapter.AddPolicyCtx(ctx, permissionPolicy, permissionPolicy, []string{
			string(role.Role), string(permission.Resource), string(permission.Action),
		})
		if err != nil {
			return fmt.Errorf("seed permission %q on %q for %q: %w", permission.Action, permission.Resource, role.Role, err)
		}
	}
	return nil
}

func (m *Manager) PrincipalHasPermission(principal auth.Principal, scope auth.Scope, permission auth.Permission) (bool, error) {
	allowed, err := m.enforcer.Enforce(
		subject(principal), domain(scope), string(permission.Resource), string(permission.Action),
	)
	if err != nil {
		return false, fmt.Errorf("evaluate Casbin permission: %w", err)
	}
	return allowed, nil
}

func (m *Manager) PrincipalHasRole(principal auth.Principal, scope auth.Scope, role auth.RoleID) (bool, error) {
	found, err := m.enforcer.HasGroupingPolicy(subject(principal), string(role), domain(scope))
	if err != nil {
		return false, fmt.Errorf("check Casbin role assignment: %w", err)
	}
	return found, nil
}

func (m *Manager) RoleHasPermission(role auth.RoleID, permission auth.Permission) (bool, error) {
	allowed, err := m.enforcer.HasPolicy(string(role), string(permission.Resource), string(permission.Action))
	if err != nil {
		return false, fmt.Errorf("check Casbin role permission: %w", err)
	}
	return allowed, nil
}

func (m *Manager) BindRole(ctx context.Context, principal auth.Principal, role auth.RoleID, scope auth.Scope) error {
	database := m.sessionFactory.New(ctx)
	gormadapter.TurnOffAutoMigrate(database)
	adapter, err := gormadapter.NewAdapterByDB(database)
	if err != nil {
		return fmt.Errorf("open policy adapter for role binding: %w", err)
	}

	err = adapter.AddPolicyCtx(ctx, groupingPolicy, groupingPolicy, []string{
		subject(principal), string(role), domain(scope),
	})
	if err != nil {
		return fmt.Errorf("bind role %q to %q in %q: %w", role, subject(principal), domain(scope), err)
	}
	return nil
}

func (m *Manager) UnbindRole(ctx context.Context, principal auth.Principal, role auth.RoleID, scope auth.Scope) error {
	database := m.sessionFactory.New(ctx)
	gormadapter.TurnOffAutoMigrate(database)
	adapter, err := gormadapter.NewAdapterByDB(database)
	if err != nil {
		return fmt.Errorf("open policy adapter for role unbinding: %w", err)
	}
	err = adapter.RemovePolicyCtx(ctx, groupingPolicy, groupingPolicy, []string{
		subject(principal), string(role), domain(scope),
	})
	if err != nil {
		return fmt.Errorf("unbind role %q from %q in %q: %w", role, subject(principal), domain(scope), err)
	}
	return nil
}

func (m *Manager) RefreshPolicies() error {
	if err := m.enforcer.LoadPolicy(); err != nil {
		return fmt.Errorf("reload Casbin policies: %w", err)
	}
	return nil
}

func (m *Manager) Close() {
	m.enforcer.StopAutoLoadPolicy()
}

func subject(principal auth.Principal) string {
	return string(principal.Kind) + ":" + principal.ID
}

func domain(scope auth.Scope) string {
	return string(scope.Kind) + ":" + scope.ID
}
