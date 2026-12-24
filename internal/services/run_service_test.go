package services

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/axernel-labs/axernel/internal/auth"
	"github.com/axernel-labs/axernel/internal/db"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/mocks"
	"github.com/axernel-labs/axernel/internal/models"
	mcpcredentialsvalidator "github.com/axernel-labs/axernel/internal/validator/mcpcredentials"
	runvalidator "github.com/axernel-labs/axernel/internal/validator/run"
	"github.com/axernel-labs/axernel/internal/worker/checkpointreaper"
	"github.com/axernel-labs/axernel/pkg/logger"
	"github.com/axernel-labs/axernel/pkg/worker"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
	"k8s.io/utils/ptr"
)

func TestRunService(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Run Service")
}

type runEnqueuerFunc func(worker.Operand) error

func (f runEnqueuerFunc) Enqueue(operand worker.Operand) error {
	return f(operand)
}

var _ = Describe("Run request hashing", func() {
	It("normalizes whitespace and nested object key order", func() {
		first := RunInput{
			Data: json.RawMessage(`{"task":"Review","options":{"depth":2,"format":"markdown"}}`),
		}
		second := RunInput{
			Data: json.RawMessage(`{
				"options": {"format": "markdown", "depth": 2},
				"task": "Review"
			}`),
		}

		firstHash, err := hashRunRequest(CreateRunInput{Input: first})
		Expect(err).NotTo(HaveOccurred())

		secondHash, err := hashRunRequest(CreateRunInput{Input: second})
		Expect(err).NotTo(HaveOccurred())

		Expect(secondHash).To(Equal(firstHash))

		digest, err := hex.DecodeString(firstHash)
		Expect(err).NotTo(HaveOccurred())
		Expect(digest).To(HaveLen(32))
	})

	DescribeTable("distinguishes meaningful task changes", func(first, second string) {
		firstHash, err := hashRunRequest(CreateRunInput{Input: RunInput{Data: json.RawMessage(first)}})
		Expect(err).NotTo(HaveOccurred())

		secondHash, err := hashRunRequest(CreateRunInput{Input: RunInput{Data: json.RawMessage(second)}})
		Expect(err).NotTo(HaveOccurred())

		Expect(secondHash).NotTo(Equal(firstHash))
	},
		Entry("task text", `{"task":"Review"}`, `{"task":"Run tests"}`),
		Entry("array order", `{"files":["a","b"]}`, `{"files":["b","a"]}`),
		Entry("large adjacent integers", `{"id":9007199254740992}`, `{"id":9007199254740993}`),
		Entry("number spelling remains significant", `{"depth":1}`, `{"depth":1.0}`),
	)

	DescribeTable("includes the reply target and answers", func(change func(*models.RunReply)) {
		original := replyForHashing()
		changed := replyForHashing()
		change(changed)

		firstHash, err := hashRunRequest(CreateRunInput{Input: RunInput{Reply: original}})
		Expect(err).NotTo(HaveOccurred())

		secondHash, err := hashRunRequest(CreateRunInput{Input: RunInput{Reply: changed}})
		Expect(err).NotTo(HaveOccurred())

		Expect(secondHash).NotTo(Equal(firstHash))
	},
		Entry("target run", func(reply *models.RunReply) {
			reply.ToRunID = "run-2"
		}),
		Entry("question ID", func(reply *models.RunReply) {
			reply.Answers[0].QuestionID = "branch"
		}),
		Entry("answer value", func(reply *models.RunReply) {
			reply.Answers[0].Value = "other/project"
		}),
	)

	It("returns the same hash for an identical reply", func() {
		firstHash, err := hashRunRequest(CreateRunInput{Input: RunInput{Reply: replyForHashing()}})
		Expect(err).NotTo(HaveOccurred())

		secondHash, err := hashRunRequest(CreateRunInput{Input: RunInput{Reply: replyForHashing()}})
		Expect(err).NotTo(HaveOccurred())

		Expect(secondHash).To(Equal(firstHash))
	})

	DescribeTable("includes the requested timeout in request identity", func(first, second *int32, same bool) {
		input := RunInput{Data: json.RawMessage(`{"task":"Review"}`)}

		firstHash, err := hashRunRequest(CreateRunInput{Input: input, TimeoutMinutes: first})
		Expect(err).NotTo(HaveOccurred())

		secondHash, err := hashRunRequest(CreateRunInput{Input: input, TimeoutMinutes: second})
		Expect(err).NotTo(HaveOccurred())

		Expect(firstHash == secondHash).To(Equal(same))
	},
		Entry("same explicit timeout", ptr.To[int32](10), ptr.To[int32](10), true),
		Entry("changed explicit timeout", ptr.To[int32](10), ptr.To[int32](20), false),
		Entry("omitted timeout", nil, nil, true),
		Entry("omitted versus explicit timeout", nil, ptr.To[int32](10), false),
	)

	It("excludes the idempotency key from the content hash", func() {
		input := CreateRunInput{
			IdempotencyKey: "key-1",
			Input:          RunInput{Data: json.RawMessage(`{"task":"Review"}`)},
		}

		firstHash, err := hashRunRequest(input)
		Expect(err).NotTo(HaveOccurred())

		input.IdempotencyKey = "key-2"
		secondHash, err := hashRunRequest(input)
		Expect(err).NotTo(HaveOccurred())

		Expect(secondHash).To(Equal(firstHash))
	})

	It("classifies malformed task JSON as invalid input", func() {
		hash, err := hashRunRequest(CreateRunInput{Input: RunInput{Data: json.RawMessage(`{"task":`)}})
		Expect(hash).To(BeEmpty())
		expectRunErrorCode(err, apperrors.CodeInvalidRequest)
	})
})

