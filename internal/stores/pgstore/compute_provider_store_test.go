package pgstore

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/glebarez/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

func TestPgStore(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Postgres store")
}

// sqliteSessionFactory stands in for the postgres one. The queries under test
// are plain SQL that both databases answer the same way.
type sqliteSessionFactory struct{ database *gorm.DB }

func (f sqliteSessionFactory) New(ctx context.Context) *gorm.DB {
	return f.database.WithContext(ctx)
}

// migratedProvider is the model's own table with the primary key's postgres
// default dropped, which is all sqlite cannot parse. The shadowing field wins
// over the embedded one, so every other column still comes from the model.
type migratedProvider struct {
	models.ComputeProvider
	ID string `gorm:"type:uuid;primaryKey"`
}

func (migratedProvider) TableName() string { return computeProvidersTable }

var _ = Describe("Compute provider list", func() {
	const (
		organisation      = "0b9f1c52-6a7e-4d1f-9a43-2f6c1e8d0a01"
		otherOrganisation = "1c0e2d63-7b8f-4e20-ab54-3f7d2e9f1b02"

		platformProviderID  = "2d1f3e74-8c90-4f31-bc65-4a8e3f0a2c03"
		orgDockerID         = "3e204f85-9da1-4042-cd76-5b9f4a1b3d04"
		orgModalID          = "4f315a96-aeb2-4153-de87-6ca05b2c4e05"
		otherOrgProviderID  = "5a426ba7-bfc3-4264-ef98-7db16c3d5f06"
		deletedProviderID   = "6b537cb8-c0d4-4375-f0a9-8ec27d4e6007"
		thirdOrgProviderID  = "7c648dc9-d1e5-4486-01ba-9fd38e5f7108"
		fourthOrgProviderID = "8d759eda-e2f6-4597-12cb-a0e49f608219"
	)

	var (
		ctx   context.Context
		store stores.ComputeProviderStore
		clock time.Time
	)

	ownedBy := func(orgID string) *string { return &orgID }

	provider := func(id, name string, orgID *string, minutes int) *models.ComputeProvider {
		createdAt := clock.Add(time.Duration(minutes) * time.Minute)
		docker := models.ComputeProviderConfiguration{
			Docker: &models.DockerProviderConfiguration{Host: "unix:///var/run/docker.sock"},
		}
		return &models.ComputeProvider{
			ID:            id,
			OrgID:         orgID,
			Name:          name,
			Type:          models.ComputeProviderDocker,
			Configuration: docker,
			CreatedAt:     createdAt,
			UpdatedAt:     createdAt,
		}
	}

	create := func(item *models.ComputeProvider) {
		_, err := store.Create(ctx, item)
		Expect(err).NotTo(HaveOccurred())
	}

	// The platform's own provider first, then this organisation's, then a
	// provider belonging to a different organisation and one this organisation
	// has deleted.
	seed := func(extraOrgProviders int) {
		create(provider(platformProviderID, "Built-in Docker", nil, 0))
		create(provider(orgDockerID, "Team Docker", ownedBy(organisation), 1))
		create(provider(orgModalID, "Team Modal", ownedBy(organisation), 2))
		create(provider(otherOrgProviderID, "Neighbour Docker", ownedBy(otherOrganisation), 3))

		retired := provider(deletedProviderID, "Retired Docker", ownedBy(organisation), 4)
		deletedAt := clock.Add(5 * time.Minute)
		retired.DeletionTimestamp = &deletedAt
		create(retired)

		for index, id := range []string{thirdOrgProviderID, fourthOrgProviderID}[:extraOrgProviders] {
			create(provider(id, "Extra Docker", ownedBy(organisation), 6+index))
		}
	}

	names := func(items []models.ComputeProvider) []string {
		result := make([]string, 0, len(items))
		for _, item := range items {
			result = append(result, item.Name)
		}
		return result
	}

	BeforeEach(func() {
		ctx = context.Background()
		clock = time.Date(2026, time.December, 1, 9, 0, 0, 0, time.UTC)
		database, err := gorm.Open(sqlite.Open(filepath.Join(GinkgoT().TempDir(), "pgstore.db")), &gorm.Config{})
		Expect(err).NotTo(HaveOccurred())
		Expect(database.AutoMigrate(&migratedProvider{})).To(Succeed())
		store = NewComputeProviderStore(ComputeProviderStoreSpec{SessionFactory: sqliteSessionFactory{database: database}})
	})

	It("lists platform providers alongside the organisation's own", func() {
		seed(0)

		result, err := store.List(ctx, organisation, auth.ResourceAccess{All: true}, stores.ListParams{})
		Expect(err).NotTo(HaveOccurred())
		Expect(names(result.Items)).To(Equal([]string{"Built-in Docker", "Team Docker", "Team Modal"}))
		Expect(result.Total).To(Equal(int64(3)))
		Expect(result.Items[0].IsPlatformManaged()).To(BeTrue())
		Expect(result.Items[1].IsOwnedByOrganisation(organisation)).To(BeTrue())
	})

	It("keeps out any provider the caller may not read", func() {
		seed(0)

		readable := auth.ResourceAccess{IDs: []string{platformProviderID, otherOrgProviderID}}
		granted, err := store.List(ctx, organisation, readable, stores.ListParams{})
		Expect(err).NotTo(HaveOccurred())
		Expect(names(granted.Items)).To(Equal([]string{"Built-in Docker"}))

		none, err := store.List(ctx, organisation, auth.ResourceAccess{}, stores.ListParams{})
		Expect(err).NotTo(HaveOccurred())
		Expect(none.Items).To(BeEmpty())
		Expect(none.Total).To(BeZero())
	})

	It("pages the combined list", func() {
		seed(2)

		first, err := store.List(ctx, organisation, auth.ResourceAccess{All: true}, stores.ListParams{Page: 1, PageSize: 2})
		Expect(err).NotTo(HaveOccurred())
		Expect(names(first.Items)).To(Equal([]string{"Built-in Docker", "Team Docker"}))
		Expect(first.Total).To(Equal(int64(5)))
		Expect(first.TotalPages).To(Equal(3))

		last, err := store.List(ctx, organisation, auth.ResourceAccess{All: true}, stores.ListParams{Page: 3, PageSize: 2})
		Expect(err).NotTo(HaveOccurred())
		Expect(names(last.Items)).To(Equal([]string{"Extra Docker"}))
	})
})
