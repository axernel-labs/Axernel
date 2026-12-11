package run

import (
	"context"
	"errors"
	"fmt"
	"path"

	supervisor "github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/Stackdome/Axernel-Strands/pkg/storage"
	"golang.org/x/sync/errgroup"
	"k8s.io/apimachinery/pkg/api/meta"
)

const maxConcurrentArtifactPublications = 5

type publicationReconciler struct {
	organisationResolver auth.OrganisationResolver
	storageBackend       storage.StorageBackend
	sessions             SessionStatusRecorder
	runsStore            stores.RunStore
	instancesStore       stores.ComputeInstanceStore
	supervisor           SupervisorClient
	artifacts            ArtifactPublisher
	statusRecorder       RunStatusRecorder
}

func newPublicationReconciler(spec RunWorkerSpec) *publicationReconciler {
	return &publicationReconciler{
		organisationResolver: spec.OrganisationResolver,
		storageBackend:       spec.StorageBackend,
		sessions:             spec.SessionStatusRecorder,
		runsStore:            spec.RunsStore,
		instancesStore:       spec.InstancesStore,
		supervisor:           spec.Supervisor,
		artifacts:            spec.ArtifactPublisher,
		statusRecorder:       spec.StatusRecorder,
	}
}

func (r *publicationReconciler) Name() string {
	return "publication-reconciler"
}

