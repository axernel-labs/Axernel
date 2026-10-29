package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"path"
	"time"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/Stackdome/Axernel-Strands/pkg/storage"
	"golang.org/x/sync/errgroup"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type PublishArtifactInput struct {
	RunID                       string
	ComputeInstanceID           string
	Name                        string
	SourcePathInComputeInstance string
	MediaType                   string
}

type artifactContentMetadata struct {
	SizeBytes int64
	SHA256    string
}

type ArtifactService interface {
	Get(ctx context.Context, projectID string, artifactID string) (*models.Artifact, error)
	OpenContent(ctx context.Context, projectID string, artifactID string) (*models.Artifact, io.ReadCloser, error)
	InternalPublish(ctx context.Context, input PublishArtifactInput) (*models.Artifact, error)
}

type ArtifactServiceSpec struct {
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
		auth.ResourceArtifacts,
		artifact.ID,
		auth.ActionRead,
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

func (s *artifactService) InternalPublish(ctx context.Context, input PublishArtifactInput) (*models.Artifact, error) {
	artifact, err := s.getOrCreatePendingArtifact(ctx, input)
	if err != nil {
		return nil, err
	}
	if meta.IsStatusConditionTrue(artifact.Status.Conditions, models.ArtifactReadyCondition) {
		return artifact, nil
	}

	metadata, err := s.publishArtifactContent(ctx, artifact, input.ComputeInstanceID)
	if err != nil {
		return nil, s.recordPublicationFailure(ctx, artifact, err)
	}

	return s.recordPublishedArtifact(ctx, artifact, metadata)
}

func (s *artifactService) getOrCreatePendingArtifact(
	ctx context.Context,
	input PublishArtifactInput,
) (*models.Artifact, error) {
	var artifact *models.Artifact
	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		existing, err := s.artifactsStore.GetByRunAndName(txCtx, input.RunID, input.Name)
		switch {
		case err == nil:
			artifact = existing
			return nil
		case !apperrors.IsNotFound(err):
			return err
		}

		organisationID, err := s.artifactOrganisationID(txCtx, input.RunID)
		if err != nil {
			return err
		}
		artifact, err = s.artifactsStore.Create(txCtx, &models.Artifact{
			RunID:                       input.RunID,
			Name:                        input.Name,
			SourcePathInComputeInstance: input.SourcePathInComputeInstance,
			MediaType:                   input.MediaType,
			Status:                      pendingArtifactStatus(),
		})
		if err != nil {
			return err
		}

		artifact.StorageKey = artifactStorageKey(organisationID, artifact)
		return s.artifactsStore.SetStorageKey(txCtx, artifact.ID, artifact.StorageKey)
	})
	if err != nil {
		return nil, err
	}

	return artifact, nil
}

func (s *artifactService) artifactOrganisationID(ctx context.Context, runID string) (string, error) {
	run, err := s.runsStore.Get(ctx, runID)
	if err != nil {
		return "", err
	}
	session, err := s.sessionsStore.Get(ctx, run.SessionID)
	if err != nil {
		return "", err
	}

	return s.organisationResolver.OrganisationID(ctx, session.ProjectID)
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
	instanceID string,
) (artifactContentMetadata, error) {
	exists, err := s.storageBackend.Exists(ctx, artifact.StorageKey)
	if err != nil {
		return artifactContentMetadata{}, err
	}
	if exists {
		return s.readStoredContentMetadata(ctx, artifact.StorageKey)
	}

	instance, err := s.artifactSourceInstance(ctx, artifact.RunID, instanceID)
	if err != nil {
		return artifactContentMetadata{}, err
	}

	metadata, err := s.streamArtifactToStorage(ctx, artifact, instance)
	if errors.Is(err, storage.ErrAlreadyExists) {
		return s.readStoredContentMetadata(ctx, artifact.StorageKey)
	}
	return metadata, err
}

func (s *artifactService) artifactSourceInstance(
	ctx context.Context,
	runID string,
	instanceID string,
) (*models.ComputeInstance, error) {
	run, err := s.runsStore.Get(ctx, runID)
	if err != nil {
		return nil, err
	}
	instance, err := s.instancesStore.Get(ctx, instanceID)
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
