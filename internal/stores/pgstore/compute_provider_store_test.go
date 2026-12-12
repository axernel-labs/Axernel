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

func TestComputeProviderStore(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Compute provider store")
}

// testSessionFactory hands the store one database, the way a request-scoped
// session does in production.
type testSessionFactory struct {
	database *gorm.DB
}

func (f testSessionFactory) New(context.Context) *gorm.DB {
	return f.database
}

// computeProviderTable mirrors models.ComputeProvider for SQLite, which cannot
// evaluate the model's `gen_random_uuid()` column default. Every field the
// store reads or filters on is here, so a drift in the model shows up as a
// failing spec rather than a missing column.
type computeProviderTable struct {
	ID                 string `gorm:"primaryKey"`
	OrgID              *string
	Name               string `gorm:"not null"`
	PreloadImages      bool   `gorm:"not null;default:false"`
	IsDefault          bool   `gorm:"not null;default:false"`
	MaxLifetimeMinutes *int32
	IdleTimeoutMinutes *int32
	Type               models.ComputeProviderType `gorm:"not null"`
	CredentialSecretID *string
	Configuration      models.ComputeProviderConfiguration `gorm:"serializer:json;not null"`
	DeletionTimestamp  *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (computeProviderTable) TableName() string {
	return computeProvidersTable
}

var _ = Describe("Compute provider store", func() {
	const (
		organisationID = "11111111-1111-1111-1111-111111111111"
		otherOrgID     = "22222222-2222-2222-2222-222222222222"
	)

	var (
		ctx    context.Context
		store  stores.ComputeProviderStore
		ownOne models.ComputeProvider
		ownTwo models.ComputeProvider
		seeded models.ComputeProvider
	)

	BeforeEach(func() {
		ctx = context.Background()
		database, err := gorm.Open(
			sqlite.Open(filepath.Join(GinkgoT().TempDir(), "compute-providers.db")),
			&gorm.Config{TranslateError: true},
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(database.AutoMigrate(&computeProviderTable{})).To(Succeed())
		store = NewComputeProviderStore(ComputeProviderStoreSpec{SessionFactory: testSessionFactory{database: database}})

		organisation := organisationID
		otherOrganisation := otherOrgID
		created := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
		ownOne = models.ComputeProvider{
			ID: "11111111-1111-1111-1111-1111111111a1", OrgID: &organisation, Name: "team-docker",
			Type: models.ComputeProviderDocker, Configuration: models.ComputeProviderConfiguration{
				Docker: &models.DockerProviderConfiguration{Host: "unix:///var/run/docker.sock"},
			}, CreatedAt: created, UpdatedAt: created,
		}
		ownTwo = models.ComputeProvider{
			ID: "11111111-1111-1111-1111-1111111111a2", OrgID: &organisation, Name: "team-modal",
			Type: models.ComputeProviderModal, CreatedAt: created.Add(time.Minute), UpdatedAt: created.Add(time.Minute),
		}
		// The built-in provider a fresh installation seeds: no organisation owns it.
		seeded = models.ComputeProvider{
			ID: "11111111-1111-1111-1111-1111111111b1", Name: "docker",
			Type: models.ComputeProviderDocker, Configuration: models.ComputeProviderConfiguration{
				Docker: &models.DockerProviderConfiguration{Host: "unix:///var/run/docker.sock"},
			}, CreatedAt: created.Add(2 * time.Minute), UpdatedAt: created.Add(2 * time.Minute),
		}
		deletedAt := created.Add(3 * time.Minute)
		deleted := models.ComputeProvider{
			ID: "11111111-1111-1111-1111-1111111111a3", OrgID: &organisation, Name: "retired",
			Type: models.ComputeProviderDocker, DeletionTimestamp: &deletedAt, CreatedAt: deletedAt, UpdatedAt: deletedAt,
		}
		foreign := models.ComputeProvider{
			ID: "22222222-2222-2222-2222-2222222222a1", OrgID: &otherOrganisation, Name: "their-docker",
			Type: models.ComputeProviderDocker, CreatedAt: created.Add(4 * time.Minute), UpdatedAt: created.Add(4 * time.Minute),
		}

		for _, provider := range []models.ComputeProvider{ownOne, ownTwo, seeded, deleted, foreign} {
			Expect(database.Create(&provider).Error).To(Succeed())
		}
	})

	list := func(access auth.ResourceAccess, params stores.ListParams) *stores.PaginatedResult[models.ComputeProvider] {
		result, err := store.List(ctx, organisationID, access, params)
		Expect(err).NotTo(HaveOccurred())
		return result
	}

	names := func(result *stores.PaginatedResult[models.ComputeProvider]) []string {
		found := make([]string, 0, len(result.Items))
		for _, provider := range result.Items {
			found = append(found, provider.Name)
		}
		return found
	}

	It("lists the organisation's own providers alongside the platform's", func() {
		result := list(auth.ResourceAccess{All: true}, stores.ListParams{})

		Expect(names(result)).To(Equal([]string{"team-docker", "team-modal", "docker"}))
		Expect(result.Items[2].IsPlatformManaged()).To(BeTrue())
		Expect(result.Total).To(Equal(int64(3)))
	})

	It("leaves out deleted providers and providers owned by another organisation", func() {
		result := list(auth.ResourceAccess{All: true}, stores.ListParams{})

		Expect(names(result)).NotTo(ContainElements("retired", "their-docker"))
	})

	It("applies the caller's list access to the combined result", func() {
		result := list(auth.ResourceAccess{IDs: []string{ownTwo.ID, seeded.ID}}, stores.ListParams{})

		Expect(names(result)).To(Equal([]string{"team-modal", "docker"}))
		Expect(result.Total).To(Equal(int64(2)))
	})

	It("lists nothing for a caller with no access to any provider", func() {
		result := list(auth.ResourceAccess{}, stores.ListParams{})

		Expect(result.Items).To(BeEmpty())
		Expect(result.Total).To(BeZero())
	})

	It("counts and pages the combined result", func() {
		params := stores.ListParams{PageSize: 2}
		first := list(auth.ResourceAccess{All: true}, params)
		Expect(names(first)).To(Equal([]string{"team-docker", "team-modal"}))
		Expect(first.Total).To(Equal(int64(3)))
		Expect(first.TotalPages).To(Equal(2))

		second := list(auth.ResourceAccess{All: true}, stores.ListParams{Page: 2, PageSize: 2})
		Expect(names(second)).To(Equal([]string{"docker"}))
		Expect(second.Total).To(Equal(int64(3)))
		Expect(second.Page).To(Equal(2))
	})

	It("does not let an organisation rename a platform provider", func() {
		_, err := store.UpdateName(ctx, organisationID, seeded.ID, "renamed")

		Expect(err).To(HaveOccurred())
		provider, err := store.Get(ctx, seeded.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(provider.Name).To(Equal("docker"))
	})

	It("still reads a platform provider by id for an organisation", func() {
		provider, err := store.GetAvailableForOrganisation(ctx, organisationID, seeded.ID)

		Expect(err).NotTo(HaveOccurred())
		Expect(provider.Name).To(Equal("docker"))
	})
})
