//go:build integration

package integration

import (
	"encoding/json"
	"time"

	api "github.com/Stackdome/Axernel-Strands/apis/supervisor"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("supervisor sandbox", func() {
	var supervisor *sandbox

	BeforeEach(func(ctx SpecContext) {
		supervisor = newSandbox(supervisorImage)
		DeferCleanup(func(ctx SpecContext) {
			Expect(supervisor.Stop(ctx)).To(Succeed())
		}, NodeTimeout(30*time.Second))

		By("starting a fresh supervisor container")
		Expect(supervisor.Start(ctx)).To(Succeed())
	}, NodeTimeout(time.Minute))

	It("boots healthy and ready for an assignment", func(ctx SpecContext) {
		By("waiting for the authenticated health check")
		Eventually(ctx, supervisor.Healthy).WithTimeout(30 * time.Second).WithPolling(100 * time.Millisecond).Should(BeTrue())

		By("checking that the supervisor has no active run")
		status, err := supervisor.Status(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(status.State).To(Equal("ready"))
		Expect(status.ActiveRunId).To(BeNil())
	}, SpecTimeout(time.Minute))

	It("completes a run with a verified artifact", func(ctx SpecContext) {
		By("starting the scripted model")
		model, err := startModel("scenarios/result.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(func() {
			if !CurrentSpecReport().Failed() {
				return
			}
			requests, err := json.MarshalIndent(model.gateway.Requests(), "", "  ")
			Expect(err).NotTo(HaveOccurred())
			AddReportEntry("model requests", string(requests), ReportEntryVisibilityFailureOrVerbose)
		})

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning the report task")
		Expect(supervisor.AssignRunRequest(ctx, "report", reportAssignment(model.BaseURL))).To(Succeed())

		By("waiting for processing to complete")
		var completed *api.Run
		Eventually(ctx, func(g Gomega) {
			run, err := supervisor.GetRun(ctx, "report")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(isProcessingCompleted(run)).To(BeTrue())
			completed = run
		}).WithTimeout(time.Minute).WithPolling(100 * time.Millisecond).Should(Succeed())

		DeferCleanup(func() {
			if CurrentSpecReport().Failed() {
				AddReportEntry("completed run", completed, ReportEntryVisibilityAlways)
			}
		})

		By("checking the accepted result and verified artifact")
		Expect(completed.Status.Phase).To(Equal("completed"))
		Expect(completed.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(completed.Status.Submission).NotTo(BeNil())
		result := completed.Status.Submission.AcceptedResult
		Expect(result).NotTo(BeNil())
		Expect(result.Value).To(Equal(map[string]any{
			"summary": "Created the integration report.",
		}))
		Expect(result.Artifacts).To(HaveLen(1))
		Expect(result.Artifacts[0].Name).To(Equal("report"))
		Expect(result.Artifacts[0].FileName).To(Equal("report.md"))

		By("checking the model request expectations")
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())
	}, SpecTimeout(2*time.Minute))
})

func reportAssignment(modelURL string) api.AssignRunRequest {
	return api.AssignRunRequest{
		Spec: api.RunSpec{
			Input: api.DataInputAsRunInput(&api.DataInput{
				Data: map[string]any{"task": "Create the integration report."},
			}),
			Agent: api.AgentSpec{
				Instructions: "Write the required report and submit its summary.",
				OutputSchema: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"summary": map[string]any{"type": "string"},
					},
					"required":             []string{"summary"},
					"additionalProperties": false,
				},
			},
			Model: api.ModelSpec{
				BaseUrl:            modelURL,
				ModelId:            "integration-model",
				CredentialRef:      "model-key",
				ContextWindowLimit: 200000,
			},
			Artifacts: []api.ArtifactRequirement{
				{Name: "report", FileName: "report.md", Required: true},
			},
			Limits: api.RunLimits{
				MaxSteps:   5,
				DeadlineAt: time.Now().Add(time.Minute),
			},
		},
		Credentials: map[string]string{"model-key": "test-model-key"},
	}
}

func isProcessingCompleted(run *api.Run) bool {
	for _, condition := range run.Status.Conditions {
		if condition.Type == "Completed" &&
			condition.Status == "True" &&
			condition.ObservedRunAttempt == run.Status.RunAttempt {
			return true
		}
	}
	return false
}