var _ = Describe("Run idempotency lookup", func() {
	var (
		ctx       context.Context
		runsStore *mocks.MockRunStore
		service   *runService
	)

	BeforeEach(func() {
		ctx = context.Background()
		runsStore = mocks.NewMockRunStore(gomock.NewController(GinkgoT()))
		service = &runService{runsStore: runsStore}
	})

	It("returns a matching run, even when it is still running", func() {
		existing := &models.Run{
			ID:             "run-1",
			SessionID:      "session-1",
			IdempotencyKey: "key-1",
			RequestHash:    "hash-1",
			Status:         models.RunStatus{Phase: models.RunRunning},
		}

		runsStore.EXPECT().GetByIdempotencyKey(ctx, "session-1", "key-1").Return(existing, nil)

		run, err := service.findMatchingRun(ctx, "session-1", "key-1", "hash-1")
		Expect(err).NotTo(HaveOccurred())
		Expect(run).To(BeIdenticalTo(existing))
	})

	It("leaves a new key available even when another key has identical input", func() {
		existing := &models.Run{
			ID:          "run-1",
			RequestHash: "same-input",
		}

		runsStore.EXPECT().GetByIdempotencyKey(ctx, "session-1", "key-1").Return(existing, nil)
		runsStore.EXPECT().
			GetByIdempotencyKey(ctx, "session-1", "key-2").
			Return(nil, apperrors.NotFound("Run not found."))

		run, err := service.findMatchingRun(ctx, "session-1", "key-1", "same-input")
		Expect(err).NotTo(HaveOccurred())
		Expect(run).To(BeIdenticalTo(existing))

		run, err = service.findMatchingRun(ctx, "session-1", "key-2", "same-input")
		Expect(err).NotTo(HaveOccurred())
		Expect(run).To(BeNil())
	})

	It("rejects reusing a key for different input", func() {
		existing := &models.Run{
			ID:          "run-1",
			RequestHash: "original",
		}

		runsStore.EXPECT().GetByIdempotencyKey(ctx, "session-1", "key-1").Return(existing, nil)

		run, err := service.findMatchingRun(ctx, "session-1", "key-1", "changed")
		Expect(run).To(BeNil())
		expectRunErrorCode(err, apperrors.CodeAlreadyExists)
	})

	DescribeTable("propagates lookup failures", func(storeError error) {
		runsStore.EXPECT().GetByIdempotencyKey(ctx, "session-1", "key-1").Return(nil, storeError)

		run, err := service.findMatchingRun(ctx, "session-1", "key-1", "hash-1")
		Expect(run).To(BeNil())
		Expect(errors.Is(err, storeError)).To(BeTrue())
	},
		Entry("database unavailable", errors.New("database unavailable")),
		Entry("context cancelled", context.Canceled),
	)
})

