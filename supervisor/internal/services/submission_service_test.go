package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/axernel-labs/axernel/supervisor/internal/models"
	"github.com/axernel-labs/axernel/supervisor/internal/services"
	"github.com/axernel-labs/axernel/supervisor/internal/stores"
	"github.com/axernel-labs/axernel/supervisor/internal/stores/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("submitting an agent outcome", func() {
	const runID = "run-1"
	var ctx context.Context
	var runStore *sqlite.Store
	var submissionStore *sqlite.RunSubmissionStore
	var service services.SubmissionService
	var directory string
	var run models.Run
	var result models.SubmissionCandidate

	BeforeEach(func() {
		ctx = context.Background()
		artifactRoot := GinkgoT().TempDir()
		directory = filepath.Join(artifactRoot, runID)
		Expect(os.Mkdir(directory, 0700)).To(Succeed())
		var err error
		runStore, err = sqlite.Open(ctx, filepath.Join(GinkgoT().TempDir(), "supervisor.sqlite"))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(runStore.Close)
		submissionStore = sqlite.NewRunSubmissionStore(runStore)
		service = services.NewSubmissionService(services.SubmissionServiceSpec{
			Runs: runStore, Submissions: submissionStore,
			Artifacts: artifactVerifier(artifactRoot),
		})
		run = models.Run{
			ID: runID, Status: models.RunStatus{RunAttempt: 1},
			Spec: models.RunSpec{
				Agent: models.AgentSpec{
					OutputSchema: json.RawMessage(
						`{"type":"object","properties":{"summary":{"type":"string"}},` +
							`"required":["summary"],"additionalProperties":false}`,
					),
				},
				Artifacts: []models.ArtifactRequirement{{Name: "report", FileName: "report.md", Required: true}},
			},
		}
		result = models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(`{"summary":"Done"}`)}}
	})

	JustBeforeEach(func() {
		_, _, err := runStore.Create(ctx, run)
		Expect(err).NotTo(HaveOccurred())
	})

	Context("with dynamic artifacts", func() {
		BeforeEach(func() {
			run.Spec.Artifacts = nil
			run.Spec.DynamicArtifacts = &models.DynamicArtifactPolicy{
				MinFiles: 1,
				MaxFiles: new(int32(5)),
			}
		})

		It("accepts a repaired submission and stores the relative path", func() {
			accepted, attempt, problems, err := service.Submit(ctx, runID, 1, result)
			Expect(err).NotTo(HaveOccurred())
			Expect(accepted).To(BeNil())
			Expect(attempt).To(Equal(1))
			Expect(problems).To(Equal([]string{"Expected at least 1 artifact files. Found 0."}))

			videos := filepath.Join(directory, "videos")
			Expect(os.Mkdir(videos, 0700)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(videos, "intro.mp4"), nil, 0600)).To(Succeed())

			accepted, attempt, problems, err = service.Submit(ctx, runID, 1, result)
			Expect(err).NotTo(HaveOccurred())
			Expect(problems).To(BeEmpty())
			Expect(attempt).To(Equal(2))
			Expect(accepted.Result.VerifiedArtifacts).To(Equal([]models.VerifiedArtifact{
				{Name: "videos/intro.mp4", FileName: "videos/intro.mp4"},
			}))

			saved, err := submissionStore.Get(ctx, runID, 1)
			Expect(err).NotTo(HaveOccurred())
			Expect(saved.Submission).To(Equal(*accepted))
		})

		It("returns the accepted file list on retry even if the directory changes", func() {
			file := filepath.Join(directory, "report.md")
			Expect(os.WriteFile(file, nil, 0600)).To(Succeed())

			original, _, problems, err := service.Submit(ctx, runID, 1, result)
			Expect(err).NotTo(HaveOccurred())
			Expect(problems).To(BeEmpty())
			Expect(os.Remove(file)).To(Succeed())

			repeated, attempt, problems, err := service.Submit(ctx, runID, 1, result)

			Expect(err).NotTo(HaveOccurred())
			Expect(problems).To(BeEmpty())
			Expect(attempt).To(Equal(1))
			Expect(repeated).To(Equal(original))
		})

		It("allows a question before any files exist", func() {
			question := &models.NeedsInputSubmission{
				Questions: []models.SubmissionQuestion{
					{ID: "topic", Prompt: "Which workflow?"},
				},
			}
			candidate := models.SubmissionCandidate{NeedsInput: question}

			accepted, _, problems, err := service.Submit(ctx, runID, 1, candidate)

			Expect(err).NotTo(HaveOccurred())
			Expect(problems).To(BeEmpty())
			Expect(accepted.NeedsInput).To(Equal(question))
		})
	})

	It("returns schema feedback without saving a rejection, then accepts a corrected result", func() {
		invalid := models.SubmissionCandidate{Result: &models.ResultCandidate{Value: json.RawMessage(`{"summary":42}`)}}
		accepted, attempt, problems, err := service.Submit(ctx, run.ID, 1, invalid)
		Expect(err).NotTo(HaveOccurred())
		Expect(accepted).To(BeNil())
		Expect(attempt).To(Equal(1))
		Expect(problems).To(HaveLen(1))
		Expect(problems[0]).To(ContainSubstring("summary"))
		saved, err := submissionStore.Get(ctx, run.ID, 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(BeNil())

		Expect(os.WriteFile(filepath.Join(directory, "report.md"), []byte("Report"), 0600)).To(Succeed())
		accepted, attempt, problems, err = service.Submit(ctx, run.ID, 1, result)
		Expect(err).NotTo(HaveOccurred())
		Expect(problems).To(BeEmpty())
		Expect(attempt).To(Equal(2))
		Expect(accepted.Result.Value).To(MatchJSON(`{"summary":"Done"}`))
		Expect(accepted.Result.VerifiedArtifacts).To(Equal([]models.VerifiedArtifact{{Name: "report", FileName: "report.md"}}))
		saved, err = submissionStore.Get(ctx, run.ID, 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.Submission).To(Equal(*accepted))
		storedRun, err := runStore.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(storedRun.Status.SubmissionAttempts).To(Equal(2))
	})

	It("returns artifact feedback and accepts after the missing file is written", func() {
		accepted, attempt, problems, err := service.Submit(ctx, run.ID, 1, result)
		Expect(err).NotTo(HaveOccurred())
		Expect(accepted).To(BeNil())
		Expect(attempt).To(Equal(1))
		Expect(problems).To(Equal([]string{`Required artifact "report" is missing at "report.md".`}))
		saved, err := submissionStore.Get(ctx, run.ID, 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(BeNil())
		Expect(os.WriteFile(filepath.Join(directory, "report.md"), nil, 0600)).To(Succeed())
		accepted, attempt, problems, err = service.Submit(ctx, run.ID, 1, result)
		Expect(err).NotTo(HaveOccurred())
		Expect(problems).To(BeEmpty())
		Expect(attempt).To(Equal(2))
		Expect(accepted.Result).NotTo(BeNil())
	})

	DescribeTable("accepts an alternative outcome without checking artifact files",
		func(candidate models.SubmissionCandidate, expected models.AcceptedSubmission) {
			// This verifier would fail if invoked because its root is a regular file.
			path := filepath.Join(directory, "not-a-directory")
			Expect(os.WriteFile(path, nil, 0600)).To(Succeed())
			service = services.NewSubmissionService(services.SubmissionServiceSpec{
				Runs: runStore, Submissions: submissionStore, Artifacts: artifactVerifier(path),
			})
			accepted, attempt, problems, err := service.Submit(ctx, run.ID, 1, candidate)
			Expect(err).NotTo(HaveOccurred())
			Expect(problems).To(BeEmpty())
			Expect(attempt).To(Equal(1))
			Expect(accepted).To(Equal(&expected))
			saved, err := submissionStore.Get(ctx, run.ID, 1)
			Expect(err).NotTo(HaveOccurred())
			Expect(saved.Submission).To(Equal(expected))
		},
		Entry(
			"needs input",
			models.SubmissionCandidate{
				NeedsInput: &models.NeedsInputSubmission{
					Questions: []models.SubmissionQuestion{{ID: "repo", Prompt: "Which repository?"}},
				},
			},
			models.AcceptedSubmission{
				NeedsInput: &models.NeedsInputSubmission{
					Questions: []models.SubmissionQuestion{{ID: "repo", Prompt: "Which repository?"}},
				},
			},
		),
		Entry("unable to complete",
			models.SubmissionCandidate{UnableToComplete: &models.UnableToCompleteSubmission{Reason: "Resource unavailable"}},
			models.AcceptedSubmission{UnableToComplete: &models.UnableToCompleteSubmission{Reason: "Resource unavailable"}},
		),
	)

	It("rejects a late candidate without validation, counting, or persistence", func() {
		runs := services.NewRunService(services.RunServiceSpec{Runs: runStore})
		Expect(
			runs.RecordCompletedWithFailure(
				ctx,
				run.ID,
				1,
				models.RunFailure{Code: models.RunFailureDeadlineExceeded, Message: "Deadline exceeded."},
			),
		).To(Succeed())
		Expect(runStore.IncrementSubmissionAttempts(ctx, run.ID)).To(Succeed())
		before, err := runStore.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		// The required report is missing; completion must reject before artifact validation.
		accepted, attempt, problems, err := service.Submit(ctx, run.ID, 1, result)
		Expect(err).To(MatchError(services.ErrRunCompleted))
		Expect(accepted).To(BeNil())
		Expect(attempt).To(Equal(1))
		Expect(problems).To(BeEmpty())
		after, err := runStore.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(after.Status).To(Equal(before.Status))
		saved, err := submissionStore.Get(ctx, run.ID, 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(BeNil())
	})

	It("returns the accepted outcome on a repeat request after completion", func() {
		Expect(os.WriteFile(filepath.Join(directory, "report.md"), nil, 0600)).To(Succeed())
		original, _, _, err := service.Submit(ctx, run.ID, 1, result)
		Expect(err).NotTo(HaveOccurred())
		runs := services.NewRunService(services.RunServiceSpec{Runs: runStore})
		Expect(runs.RecordProcessingCompleted(ctx, run.ID, 1)).To(Succeed())
		Expect(os.Remove(filepath.Join(directory, "report.md"))).To(Succeed())
		accepted, attempt, problems, err := service.Submit(ctx, run.ID, 1, result)
		Expect(err).NotTo(HaveOccurred())
		Expect(accepted).To(Equal(original))
		Expect(attempt).To(Equal(1))
		Expect(problems).To(BeEmpty())
		stored, err := runStore.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(stored.Status.SubmissionAttempts).To(Equal(1))
	})

	It("ignores an earlier attempt's completion when accepting a current candidate", func() {
		runs := services.NewRunService(services.RunServiceSpec{Runs: runStore})
		Expect(runs.RecordProcessingCompleted(ctx, run.ID, 1)).To(Succeed())
		Expect(runStore.IncrementRunAttempt(ctx, run.ID)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(directory, "report.md"), nil, 0600)).To(Succeed())
		accepted, attempt, problems, err := service.Submit(ctx, run.ID, 2, result)
		Expect(err).NotTo(HaveOccurred())
		Expect(accepted).NotTo(BeNil())
		Expect(attempt).To(Equal(1))
		Expect(problems).To(BeEmpty())
	})

	It("rejects an earlier runner attempt without consuming a submission attempt", func() {
		accepted, _, _, err := service.Submit(ctx, run.ID, 0, result)
		Expect(errors.Is(err, services.ErrRunAttemptMismatch)).To(BeTrue())
		Expect(accepted).To(BeNil())
		stored, err := runStore.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(stored.Status.SubmissionAttempts).To(BeZero())
	})

	It("does not increment or accept after the submission limit", func() {
		for range services.MaxSubmissionAttempts {
			Expect(runStore.IncrementSubmissionAttempts(ctx, run.ID)).To(Succeed())
		}
		accepted, attempt, problems, err := service.Submit(ctx, run.ID, 1, result)
		Expect(err).NotTo(HaveOccurred())
		Expect(accepted).To(BeNil())
		Expect(attempt).To(Equal(services.MaxSubmissionAttempts))
		Expect(problems).To(Equal([]string{"Submission attempt limit reached."}))
		stored, err := runStore.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(stored.Status.SubmissionAttempts).To(Equal(services.MaxSubmissionAttempts))
		saved, err := submissionStore.Get(ctx, run.ID, 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(BeNil())
	})

	It("accepts the last allowed candidate and returns that outcome on repeated requests", func() {
		for range services.MaxSubmissionAttempts - 1 {
			Expect(runStore.IncrementSubmissionAttempts(ctx, run.ID)).To(Succeed())
		}
		Expect(os.WriteFile(filepath.Join(directory, "report.md"), nil, 0600)).To(Succeed())
		accepted, attempt, problems, err := service.Submit(ctx, run.ID, 1, result)
		Expect(err).NotTo(HaveOccurred())
		Expect(problems).To(BeEmpty())
		Expect(attempt).To(Equal(services.MaxSubmissionAttempts))
		original, err := submissionStore.Get(ctx, run.ID, 1)
		Expect(err).NotTo(HaveOccurred())
		// Existing acceptance wins: the new payload is neither validated nor stored.
		repeated, attempt, problems, err := service.Submit(ctx, run.ID, 1, models.SubmissionCandidate{})
		Expect(err).NotTo(HaveOccurred())
		Expect(problems).To(BeEmpty())
		Expect(repeated).To(Equal(accepted))
		Expect(attempt).To(Equal(services.MaxSubmissionAttempts))
		saved, err := submissionStore.Get(ctx, run.ID, 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved.ID).To(Equal(original.ID))
		stored, err := runStore.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(stored.Status.SubmissionAttempts).To(Equal(services.MaxSubmissionAttempts))
	})

	It("returns invalid configured schemas as errors without consuming an attempt", func() {
		run.ID = "invalid-schema"
		run.Spec.Agent.OutputSchema = json.RawMessage(`{"type":42}`)
		_, _, err := runStore.Create(ctx, run)
		Expect(err).NotTo(HaveOccurred())
		accepted, attempt, problems, err := service.Submit(ctx, run.ID, 1, result)
		Expect(err).To(MatchError(ContainSubstring("prepare submission validation")))
		Expect(accepted).To(BeNil())
		Expect(problems).To(BeEmpty())
		Expect(attempt).To(BeZero())
		stored, err := runStore.Get(ctx, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(stored.Status.SubmissionAttempts).To(BeZero())
	})

	It("preserves artifact inspection errors and counts the attempted submission", func() {
		path := filepath.Join(directory, "not-a-directory")
		Expect(os.WriteFile(path, nil, 0600)).To(Succeed())
		service = services.NewSubmissionService(services.SubmissionServiceSpec{
			Runs: runStore, Submissions: submissionStore, Artifacts: artifactVerifier(path),
		})
		accepted, attempt, problems, err := service.Submit(ctx, run.ID, 1, result)
		Expect(err).To(MatchError(ContainSubstring("validate submission for run run-1")))
		Expect(accepted).To(BeNil())
		Expect(problems).To(BeEmpty())
		Expect(attempt).To(Equal(1))
		saved, err := submissionStore.Get(ctx, run.ID, 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(saved).To(BeNil())
	})

	It("preserves the not-found error for an unknown run", func() {
		_, _, _, err := service.Submit(ctx, "missing", 1, result)
		Expect(errors.Is(err, stores.ErrNotFound)).To(BeTrue())
	})
})
