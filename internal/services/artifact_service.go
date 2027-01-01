package services

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"time"

	"github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/internal/auth"
	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/pkg/storage"
	"github.com/samber/lo"
	"golang.org/x/sync/errgroup"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const maxConcurrentArtifactPublications = 10

type artifactPublicationBatch struct {
	runID          string
	organisationID string
	instance       *models.ComputeInstance
}

type artifactContentMetadata struct {
	SizeBytes int64
	SHA256    string
}

type ArtifactService interface {
	Get(ctx context.Context, projectID string, artifactID string) (*models.Artifact, error)
	OpenContent(ctx context.Context, projectID string, artifactID string) (*models.Artifact, io.ReadCloser, error)
	PrepareRunArchive(ctx context.Context, projectID, sessionID, runID string) (*RunArtifactArchive, error)
	InternalPublishRunArtifacts(
		ctx context.Context,
		run *models.Run,
		session *models.Session,
		artifacts []supervisor.VerifiedArtifact,
	) ([]models.RunArtifact, error)
}

type ArtifactServiceSpec struct {
	RunService                       RunService
	PermissionService                auth.PermissionService
	ComputeProviderOperationsService ComputeProviderOperationsService
	ArtifactStore                    stores.ArtifactStore
	RunStore                         stores.RunStore
	SessionStore                     stores.SessionStore
	ComputeInstanceStore             stores.ComputeInstanceStore
	OrganisationResolver             auth.OrganisationResolver
	AtomicExecutor                   stores.AtomicExecutor
	StorageBackend                   storage.StorageBackend
}

type artifactService struct {
	runService                       RunService
	permissions                      auth.PermissionService
	artifactsStore                   stores.ArtifactStore
	runsStore                        stores.RunStore
	sessionsStore                    stores.SessionStore
	instancesStore                   stores.ComputeInstanceStore
	organisationResolver             auth.OrganisationResolver
	atomicExecutor                   stores.AtomicExecutor
	storageBackend                   storage.StorageBackend
	computeProviderOperationsService ComputeProviderOperationsService
}

func NewArtifactService(spec ArtifactServiceSpec) ArtifactService {
	return &artifactService{
		runService:                       spec.RunService,
		permissions:                      spec.PermissionService,
		computeProviderOperationsService: spec.ComputeProviderOperationsService,
		artifactsStore:                   spec.ArtifactStore,
		runsStore:                        spec.RunStore,
		sessionsStore:                    spec.SessionStore,
		instancesStore:                   spec.ComputeInstanceStore,
		organisationResolver:             spec.OrganisationResolver,
		atomicExecutor:                   spec.AtomicExecutor,
		storageBackend:                   spec.StorageBackend,
	}
}

