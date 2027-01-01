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
	"k8s.io/utils/ptr"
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
			AgentStore:        agents,
			AgentVersionStore: versions,
			AgentValidator:    agentvalidator.NewAgentValidator(50),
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

	It("preserves built-in tools when an update omits them", func() {
		input.Version.Spec.BuiltinTools = models.BuiltinTools{models.BuiltinToolRead}

		agent, err := service.CreateForProject(ctx, "project", input)
		Expect(err).NotTo(HaveOccurred())

		edit := UpdateAgentInput{Name: input.Name, BaseVersion: 1, Version: input.Version}
		edit.Version.Spec.BuiltinTools = nil
		edit.Version.Spec.Instructions = "Review test coverage"

		agent, err = service.UpdateForProject(ctx, "project", agent.ID, edit)
		Expect(err).NotTo(HaveOccurred())
		Expect(agent.CurrentVersion.Spec.BuiltinTools).To(Equal(
			models.BuiltinTools{models.BuiltinToolRead},
		))
	})

	It("creates a new version when all built-in tools are disabled", func() {
		agent, err := service.CreateForProject(ctx, "project", input)
		Expect(err).NotTo(HaveOccurred())

		edit := UpdateAgentInput{Name: input.Name, BaseVersion: 1, Version: input.Version}
		edit.Version.Spec.BuiltinTools = models.BuiltinTools{}

		agent, err = service.UpdateForProject(ctx, "project", agent.ID, edit)
		Expect(err).NotTo(HaveOccurred())
		Expect(agent.CurrentVersion.Version).To(Equal(2))
		Expect(agent.CurrentVersion.Spec.BuiltinTools).To(Equal(models.BuiltinTools{}))
	})

	DescribeTable("rejects invalid built-in tools",
		func(tools models.BuiltinTools, message string) {
			input.Version.Spec.BuiltinTools = tools

			_, err := service.CreateForProject(ctx, "project", input)

			Expect(err).To(MatchError(message))
		},
		Entry("unknown tool", models.BuiltinTools{"browser"}, `Unsupported built-in tool "browser".`),
		Entry("duplicate tool",
			models.BuiltinTools{models.BuiltinToolRead, models.BuiltinToolRead},
			`Duplicate built-in tool "read".`,
		),
	)

	It("rejects declared artifacts above the platform limit", func() {
		input.Version.Spec.Artifacts = make([]models.AgentArtifactRequirement, 51)

		_, err := service.CreateForProject(ctx, "project", input)

		Expect(err).To(MatchError("An agent can produce at most 50 artifacts per run."))
	})

	Describe("dynamic artifacts", func() {
		DescribeTable("resolves the effective artifact limit",
			func(platformLimit int32, agentLimit *int32, expected int32) {
				assigner := supervisorRunAssigner{
					maxArtifactsPerRun: platformLimit,
				}
				policy := &models.DynamicArtifactPolicy{
					MaxFiles: agentLimit,
				}

				resolved, err := assigner.resolveDynamicArtifacts(policy)

				Expect(err).NotTo(HaveOccurred())
				Expect(resolved.MaxFiles).To(HaveValue(Equal(expected)))
				Expect(policy.MaxFiles).To(Equal(agentLimit))
			},
			Entry("uses the platform limit", int32(50), nil, int32(50)),
			Entry("respects a lower agent limit", int32(50), ptr.To(int32(10)), int32(10)),
			Entry("applies a reduced platform limit", int32(50), ptr.To(int32(100)), int32(50)),
			Entry("supports a larger platform limit", int32(500), nil, int32(500)),
		)

		It("rejects an impossible minimum after a platform limit reduction", func() {
			assigner := supervisorRunAssigner{
				maxArtifactsPerRun: 50,
			}
			policy := &models.DynamicArtifactPolicy{
				MinFiles: 100,
			}

			_, err := assigner.resolveDynamicArtifacts(policy)

			Expect(err).To(MatchError(
				"The agent's artifact requirements exceed the platform limit of 50 files per run.",
			))
		})

		It("disables dynamic artifacts when an update omits the policy", func() {
			input.Version.Spec.DynamicArtifacts = &models.DynamicArtifactPolicy{
				MinFiles: 1,
			}

			agent, err := service.CreateForProject(ctx, "project", input)
			Expect(err).NotTo(HaveOccurred())

			edit := UpdateAgentInput{
				Name:        input.Name,
				BaseVersion: 1,
				Version:     input.Version,
			}
			edit.Version.Spec.DynamicArtifacts = nil

			agent, err = service.UpdateForProject(ctx, "project", agent.ID, edit)

			Expect(err).NotTo(HaveOccurred())
			Expect(agent.CurrentVersion.Version).To(Equal(2))
			Expect(agent.CurrentVersion.Spec.DynamicArtifacts).To(BeNil())
		})

		It("creates a new version when artifact constraints change", func() {
			input.Version.Spec.DynamicArtifacts = &models.DynamicArtifactPolicy{}

			agent, err := service.CreateForProject(ctx, "project", input)
			Expect(err).NotTo(HaveOccurred())

			edit := UpdateAgentInput{
				Name:        input.Name,
				BaseVersion: 1,
				Version:     input.Version,
			}
			edit.Version.Spec.DynamicArtifacts = &models.DynamicArtifactPolicy{
				MinFiles: 1,
			}

			agent, err = service.UpdateForProject(ctx, "project", agent.ID, edit)

			Expect(err).NotTo(HaveOccurred())
			Expect(agent.CurrentVersion.Version).To(Equal(2))
			Expect(agent.CurrentVersion.Spec.DynamicArtifacts).To(Equal(
				edit.Version.Spec.DynamicArtifacts,
			))
		})

		DescribeTable("stores the policy on the agent version",
			func(policy models.DynamicArtifactPolicy) {
				input.Version.Spec.DynamicArtifacts = &policy

				agent, err := service.CreateForProject(ctx, "project", input)

				Expect(err).NotTo(HaveOccurred())
				Expect(agent.CurrentVersion.Spec.DynamicArtifacts).To(Equal(&policy))
			},
			Entry("without constraints", models.DynamicArtifactPolicy{}),
			Entry("with file count constraints", models.DynamicArtifactPolicy{
				MinFiles: 1,
				MaxFiles: ptr.To(int32(10)),
			}),
		)

		It("rejects a policy combined with declared files", func() {
			input.Version.Spec.DynamicArtifacts = &models.DynamicArtifactPolicy{}
			input.Version.Spec.Artifacts = []models.AgentArtifactRequirement{
				{Name: "report", FileName: "report.pdf"},
			}

			_, err := service.CreateForProject(ctx, "project", input)

			Expect(err).To(MatchError("Choose either declared or dynamic artifacts."))
		})

		DescribeTable("rejects invalid file counts",
			func(minFiles int32, maxFiles *int32, message string) {
				input.Version.Spec.DynamicArtifacts = &models.DynamicArtifactPolicy{
					MinFiles: minFiles,
					MaxFiles: maxFiles,
				}

				_, err := service.CreateForProject(ctx, "project", input)

				Expect(err).To(MatchError(message))
			},
			Entry("negative minimum", int32(-1), nil, "Minimum file count cannot be negative."),
			Entry("zero maximum", int32(0), ptr.To(int32(0)), "Maximum file count must be positive."),
			Entry("minimum above maximum", int32(3), ptr.To(int32(2)), "Minimum file count cannot exceed maximum file count."),
			Entry("minimum above platform limit", int32(51), nil, "An agent can produce at most 50 artifacts per run."),
			Entry("maximum above platform limit",
				int32(0), ptr.To(int32(51)), "An agent can produce at most 50 artifacts per run.",
			),
		)
	})

	It("rejects unsupported harnesses", func() {
		input.Version.Spec.Harness = "opencode"
		_, err := service.CreateForProject(ctx, "project", input)
		Expect(err).To(MatchError(`Unsupported agent harness "opencode".`))
	})
})