var _ = Describe("MCP credential validation", func() {
	It("rejects an authorization as soon as deletion starts", func() {
		controller := gomock.NewController(GinkgoT())
		connections := mocks.NewMockMCPConnectionStore(controller)
		authorizations := mocks.NewMockMCPAuthorizationStore(controller)
		validator := mcpcredentialsvalidator.NewMCPCredentialsValidator(mcpcredentialsvalidator.MCPCredentialsValidatorSpec{
			ConnectionsStore:    connections,
			AuthorizationsStore: authorizations,
		})
		ctx := context.Background()
		connections.EXPECT().Get(ctx, "connection-1").Return(&models.MCPConnection{
			ID:             "connection-1",
			Authentication: models.MCPAuthentication{Type: models.MCPAuthenticationHeaders},
		}, nil)
		authorizations.EXPECT().Get(ctx, "authorization-1").Return(&models.MCPAuthorization{
			ID:                "authorization-1",
			ProjectID:         "project-1",
			ConnectionID:      "connection-1",
			DeletionTimestamp: ptr.To(time.Now()),
		}, nil)

		err := validator.Validate(ctx, "project-1",
			[]models.AgentMCPConnection{{ConnectionID: "connection-1", ConnectionName: "linear"}},
			[]MCPCredentialsInput{{ConnectionName: "linear", AuthorizationID: ptr.To("authorization-1")}},
		)
		expectRunErrorCode(err, apperrors.CodeMCPAuthorizationDeleting)
	})
})

