package casbin

import (
	"context"
	"path/filepath"
	"slices"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	"github.com/Stackdome/Axernel-Strands/internal/auth/policy"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

var _ = Describe("Seeding default roles", func() {
	It("replaces every permission of a built-in role and keeps custom roles and assignments", func() {
		ctx := context.Background()
		db, err := gorm.Open(sqlite.Open(filepath.Join(GinkgoT().TempDir(), "policy.db")), &gorm.Config{})
		Expect(err).NotTo(HaveOccurred())
		pool, err := db.DB()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(pool.Close)
		adapter, err := gormadapter.NewAdapterByDB(db)
		Expect(err).NotTo(HaveOccurred())
		Expect(db.AutoMigrate(&seededRoleDefaults{})).To(Succeed())
		Expect(db.Create(&seededRoleDefaults{ID: 1}).Error).To(Succeed())
		Expect(adapter.AddPolicyCtx(ctx, "g", "g", []string{"user:priya", "project_agent_runner", "project:evals"})).To(Succeed())
		Expect(adapter.AddPolicyCtx(ctx, "p", "p", []string{"role:custom", "runs", "read"})).To(Succeed())
		Expect(adapter.AddPolicyCtx(ctx, "p", "p", []string{"project_agent_runner", "files", "write"})).To(Succeed())
		Expect(adapter.AddPolicyCtx(ctx, "p", "p", []string{"org_admin", "*", "*"})).To(Succeed())
		Expect(adapter.AddPolicyCtx(ctx, "p", "p", []string{"project_viewer", "agents", "write"})).To(Succeed())
		Expect(adapter.AddPolicyCtx(ctx, "p", "p", []string{"project_viewer", "sessions", "close"})).To(Succeed())

		count := func(ptype, subject, resource, action string) int64 {
			var n int64
			err := db.Model(&gormadapter.CasbinRule{}).Where(
				"ptype = ? AND v0 = ? AND v1 = ? AND v2 = ?", ptype, subject, resource, action,
			).Count(&n).Error
			Expect(err).NotTo(HaveOccurred())
			return n
		}

		defaults := policy.Defaults()
		Expect(seedDefaultRolePermissions(ctx, db, defaults)).To(Succeed())
		Expect(count("p", "project_viewer", "runs", "read")).To(Equal(int64(1)))
		Expect(count("p", "project_viewer", "agents", "write")).To(BeZero())
		Expect(count("p", "project_viewer", "sessions", "close")).To(BeZero())

		viewerRunPermissions := []auth.Permission{auth.RunRead, auth.RunList, auth.RunReadCost}
		defaults.Version++
		for i := range defaults.Roles {
			defaults.Roles[i].Permissions = slices.DeleteFunc(
				slices.Clone(defaults.Roles[i].Permissions),
				func(permission auth.Permission) bool { return slices.Contains(viewerRunPermissions, permission) },
			)
		}
		for range 2 {
			Expect(seedDefaultRolePermissions(ctx, db, defaults)).To(Succeed())
		}

		for _, role := range []auth.ProjectRole{
			auth.ProjectRoleViewer, auth.ProjectRoleAgentRunner, auth.ProjectRoleEditor, auth.ProjectRoleAdmin,
		} {
			roleID := string(role.RoleID())
			for _, permission := range viewerRunPermissions {
				Expect(count("p", roleID, "runs", string(permission.Action))).To(BeZero())
			}
		}
		Expect(count("p", "project_agent_runner", "runs", "create")).To(Equal(int64(1)))
		Expect(count("p", "project_agent_runner", "sessions", "close")).To(Equal(int64(1)))
		Expect(count("p", "project_editor", "agents", "write")).To(Equal(int64(1)))
		Expect(count("p", "role:custom", "runs", "read")).To(Equal(int64(1)))
		Expect(count("p", "project_agent_runner", "files", "write")).To(BeZero())
		Expect(count("p", "project_agent_runner", "files", "attach")).To(Equal(int64(1)))
		Expect(count("p", "org_admin", "*", "*")).To(BeZero())
		Expect(count("p", "org_member", "configured_models", "read")).To(Equal(int64(1)))
		Expect(count("g", "user:priya", "project_agent_runner", "project:evals")).To(Equal(int64(1)))
	})
})
