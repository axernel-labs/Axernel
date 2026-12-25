package services

import (
	"context"
	"errors"
	"io"

	"github.com/axernel-labs/axernel/internal/checkpoints/archive"
	"github.com/axernel-labs/axernel/internal/mocks"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.uber.org/mock/gomock"
)

var _ = Describe("Recording a checkpoint restore", func() {
	It("retries the database write without restoring the files again", func(ctx SpecContext) {
		instance := &models.ComputeInstance{ID: "instance-2"}
		instance.Spec.SessionID = "session-1"
		instance.Spec.CheckpointRestore = &models.CheckpointRestoreSpec{CheckpointRunID: "run-1"}
		session := &models.Session{ID: instance.Spec.SessionID}
		session.Status.CurrentComputeInstanceID = &instance.ID

		controller := gomock.NewController(GinkgoT())
		atomic := mocks.NewMockAtomicExecutor(controller)
		atomic.EXPECT().WithTransaction(ctx, gomock.Any()).DoAndReturn(
			func(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) },
		).Times(2)
		sessions := mocks.NewMockSessionStore(controller)
		sessions.EXPECT().GetForUpdate(ctx, session.ID).Return(session, nil).Times(2)
		sessions.EXPECT().UpdateRunnerSessionID(ctx, session.ID, "runner-1").Return(nil)

		sandbox := &restoredSandbox{}
		instances := &restoreInstanceStore{instance: instance, recordErr: errors.New("database unavailable")}
		service := NewRunCheckpointService(RunCheckpointServiceSpec{
			RunCheckpointStore:   restoreCheckpointStore{},
			ComputeInstanceStore: instances,
			SessionStore:         sessions,
			AtomicExecutor:       atomic,
			ArchiveBackend:       archive.NewBackend(archive.BackendSpec{ComputeProvider: sandbox}),
		})

		Expect(service.Restore(ctx, instance)).To(MatchError(instances.recordErr))
		instances.recordErr = nil
		Expect(service.Restore(ctx, instance)).To(Succeed())
		Expect(instance.Status.IsCheckpointRestored("run-1")).To(BeTrue())
		Expect(sandbox.statusChecks).To(Equal(2))
	})
})

type restoreCheckpointStore struct {
	stores.RunCheckpointStore
}

func (restoreCheckpointStore) Get(_ context.Context, runID string) (*models.RunCheckpoint, error) {
	Expect(runID).To(Equal("run-1"))
	return &models.RunCheckpoint{
		RunID:           runID,
		SessionID:       "session-1",
		RunnerSessionID: "runner-1",
		Data:            models.CheckpointData{Archive: &models.ArchiveCheckpoint{StorageKey: "archive.tar.gz"}},
	}, nil
}

type restoreInstanceStore struct {
	stores.ComputeInstanceStore
	instance  *models.ComputeInstance
	recordErr error
}

func (s *restoreInstanceStore) GetForUpdate(_ context.Context, instanceID string) (*models.ComputeInstance, error) {
	Expect(instanceID).To(Equal(s.instance.ID))
	instance := *s.instance
	return &instance, nil
}

func (s *restoreInstanceStore) UpdateStatus(_ context.Context, instanceID string, status models.ComputeInstanceStatus) error {
	Expect(instanceID).To(Equal(s.instance.ID))
	if s.recordErr != nil {
		return s.recordErr
	}
	s.instance.Status = status
	return nil
}

type restoredSandbox struct {
	archive.ComputeProvider
	statusChecks int
}

func (s *restoredSandbox) Execute(
	_ context.Context, _ *models.ComputeInstance, command compute.Command,
) (compute.CommandResult, error) {
	Expect(command.Args[1]).To(Equal("restore-status"))
	s.statusChecks++
	_, err := io.WriteString(command.Stdout, `{"completed":true}`)
	return compute.CommandResult{}, err
}