func (s *artifactService) Get(
	ctx context.Context,
	projectID string,
	artifactID string,
) (*models.Artifact, error) {
	artifact, err := s.artifactsStore.Get(ctx, artifactID)
	if err != nil {
		return nil, err
	}

	run, err := s.runsStore.Get(ctx, artifact.RunID)
	if err != nil {
		return nil, err
	}

	session, err := s.sessionsStore.Get(ctx, run.SessionID)
	if err != nil {
		return nil, err
	}

	if session.ProjectID != projectID {
		return nil, apperrors.NotFound("Artifact not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(session.ProjectID),
		artifact.ID,
		auth.ArtifactRead,
	); err != nil {
		return nil, err
	}

	return artifact, nil
}

func (s *artifactService) OpenContent(
	ctx context.Context,
	projectID string,
	artifactID string,
) (*models.Artifact, io.ReadCloser, error) {
	artifact, err := s.Get(ctx, projectID, artifactID)
	if err != nil {
		return nil, nil, err
	}

	if !meta.IsStatusConditionTrue(artifact.Status.Conditions, models.ArtifactReadyCondition) {
		return nil, nil, apperrors.ArtifactNotReady(artifact.ID)
	}

	content, err := s.storageBackend.Open(ctx, artifact.StorageKey)
	if err != nil {
		return nil, nil, err
	}

	return artifact, content, nil
}

type RunArtifactArchive struct {
	artifacts      []models.Artifact
	storageBackend storage.StorageBackend
}

func (s *artifactService) PrepareRunArchive(
	ctx context.Context,
	projectID, sessionID, runID string,
) (*RunArtifactArchive, error) {
	run, err := s.runService.Get(ctx, projectID, sessionID, runID)
	if err != nil {
		return nil, err
	}
	if err := s.permissions.Check(ctx, auth.ProjectScope(projectID), "", auth.ArtifactRead); err != nil {
		return nil, err
	}
	if len(run.Status.Artifacts) == 0 {
		return nil, apperrors.NotFound("Run has no published artifacts.")
	}

	ids := lo.Map(run.Status.Artifacts, func(file models.RunArtifact, _ int) string { return file.ArtifactID })
	artifacts, err := s.artifactsStore.ListByRunAndIDs(ctx, run.ID, ids)
	if err != nil {
		return nil, err
	}
	if len(artifacts) != len(ids) {
		return nil, fmt.Errorf("missing published artifacts for run %s", run.ID)
	}

	for _, artifact := range artifacts {
		if !meta.IsStatusConditionTrue(artifact.Status.Conditions, models.ArtifactReadyCondition) {
			return nil, apperrors.ArtifactNotReady(artifact.ID)
		}
	}
	return &RunArtifactArchive{artifacts: artifacts, storageBackend: s.storageBackend}, nil
}

func (a *RunArtifactArchive) WriteZIP(ctx context.Context, dst io.Writer) error {
	archive := zip.NewWriter(dst)
	for _, artifact := range a.artifacts {
		entry, err := archive.Create(artifact.RelativePath)
		if err != nil {
			return err
		}
		content, err := a.storageBackend.Open(ctx, artifact.StorageKey)
		if err != nil {
			return err
		}

		_, copyErr := io.Copy(entry, content)
		if err := errors.Join(copyErr, content.Close()); err != nil {
			return fmt.Errorf("archive artifact %s: %w", artifact.ID, err)
		}
	}
	return archive.Close()
}

func (s *artifactService) InternalPublishRunArtifacts(
	ctx context.Context,
	run *models.Run,
	session *models.Session,
	artifacts []supervisor.VerifiedArtifact,
) ([]models.RunArtifact, error) {
	if len(artifacts) == 0 {
		return nil, nil
	}
	if run.SessionID != session.ID {
		return nil, fmt.Errorf("run %s does not belong to session %s", run.ID, session.ID)
	}

	organisationID, err := s.organisationResolver.OrganisationID(ctx, session.ProjectID)
	if err != nil {
		return nil, err
	}

	instance, err := s.artifactSourceInstance(ctx, run)
	if err != nil {
		return nil, err
	}
	batch := artifactPublicationBatch{
		runID:          run.ID,
		organisationID: organisationID,
		instance:       instance,
	}

	group, publishCtx := errgroup.WithContext(ctx)
	group.SetLimit(maxConcurrentArtifactPublications)

	published := make([]models.RunArtifact, len(artifacts))
	for index, file := range artifacts {
		group.Go(func() error {
			artifact, err := s.publishArtifact(publishCtx, batch, file)
			if errors.Is(err, compute.ErrFileUnavailable) {
				return apperrors.ArtifactUnavailable(file.Name, file.FileName, err)
			}
			if err != nil {
				return fmt.Errorf("publish artifact %s for run %s: %w", file.Name, run.ID, err)
			}
			if artifact.Status.SizeBytes == nil {
				return fmt.Errorf("published artifact %s has no size", artifact.ID)
			}
			published[index] = models.RunArtifact{
				Name:         artifact.Name,
				ArtifactID:   artifact.ID,
				RelativePath: artifact.RelativePath,
				SizeBytes:    *artifact.Status.SizeBytes,
				MediaType:    artifact.MediaType,
			}
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return published, nil
}

func (s *artifactService) publishArtifact(
	ctx context.Context,
	batch artifactPublicationBatch,
	file supervisor.VerifiedArtifact,
) (*models.Artifact, error) {
	artifact, err := s.getOrCreatePendingArtifact(ctx, batch, file)
	if err != nil {
		return nil, err
	}
	if meta.IsStatusConditionTrue(artifact.Status.Conditions, models.ArtifactReadyCondition) {
		return artifact, nil
	}

	metadata, err := s.publishArtifactContent(ctx, artifact, batch.instance)
	if err != nil {
		return nil, s.recordPublicationFailure(ctx, artifact, err)
	}

	return s.recordPublishedArtifact(ctx, artifact, metadata)
}

func (s *artifactService) getOrCreatePendingArtifact(
	ctx context.Context,
	batch artifactPublicationBatch,
	input supervisor.VerifiedArtifact,
) (*models.Artifact, error) {
	var artifact *models.Artifact
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		existing, err := s.artifactsStore.GetByRunAndName(txCtx, batch.runID, input.Name)
		switch {
		case err == nil:
			artifact = existing
			return nil
		case !apperrors.IsNotFound(err):
			return err
		}

		artifact, err = s.artifactsStore.Create(txCtx, &models.Artifact{
			RunID:                       batch.runID,
			Name:                        input.Name,
			RelativePath:                input.FileName,
			SourcePathInComputeInstance: path.Join(models.ComputeInstanceArtifactsDirectory, batch.runID, input.FileName),
			MediaType:                   input.GetMediaType(),
			Status:                      pendingArtifactStatus(),
		})
		if err != nil {
			return err
		}

		artifact.StorageKey = artifactStorageKey(batch.organisationID, artifact)
		return s.artifactsStore.SetStorageKey(txCtx, artifact.ID, artifact.StorageKey)
	})
	if err != nil {
		return nil, err
	}

	return artifact, nil
}

func pendingArtifactStatus() models.ArtifactStatus {
	status := models.ArtifactStatus{Phase: models.ArtifactPending}
	meta.SetStatusCondition(&status.Conditions, metav1.Condition{
		Type:    models.ArtifactReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.ArtifactReasonPublicationPending,
		Message: "Artifact publication is pending.",
	})
	return status
}

func (s *artifactService) publishArtifactContent(
	ctx context.Context,
	artifact *models.Artifact,
	instance *models.ComputeInstance,
) (artifactContentMetadata, error) {
	exists, err := s.storageBackend.Exists(ctx, artifact.StorageKey)
	if err != nil {
		return artifactContentMetadata{}, err
	}
	if exists {
		return s.readStoredContentMetadata(ctx, artifact.StorageKey)
	}

	metadata, err := s.streamArtifactToStorage(ctx, artifact, instance)
	if errors.Is(err, storage.ErrAlreadyExists) {
		return s.readStoredContentMetadata(ctx, artifact.StorageKey)
	}
	return metadata, err
}

func (s *artifactService) artifactSourceInstance(ctx context.Context, run *models.Run) (*models.ComputeInstance, error) {
	if run.Status.ComputeInstanceID == nil {
		return nil, fmt.Errorf("run %s has no artifact source instance", run.ID)
	}
	instance, err := s.instancesStore.Get(ctx, *run.Status.ComputeInstanceID)
	if err != nil {
		return nil, err
	}
	if instance.Spec.SessionID != run.SessionID {
		return nil, apperrors.ArtifactSourceMismatch(instance.ID, run.ID)
	}
	return instance, nil
}

func (s *artifactService) streamArtifactToStorage(
	ctx context.Context,
	artifact *models.Artifact,
	instance *models.ComputeInstance,
) (artifactContentMetadata, error) {
	providerInstance, err := s.computeProviderOperationsService.Inspect(ctx, instance)
	if err != nil {
		return artifactContentMetadata{}, err
	}

	if providerInstance.State != compute.InstanceRunning {
		return artifactContentMetadata{}, apperrors.ArtifactSourceUnavailable(instance.ID)
	}

	hasher := sha256.New()
	pipeReader, pipeWriter := io.Pipe()
	multiWriter := io.MultiWriter(hasher, pipeWriter)

	errGroup, errGroupCtx := errgroup.WithContext(ctx)
	deRegisterPipeCancellation := context.AfterFunc(errGroupCtx, func() {
		_ = pipeReader.CloseWithError(errGroupCtx.Err())
		_ = pipeWriter.CloseWithError(errGroupCtx.Err())
	})
	defer deRegisterPipeCancellation()

	var sizeBytes int64
	errGroup.Go(func() error {
		n, downloadErr := s.computeProviderOperationsService.Download(
			errGroupCtx, instance, artifact.SourcePathInComputeInstance, multiWriter,
		)
		sizeBytes = n
		return errors.Join(downloadErr, pipeWriter.CloseWithError(downloadErr))
	})

	errGroup.Go(func() error {
		storageError := s.storageBackend.Put(errGroupCtx, artifact.StorageKey, pipeReader)
		return errors.Join(storageError, pipeReader.CloseWithError(storageError))
	})

	if err := errGroup.Wait(); err != nil {
		return artifactContentMetadata{}, err
	}

	return artifactContentMetadata{
		SizeBytes: sizeBytes,
		SHA256:    hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}

func (s *artifactService) readStoredContentMetadata(ctx context.Context, key string) (artifactContentMetadata, error) {
	content, err := s.storageBackend.Open(ctx, key)
	if err != nil {
		return artifactContentMetadata{}, err
	}

	hasher := sha256.New()
	size, readErr := io.Copy(hasher, content)
	if err := errors.Join(readErr, content.Close(), ctx.Err()); err != nil {
		return artifactContentMetadata{}, err
	}

	return artifactContentMetadata{
		SizeBytes: size,
		SHA256:    hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}

func (s *artifactService) recordPublishedArtifact(
	ctx context.Context,
	artifact *models.Artifact,
	metadata artifactContentMetadata,
) (*models.Artifact, error) {
	publishedAt := time.Now().UTC()
	artifact.Status.Phase = models.ArtifactAvailable
	artifact.Status.SizeBytes = &metadata.SizeBytes
	artifact.Status.SHA256 = metadata.SHA256
	artifact.Status.PublishedAt = &publishedAt
	meta.SetStatusCondition(&artifact.Status.Conditions, metav1.Condition{
		Type:    models.ArtifactReadyCondition,
		Status:  metav1.ConditionTrue,
		Reason:  models.ArtifactReasonContentPublished,
		Message: "Artifact content is retained and available for download.",
	})
	if err := s.artifactsStore.UpdateStatus(ctx, artifact.ID, artifact.Status); err != nil {
		return nil, err
	}

	return artifact, nil
}

func (s *artifactService) recordPublicationFailure(ctx context.Context, artifact *models.Artifact, cause error) error {
	artifact.Status.Phase = models.ArtifactFailed
	meta.SetStatusCondition(&artifact.Status.Conditions, metav1.Condition{
		Type:    models.ArtifactReadyCondition,
		Status:  metav1.ConditionFalse,
		Reason:  models.ArtifactReasonPublicationFailed,
		Message: "Artifact publication failed and can be retried.",
	})
	return errors.Join(cause, s.artifactsStore.UpdateStatus(ctx, artifact.ID, artifact.Status))
}

func artifactStorageKey(organisationID string, artifact *models.Artifact) string {
	return path.Join(organisationID, "artifacts", artifact.RunID, artifact.ID)
}
