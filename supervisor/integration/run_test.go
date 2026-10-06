//go:build integration

package integration

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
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

	It("fails at the deadline when the model does not respond", func(ctx SpecContext) {
		By("starting a model that keeps its request stalled")
		model, err := startModel("scenarios/deadline.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning a task with a twenty-second deadline")
		assignment := taskAssignment(model.BaseURL, "Summarize the project.")
		assignment.Spec.Limits.DeadlineAt = time.Now().Add(20 * time.Second)
		Expect(supervisor.AssignRunRequest(ctx, "deadline", assignment)).To(Succeed())

		By("checking that the runner reached the model before the deadline")
		Eventually(ctx, func(g Gomega) {
			run, err := supervisor.GetRun(ctx, "deadline")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(run.Status.Phase).To(Equal("running"))
			g.Expect(run.Status.RunAttempt).To(BeNumerically("==", 1))
			g.Expect(model.gateway.Requests()).To(HaveLen(1))
		}).WithTimeout(15 * time.Second).WithPolling(100 * time.Millisecond).Should(Succeed())

		By("waiting for deadline enforcement to finish processing")
		completed := waitForCompletedRun(ctx, supervisor, "deadline")
		Expect(completed.Status.Phase).To(Equal("failed"))
		Expect(completed.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(completed.Status.Failure).NotTo(BeNil())
		Expect(completed.Status.Failure.Code).To(Equal("DEADLINE_EXCEEDED"))
		Expect(completed.Status.Submission).To(BeNil())
		Expect(completed.Status.Conditions).To(ContainElement(
			And(
				HaveField("Type", Equal("Failed")),
				HaveField("Status", Equal("True")),
				HaveField("ObservedRunAttempt", Equal(completed.Status.RunAttempt)),
			),
		))

		By("checking that the supervisor is ready for another assignment")
		status, err := supervisor.Status(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(status.State).To(Equal("ready"))
		Expect(status.ActiveRunId).To(BeNil())

		By("checking that no replacement runner requested the model")
		Expect(model.gateway.Requests()).To(HaveLen(1))
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())
	}, SpecTimeout(2*time.Minute))

	It("captures and serves a downloadable checkpoint", func(ctx SpecContext) {
		By("starting the report scenario")
		model, err := startModel("scenarios/result.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning the report with checkpoint capture enabled")
		assignment := reportAssignment(model.BaseURL)
		enabled := true
		assignment.Spec.CheckpointEnabled = &enabled
		Expect(supervisor.AssignRunRequest(ctx, "checkpoint", assignment)).To(Succeed())

		By("waiting for execution and checkpoint capture to complete")
		completed := waitForCompletedRun(ctx, supervisor, "checkpoint")
		Expect(completed.Status.Phase).To(Equal("completed"))
		Expect(completed.Status.Failure).To(BeNil())
		for _, conditionType := range []string{"ExecutionCompleted", "CheckpointReady", "Completed"} {
			Expect(completed.Status.Conditions).To(ContainElement(
				And(
					HaveField("Type", Equal(conditionType)),
					HaveField("Status", Equal("True")),
					HaveField("ObservedRunAttempt", Equal(completed.Status.RunAttempt)),
				),
			))
		}
		Expect(completed.Status.Checkpoint).NotTo(BeNil())
		Expect(completed.Status.Checkpoint.Path).To(Equal("/axernel/state/checkpoints/checkpoint.tar.gz"))
		Expect(completed.Status.Checkpoint.SizeBytes).To(BeNumerically(">", 0))

		By("rejecting a download without supervisor authentication")
		unauthorized, err := supervisor.RequestCheckpoint(ctx, "checkpoint", "")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(unauthorized.Body.Close)
		Expect(unauthorized.StatusCode).To(Equal(http.StatusUnauthorized))

		By("downloading the captured archive with supervisor authentication")
		response, err := supervisor.RequestCheckpoint(ctx, "checkpoint", supervisor.token)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(response.Body.Close)
		Expect(response.StatusCode).To(Equal(http.StatusOK))
		Expect(response.Header.Get("Content-Type")).To(Equal("application/gzip"))
		contents, err := io.ReadAll(response.Body)
		Expect(err).NotTo(HaveOccurred())
		Expect(int64(len(contents))).To(Equal(completed.Status.Checkpoint.SizeBytes))

		By("checking the report in the archive")
		files, err := readCheckpointFiles(contents)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(files["workspace/artifacts/report.md"])).To(Equal(
			"# Integration report\n\nThe runner created this file.\n",
		))

		By("checking the model request expectations")
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())
	}, SpecTimeout(2*time.Minute))

	It("restores workspace and session into a replacement sandbox", func(ctx SpecContext) {
		By("starting the checkpoint restoration scenario")
		model, err := startModel("scenarios/checkpoint_restore.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)
		Eventually(ctx, supervisor.Healthy).WithTimeout(30 * time.Second).Should(BeTrue())

		By("saving the initial conversation and workspace with a checkpoint")
		assignment := taskAssignment(model.BaseURL,
			"Remember the project codename: Cedar Finch. Write the initial project notes.")
		assignment.Spec.Limits.MaxSteps = 10
		enabled := true
		assignment.Spec.CheckpointEnabled = &enabled
		Expect(supervisor.AssignRunRequest(ctx, "original", assignment)).To(Succeed())
		original := waitForCompletedRun(ctx, supervisor, "original")
		Expect(original.Status.Phase).To(Equal("completed"))
		Expect(original.Status.Failure).To(BeNil())
		Expect(original.Status.SessionId).NotTo(BeNil())
		Expect(*original.Status.SessionId).NotTo(BeEmpty())
		Expect(original.Status.Checkpoint).NotTo(BeNil())
		Expect(original.Status.Conditions).To(ContainElement(And(
			HaveField("Type", Equal("CheckpointReady")),
			HaveField("Status", Equal("True")),
			HaveField("ObservedRunAttempt", Equal(original.Status.RunAttempt)),
		)))

		By("downloading the checkpoint and destroying the original sandbox")
		response, err := supervisor.RequestCheckpoint(ctx, "original", supervisor.token)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(response.Body.Close)
		Expect(response.StatusCode).To(Equal(http.StatusOK))
		checkpoint, err := io.ReadAll(response.Body)
		Expect(err).NotTo(HaveOccurred())
		Expect(supervisor.Stop(ctx)).To(Succeed())

		By("restoring the checkpoint before starting a new supervisor")
		replacement := newSandbox(supervisorImage)
		DeferCleanup(func(ctx SpecContext) {
			Expect(replacement.Stop(ctx)).To(Succeed())
		}, NodeTimeout(30*time.Second))
		Expect(replacement.StartFromCheckpoint(ctx, checkpoint)).To(Succeed())
		Eventually(ctx, replacement.Healthy).WithTimeout(30 * time.Second).Should(BeTrue())

		By("checking that the replacement has no previous run database")
		_, response, err = replacement.client.API.DefaultApi.GetRun(ctx, "original").Execute()
		Expect(err).To(HaveOccurred())
		Expect(response).NotTo(BeNil())
		Expect(response.StatusCode).To(Equal(http.StatusNotFound))

		By("continuing the conversation using the restored session ID")
		continuation := taskAssignment(model.BaseURL,
			"Read the saved notes and append the project codename from our earlier conversation.")
		continuation.Spec.SessionId = original.Status.SessionId
		continuation.Spec.Limits.MaxSteps = 10
		Expect(replacement.AssignRunRequest(ctx, "continued", continuation)).To(Succeed())
		completed := waitForCompletedRun(ctx, replacement, "continued")

		By("checking the accepted result in the same session")
		Expect(completed.Status.Phase).To(Equal("completed"))
		Expect(completed.Status.Failure).To(BeNil())
		Expect(completed.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(completed.Status.SessionId).To(Equal(original.Status.SessionId))
		Expect(completed.Status.Submission).NotTo(BeNil())
		result := completed.Status.Submission.AcceptedResult
		Expect(result).NotTo(BeNil())
		Expect(result.Value).To(Equal(map[string]any{
			"summary": "Extended the restored notes with the remembered codename.",
		}))

		By("verifying restored history, file contents, and the workspace update")
		Expect(model.gateway.Requests()).To(HaveLen(6))
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())
	}, SpecTimeout(3*time.Minute))

	It("discards uncheckpointed progress and replays the task after sandbox loss", func(ctx SpecContext) {
		By("starting the scripted checkpoint and revision tasks")
		model, err := startModel("scenarios/checkpoint_replay.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)
		Eventually(ctx, supervisor.Healthy).WithTimeout(30 * time.Second).Should(BeTrue())

		By("completing the first task and publishing its recovery point")
		initialAssignment := taskAssignment(model.BaseURL, "Write the approved project notes.")
		enabled := true
		initialAssignment.Spec.CheckpointEnabled = &enabled
		initialAssignment.Spec.Limits.MaxSteps = 10
		Expect(supervisor.AssignRunRequest(ctx, "approved-notes", initialAssignment)).To(Succeed())
		checkpointedRun := waitForCompletedRun(ctx, supervisor, "approved-notes")
		Expect(checkpointedRun.Status.Phase).To(Equal("completed"))
		Expect(checkpointedRun.Status.Failure).To(BeNil())
		Expect(checkpointedRun.Status.SessionId).NotTo(BeNil())
		Expect(checkpointedRun.Status.Checkpoint).NotTo(BeNil())

		By("retaining the checkpoint outside the sandbox")
		response, err := supervisor.RequestCheckpoint(ctx, "approved-notes", supervisor.token)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(response.Body.Close)
		Expect(response.StatusCode).To(Equal(http.StatusOK))
		checkpoint, err := io.ReadAll(response.Body)
		Expect(err).NotTo(HaveOccurred())

		By("starting a second task in the same session")
		const revisionTask = "Revise the project notes."
		revisionAssignment := taskAssignment(model.BaseURL, revisionTask)
		revisionAssignment.Spec.SessionId = checkpointedRun.Status.SessionId
		revisionAssignment.Spec.Limits.MaxSteps = 10
		Expect(supervisor.AssignRunRequest(ctx, "revise-notes", revisionAssignment)).To(Succeed())

		By("waiting until the runner has overwritten and read back the notes, then stalled")
		// Two requests complete the first task; four reach the stalled revision.
		Eventually(ctx, func(g Gomega) {
			g.Expect(model.gateway.Requests()).To(HaveLen(6))
			run, err := supervisor.GetRun(ctx, "revise-notes")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(run.Status.Phase).To(Equal("running"))
			g.Expect(run.Status.Submission).To(BeNil())
		}).WithTimeout(30 * time.Second).Should(Succeed())
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())

		By("destroying the sandbox before the revision can be accepted or checkpointed")
		Expect(supervisor.Stop(ctx)).To(Succeed())

		By("restoring the earlier checkpoint into a replacement sandbox")
		replacement := newSandbox(supervisorImage)
		DeferCleanup(func(ctx SpecContext) {
			Expect(replacement.Stop(ctx)).To(Succeed())
		}, NodeTimeout(30*time.Second))
		Expect(replacement.StartFromCheckpoint(ctx, checkpoint)).To(Succeed())
		Eventually(ctx, replacement.Healthy).WithTimeout(30 * time.Second).Should(BeTrue())

		By("resubmitting the exact original revision assignment and run ID")
		Expect(replacement.AssignRunRequest(ctx, "revise-notes", revisionAssignment)).To(Succeed())
		replayedRun := waitForCompletedRun(ctx, replacement, "revise-notes")
		Expect(replayedRun.Status.Phase).To(Equal("completed"))
		Expect(replayedRun.Status.Failure).To(BeNil())
		Expect(replayedRun.Status.SessionId).To(Equal(checkpointedRun.Status.SessionId))
		Expect(replayedRun.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(replayedRun.Status.Submission).NotTo(BeNil())
		result := replayedRun.Status.Submission.AcceptedResult
		Expect(result).NotTo(BeNil())
		Expect(result.Value).To(Equal(map[string]any{
			"summary": "Replayed the revision from the published checkpoint.",
		}))

		By("checking that the replay starts with one task input and no discarded tool history")
		requests := model.gateway.Requests()
		Expect(requests).To(HaveLen(10))
		// The seventh request is the replacement runner's first model request.
		replayedHistory, err := json.Marshal(requests[6].Body.Messages)
		Expect(err).NotTo(HaveOccurred())
		Expect(strings.Count(string(replayedHistory), revisionTask)).To(Equal(1))
		Expect(string(replayedHistory)).NotTo(ContainSubstring("Draft written after checkpoint."))

		By("checking that both executions read the checkpointed notes before changing them")
		Expect(model.gateway.ExpectFailures()).To(BeEmpty())
	}, SpecTimeout(3*time.Minute))

	It("fails before launching the runner when an attachment is missing", func(ctx SpecContext) {
		By("starting a model to detect unexpected requests")
		model, err := startModel("scenarios/result.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning a task with an attachment that was not staged")
		assignment := taskAssignment(model.BaseURL, "Review the attached design.")
		assignment.Spec.Input.DataInput.Attachments = []api.PreparedAttachment{
			{
				Name:      "design.md",
				Path:      "/workspace/attachments/design.md",
				MediaType: "text/markdown",
			},
		}
		Expect(supervisor.AssignRunRequest(ctx, "missing-attachment", assignment)).To(Succeed())

		By("checking terminal preparation failure without retries")
		completed := waitForCompletedRun(ctx, supervisor, "missing-attachment")
		Expect(completed.Status.Phase).To(Equal("failed"))
		Expect(completed.Status.RunAttempt).To(BeNumerically("==", 1))
		Expect(completed.Status.Failure).NotTo(BeNil())
		Expect(completed.Status.Failure.Code).To(Equal("ATTACHMENT_VALIDATION_FAILED"))
		Expect(completed.Status.Failure.Message).To(ContainSubstring("/workspace/attachments/design.md"))
		Expect(completed.Status.Conditions).To(ContainElement(
			And(
				HaveField("Type", Equal("Failed")),
				HaveField("Status", Equal("True")),
				HaveField("ObservedRunAttempt", Equal(completed.Status.RunAttempt)),
			),
		))

		By("checking that execution and submission never started")
		Expect(completed.Status.SessionId).To(BeNil())
		Expect(completed.Status.StartedAt).To(BeNil())
		Expect(completed.Status.Submission).To(BeNil())
		Expect(completed.Status.SubmissionAttempts).To(BeZero())
		Expect(model.gateway.Requests()).To(BeEmpty())
	}, SpecTimeout(time.Minute))

	It("streams events and audit records and resumes after the last received ID", func(ctx SpecContext) {
		By("starting the report scenario")
		model, err := startModel("scenarios/result.yaml")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(model.Close)
		DeferCleanup(model.ReportRequestsOnFailure)

		By("waiting for the supervisor")
		Eventually(ctx, supervisor.Healthy).
			WithTimeout(30 * time.Second).Should(BeTrue())

		By("assigning the report and opening both streams")
		Expect(supervisor.AssignRunRequest(ctx, "streams", reportAssignment(model.BaseURL))).To(Succeed())
		eventStream, err := supervisor.client.StreamEvents(ctx, "streams", 0)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(eventStream.Close)
		auditStream, err := supervisor.client.StreamAudit(ctx, "streams", 0)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(auditStream.Close)

		By("reading ordered event and audit streams through completion")
		events := collectStream(eventStream)
		audits := collectStream(auditStream)

		By("checking the UI events")
		var eventTypes []string
		var toolNames []string
		var previousEventID int64
		for _, event := range events {
			Expect(event.RunId).To(Equal("streams"))
			Expect(event.RunAttempt).To(BeNumerically("==", 1))
			Expect(event.Sequence).To(BeNumerically(">", previousEventID))
			previousEventID = event.Sequence
			eventTypes = append(eventTypes, event.Type)
			if event.Type == "tool.started" {
				Expect(event.ToolName).NotTo(BeNil())
				toolNames = append(toolNames, *event.ToolName)
			}
		}
		Expect(eventTypes).To(ContainElements(
			"session.ready", "execution.started", "tool.started", "tool.completed", "execution.finished",
		))
		Expect(eventTypes[0]).To(Equal("session.ready"))
		Expect(eventTypes[len(eventTypes)-1]).To(Equal("execution.finished"))
		Expect(toolNames).To(Equal([]string{"write", "submission_submit_response"}))

		By("checking tool inputs and results in the audit stream")
		var previousAuditID int64
		for _, record := range audits {
			Expect(record.RunId).To(Equal("streams"))
			Expect(record.RunAttempt).To(BeNumerically("==", 1))
			Expect(record.Sequence).To(BeNumerically(">", previousAuditID))
			previousAuditID = record.Sequence
			Expect(record.Payload.Text).NotTo(BeEmpty())
		}
		Expect(audits).To(HaveLen(4))
		Expect(audits[0].Type).To(Equal("tool.input"))
		Expect(audits[0].ToolName).To(Equal("write"))
		Expect(audits[0].Payload.Text).To(ContainSubstring("/workspace/artifacts/report.md"))
		Expect(audits[1].Type).To(Equal("tool.output"))
		Expect(audits[1].ToolName).To(Equal("write"))
		Expect(audits[2].Type).To(Equal("tool.input"))
		Expect(audits[2].ToolName).To(Equal("submission_submit_response"))
		Expect(audits[3].Type).To(Equal("tool.output"))
		Expect(audits[3].ToolName).To(Equal("submission_submit_response"))
		Expect(audits[3].Payload.Text).To(ContainSubstring("Response accepted."))

		By("reconnecting the event stream after its second record")
		replayEvents, err := supervisor.client.StreamEvents(ctx, "streams", events[1].Sequence)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(replayEvents.Close)
		Expect(collectStream(replayEvents)).To(Equal(events[2:]))

		By("reconnecting the audit stream after its second record")
		replayAudit, err := supervisor.client.StreamAudit(ctx, "streams", audits[1].Sequence)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(replayAudit.Close)
		Expect(collectStream(replayAudit)).To(Equal(audits[2:]))

		By("checking that the run completed successfully")
		completed := waitForCompletedRun(ctx, supervisor, "streams")
		Expect(completed.Status.Phase).To(Equal("completed"))
		Expect(completed.Status.Failure).To(BeNil())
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
