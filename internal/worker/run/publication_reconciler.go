package run

import (
	"context"
	"errors"
	"fmt"
	"path"

	supervisor "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/internal/checkpoints"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
	"golang.org/x/sync/errgroup"
	"k8s.io/apimachinery/pkg/api/meta"
)

const maxConcurrentArtifactPublications = 5

type publicationReconciler struct {
	runsStore         stores.RunStore
	instancesStore    stores.ComputeInstanceStore
	supervisor        SupervisorClient
	artifacts         ArtifactPublisher
	statusRecorder    RunStatusRecorder
	checkpointService RunCheckpointService
}

func newPublicationReconciler(spec RunWorkerSpec) *publicationReconciler {
	return &publicationReconciler{
		runsStore:         spec.RunsStore,
		instancesStore:    spec.InstancesStore,
		supervisor:        spec.Supervisor,
		artifacts:         spec.ArtifactPublisher,
		statusRecorder:    spec.StatusRecorder,
		checkpointService: spec.RunCheckpointService,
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

	supervisorRun, err := r.loadSupervisorRun(ctx, run)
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
) (*supervisor.Run, error) {
	instance, err := r.instancesStore.Get(ctx, *run.Status.ComputeInstanceID)
	if err != nil {
		return nil, err
	}
	supervisorRun, found, err := r.supervisor.GetRun(ctx, instance, run.ID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, apperrors.SupervisorProtocolFailure("Supervisor run is missing during publication.")
	}
	return supervisorRun, nil
}

func (r *publicationReconciler) reconcileCheckpoint(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
) (subReconcilerResult, error) {
	if !session.CheckpointEnabled || run.Status.IsCheckpointPublished() {
		return subReconcilerResult{}, nil
	}

	published, err := r.checkpointService.Publish(ctx, checkpoints.PublishInput{
		Run:     run,
		Session: session,
	})
	if err != nil {
		return subReconcilerResult{}, err
	}
	if !published {
		return subReconcilerResult{RequeueAfter: supervisorObservationInterval}, nil
	}
	return subReconcilerResult{}, nil
}
