package services

import (
	"context"

	"github.com/axernel-labs/axernel/internal/auth"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/mocks"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
	"k8s.io/utils/ptr"
)

type testProjectStore struct {
	stores.ProjectStore
	created *models.Project
	update  *stores.ProjectUpdate
}

func (s *testProjectStore) Create(_ context.Context, project *models.Project) error {
	s.created = project
	return nil
}

func (s *testProjectStore) Get(_ context.Context, id string) (*models.Project, error) {
	return &models.Project{ID: id, Name: "Default", CheckpointRetentionCount: ptr.To(int32(5))}, nil
}

func (s *testProjectStore) Update(ctx context.Context, id string, update stores.ProjectUpdate) (*models.Project, error) {
	s.update = &update
	return s.Get(ctx, id)
}

var _ = Describe("Project checkpoint retention", func() {
	var projects *testProjectStore
	var permissions *mocks.MockPermissionService
	var service ProjectService

	BeforeEach(func() {
		projects = &testProjectStore{}
		permissions = mocks.NewMockPermissionService(gomock.NewController(GinkgoT()))
		service = NewProjectService(ProjectServiceSpec{Projects: projects, PermissionService: permissions})
	})

	Describe("creating a project", func() {
		BeforeEach(func() {
			permissions.EXPECT().Check(gomock.Any(), auth.OrganisationScope("org"), "", auth.ProjectCreate)
		})

		DescribeTable("passes the requested count to the store",
			func(count *int32) {
				_, err := service.Create(context.Background(), CreateProjectInput{
					OrganisationID: "org", Name: "Test", CheckpointRetentionCount: count,
				})
				Expect(err).NotTo(HaveOccurred())
				Expect(projects.created.CheckpointRetentionCount).To(Equal(count))
			},
			Entry("leaves an omitted count unset", nil),
			Entry("keeps zero for unlimited retention", ptr.To(int32(0))),
			Entry("accepts a custom count", ptr.To(int32(8))),
		)

		It("rejects a negative count", func(ctx SpecContext) {
			_, err := service.Create(ctx, CreateProjectInput{
				OrganisationID: "org", Name: "Test", CheckpointRetentionCount: ptr.To(int32(-1)),
			})
			Expect(apperrors.IsCode(err, apperrors.CodeInvalidRequest)).To(BeTrue())
			Expect(projects.created).To(BeNil())
		})
	})

	Describe("updating a project", func() {
		BeforeEach(func() {
			permissions.EXPECT().Check(gomock.Any(), auth.ProjectScope("project"), "project", auth.ProjectWrite)
		})

		It("allows switching to unlimited retention without a rename", func(ctx SpecContext) {
			_, err := service.Update(ctx, "project", UpdateProjectInput{CheckpointRetentionCount: ptr.To(int32(0))})
			Expect(err).NotTo(HaveOccurred())
			Expect(projects.update).To(Equal(&stores.ProjectUpdate{CheckpointRetentionCount: ptr.To(int32(0))}))
		})

		It("leaves retention alone on rename", func(ctx SpecContext) {
			_, err := service.Update(ctx, "project", UpdateProjectInput{Name: ptr.To("  New  ")})
			Expect(err).NotTo(HaveOccurred())
			Expect(projects.update).To(Equal(&stores.ProjectUpdate{Name: ptr.To("New")}))
		})

		DescribeTable("rejects invalid updates before writing",
			func(input UpdateProjectInput) {
				_, err := service.Update(context.Background(), "project", input)
				Expect(apperrors.IsCode(err, apperrors.CodeInvalidRequest)).To(BeTrue())
				Expect(projects.update).To(BeNil())
			},
			Entry("no changes", UpdateProjectInput{}),
			Entry("blank name", UpdateProjectInput{Name: ptr.To(" ")}),
			Entry("negative count with a valid rename", UpdateProjectInput{
				Name:                     ptr.To("New"),
				CheckpointRetentionCount: ptr.To(int32(-1)),
			}),
		)
	})
})