var _ = Describe("Run creation", func() {
	var (
		ctx           context.Context
		txCtx         context.Context
		permissions   *mocks.MockPermissionService
		sessionsStore *mocks.MockSessionStore
		runsStore     *mocks.MockRunStore
		versionsStore *mocks.MockAgentVersionStore
		service       RunService
		session       *models.Session
		version       *models.AgentVersion
		input         CreateRunInput
		commitError   error
	)

	BeforeEach(func() {
		controller := gomock.NewController(GinkgoT())
		ctx = context.Background()
		var cancel context.CancelFunc
		txCtx, cancel = context.WithCancel(ctx)
		DeferCleanup(cancel)
		var hooks *db.PostCommitHooks
		txCtx, hooks = db.CtxWithPostCommitHooks(txCtx)

		permissions = mocks.NewMockPermissionService(controller)
		sessionsStore = mocks.NewMockSessionStore(controller)
		runsStore = mocks.NewMockRunStore(controller)
		versionsStore = mocks.NewMockAgentVersionStore(controller)
		modelsStore := mocks.NewMockConfiguredModelStore(controller)
		modelsStore.EXPECT().Get(gomock.Any(), gomock.Any()).Return(&models.ConfiguredModel{
			ProviderID: "provider-1",
			Provider:   &models.ModelProvider{ID: "provider-1"},
		}, nil).AnyTimes()
		atomic := mocks.NewMockAtomicExecutor(controller)
		commitError = nil

		atomic.EXPECT().WithTransaction(ctx, gomock.Any()).DoAndReturn(
			func(_ context.Context, fn func(context.Context) error) error {
				if err := fn(txCtx); err != nil {
					return err
				}
				if commitError != nil {
					return commitError
				}
				hooks.Run()
				return nil
			},
		)

		service = NewRunService(RunServiceSpec{
			MCPCredentialsValidator: mcpcredentialsvalidator.NewMCPCredentialsValidator(
				mcpcredentialsvalidator.MCPCredentialsValidatorSpec{},
			),
			FileService:          NewFileService(FileServiceSpec{}),
			Logger:               logger.NewLogger(),
			Enqueuer:             runEnqueuerFunc(func(worker.Operand) error { return nil }),
			PermissionService:    permissions,
			RunStore:             runsStore,
			SessionStore:         sessionsStore,
			AgentVersionStore:    versionsStore,
			ConfiguredModelStore: modelsStore,
			Validator:            runvalidator.NewRunValidator(runvalidator.RunValidatorSpec{RunStore: runsStore}),
			AtomicExecutor:       atomic,
		})

		session = &models.Session{ID: "session-1", ProjectID: "project-1", AgentVersionID: "version-1"}
		version = &models.AgentVersion{
			ID: "version-1",
			Spec: models.AgentSpec{
				InputSchema: json.RawMessage(`{"type":"object","required":["task"]}`),
				Limits:      models.AgentLimits{TimeoutMinutes: 10},
			},
		}
		input = CreateRunInput{
			IdempotencyKey: "key-1",
			Input:          RunInput{Data: json.RawMessage(`{"task":"Review"}`)},
		}
	})

	expectSessionAccess := func() {
		GinkgoHelper()
		gomock.InOrder(
			sessionsStore.EXPECT().GetForUpdate(txCtx, session.ID).Return(session, nil),
			permissions.EXPECT().Check(
				txCtx, auth.ProjectScope(session.ProjectID), "", auth.RunCreate,
			).Return(nil),
		)
	}

	expectNewAdmission := func() {
		GinkgoHelper()
		expectSessionAccess()
		gomock.InOrder(
			runsStore.EXPECT().GetByIdempotencyKey(txCtx, session.ID, input.IdempotencyKey).
				Return(nil, apperrors.NotFound("Run not found.")),
			runsStore.EXPECT().HasUnfinishedRun(txCtx, session.ID).Return(false, nil),
		)
	}

	expectVersion := func() {
		GinkgoHelper()
		versionsStore.EXPECT().Get(txCtx, session.AgentVersionID).Return(version, nil)
	}

	expectNoPendingInputRequest := func() {
		GinkgoHelper()
		runsStore.EXPECT().ListLatestForSessions(txCtx, []string{session.ID}).Return(nil, nil)
	}

	DescribeTable("persists a pending run with the resolved timeout", func(override *int32, expected int32) {
		input.TimeoutMinutes = override
		expectNewAdmission()
		expectVersion()
		expectNoPendingInputRequest()

		requestHash, err := hashRunRequest(input)
		Expect(err).NotTo(HaveOccurred())
		var persistedRun *models.Run

		gomock.InOrder(
			runsStore.EXPECT().Create(txCtx, gomock.Any()).DoAndReturn(
				func(_ context.Context, run *models.Run) (*models.Run, error) {
					Expect(run.ID).To(BeEmpty())
					Expect(run.SessionID).To(Equal(session.ID))
					Expect(run.IdempotencyKey).To(Equal(input.IdempotencyKey))
					Expect(run.RequestHash).To(Equal(requestHash))
					Expect(run.Spec.Input).To(Equal(models.RunInput{
						Data:        input.Input.Data,
						Reply:       input.Input.Reply,
						Attachments: []models.Attachment{},
					}))
					Expect(run.Spec.TimeoutMinutes).To(Equal(expected))
					Expect(run.Status.Phase).To(Equal(models.RunPending))
					Expect(run.Status.ExecutionStartedAt).To(BeNil())
					run.ID = "new-run"
					persistedRun = run
					return run, nil
				},
			),
		)

		details, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(err).NotTo(HaveOccurred())
		Expect(details.Run).To(BeIdenticalTo(persistedRun))
		Expect(created).To(BeTrue())
	},
		Entry("agent default when omitted", nil, int32(10)),
		Entry("shorter explicit timeout", ptr.To[int32](2), int32(2)),
		Entry("longer explicit timeout", ptr.To[int32](30), int32(30)),
	)

	It("returns an identical retry before busy checks or validation", func() {
		expectSessionAccess()
		hash, err := hashRunRequest(input)
		Expect(err).NotTo(HaveOccurred())
		existing := &models.Run{ID: "existing-run", RequestHash: hash, Status: models.RunStatus{Phase: models.RunRunning}}
		runsStore.EXPECT().GetByIdempotencyKey(txCtx, session.ID, input.IdempotencyKey).Return(existing, nil)

		details, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(err).NotTo(HaveOccurred())
		Expect(details.Run).To(BeIdenticalTo(existing))
		Expect(created).To(BeFalse())
	})

	It("rejects an existing key with a changed timeout", func() {
		expectSessionAccess()
		originalHash, err := hashRunRequest(input)
		Expect(err).NotTo(HaveOccurred())
		input.TimeoutMinutes = ptr.To[int32](20)
		existing := &models.Run{ID: "existing-run", RequestHash: originalHash}
		runsStore.EXPECT().GetByIdempotencyKey(txCtx, session.ID, input.IdempotencyKey).Return(existing, nil)

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		expectRunErrorCode(err, apperrors.CodeAlreadyExists)
	})

	It("rejects a new request while the session has unfinished work", func() {
		expectSessionAccess()
		gomock.InOrder(
			runsStore.EXPECT().GetByIdempotencyKey(txCtx, session.ID, input.IdempotencyKey).
				Return(nil, apperrors.NotFound("Run not found.")),
			runsStore.EXPECT().HasUnfinishedRun(txCtx, session.ID).Return(true, nil),
		)

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		expectRunErrorCode(err, apperrors.CodeAlreadyExists)
	})

	It("returns not-found when the session belongs to another project", func() {
		sessionsStore.EXPECT().GetForUpdate(txCtx, session.ID).Return(session, nil)

		run, created, err := service.Create(ctx, "another-project", session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		expectRunErrorCode(err, apperrors.CodeNotFound)
	})

	It("checks create permission even for an idempotent retry", func() {
		denied := apperrors.Forbidden("Not permitted.")
		sessionsStore.EXPECT().GetForUpdate(txCtx, session.ID).Return(session, nil)
		permissions.EXPECT().Check(
			txCtx, auth.ProjectScope(session.ProjectID), "", auth.RunCreate,
		).Return(denied)

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		Expect(err).To(BeIdenticalTo(denied))
	})

	It("propagates a session lock error", func() {
		unavailable := errors.New("session lookup failed")
		sessionsStore.EXPECT().GetForUpdate(txCtx, session.ID).Return(nil, unavailable)

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		Expect(err).To(MatchError(unavailable))
	})

	It("propagates an idempotency lookup error", func() {
		expectSessionAccess()
		unavailable := errors.New("run lookup failed")
		runsStore.EXPECT().GetByIdempotencyKey(txCtx, session.ID, input.IdempotencyKey).Return(nil, unavailable)

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		Expect(err).To(MatchError(unavailable))
	})

	It("does not admit a run when the unfinished-run query fails", func() {
		expectSessionAccess()
		unavailable := errors.New("unfinished-run query failed")
		runsStore.EXPECT().GetByIdempotencyKey(txCtx, session.ID, input.IdempotencyKey).
			Return(nil, apperrors.NotFound("Run not found."))
		runsStore.EXPECT().HasUnfinishedRun(txCtx, session.ID).Return(false, unavailable)

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		Expect(err).To(MatchError(unavailable))
	})

	DescribeTable("rejects nonpositive timeout overrides before persistence", func(minutes int32) {
		input.TimeoutMinutes = &minutes
		expectNewAdmission()

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		expectRunErrorCode(err, apperrors.CodeInvalidRequest)
	}, Entry("zero", int32(0)), Entry("negative", int32(-1)))

	It("propagates a missing pinned agent version", func() {
		expectNewAdmission()
		missing := apperrors.NotFound("Version not found.")
		versionsStore.EXPECT().Get(txCtx, session.AgentVersionID).Return(nil, missing)

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		Expect(err).To(BeIdenticalTo(missing))
	})

	It("validates task input against the pinned schema before persistence", func() {
		input.Input.Data = json.RawMessage(`{"other":"value"}`)
		expectNewAdmission()
		expectVersion()

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		expectRunErrorCode(err, apperrors.CodeInvalidRequest)
	})

	It("rejects a missing idempotency key before persistence", func() {
		input.IdempotencyKey = ""
		expectNewAdmission()
		expectVersion()

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		expectRunErrorCode(err, apperrors.CodeInvalidRequest)
	})

	It("propagates persistence failure", func() {
		expectNewAdmission()
		expectVersion()
		expectNoPendingInputRequest()
		unavailable := errors.New("run insert failed")
		runsStore.EXPECT().Create(txCtx, gomock.Any()).Return(nil, unavailable)

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		Expect(err).To(MatchError(unavailable))
	})

	It("does not return a created run when committing fails", func() {
		expectNewAdmission()
		expectVersion()
		expectNoPendingInputRequest()
		commitError = errors.New("commit failed")
		runsStore.EXPECT().Create(txCtx, gomock.Any()).Return(&models.Run{ID: "new-run"}, nil)

		run, created, err := service.Create(ctx, session.ProjectID, session.ID, input)
		Expect(run).To(BeNil())
		Expect(created).To(BeFalse())
		Expect(err).To(MatchError(commitError))
	})
})

var _ = Describe("Run retrieval", func() {
	var (
		ctx           context.Context
		runsStore     *mocks.MockRunStore
		sessionsStore *mocks.MockSessionStore
		permissions   *mocks.MockPermissionService
		service       RunService
		run           *models.Run
		session       *models.Session
	)

	BeforeEach(func() {
		ctx = context.Background()
		controller := gomock.NewController(GinkgoT())
		runsStore = mocks.NewMockRunStore(controller)
		sessionsStore = mocks.NewMockSessionStore(controller)
		permissions = mocks.NewMockPermissionService(controller)
		service = NewRunService(RunServiceSpec{
			RunStore:          runsStore,
			SessionStore:      sessionsStore,
			PermissionService: permissions,
		})
		run = &models.Run{ID: "run-1", SessionID: "session-1"}
		session = &models.Session{ID: "session-1", ProjectID: "project-1"}
	})

	DescribeTable("authorizes the stream before resolving its compute instance",
		func(audit bool, permission auth.Permission, denied bool) {
			runsStore.EXPECT().Get(ctx, run.ID).Return(run, nil)
			sessionsStore.EXPECT().Get(ctx, session.ID).Return(session, nil)
			var permissionErr error
			want := apperrors.CodeStreamNotReady
			if denied {
				permissionErr = apperrors.Forbidden("Audit denied.")
				want = apperrors.CodeForbidden
			}
			permissions.EXPECT().Check(
				ctx, auth.ProjectScope(session.ProjectID), run.ID, permission,
			).Return(permissionErr)
			streams := NewRunStreamService(RunStreamServiceSpec{RunsService: service})
			var err error
			if audit {
				_, err = streams.OpenAudit(ctx, session.ProjectID, session.ID, run.ID, "")
			} else {
				_, err = streams.OpenEvents(ctx, session.ProjectID, session.ID, run.ID, "")
			}
			expectRunErrorCode(err, want)
		},
		Entry("ordinary events", false, auth.RunRead, false),
		Entry("audit-only access", true, auth.RunReadAudit, false),
		Entry("audit denied", true, auth.RunReadAudit, true),
	)

	It("rejects an audit request for a different project before checking grants", func() {
		runsStore.EXPECT().Get(ctx, run.ID).Return(run, nil)
		sessionsStore.EXPECT().Get(ctx, session.ID).Return(session, nil)
		streams := NewRunStreamService(RunStreamServiceSpec{RunsService: service})
		_, err := streams.OpenAudit(ctx, "another-project", session.ID, run.ID, "")
		expectRunErrorCode(err, apperrors.CodeNotFound)
	})

	It("returns the run after checking its session, project, and read permission", func() {
		gomock.InOrder(
			runsStore.EXPECT().Get(ctx, run.ID).Return(run, nil),
			sessionsStore.EXPECT().Get(ctx, session.ID).Return(session, nil),
			permissions.EXPECT().Check(
				ctx, auth.ProjectScope(session.ProjectID), run.ID, auth.RunRead,
			).Return(nil),
		)

		found, err := service.Get(ctx, session.ProjectID, session.ID, run.ID)
		Expect(err).NotTo(HaveOccurred())
		Expect(found).To(BeIdenticalTo(run))
	})

	It("returns not-found when the URL names a different session", func() {
		runsStore.EXPECT().Get(ctx, run.ID).Return(run, nil)

		found, err := service.Get(ctx, session.ProjectID, "another-session", run.ID)
		Expect(found).To(BeNil())
		expectRunErrorCode(err, apperrors.CodeNotFound)
	})

	It("returns not-found when the session belongs to a different project", func() {
		runsStore.EXPECT().Get(ctx, run.ID).Return(run, nil)
		sessionsStore.EXPECT().Get(ctx, session.ID).Return(session, nil)

		found, err := service.Get(ctx, "another-project", session.ID, run.ID)
		Expect(found).To(BeNil())
		expectRunErrorCode(err, apperrors.CodeNotFound)
	})

	It("propagates a missing run", func() {
		missing := apperrors.NotFound("Run not found.")
		runsStore.EXPECT().Get(ctx, run.ID).Return(nil, missing)

		found, err := service.Get(ctx, session.ProjectID, session.ID, run.ID)
		Expect(found).To(BeNil())
		Expect(err).To(BeIdenticalTo(missing))
	})

	It("propagates session lookup failures", func() {
		unavailable := errors.New("session lookup failed")
		runsStore.EXPECT().Get(ctx, run.ID).Return(run, nil)
		sessionsStore.EXPECT().Get(ctx, session.ID).Return(nil, unavailable)

		found, err := service.Get(ctx, session.ProjectID, session.ID, run.ID)
		Expect(found).To(BeNil())
		Expect(err).To(MatchError(unavailable))
	})

	It("does not return the run when read permission is denied", func() {
		denied := apperrors.Forbidden("Not permitted.")
		runsStore.EXPECT().Get(ctx, run.ID).Return(run, nil)
		sessionsStore.EXPECT().Get(ctx, session.ID).Return(session, nil)
		permissions.EXPECT().Check(
			ctx, auth.ProjectScope(session.ProjectID), run.ID, auth.RunRead,
		).Return(denied)

		found, err := service.Get(ctx, session.ProjectID, session.ID, run.ID)
		Expect(found).To(BeNil())
		Expect(err).To(BeIdenticalTo(denied))
	})
})

var _ = Describe("Enqueueing checkpoint cleanup on run completion", func() {
	It("enqueues the session once after commit, even when completion is retried", func() {
		ctx, hooks := db.CtxWithPostCommitHooks(context.Background())
		controller := gomock.NewController(GinkgoT())
		runs := mocks.NewMockRunStore(controller)
		atomic := mocks.NewMockAtomicExecutor(controller)
		var queued []worker.Operand
		service := NewRunService(RunServiceSpec{
			RunStore:       runs,
			AtomicExecutor: atomic,
			Enqueuer: runEnqueuerFunc(func(operand worker.Operand) error {
				queued = append(queued, operand)
				return nil
			}),
		})

		run := &models.Run{ID: "run-1", SessionID: "session-1"}
		stored := *run
		stored.Status.MarkCheckpointPublished()
		atomic.EXPECT().WithTransaction(ctx, gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
		).Times(2)
		runs.EXPECT().GetForUpdate(ctx, run.ID).Return(&stored, nil).Times(2)
		runs.EXPECT().UpdateStatus(ctx, run.ID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ string, status models.RunStatus) error {
				stored.Status = status
				return nil
			},
		)

		for range 2 {
			completed, err := service.InternalRecordCompleted(ctx, run)
			Expect(err).NotTo(HaveOccurred())
			Expect(completed).To(BeTrue())
		}
		Expect(queued).To(BeEmpty())
		hooks.Run()
		Expect(queued).To(ConsistOf(checkpointreaper.CheckpointReaperOperand{SessionID: run.SessionID}))
	})
})

