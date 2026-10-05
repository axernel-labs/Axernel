//go:build integration

package integration

import (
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
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning the report task")
		Expect(supervisor.AssignRunRequest(ctx, "report", reportAssignment(model.BaseURL))).To(Succeed())

		By("waiting for processing to complete")
		completed := waitForCompletedRun(ctx, supervisor, "report")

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

	It("returns the question when a run needs caller input", func(ctx SpecContext) {
		By("starting the scripted model")
		model, err := startModel("scenarios/needs_input.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning a review without a pull request")
		Expect(supervisor.AssignRunRequest(
			ctx, "review", needsInputAssignment(model.BaseURL),
		)).To(Succeed())

		By("waiting for processing to complete")
		completed := waitForCompletedRun(ctx, supervisor, "review")

		By("checking that the accepted question is available to the caller")
		Expect(completed.Status.Phase).To(Equal("completed"))
		Expect(completed.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(completed.Status.Failure).To(BeNil())
		Expect(completed.Status.SessionId).NotTo(BeNil())
		Expect(*completed.Status.SessionId).NotTo(BeEmpty())
		Expect(completed.Status.Submission).NotTo(BeNil())
		submission := completed.Status.Submission.NeedsInputCandidate
		Expect(submission).NotTo(BeNil())
		Expect(submission.Kind).To(Equal("needs_input"))
		Expect(submission.Questions).To(Equal([]api.Question{
			{Id: "pull-request", Prompt: "Which pull request should I review?"},
		}))

		By("checking the model request expectations")
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())
	}, SpecTimeout(2*time.Minute))

	It("restores the session when the caller answers a question", func(ctx SpecContext) {
		By("starting the scripted model")
		model, err := startModel("scenarios/needs_input_reply.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("running the task until it needs caller input")
		assignment := needsInputAssignment(model.BaseURL)
		Expect(supervisor.AssignRunRequest(ctx, "review-request", assignment)).To(Succeed())
		first := waitForCompletedRun(ctx, supervisor, "review-request")
		Expect(first.Status.Phase).To(Equal("completed"))
		Expect(first.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(first.Status.Failure).To(BeNil())
		Expect(first.Status.SessionId).NotTo(BeNil())
		Expect(*first.Status.SessionId).NotTo(BeEmpty())
		Expect(first.Status.Submission).NotTo(BeNil())
		question := first.Status.Submission.NeedsInputCandidate
		Expect(question).NotTo(BeNil())
		Expect(question.Kind).To(Equal("needs_input"))
		Expect(question.Questions).To(HaveLen(1))

		By("answering the question in the saved session")
		reply := replyAssignment(
			assignment, *first.Status.SessionId, "review-request",
			question.Questions[0].Id,
			"Review https://github.com/example/project/pull/42.",
		)
		Expect(supervisor.AssignRunRequest(ctx, "review-reply", reply)).To(Succeed())
		second := waitForCompletedRun(ctx, supervisor, "review-reply")

		By("checking completion in the same session")
		Expect(second.Status.Phase).To(Equal("completed"))
		Expect(second.Status.Failure).To(BeNil())
		Expect(second.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(second.Status.SessionId).To(Equal(first.Status.SessionId))
		Expect(second.Status.Submission).NotTo(BeNil())
		result := second.Status.Submission.AcceptedResult
		Expect(result).NotTo(BeNil())
		Expect(result.Value).To(Equal(map[string]any{
			"summary": "Review completed.",
		}))

		By("checking that the model received the restored conversation")
		Expect(model.gateway.Requests()).To(HaveLen(2))
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())
	}, SpecTimeout(3*time.Minute))

	It("returns the reason when the task cannot be completed", func(ctx SpecContext) {
		By("starting the scripted model")
		model, err := startModel("scenarios/unable_to_complete.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning the task")
		assignment := taskAssignment(model.BaseURL, "Review the repository at https://github.com/example/private-project.")
		Expect(supervisor.AssignRunRequest(ctx, "blocked-review", assignment)).To(Succeed())

		By("waiting for processing to complete")
		completed := waitForCompletedRun(ctx, supervisor, "blocked-review")

		By("checking that the accepted reason is available without a run failure")
		Expect(completed.Status.Phase).To(Equal("completed"))
		Expect(completed.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(completed.Status.Failure).To(BeNil())
		Expect(completed.Status.Submission).NotTo(BeNil())
		submission := completed.Status.Submission.UnableToCompleteCandidate
		Expect(submission).NotTo(BeNil())
		Expect(submission.Kind).To(Equal("unable_to_complete"))
		Expect(submission.Reason).To(Equal("The repository is unavailable with the supplied access."))

		By("checking the model request expectations")
		Expect(model.gateway.Requests()).To(HaveLen(1))
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())
	}, SpecTimeout(2*time.Minute))

	It("fails without retrying when inspection exhausts the step budget", func(ctx SpecContext) {
		By("starting the five-step inspection scenario")
		model, err := startModel("scenarios/step_limit.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning an inspection with a five-step budget")
		assignment := taskAssignment(model.BaseURL, "Inspect the workspace and summarize the project.")
		assignment.Spec.Limits.MaxSteps = 5
		Expect(supervisor.AssignRunRequest(ctx, "step-limit", assignment)).To(Succeed())

		By("waiting for the runner to exhaust its budget")
		completed := waitForCompletedRun(ctx, supervisor, "step-limit")

		By("checking terminal failure without an accepted submission or retry")
		Expect(completed.Status.Phase).To(Equal("failed"))
		Expect(completed.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(completed.Status.Failure).NotTo(BeNil())
		Expect(completed.Status.Failure.Code).To(Equal("STEP_LIMIT_REACHED"))
		Expect(completed.Status.Submission).To(BeNil())
		Expect(completed.Status.Conditions).To(ContainElement(
			And(
				HaveField("Type", Equal("Failed")),
				HaveField("Status", Equal("True")),
				HaveField("ObservedRunAttempt", Equal(completed.Status.RunAttempt)),
			),
		))

		By("checking that all five model steps ran")
		Expect(model.gateway.Requests()).To(HaveLen(5))
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())
	}, SpecTimeout(2*time.Minute))

	It("resumes the saved task after the runner is killed", func(ctx SpecContext) {
		By("starting a model that stalls the first request")
		model, err := startModel("scenarios/runner_recovery.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning the task")
		assignment := taskAssignment(model.BaseURL, "Summarize the project.")
		Expect(supervisor.AssignRunRequest(ctx, "recovery", assignment)).To(Succeed())

		By("waiting until attempt 1 has saved the task and reached the model")
		var running *api.Run
		Eventually(ctx, func(g Gomega) {
			run, err := supervisor.GetRun(ctx, "recovery")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(run.Status.Phase).To(Equal("running"))
			g.Expect(run.Status.RunAttempt).To(BeNumerically("==", 1))
			g.Expect(run.Status.SessionId).NotTo(BeNil())
			g.Expect(*run.Status.SessionId).NotTo(BeEmpty())
			g.Expect(model.gateway.Requests()).To(HaveLen(1))
			running = run
		}).WithTimeout(30 * time.Second).WithPolling(100 * time.Millisecond).Should(Succeed())

		By("killing the runner while its model request is stalled")
		Expect(supervisor.KillRunner(ctx)).To(Succeed())

		By("waiting for the supervisor to restart and finish the task")
		completed := waitForCompletedRun(ctx, supervisor, "recovery")
		Expect(completed.Status.Phase).To(Equal("completed"))
		Expect(completed.Status.RunAttempt).To(BeNumerically("==", 2))
		Expect(completed.Status.SessionId).To(Equal(running.Status.SessionId))
		Expect(completed.Status.Failure).To(BeNil())
		Expect(completed.Status.Submission).NotTo(BeNil())
		result := completed.Status.Submission.AcceptedResult
		Expect(result).NotTo(BeNil())
		Expect(result.Value).To(Equal(map[string]any{
			"summary": "Recovered the saved task.",
		}))
	}, SpecTimeout(2*time.Minute))

	It("accepts a repaired artifact after rejecting the first submission", func(ctx SpecContext) {
		By("starting the artifact-repair scenario")
		model, err := startModel("scenarios/artifact_repair.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning a report with a required artifact")
		assignment := reportAssignment(model.BaseURL)

		assignment.Spec.Limits.MaxSteps = 10
		Expect(supervisor.AssignRunRequest(
			ctx, "artifact-repair", assignment,
		)).To(Succeed())

		By("waiting for rejection, file creation, and resubmission")
		completed := waitForCompletedRun(ctx, supervisor, "artifact-repair")

		By("checking that repair succeeded within the original run attempt")
		Expect(completed.Status.Phase).To(Equal("completed"))
		Expect(completed.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(completed.Status.SubmissionAttempts).To(BeNumerically("==", 2))
		Expect(completed.Status.Failure).To(BeNil())
		Expect(completed.Status.Submission).NotTo(BeNil())
		result := completed.Status.Submission.AcceptedResult
		Expect(result).NotTo(BeNil())
		Expect(result.Value).To(Equal(map[string]any{
			"summary": "Created the missing report after submission feedback.",
		}))
		Expect(result.Artifacts).To(HaveLen(1))
		Expect(result.Artifacts[0].Name).To(Equal("report"))
		Expect(result.Artifacts[0].FileName).To(Equal("report.md"))

		By("checking that the model received the missing-artifact feedback")
		Expect(model.gateway.Requests()).To(HaveLen(3))
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())
	}, SpecTimeout(2*time.Minute))

})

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
		if condition.Type == "Completed" &&
			condition.Status == "True" &&
			condition.ObservedRunAttempt == run.Status.RunAttempt {
			return true
		}
	}
	return false
}

func waitForCompletedRun(ctx SpecContext, supervisor *sandbox, runID string) *api.Run {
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
