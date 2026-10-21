package auth

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/db"
	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
)

//go:embed casbin_model.conf
var casbinModel string

const permissionPolicy = "p"

type PolicyManager interface {
	CheckPermission(subject, domain string, resource Resource, action Action) (bool, error)
	HasRole(subject, domain, role string) (bool, error)
	RefreshPolicies() error
	Close()
}

type PolicyManagerSpec struct {
	SessionFactory  db.SessionFactory
	RefreshInterval time.Duration
}

type policyManager struct {
	enforcer *casbin.SyncedEnforcer
}

func NewPolicyManager(ctx context.Context, spec PolicyManagerSpec) (PolicyManager, error) {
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

	if err := seedBuiltInPolicies(ctx, adapter); err != nil {
		return nil, err
	}

	enforcer, err := casbin.NewSyncedEnforcer(policyModel, adapter)
	if err != nil {
		return nil, fmt.Errorf("initialize Casbin enforcer: %w", err)
	}

	enforcer.StartAutoLoadPolicy(spec.RefreshInterval)

	return &policyManager{enforcer: enforcer}, nil
}

func seedBuiltInPolicies(ctx context.Context, adapter *gormadapter.Adapter) error {
	for _, policy := range builtInPolicies() {
		err := adapter.AddPolicyCtx(ctx, permissionPolicy, permissionPolicy, []string{
			policy.Role,
			string(policy.Resource),
			string(policy.Action),
		})
		if err != nil {
			return fmt.Errorf("seed built-in Casbin policy: %w", err)
		}
	}
	return nil
}

func (m *policyManager) CheckPermission(subject, domain string, resource Resource, action Action) (bool, error) {
	allowed, err := m.enforcer.Enforce(subject, domain, string(resource), string(action))
	if err != nil {
		return false, fmt.Errorf("evaluate Casbin permission: %w", err)
	}
	return allowed, nil
}

func (m *policyManager) HasRole(subject, domain, role string) (bool, error) {
	found, err := m.enforcer.HasGroupingPolicy(subject, role, domain)
	if err != nil {
		return false, fmt.Errorf("check Casbin role assignment: %w", err)
	}
	return found, nil
}

func (m *policyManager) RefreshPolicies() error {
	if err := m.enforcer.LoadPolicy(); err != nil {
		return fmt.Errorf("reload Casbin policies: %w", err)
	}
	return nil
}

func (m *policyManager) Close() {
	m.enforcer.StopAutoLoadPolicy()
}
