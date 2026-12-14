package runworker_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/pkg/worker/workermanager"
	"github.com/axernel-labs/axernel/supervisor/internal/artifacts"
	"github.com/axernel-labs/axernel/supervisor/internal/attachments"
	"github.com/axernel-labs/axernel/supervisor/internal/config"
	"github.com/axernel-labs/axernel/supervisor/internal/models"
	"github.com/axernel-labs/axernel/supervisor/internal/runnerprocess"
	"github.com/axernel-labs/axernel/supervisor/internal/runoutcome"
	"github.com/axernel-labs/axernel/supervisor/internal/services"
	"github.com/axernel-labs/axernel/supervisor/internal/skills"
	"github.com/axernel-labs/axernel/supervisor/internal/stores/sqlite"
	runworker "github.com/axernel-labs/axernel/supervisor/internal/worker"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("running an assignment through the supervisor components", func() {
	It("launches, persists streams, reconciles startup, and finalizes after exit", func() {
		if runtime.GOOS != "linux" || os.Geteuid() != 0 {
			Skip("requires the Linux sandbox image running as root with the runner account")
		}
		ctx := context.Background()
		directory, err := os.MkdirTemp("", "run-integration-")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(os.RemoveAll(directory)).To(Succeed()) })
		Expect(os.Chown(directory, 10001, 10001)).To(Succeed())
		Expect(os.Chmod(directory, 0755)).To(Succeed())
		databasePath := filepath.Join(directory, "supervisor.sqlite")
		store, err := sqlite.Open(ctx, databasePath)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		database, err := sql.Open("sqlite", databasePath)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(database.Close)

		script, err := os.ReadFile("testdata/runner.sh")
		Expect(err).NotTo(HaveOccurred())
		executable := filepath.Join(directory, "runner")
		Expect(os.WriteFile(executable, script, 0755)).To(Succeed())
		requestFile := filepath.Join(directory, "request.json")
		finishFile := filepath.Join(directory, "finish")

		log := logger.NewLoggerWithWriter(GinkgoWriter)
		queue := workermanager.NewWorkerManager(workermanager.WorkerManagerSpec{
			MaxConcurrentReconciles: 1, Logger: log,
		})
		service := services.NewRunService(
			services.RunServiceSpec{Runs: store, Submissions: sqlite.NewRunSubmissionStore(store), Queue: queue},
		)
		events := sqlite.NewRunEventStore(store)
		audit := sqlite.NewRunAuditStore(store)
		supervisorCtx, cancelSupervisor := context.WithCancel(ctx)
		exitEnqueued := make(chan error, 1)
		artifactDirectories := artifacts.NewRunDirectories(artifacts.RunDirectoriesSpec{
			Root: directory, OwnerUID: 10001, OwnerGID: 10001,
		})
		processes := runnerprocess.NewManager(supervisorCtx, runnerprocess.ManagerSpec{
			Executables: map[models.AgentRunner]string{models.AgentRunnerPi: executable},
			Attachments: attachments.NewFilesystemValidator(directory),
			Skills: skills.NewResolver(skills.PrepareSpec{
				HTTPClient: http.DefaultClient,
				Installation: skills.InstallSpec{
					InstallationDirectory: filepath.Join(directory, ".axernel", "skills"),
					OwnerUID:              10001, OwnerGID: 10001,
				},
			}),
			ArtifactDirectories: artifactDirectories,
			RunnerConfig: config.RunnerConfig{
				SessionDirectory: directory, WorkingDirectory: directory, ArtifactDirectory: directory,
				SupervisorURL:   "http://127.0.0.1:8080",
				BaseEnvironment: map[string]string{"REQUEST_FILE": requestFile, "FINISH_FILE": finishFile},
			},
			Observer: runnerprocess.NewObserver(runnerprocess.ObserverSpec{
				Events: events, Audit: audit, Logger: log,
				OnEventSaved: func(_ context.Context, runID string, eventType models.RunnerEventType) error {
					switch eventType {
					case models.RunnerEventSessionReady, models.RunnerEventExecutionStarted:
						return queue.Enqueue(runworker.RunOperand{ID: runID})
					default:
						return nil
					}
				},
			}), Diagnostics: io.Discard, Logger: log,
			EnqueueRun: func(runID string) error {
				err := queue.Enqueue(runworker.RunOperand{ID: runID})
				exitEnqueued <- err
				return err
			},
		})
		submissions := sqlite.NewRunSubmissionStore(store)
		outcomes := runoutcome.NewEvaluator(runoutcome.EvaluatorSpec{
			Events: events, Submissions: submissions,
		})
		submissionService := services.NewSubmissionService(services.SubmissionServiceSpec{
			Runs: store, Submissions: submissions, Artifacts: artifacts.NewFilesystemVerifier(artifactDirectories),
		})
		w := runworker.NewRunWorker(runworker.RunWorkerSpec{
			RunsStore: store, Events: events, Service: service,
			Execution: processes, Outcomes: outcomes, Logger: log,
		})
		Expect(queue.RegisterWorker(w, runworker.RunOperand{})).To(Succeed())
		Expect(queue.Start()).To(Succeed())
		// Stop the worker before closing its store, including on assertion failures.
		DeferCleanup(func() {
			cancelSupervisor()
			queue.Stop()
			Eventually(func() runnerprocess.Phase {
				state, _ := processes.Inspect(ctx, "integration-run", 1)
				return state.Phase
			}, 5*time.Second).ShouldNot(Equal(runnerprocess.PhaseRunning))
		})

		By("assigning the run through the real service and queue")
		_, created, err := service.Assign(ctx, "integration-run", models.RunAssignment{
			Spec: models.RunSpec{
				Input: models.RunInput{Data: json.RawMessage(`{"task":"write a note"}`)},
				Agent: models.AgentSpec{
					Runner:       models.AgentRunnerPi,
					OutputSchema: json.RawMessage(`{"type":"object"}`),
				},
				Model:  models.ModelSpec{CredentialRef: "model-key"},
				Limits: models.RunLimits{MaxSteps: 20, DeadlineAt: time.Now().Add(time.Minute)},
			},
			Credentials: map[string]string{"model-key": "fixture-secret"},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(created).To(BeTrue())

		By("waiting for the observer to persist startup events")
		Eventually(func(g Gomega) {
			event, err := events.FirstExecutionStartedEvent(ctx, "integration-run", 1)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(event).NotTo(BeNil())
		}, 5*time.Second).Should(Succeed())
		requestBytes, err := os.ReadFile(requestFile)
		Expect(err).NotTo(HaveOccurred())
		var request struct {
			RunID      string          `json:"runId"`
			RunAttempt int             `json:"runAttempt"`
			Input      models.RunInput `json:"input"`
		}
		Expect(json.Unmarshal(requestBytes, &request)).To(Succeed())
		Expect(request.RunID).To(Equal("integration-run"))
		Expect(request.RunAttempt).To(Equal(1))
		Expect(request.Input.Data).To(MatchJSON(`{"task":"write a note"}`))
		Expect(string(requestBytes)).NotTo(ContainSubstring("fixture-secret"))

		By("observing startup status updated through saved-event notifications")
		Eventually(func(g Gomega) {
			run, err := service.Get(ctx, "integration-run")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(run.Status.RunAttempt).To(Equal(1))
			g.Expect(run.Status.SessionID).To(HaveValue(Equal("session-1")))
			g.Expect(run.Status.IsConditionTrue(models.RunExecutionStartedCondition)).To(BeTrue())
			g.Expect(run.Status.StartedAt).To(HaveValue(BeTemporally("==", time.Date(2026, 9, 30, 8, 0, 1, 0, time.UTC))))
		}, 5*time.Second).Should(Succeed())

		By("accepting a result before the runner exits")
		accepted, _, problems, err := submissionService.Submit(ctx, "integration-run", 1, models.SubmissionCandidate{
			Result: &models.ResultCandidate{Value: json.RawMessage(`{"summary":"Done"}`)},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(problems).To(BeEmpty())
		Expect(accepted).NotTo(BeNil())

		By("letting process exit enqueue the final reconciliation")
		Expect(os.WriteFile(finishFile, nil, 0600)).To(Succeed())
		var enqueueErr error
		Eventually(exitEnqueued, 5*time.Second).Should(Receive(&enqueueErr))
		Expect(enqueueErr).NotTo(HaveOccurred())
		Eventually(func(g Gomega) {
			run, err := service.Get(ctx, "integration-run")
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(run.Status.RunAttempt).To(Equal(1))
			g.Expect(run.Status.IsConditionTrue(models.RunCompletedCondition)).To(BeTrue())
			g.Expect(run.Status.IsConditionTrue(models.RunFailedCondition)).To(BeFalse())
		}, 5*time.Second).Should(Succeed())
		unfinished, err := store.ListUnfinishedRunIDs(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(unfinished).To(BeEmpty())
		queue.Stop()

		By("checking that both streams were saved before finalization")
		var eventCount, auditCount int
		Expect(
			database.QueryRowContext(ctx, "SELECT count(*) FROM run_events WHERE run_id = ?", "integration-run").
				Scan(&eventCount),
		).To(Succeed())
		Expect(
			database.QueryRowContext(ctx, "SELECT count(*) FROM run_audit WHERE run_id = ?", "integration-run").Scan(&auditCount),
		).To(Succeed())
		Expect(eventCount).To(Equal(3))
		Expect(auditCount).To(Equal(1))
	})
})
