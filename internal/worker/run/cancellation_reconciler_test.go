package run

import (
	"context"
	"time"

	supervisor "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/pkg/worker"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

var _ = Describe("Cancelling a run", func() {
	It("removes a half-restored sandbox before completing the run", func(ctx SpecContext) {
		session := &models.Session{ID: "session-1"}
		run := &models.Run{ID: "run-2"}
		instance := &models.ComputeInstance{ID: "instance-1", ActiveRunID: ptr.To(run.ID)}

		// Restore failed before the supervisor started.
		instance.Spec.StartupMode = models.ComputeInstanceStartupWait
		instance.Spec.CheckpointRestore = &models.CheckpointRestoreSpec{CheckpointRunID: "run-1"}
		run.Status.ComputeInstanceID = ptr.To(instance.ID)
		run.Status.Conditions = []metav1.Condition{{
			Type: models.RunCancelledCondition, Status: metav1.ConditionTrue,
		}}

		fakes := &cancellationFakes{instance: instance, state: compute.InstanceRunning}
		w := NewRunWorker(RunWorkerSpec{
			InstancesStore:   fakes,
			ComputeInstances: fakes,
			ComputeProvider:  fakes,
			Supervisor:       fakes,
			StatusRecorder:   fakes,
			MCPAccess:        fakes,
		})

		result, err := w.reconcileRun(ctx, run, session)

		// Wait for the sandbox to go away.
		Expect(err).NotTo(HaveOccurred())
		Expect(fakes.cancelCalls).To(BeZero())
		Expect(fakes.deletionRequests).To(Equal(1))
		Expect(fakes.released).To(BeFalse())
		Expect(fakes.completed).To(BeFalse())
		Expect(result.RequeueAfter).To(Equal(defaultRequeueAfter))

		// The compute worker has deleted the sandbox.
		instance.DeletionTimestamp = ptr.To(time.Now())
		fakes.state = compute.InstanceAbsent

		result, err = w.reconcileRun(ctx, run, session)

		Expect(err).NotTo(HaveOccurred())
		Expect(fakes.cancelCalls).To(BeZero())
		Expect(fakes.deletionRequests).To(Equal(1))
		Expect(fakes.released).To(BeTrue())
		Expect(fakes.completed).To(BeTrue())
		Expect(result).To(Equal(worker.Result{}))
	})
})

type cancellationFakes struct {
	stores.ComputeInstanceStore
	ComputeInstanceService
	ComputeProvider
	SupervisorClient
	RunStatusRecorder
	MCPAccess

	instance         *models.ComputeInstance
	state            compute.InstanceState
	cancelCalls      int
	deletionRequests int
	released         bool
	completed        bool
}

func (f *cancellationFakes) Get(_ context.Context, id string) (*models.ComputeInstance, error) {
	Expect(id).To(Equal(f.instance.ID))
	return f.instance, nil
}

func (f *cancellationFakes) Inspect(context.Context, *models.ComputeInstance) (compute.Instance, error) {
	return compute.Instance{State: f.state}, nil
}

func (f *cancellationFakes) CancelRun(context.Context, *models.ComputeInstance, string) (*supervisor.Run, bool, error) {
	f.cancelCalls++
	return nil, false, nil
}

func (f *cancellationFakes) InternalRequestDeletion(_ context.Context, instanceID, runID string) error {
	Expect(instanceID).To(Equal(f.instance.ID))
	Expect(runID).To(Equal(*f.instance.ActiveRunID))
	f.deletionRequests++
	return nil
}

func (f *cancellationFakes) InternalReleaseFromRun(_ context.Context, instanceID, runID string) error {
	Expect(instanceID).To(Equal(f.instance.ID))
	Expect(runID).To(Equal(*f.instance.ActiveRunID))
	f.released = true
	return nil
}

func (f *cancellationFakes) InternalDeleteRunHeaderCredentials(context.Context, string) error {
	return nil
}

func (f *cancellationFakes) InternalRecordCompleted(_ context.Context, run *models.Run) (bool, error) {
	Expect(run.ID).To(Equal(*f.instance.ActiveRunID))
	f.completed = true
	return true, nil
}