func (r *publicationReconciler) Reconcile(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (subReconcilerResult, error) {
	current, err := r.runsStore.Get(ctx, run.ID)
	if err != nil {
		return subReconcilerResult{}, err
	}
	if err := r.reconcileArtifacts(ctx, current); err != nil {
		return subReconcilerResult{}, err
	}
	return r.reconcileCheckpoint(ctx, current, session)
}

func (r *publicationReconciler) reconcileArtifacts(ctx context.Context, run *models.Run) error {
	if meta.IsStatusConditionTrue(run.Status.Conditions, models.RunArtifactsPublishedCondition) {
		return nil
	}
	return r.publishArtifacts(ctx, run)
}

func (r *publicationReconciler) publishArtifacts(ctx context.Context, run *models.Run) error {
	verifiedArtifacts, err := r.loadVerifiedArtifacts(ctx, run)
	if err != nil {
		return err
	}

	published := make([]models.RunArtifact, len(verifiedArtifacts))
	group, publishCtx := errgroup.WithContext(ctx)
	group.SetLimit(maxConcurrentArtifactPublications)

	for index, verified := range verifiedArtifacts {
		group.Go(func() error {
			artifact, err := r.artifacts.InternalPublish(publishCtx, PublishArtifactInput{
				RunID:             run.ID,
				ComputeInstanceID: *run.Status.ComputeInstanceID,
				Name:              verified.Name,
				SourcePathInComputeInstance: path.Join(
					artifactDirectory,
					run.ID,
					verified.FileName,
				),
				MediaType: verified.GetMediaType(),
			})
			if errors.Is(err, compute.ErrFileUnavailable) {
				return apperrors.ArtifactUnavailable(verified.Name, verified.FileName, err)
			}
			if err != nil {
				return fmt.Errorf("publish artifact %s for run %s: %w", verified.Name, run.ID, err)
			}
			published[index] = models.RunArtifact{Name: artifact.Name, ArtifactID: artifact.ID}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return err
	}

	return r.statusRecorder.InternalRecordArtifactsPublished(ctx, run.ID, published)
}

func (r *publicationReconciler) loadVerifiedArtifacts(
	ctx context.Context,
	run *models.Run,
) ([]supervisor.VerifiedArtifact, error) {
	if run.Status.Submission == nil {
		return nil, apperrors.SupervisorProtocolFailure("Run has no recorded accepted submission.")
	}
	if run.Status.Submission.NeedsInput != nil || run.Status.Submission.UnableToComplete != nil {
		return nil, nil
	}
	if run.Status.Submission.Result == nil {
		return nil, apperrors.SupervisorProtocolFailure("Run has no recorded accepted outcome.")
	}

	_, supervisorRun, err := r.loadSupervisorRun(ctx, run)
	if err != nil {
		return nil, err
	}
	if supervisorRun.Status.Submission == nil || supervisorRun.Status.Submission.AcceptedResult == nil {
		return nil, apperrors.SupervisorProtocolFailure("Supervisor has no accepted result for artifact publication.")
	}
	return supervisorRun.Status.Submission.AcceptedResult.Artifacts, nil
}

func (r *publicationReconciler) loadSupervisorRun(
	ctx context.Context,
	run *models.Run,
) (*models.ComputeInstance, *supervisor.Run, error) {
	instance, err := r.instancesStore.Get(ctx, *run.Status.ComputeInstanceID)
	if err != nil {
		return nil, nil, err
	}
	supervisorRun, found, err := r.supervisor.GetRun(ctx, instance, run.ID)
	if err != nil {
		return nil, nil, err
	}
	if !found {
		return nil, nil, apperrors.SupervisorProtocolFailure("Supervisor run is missing during publication.")
	}
	return instance, supervisorRun, nil
}

func (r *publicationReconciler) reconcileCheckpoint(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (subReconcilerResult, error) {
	if !session.CheckpointEnabled {
		return subReconcilerResult{}, nil
	}
	if !meta.IsStatusConditionTrue(run.Status.Conditions, models.RunCheckpointPublishedCondition) {
		result, err := r.reconcileCheckpointPublication(ctx, run, session)
		if err != nil || result.stopsChain() {
			return result, err
		}
	}
	err := r.sessions.InternalRecordLatestCheckpoint(ctx, session.ID, run.ID)
	return subReconcilerResult{}, err
}

func (r *publicationReconciler) reconcileCheckpointPublication(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (subReconcilerResult, error) {
	instance, supervisorRun, err := r.loadSupervisorRun(ctx, run)
	if err != nil {
		return subReconcilerResult{}, err
	}
	if !supervisorConditionTrue(supervisorRun, supervisor.CHECKPOINT_READY) {
		return subReconcilerResult{RequeueAfter: supervisorObservationInterval}, nil
	}
	checkpoint, err := r.uploadCheckpointToStorage(ctx, run, session, instance, supervisorRun)
	if err != nil {
		return subReconcilerResult{}, err
	}
	err = r.statusRecorder.InternalRecordCheckpointPublished(ctx, run.ID, checkpoint)
	return subReconcilerResult{}, err
}

func (r *publicationReconciler) uploadCheckpointToStorage(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	instance *models.ComputeInstance,
	supervisorRun *supervisor.Run,
) (checkpoint models.RunCheckpoint, operationErr error) {
	if supervisorRun.Status.Checkpoint == nil ||
		supervisorRun.Status.SessionId == nil || *supervisorRun.Status.SessionId == "" {
		return models.RunCheckpoint{}, apperrors.SupervisorProtocolFailure(
			"Supervisor reported a ready checkpoint without recovery metadata.",
		)
	}
	organisationID, err := r.organisationResolver.OrganisationID(ctx, session.ProjectID)
	if err != nil {
		return models.RunCheckpoint{}, err
	}
	checkpoint = models.RunCheckpoint{
		StorageKey: models.CheckpointStorageKey(
			organisationID,
			run.ID,
			instance.ID,
		),
		RunnerSessionID: *supervisorRun.Status.SessionId,
		SizeBytes:       supervisorRun.Status.Checkpoint.SizeBytes,
	}
	exists, err := r.storageBackend.Exists(ctx, checkpoint.StorageKey)
	if err != nil {
		return models.RunCheckpoint{}, err
	}
	if exists {
		return checkpoint, nil
	}
	archive, err := r.supervisor.OpenCheckpoint(ctx, instance, run.ID)
	if err != nil {
		return models.RunCheckpoint{}, err
	}
	defer func() { operationErr = errors.Join(operationErr, archive.Close()) }()
	if err := r.storageBackend.Put(ctx, checkpoint.StorageKey, archive); err != nil && !errors.Is(err, storage.ErrAlreadyExists) {
		return models.RunCheckpoint{}, fmt.Errorf("upload checkpoint for run %s: %w", run.ID, err)
	}
	return checkpoint, nil
}