var _ = Describe("Recording a run's compute instance", func() {
	It("counts each instance once", func() {
		ctx := context.Background()
		controller := gomock.NewController(GinkgoT())
		runsStore := mocks.NewMockRunStore(controller)
		atomic := mocks.NewMockAtomicExecutor(controller)
		service := &runService{runsStore: runsStore, atomicExecutor: atomic}
		run := &models.Run{ID: "run-1"}

		atomic.EXPECT().WithTransaction(ctx, gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
		).Times(3)
		runsStore.EXPECT().GetForUpdate(ctx, run.ID).Return(run, nil).Times(3)
		runsStore.EXPECT().UpdateStatus(ctx, run.ID, gomock.Any()).DoAndReturn(
			func(_ context.Context, _ string, status models.RunStatus) error {
				run.Status = status
				return nil
			},
		).Times(2)

		for _, instanceID := range []string{"instance-1", "instance-1", "instance-2"} {
			Expect(service.InternalRecordComputeInstance(ctx, run.ID, instanceID)).To(Succeed())
		}

		Expect(run.Status.ComputeInstancesUsed).To(Equal(2))
	})
})

func replyForHashing() *models.RunReply {
	return &models.RunReply{
		ToRunID: "run-1",
		Answers: []models.RunReplyAnswer{
			{
				QuestionID: "repository",
				Value:      "example/project",
			},
		},
	}
}

func expectRunErrorCode(err error, code apperrors.Code) {
	GinkgoHelper()

	Expect(err).To(HaveOccurred())

	var applicationError *apperrors.Error
	Expect(errors.As(err, &applicationError)).To(BeTrue())
	Expect(applicationError.Code).To(Equal(code))
}
