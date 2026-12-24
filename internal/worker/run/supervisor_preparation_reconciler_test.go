package run

import (
	"context"
	"errors"
	"io"

	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/pkg/compute"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Recording a checkpoint restore", func() {
	It("retries the database write without restoring the files again", func(ctx SpecContext) {
		instance := &models.ComputeInstance{ID: "instance-2"}
		instance.Spec.CheckpointRestore = &models.CheckpointRestoreSpec{CheckpointRunID: "run-1"}

		// The sandbox has the files, but the database write failed.
		fake := &restoredSandbox{recordErr: errors.New("database unavailable")}
		r := &supervisorPreparationReconciler{computeProvider: fake, checkpoints: fake}

		_, err := r.reconcileCheckpointRestore(ctx, instance)
		Expect(err).To(MatchError(fake.recordErr))

		fake.recordErr = nil
		result, err := r.reconcileCheckpointRestore(ctx, instance)
		Expect(err).NotTo(HaveOccurred())
		Expect(fake.recordAttempts).To(Equal(2))
		Expect(result.Requeue).To(BeTrue())

		// The next pass sees the committed restore and can proceed to assignment.
		instance.Status.MarkCheckpointRestored("run-1")
		result, err = r.reconcileCheckpointRestore(ctx, instance)
		Expect(err).NotTo(HaveOccurred())
		Expect(result.stopsChain()).To(BeFalse())
		Expect(fake.recordAttempts).To(Equal(2))
	})
})

type restoredSandbox struct {
	SupervisorComputeProvider
	RunCheckpointService
	recordErr      error
	recordAttempts int
}

func (s *restoredSandbox) Execute(
	_ context.Context, _ *models.ComputeInstance, command compute.Command,
) (compute.CommandResult, error) {
	Expect(command.Args[1]).To(Equal("restore-status"))
	_, err := io.WriteString(command.Stdout, `{"completed":true}`)
	return compute.CommandResult{}, err
}

func (s *restoredSandbox) InternalRecordRestoration(_ context.Context, instanceID, checkpointRunID string) error {
	Expect(instanceID).To(Equal("instance-2"))
	Expect(checkpointRunID).To(Equal("run-1"))
	s.recordAttempts++
	return s.recordErr
}
