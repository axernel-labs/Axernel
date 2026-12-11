package runnerprocess

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/Stackdome/Axernel-Strands/pkg/logger"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/artifacts"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/config"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/models"
	"github.com/Stackdome/Axernel-Strands/supervisor/internal/strandsrequest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type processObserverFunc func(context.Context, string, int, Process) ProcessObservation

type skillResolverFunc func(context.Context, []models.SkillSource, bool) ([]string, error)

type attachmentValidatorFunc func(context.Context, []models.PreparedAttachment) error

func (f attachmentValidatorFunc) Validate(ctx context.Context, attachments []models.PreparedAttachment) error {
	return f(ctx, attachments)
}

func (f skillResolverFunc) Resolve(ctx context.Context, sources []models.SkillSource, resuming bool) ([]string, error) {
	return f(ctx, sources, resuming)
}

func (f processObserverFunc) Observe(ctx context.Context, runID string, runAttempt int, process Process) ProcessObservation {
	return f(ctx, runID, runAttempt, process)
}

type capturedProcess struct {
	runID         string
	attempt       int
	request       []byte
	audit         []byte
	err           error
	observerError error
}

var _ = Describe("managing runner processes", func() {
	var manager *Manager
	var run models.Run
	var credentials map[string]string
	var captured chan capturedProcess
	var enqueued chan State
	var release func()
	var cancelSupervisor context.CancelFunc
	var script string
	ctx := context.Background()

	BeforeEach(func() {
		if runtime.GOOS != "linux" || os.Geteuid() != 0 {
			Skip("requires the Linux sandbox image running as root with the runner account")
		}
		directory, err := os.MkdirTemp("", "runner-manager-")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(os.RemoveAll(directory)).To(Succeed()) })
		Expect(os.Chown(directory, 10001, 10001)).To(Succeed())
		Expect(os.Chmod(directory, 0755)).To(Succeed())
		script = filepath.Join(directory, "runner")
		Expect(
			os.WriteFile(
				script,
				[]byte(
					"#!/bin/sh\nIFS= read -r request\nprintf '%s\\n' \"$request\"\nprintf '%s' \"$AXERNEL_MODEL_API_KEY\" >&3\n",
				),
				0755,
			),
		).To(Succeed())
		run = models.Run{
			ID: "run-1", Status: models.RunStatus{RunAttempt: 1},
			Spec: models.RunSpec{
				Input: models.RunInput{Data: json.RawMessage(`{"task":"write a note"}`)},
				Agent: models.AgentSpec{OutputSchema: json.RawMessage(`{"type":"object"}`)},
				Model: models.ModelSpec{CredentialRef: "model-key"},
			},
		}
		credentials = map[string]string{"model-key": "test-secret"}
		captured = make(chan capturedProcess, 2)
		enqueued = make(chan State, 2)
		released := make(chan struct{})
		release = sync.OnceFunc(func() { close(released) })
		supervisorCtx, cancel := context.WithCancel(ctx)
		cancelSupervisor = cancel
		DeferCleanup(func() { cancelSupervisor(); release() })
		manager = NewManager(supervisorCtx, ManagerSpec{
			Attachments: attachmentValidatorFunc(func(context.Context, []models.PreparedAttachment) error {
				return nil
			}),
			Skills: skillResolverFunc(func(context.Context, []models.SkillSource, bool) ([]string, error) {
				return nil, nil
			}),
			ArtifactDirectories: artifacts.NewRunDirectories(artifacts.RunDirectoriesSpec{
				Root: directory, OwnerUID: os.Getuid(), OwnerGID: os.Getgid(),
			}),
			RunnerConfig: config.RunnerConfig{
				RunnerExecutable:  script,
				WorkingDirectory:  directory,
				SessionDirectory:  directory,
				ArtifactDirectory: directory,
			},
			Diagnostics: io.Discard,
			Logger:      logger.NewLoggerWithWriter(io.Discard),
			Observer: processObserverFunc(
				func(observerCtx context.Context, runID string, attempt int, process Process) ProcessObservation {
					request, stdoutErr := io.ReadAll(process.Stdout())
					audit, auditErr := io.ReadAll(process.Audit())
					err := errors.Join(stdoutErr, auditErr, process.Wait())
					captured <- capturedProcess{runID, attempt, request, audit, err, observerCtx.Err()}
					<-released
					return ProcessObservation{ExitError: err}
				},
			),
			EnqueueRun: func(runID string) error {
				state, err := manager.Inspect(ctx, runID, 1)
				enqueued <- state
				return err
			},
		})
	})

	It("reports an unknown run as absent", func() {
		state, err := manager.Inspect(ctx, run.ID, run.Status.RunAttempt)
		Expect(err).NotTo(HaveOccurred())
		Expect(state).To(Equal(State{Phase: PhaseAbsent}))
	})

	It("validates attachments before launching their metadata", func() {
		run.Spec.Input.Attachments = []models.PreparedAttachment{
			{Name: "design", Path: "/workspace/design.md", MediaType: "text/markdown"},
		}
		validated := false
		manager.attachments = attachmentValidatorFunc(
			func(receivedCtx context.Context, received []models.PreparedAttachment) error {
				Expect(receivedCtx).To(Equal(ctx))
				Expect(received).To(Equal(run.Spec.Input.Attachments))
				validated = true
				return nil
			},
		)
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		Expect(validated).To(BeTrue())
		var capture capturedProcess
		Eventually(captured).Should(Receive(&capture))
		Expect(capture.err).NotTo(HaveOccurred())
		var request struct {
			Input struct {
				Attachments []models.PreparedAttachment `json:"runAttachments"`
			} `json:"input"`
		}
		Expect(json.Unmarshal(capture.request, &request)).To(Succeed())
		Expect(request.Input.Attachments).To(Equal(run.Spec.Input.Attachments))
		release()
		Eventually(enqueued).Should(Receive())
	})

	It("does not resolve skills or launch when attachment validation fails", func() {
		validationError := errors.New("attachment is missing")
		manager.attachments = attachmentValidatorFunc(func(context.Context, []models.PreparedAttachment) error {
			return validationError
		})
		manager.skills = skillResolverFunc(func(context.Context, []models.SkillSource, bool) ([]string, error) {
			Fail("skills must not be resolved after attachment validation fails")
			return nil, nil
		})
		err := manager.Start(ctx, run, credentials, strandsrequest.Session{})
		Expect(errors.Is(err, validationError)).To(BeTrue())
		Expect(err).To(MatchError(ContainSubstring("validate attachments for run run-1")))
		state, err := manager.Inspect(ctx, run.ID, run.Status.RunAttempt)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Phase).To(Equal(PhaseAbsent))
	})

	DescribeTable("passes resolved skills into the runner request", func(resuming bool) {
		run.Spec.Agent.Skills = []models.SkillSource{{Archive: &models.SkillArchive{Path: "/axernel/skill-bundles/review.zip"}}}
		installed := []string{filepath.Join(filepath.Dir(script), ".axernel", "skills", "review")}
		manager.skills = skillResolverFunc(
			func(receivedCtx context.Context, sources []models.SkillSource, receivedResuming bool) ([]string, error) {
				Expect(receivedCtx).To(Equal(ctx))
				Expect(sources).To(Equal(run.Spec.Agent.Skills))
				Expect(receivedResuming).To(Equal(resuming))
				return installed, nil
			},
		)
		session := strandsrequest.Session{}
		if resuming {
			sessionID := "saved-session"
			session.ID = &sessionID
		}
		Expect(manager.Start(ctx, run, credentials, session)).To(Succeed())
		var capture capturedProcess
		Eventually(captured).Should(Receive(&capture))
		Expect(capture.err).NotTo(HaveOccurred())
		var request struct {
			Configuration struct {
				Skills []string `json:"skills"`
			} `json:"configuration"`
		}
		Expect(json.Unmarshal(capture.request, &request)).To(Succeed())
		Expect(request.Configuration.Skills).To(Equal(installed))
		release()
		Eventually(enqueued).Should(Receive())
	}, Entry("fresh session", false), Entry("resumed session", true))

	It("does not launch when skill resolution fails", func() {
		resolutionError := errors.New("skills unavailable")
		manager.skills = skillResolverFunc(func(context.Context, []models.SkillSource, bool) ([]string, error) {
			return nil, resolutionError
		})
		Expect(
			manager.Start(ctx, run, credentials, strandsrequest.Session{}),
		).To(MatchError(ContainSubstring("resolve skills for run run-1")))
		state, err := manager.Inspect(ctx, run.ID, run.Status.RunAttempt)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Phase).To(Equal(PhaseAbsent))
		Expect(captured).NotTo(Receive())
	})

	It("launches the prepared request and records exit before enqueueing", func() {
		sessionID := "saved-session"
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{
			ID: &sessionID, ResumeInterrupted: true,
		})).To(Succeed())
		var capture capturedProcess
		Eventually(captured).Should(Receive(&capture))
		Expect(capture.runID).To(Equal(run.ID))
		Expect(capture.attempt).To(Equal(1))
		Expect(capture.err).NotTo(HaveOccurred())
		Expect(string(capture.audit)).To(Equal("test-secret"))
		var request struct {
			RunID             string `json:"runId"`
			SessionID         string `json:"sessionId"`
			ResumeInterrupted bool   `json:"resumeInterrupted"`
			RunAttempt        int    `json:"runAttempt"`
		}
		Expect(json.Unmarshal(capture.request, &request)).To(Succeed())
		Expect(request.RunID).To(Equal(run.ID))
		Expect(request.SessionID).To(Equal(sessionID))
		Expect(request.ResumeInterrupted).To(BeTrue())
		Expect(request.RunAttempt).To(Equal(1))
		Expect(string(capture.request)).NotTo(ContainSubstring("test-secret"))
		state, err := manager.Inspect(ctx, run.ID, run.Status.RunAttempt)
		Expect(err).NotTo(HaveOccurred())
		Expect(state).To(Equal(State{RunAttempt: 1, Phase: PhaseRunning}))
		release()
		Eventually(enqueued).Should(Receive(&state))
		Expect(state).To(Equal(State{RunAttempt: 1, Phase: PhaseExited}))
	})

	It("launches only one process for concurrent starts of the same run", func() {
		results := make(chan error, 2)
		var starts sync.WaitGroup
		for range 2 {
			starts.Go(func() { results <- manager.Start(ctx, run, credentials, strandsrequest.Session{}) })
		}
		starts.Wait()
		first, second := <-results, <-results
		if first == nil {
			Expect(second).To(MatchError(ContainSubstring("already running")))
		} else {
			Expect(first).To(MatchError(ContainSubstring("already running")))
			Expect(second).To(Succeed())
		}
		release()
		Eventually(enqueued).Should(Receive())
	})

	It("records an exit error when setpriv cannot execute the runner", func() {
		manager.runnerConfig.RunnerExecutable = filepath.Join(filepath.Dir(script), "missing-runner")
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		var capture capturedProcess
		Eventually(captured).Should(Receive(&capture))
		Expect(capture.err).To(HaveOccurred())
		release()
		var state State
		Eventually(enqueued).Should(Receive(&state))
		Expect(state.Phase).To(Equal(PhaseExited))
		Expect(state.Observation.ExitError).To(HaveOccurred())
	})

	It("uses the supervisor lifetime rather than the reconciliation lifetime", func() {
		marker := filepath.Join(filepath.Dir(script), "started")
		Expect(
			os.WriteFile(script, []byte("#!/bin/sh\nIFS= read -r request\ntouch '"+marker+"'\nexec /bin/sleep 30\n"), 0755),
		).To(Succeed())
		reconcileCtx, cancelReconcile := context.WithCancel(ctx)
		defer cancelReconcile()
		Expect(manager.Start(reconcileCtx, run, credentials, strandsrequest.Session{})).To(Succeed())
		Eventually(func() bool { _, err := os.Stat(marker); return err == nil }).Should(BeTrue())
		cancelReconcile()
		Consistently(captured, 100*time.Millisecond).ShouldNot(Receive())
		cancelSupervisor()
		var capture capturedProcess
		Eventually(captured).Should(Receive(&capture))
		Expect(capture.err).To(HaveOccurred())
		release()
		Eventually(enqueued).Should(Receive())
	})

	It("does nothing when stopping an absent process", func() {
		Expect(manager.Stop(ctx, run.ID)).To(Succeed())
		Expect(enqueued).NotTo(Receive())
	})

	It("stops a live child and lets observation finish before reporting exit", func() {
		Expect(os.WriteFile(script, []byte("#!/bin/sh\nexec /bin/sleep 30\n"), 0755)).To(Succeed())
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		Expect(manager.Stop(ctx, run.ID)).To(Succeed())

		var capture capturedProcess
		Eventually(captured).Should(Receive(&capture))
		Expect(capture.err).To(HaveOccurred())
		// The process has been reaped, but the observer has not returned yet.
		Expect(manager.Stop(ctx, run.ID)).To(Succeed())
		state, err := manager.Inspect(ctx, run.ID, run.Status.RunAttempt)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Phase).To(Equal(PhaseRunning))
		Expect(enqueued).NotTo(Receive())

		release()
		Eventually(enqueued).Should(Receive(&state))
		Expect(state.Phase).To(Equal(PhaseExited))
		Expect(state.Observation.ExitError).To(HaveOccurred())
		Expect(manager.Stop(ctx, run.ID)).To(Succeed())
		Expect(enqueued).NotTo(Receive())
	})

	It("honors a cancelled stop context without terminating the child", func() {
		Expect(os.WriteFile(script, []byte("#!/bin/sh\nexec /bin/sleep 30\n"), 0755)).To(Succeed())
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		stopCtx, cancel := context.WithCancel(ctx)
		cancel()
		Expect(manager.Stop(stopCtx, run.ID)).To(MatchError(context.Canceled))
		Consistently(captured, 100*time.Millisecond).ShouldNot(Receive())
		Expect(manager.Stop(ctx, run.ID)).To(Succeed())
		release()
		Eventually(enqueued).Should(Receive())
	})

	It("shuts down an empty manager and rejects later starts", func() {
		Expect(manager.Shutdown(ctx)).To(Succeed())
		Expect(manager.Shutdown(ctx)).To(Succeed())
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(MatchError(ContainSubstring("shutting down")))
	})

	It("terminates all runners and waits for their observers", func() {
		Expect(os.WriteFile(script, []byte("#!/bin/sh\nexec /bin/sleep 30\n"), 0755)).To(Succeed())
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		second := run
		second.ID = "run-2"
		Expect(manager.Start(ctx, second, credentials, strandsrequest.Session{})).To(Succeed())
		shutdown := make(chan error, 1)
		go func() { shutdown <- manager.Shutdown(ctx) }()
		for range 2 {
			var capture capturedProcess
			Eventually(captured).Should(Receive(&capture))
			Expect(capture.err).To(HaveOccurred())
		}
		Consistently(shutdown, 100*time.Millisecond).ShouldNot(Receive())
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(MatchError(ContainSubstring("shutting down")))
		release()
		Eventually(shutdown).Should(Receive(BeNil()))
		for _, runID := range []string{run.ID, second.ID} {
			state, err := manager.Inspect(ctx, runID, 1)
			Expect(err).NotTo(HaveOccurred())
			Expect(state.Phase).To(Equal(PhaseExited))
		}
		Expect(manager.Shutdown(ctx)).To(Succeed())
	})

	It("cancels observation with the supervisor", func() {
		Expect(os.WriteFile(script, []byte("#!/bin/sh\nexec /bin/sleep 30\n"), 0755)).To(Succeed())
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		cancelSupervisor()
		var capture capturedProcess
		Eventually(captured).Should(Receive(&capture))
		Expect(capture.err).To(HaveOccurred())
		Expect(capture.observerError).To(MatchError(context.Canceled))
		release()
		Expect(manager.Shutdown(ctx)).To(Succeed())
	})

	It("returns a deadline error if observation has not finished", func() {
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		Eventually(captured).Should(Receive())
		shutdownCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		defer cancel()
		Expect(manager.Shutdown(shutdownCtx)).To(MatchError(context.DeadlineExceeded))
		state, err := manager.Inspect(ctx, run.ID, run.Status.RunAttempt)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Phase).To(Equal(PhaseRunning))
		release()
		Expect(manager.Shutdown(ctx)).To(Succeed())
	})

	It("reports an older exited attempt as absent without losing its observation", func() {
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		release()
		Eventually(enqueued).Should(Receive())

		next, err := manager.Inspect(ctx, run.ID, 2)
		Expect(err).NotTo(HaveOccurred())
		Expect(next.Phase).To(Equal(PhaseAbsent))
		previous, err := manager.Inspect(ctx, run.ID, 1)
		Expect(err).NotTo(HaveOccurred())
		Expect(previous.Phase).To(Equal(PhaseExited))
		Expect(previous.RunAttempt).To(Equal(1))
	})

	It("keeps an older running process visible to prevent duplicate launches", func() {
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		state, err := manager.Inspect(ctx, run.ID, 2)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.Phase).To(Equal(PhaseRunning))
		Expect(state.RunAttempt).To(Equal(1))
		run.Status.RunAttempt = 2
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(MatchError(ContainSubstring("already running")))
	})

	It("allows a replacement and ignores an earlier attempt's exit", func() {
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		release()
		Eventually(enqueued).Should(Receive())
		run.Status.RunAttempt = 2
		Expect(manager.Start(ctx, run, credentials, strandsrequest.Session{})).To(Succeed())
		Eventually(enqueued).Should(Receive())
		manager.recordExited(run.ID, 1, ProcessObservation{ExitError: errors.New("old exit")})
		state, err := manager.Inspect(ctx, run.ID, run.Status.RunAttempt)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.RunAttempt).To(Equal(2))
		Expect(state.Phase).To(Equal(PhaseExited))
		Expect(state.Observation.ExitError).NotTo(HaveOccurred())
	})
})
