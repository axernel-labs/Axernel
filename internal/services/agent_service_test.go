package services

import (
	"context"
	"encoding/json"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/mocks"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	agentvalidator "github.com/axernel-labs/axernel/internal/validator/agent"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
)

type testAgentStore struct {
	stores.AgentStore
	agent   *models.Agent
	version *models.AgentVersion
}

func (s *testAgentStore) Create(_ context.Context, agent *models.Agent) (*models.Agent, error) {
	agent.ID = "agent"
	s.agent = agent
	return agent, nil
}

func (s *testAgentStore) Get(context.Context, string) (*models.Agent, error) {
	return s.agent, nil
}

func (s *testAgentStore) GetForUpdate(context.Context, string) (*models.Agent, error) {
	return s.agent, nil
}

func (s *testAgentStore) UpdateNameAndDescription(context.Context, string, string, string) error {
	return nil
}

func (s *testAgentStore) SetCurrentVersion(context.Context, string, string) error {
	s.agent.CurrentVersion = s.version
	return nil
}

type testAgentReferences struct{ stores.EnvironmentVersionStore }

func (testAgentReferences) GetAvailableForProject(context.Context, string, string) (*models.EnvironmentVersion, error) {
	return &models.EnvironmentVersion{}, nil
}

func (testAgentReferences) OrganisationID(context.Context, string) (string, error) {
	return "org", nil
}

var _ = Describe("Agent harness", func() {
	ctx := context.Background()
	var service AgentService
	var input CreateAgentInput

	BeforeEach(func() {
		controller := gomock.NewController(GinkgoT())
		permissions := mocks.NewMockPermissionService(controller)
		permissions.EXPECT().Check(ctx, auth.ProjectScope("project"), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
		atomic := mocks.NewMockAtomicExecutor(controller)
		atomic.EXPECT().WithTransaction(ctx, gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
		).AnyTimes()
		modelsStore := mocks.NewMockConfiguredModelStore(controller)
		modelsStore.EXPECT().GetAvailableForOrganisation(ctx, "org", "model").Return(&models.ConfiguredModel{}, nil).AnyTimes()
		agents := &testAgentStore{}
		versions := mocks.NewMockAgentVersionStore(controller)
		versions.EXPECT().Create(ctx, gomock.Any()).DoAndReturn(
			func(_ context.Context, version *models.AgentVersion) (*models.AgentVersion, error) {
				agents.version = version
				return version, nil
			},
		).AnyTimes()
		service = NewAgentService(AgentServiceSpec{
			AgentStore: agents, AgentVersionStore: versions, AgentValidator: agentvalidator.NewAgentValidator(),
			PermissionService: permissions, AtomicExecutor: atomic, ConfiguredModelStore: modelsStore,
			EnvironmentVersionStore: testAgentReferences{}, OrganisationResolver: testAgentReferences{},
			SecretService: NewSecretService(SecretServiceSpec{}),
		})
		input = CreateAgentInput{Name: "reviewer", Version: AgentVersionInput{
			ConfiguredModelID: "model", EnvironmentVersionID: "environment",
			Spec: models.AgentSpec{
				Instructions: "Review PRs", OutputSchema: json.RawMessage(`{"type":"object"}`),
				Limits: models.AgentLimits{MaxSteps: 100, TimeoutMinutes: 40},
			},
		}}
	})

	It("defaults to Pi and creates one new version when switching to Strands", func() {
		agent, err := service.CreateForProject(ctx, "project", input)
		Expect(err).NotTo(HaveOccurred())
		Expect(agent.CurrentVersion.Spec.Harness).To(Equal(models.AgentHarnessPi))

		edit := UpdateAgentInput{Name: input.Name, BaseVersion: 1, Version: input.Version}
		edit.Version.Spec.Harness = models.AgentHarnessStrands
		agent, err = service.UpdateForProject(ctx, "project", agent.ID, edit)
		Expect(err).NotTo(HaveOccurred())
		Expect(agent.CurrentVersion.Spec.Harness).To(Equal(models.AgentHarnessStrands))

		edit.BaseVersion = 2
		agent, err = service.UpdateForProject(ctx, "project", agent.ID, edit)
		Expect(err).NotTo(HaveOccurred())
		Expect(agent.CurrentVersion.Version).To(Equal(2))
	})

	It("keeps Strands when an edit changes only the instructions", func() {
		input.Version.Spec.Harness = models.AgentHarnessStrands
		agent, err := service.CreateForProject(ctx, "project", input)
		Expect(err).NotTo(HaveOccurred())
		Expect(agent.CurrentVersion.Spec.Harness).To(Equal(models.AgentHarnessStrands))

		edit := UpdateAgentInput{Name: input.Name, BaseVersion: 1, Version: input.Version}
		edit.Version.Spec.Harness = ""
		edit.Version.Spec.Instructions = "Review test coverage"
		agent, err = service.UpdateForProject(ctx, "project", agent.ID, edit)
		Expect(err).NotTo(HaveOccurred())
		Expect(agent.CurrentVersion.Spec.Instructions).To(Equal("Review test coverage"))
		Expect(agent.CurrentVersion.Spec.Harness).To(Equal(models.AgentHarnessStrands))
	})

	It("rejects unsupported harnesses", func() {
		input.Version.Spec.Harness = "opencode"
		_, err := service.CreateForProject(ctx, "project", input)
		Expect(err).To(MatchError(`Unsupported agent harness "opencode".`))
	})
})
