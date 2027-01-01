package axernel_test

import (
	axernel "github.com/axernel-labs/axernel/sdk/go"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Agents", func() {
	It("creates an agent from the names of its model and environment", func(ctx SpecContext) {
		server := startFakeServer()

		_, err := server.project().Agents.Create(ctx, axernel.AgentParams{Model: "fast-model", Environment: "python"})

		Expect(err).NotTo(HaveOccurred())
		Expect(server.createAgent.lastBody()).To(And(
			ContainSubstring(`"configuredModelId":"fast-model-id"`),
			ContainSubstring(`"environmentVersionId":"python-version-id"`),
		))
		Expect(server.createAgent.lastBody()).NotTo(ContainSubstring(`"harness"`))
	})

	It("enables dynamic collection with the platform defaults", func(ctx SpecContext) {
		server := startFakeServer()

		_, err := server.project().Agents.Create(ctx, axernel.AgentParams{
			DynamicArtifacts: &axernel.DynamicArtifactPolicy{},
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(server.createAgent.lastBody()).To(ContainSubstring(`"dynamicArtifacts":{}`))
		Expect(server.createAgent.lastBody()).To(ContainSubstring(`"artifacts":[]`))
	})

	It("preserves dynamic limits when editing instructions", func(ctx SpecContext) {
		server := startFakeServer()
		const dynamic = `"artifacts": [], "dynamicArtifacts": {"minFiles": 1, "maxFiles": 5}`
		server.getAgent.respondWith(agentResponse(dynamic))

		agent, err := server.project().Agents.Get(ctx, "agent-1")
		Expect(err).NotTo(HaveOccurred())

		settings := agent.Settings()
		Expect(settings.DynamicArtifacts).To(Equal(&axernel.DynamicArtifactPolicy{
			MinFiles: 1,
			MaxFiles: 5,
		}))
		settings.DynamicArtifacts.MinFiles = 3

		_, err = agent.Update(ctx, func(settings *axernel.AgentParams) {
			settings.Instructions = "Answer in French."
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(server.updateAgent.lastBody()).To(
			MatchJSON(updateRequestJSON("Answer in French.", dynamic)),
		)
	})

	It("omits the policy when dynamic collection is disabled", func(ctx SpecContext) {
		server := startFakeServer()
		server.getAgent.respondWith(agentResponse(`"artifacts": [], "dynamicArtifacts": {}`))

		agent, err := server.project().Agents.Get(ctx, "agent-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(agent.Settings().DynamicArtifacts).NotTo(BeNil())

		_, err = agent.Update(ctx, func(settings *axernel.AgentParams) {
			settings.DynamicArtifacts = nil
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(server.updateAgent.lastBody()).NotTo(ContainSubstring(`"dynamicArtifacts"`))
	})

	DescribeTable("creates an agent with the selected harness",
		func(ctx SpecContext, harness axernel.Harness) {
			server := startFakeServer()

			_, err := server.project().Agents.Create(ctx, axernel.AgentParams{
				ModelID:              "model-1",
				EnvironmentVersionID: "environment-1",
				Harness:              harness,
			})

			Expect(err).NotTo(HaveOccurred())
			Expect(server.createAgent.lastBody()).To(ContainSubstring(`"harness":"` + string(harness) + `"`))
		},
		Entry("Pi", axernel.HarnessPi),
		Entry("Strands", axernel.HarnessStrands),
	)

	It("switches an agent from Strands to Pi", func(ctx SpecContext) {
		server := startFakeServer()
		agent, err := server.project().Agents.Get(ctx, "agent-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(agent.Settings().Harness).To(Equal(axernel.HarnessStrands))

		_, err = agent.Update(ctx, func(settings *axernel.AgentParams) {
			settings.Harness = axernel.HarnessPi
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(server.updateAgent.lastBody()).To(ContainSubstring(`"harness":"pi"`))
	})

	It("keeps every other setting when one is updated", func(ctx SpecContext) {
		server := startFakeServer()
		agent, err := server.project().Agents.Get(ctx, "agent-1")
		Expect(err).NotTo(HaveOccurred())

		_, err = agent.Update(ctx, func(settings *axernel.AgentParams) {
			settings.Instructions = "Answer in French."
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(server.updateAgent.lastBody()).To(MatchJSON(updateRequestJSON("Answer in French.", declaredArtifacts)))
	})

	It("keeps the agent's settings when a copy of them is changed in place", func(ctx SpecContext) {
		server := startFakeServer()
		agent, err := server.project().Agents.Get(ctx, "agent-1")
		Expect(err).NotTo(HaveOccurred())

		agent.Settings().OutputSchema["type"] = "number"
		_, err = agent.Update(ctx, func(settings *axernel.AgentParams) {
			settings.Instructions = "Answer in French."
		})

		Expect(err).NotTo(HaveOccurred())
		Expect(server.updateAgent.lastBody()).To(MatchJSON(updateRequestJSON("Answer in French.", declaredArtifacts)))
	})

	It("reports a name that no model has as not found", func(ctx SpecContext) {
		server := startFakeServer()

		_, err := server.client().Organisation.Models.Find(ctx, "missing")

		Expect(err).To(MatchError(axernel.ErrNotFound))
	})

	It("refuses a name that two models share", func(ctx SpecContext) {
		server := startFakeServer()
		server.listModels.respondWith(twoModelsNamedSame)

		_, err := server.client().Organisation.Models.Find(ctx, "same")

		Expect(err).To(MatchError(`more than one model named "same", use an ID instead: model-1, model-2`))
	})

	It("looks up the token's organisation only once", func(ctx SpecContext) {
		server := startFakeServer()
		organisation := server.client().Organisation

		_, firstErr := organisation.Models.Find(ctx, "fast-model")
		_, secondErr := organisation.Models.Find(ctx, "fast-model")

		Expect(firstErr).NotTo(HaveOccurred())
		Expect(secondErr).NotTo(HaveOccurred())
		Expect(server.listOrganisations.timesCalled()).To(Equal(1))
	})

	It("describes a Go struct as a JSON Schema", func() {
		type Answer struct {
			Text   string `json:"text" jsonschema:"the answer"`
			Source string `json:"source,omitempty"`
		}

		Expect(axernel.SchemaOf[Answer]()).To(Equal(axernel.Schema{
			"type": "object",
			"properties": map[string]any{
				"text":   map[string]any{"type": "string", "description": "the answer"},
				"source": map[string]any{"type": "string"},
			},
			"required":             []any{"text"},
			"additionalProperties": false,
		}))
	})
})
