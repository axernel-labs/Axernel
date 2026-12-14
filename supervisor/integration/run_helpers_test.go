//go:build integration

package integration

import (
	"time"

	api "github.com/axernel-labs/axernel/apis/supervisor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// scenarios/result.yaml writes the report into this run's artifact directory.
const reportRunID = "report"

func reportAssignment(modelURL string) api.AssignRunRequest {
	assignment := taskAssignment(modelURL, "Create the integration report.")
	assignment.Spec.Agent.Instructions = "Write the required report and submit its summary."
	assignment.Spec.Artifacts = []api.ArtifactRequirement{
		{Name: "report", FileName: "report.md", Required: true},
	}
	return assignment
}

func needsInputAssignment(modelURL string) api.AssignRunRequest {
	return taskAssignment(modelURL, "Review the pull request.")
}

func taskAssignment(modelURL, task string) api.AssignRunRequest {
	return api.AssignRunRequest{
		Spec: api.RunSpec{
			Input: api.DataInputAsRunInput(&api.DataInput{
				Data: map[string]any{"task": task},
			}),
			Agent: api.AgentSpec{
				Runner:       testRunner,
				Instructions: "Complete the requested task and submit its outcome.",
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
			Artifacts: []api.ArtifactRequirement{},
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
		if condition.Type == api.COMPLETED &&
			condition.Status == api.TRUE &&
			condition.ObservedRunAttempt == run.Status.RunAttempt {
			return true
		}
	}
	return false
}

func waitForCompletedRun(ctx SpecContext, supervisor *sandbox, runID string) *api.Run {
	GinkgoHelper()
	var latest *api.Run
	DeferCleanup(func() {
		if CurrentSpecReport().Failed() {
			AddReportEntry("latest run", latest, ReportEntryVisibilityAlways)
		}
	})
	Eventually(ctx, func(g Gomega) {
		run, err := supervisor.GetRun(ctx, runID)
		g.Expect(err).NotTo(HaveOccurred())
		latest = run
		g.Expect(isProcessingCompleted(run)).To(BeTrue())
	}).WithTimeout(time.Minute).WithPolling(100 * time.Millisecond).Should(Succeed())
	Expect(latest.Spec.Agent.Runner).To(Equal(testRunner))
	return latest
}

func replyAssignment(
	original api.AssignRunRequest,
	sessionID, previousRunID, questionID, answer string,
) api.AssignRunRequest {
	assignment := original
	assignment.Spec.SessionId = &sessionID
	assignment.Spec.Input = api.ReplyInputAsRunInput(&api.ReplyInput{
		Reply: api.Reply{
			ToRunId: previousRunID,
			Answers: []api.ReplyAnswer{
				{QuestionId: questionID, Value: answer},
			},
		},
	})
	assignment.Spec.Limits.DeadlineAt = time.Now().Add(time.Minute)
	return assignment
}

func expectRunConditionTrue(run *api.Run, conditionType api.RunConditionType) {
	GinkgoHelper()
	Expect(run.Status.Conditions).To(ContainElement(And(
		HaveField("Type", Equal(conditionType)),
		HaveField("Status", Equal(api.TRUE)),
		HaveField("ObservedRunAttempt", Equal(run.Status.RunAttempt)),
	)))
}
