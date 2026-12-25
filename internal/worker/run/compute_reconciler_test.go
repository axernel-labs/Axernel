package run

import (
	"context"
	"testing"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/mocks"
	"github.com/axernel-labs/axernel/internal/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

func TestRunWorker(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Run Worker")
}

type archiveStartupService struct {
	RunCheckpointService
}

func (archiveStartupService) GetRestoreStartupMode(
	_ context.Context, sessionID string, checkpointRunID string,
) (models.ComputeInstanceStartupMode, error) {
	Expect(sessionID).To(Equal("session-1"))
	Expect(checkpointRunID).To(Equal("run-1"))
	return models.ComputeInstanceStartupWait, nil
}

var _ = Describe("Choosing how a new sandbox starts", func() {
	var runs *mocks.MockRunStore
	var reconciler *computeReconciler
	var run *models.Run
	var session *models.Session

	BeforeEach(func() {
		runs = mocks.NewMockRunStore(gomock.NewController(GinkgoT()))
		reconciler = &computeReconciler{runsStore: runs, checkpointService: archiveStartupService{}}
		run = &models.Run{ID: "run-2"}
		session = &models.Session{ID: "session-1"}
	})

	markStarted := func() {
		run.Status.Conditions = []metav1.Condition{{
			Type: models.RunExecutionStartedCondition, Status: metav1.ConditionTrue,
		}}
	}

	It("restores the latest checkpoint, even when the run had already started", func() {
		session.Status.LatestCheckpointRunID = ptr.To("run-1")
		markStarted()

		startup, err := reconciler.selectNewInstanceStartup(context.Background(), run, session)

		Expect(err).NotTo(HaveOccurred())
		Expect(startup).To(Equal(ComputeInstanceStartup{
			Mode:              models.ComputeInstanceStartupWait,
			CheckpointRestore: &models.CheckpointRestoreSpec{CheckpointRunID: "run-1"},
		}))
	})

	It("starts empty when no earlier run succeeded", func() {
		runs.EXPECT().HasEarlierSuccessfulRun(gomock.Any(), session.ID, run.ID).Return(false, nil)

		startup, err := reconciler.selectNewInstanceStartup(context.Background(), run, session)

		Expect(err).NotTo(HaveOccurred())
		Expect(startup).To(Equal(ComputeInstanceStartup{Mode: models.ComputeInstanceStartupDefault}))
	})

	It("refuses to drop the work of a successful run that has no checkpoint", func() {
		runs.EXPECT().HasEarlierSuccessfulRun(gomock.Any(), session.ID, run.ID).Return(true, nil)

		_, err := reconciler.selectNewInstanceStartup(context.Background(), run, session)

		Expect(err).To(MatchError(apperrors.SessionStateUnavailable(session.ID)))
	})

	It("fails a started run that lost its sandbox instead of repeating it", func() {
		runs.EXPECT().HasEarlierSuccessfulRun(gomock.Any(), session.ID, run.ID).Return(false, nil)
		markStarted()

		_, err := reconciler.selectNewInstanceStartup(context.Background(), run, session)

		Expect(err).To(MatchError(apperrors.ComputeInstanceLost(run.ID)))
	})

	It("still replaces a sandbox below the limit", func() {
		session.Status.LatestCheckpointRunID = ptr.To("run-1")
		run.Status.ComputeInstancesUsed = maxComputeInstancesPerRun - 1

		startup, err := reconciler.selectNewInstanceStartup(context.Background(), run, session)

		Expect(err).NotTo(HaveOccurred())
		Expect(startup.CheckpointRestore).To(Equal(&models.CheckpointRestoreSpec{CheckpointRunID: "run-1"}))
	})

	It("stops replacing sandboxes at the limit, even with a checkpoint", func() {
		session.Status.LatestCheckpointRunID = ptr.To("run-1")
		run.Status.ComputeInstancesUsed = maxComputeInstancesPerRun

		_, err := reconciler.selectNewInstanceStartup(context.Background(), run, session)

		Expect(err).To(MatchError(apperrors.ComputeInstanceLimitExhausted(run.ID, maxComputeInstancesPerRun)))
	})
})

var _ = Describe("Reusing a sandbox for the next run", func() {
	var run *models.Run
	var instance *models.ComputeInstance

	BeforeEach(func() {
		run = &models.Run{ID: "run-2"}
		instance = &models.ComputeInstance{ID: "instance-1"}
	})

	It("reuses a sandbox that had nothing to restore", func() {
		Expect(canReuseComputeInstance(run, instance)).To(BeTrue())
	})

	It("reuses a fully restored sandbox", func() {
		instance.Spec.CheckpointRestore = &models.CheckpointRestoreSpec{CheckpointRunID: "run-1"}
		instance.Status.RestoredCheckpointRunID = ptr.To("run-1")
		instance.Status.Conditions = []metav1.Condition{{
			Type: models.ComputeInstanceCheckpointRestoredCondition, Status: metav1.ConditionTrue,
		}}

		Expect(canReuseComputeInstance(run, instance)).To(BeTrue())
	})

	It("does not reuse a half-restored sandbox", func() {
		instance.Spec.CheckpointRestore = &models.CheckpointRestoreSpec{CheckpointRunID: "run-1"}

		Expect(canReuseComputeInstance(run, instance)).To(BeFalse())
	})

	It("does not reuse the sandbox of a failed run", func() {
		run.Status.Conditions = []metav1.Condition{{
			Type: models.RunFailedCondition, Status: metav1.ConditionTrue,
		}}

		Expect(canReuseComputeInstance(run, instance)).To(BeFalse())
	})
})
