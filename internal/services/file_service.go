package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/Stackdome/Axernel-Strands/apis/supervisor"
	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	filevalidator "github.com/Stackdome/Axernel-Strands/internal/validator/file"
	"github.com/Stackdome/Axernel-Strands/pkg/compute"
	"github.com/Stackdome/Axernel-Strands/pkg/storage"
	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

const maxConcurrentAttachmentUploads = 5

type UploadFileInput struct {
	Name      string
	MediaType string
	Content   io.Reader
}

type FileService interface {
	InternalPrepareRunAttachments(
		ctx context.Context,
		run *models.Run,
		instance *models.ComputeInstance,
	) ([]supervisor.PreparedAttachment, error)

	OpenContentForOrganisation(
		ctx context.Context,
		orgID string,
		fileID string,
	) (*models.File, io.ReadCloser, error)
	OpenContentForProject(
		ctx context.Context,
		projectID string,
		fileID string,
	) (*models.File, io.ReadCloser, error)

	UploadForOrganisation(ctx context.Context, orgID string, input UploadFileInput) (*models.File, error)
	UploadForProject(ctx context.Context, projectID string, input UploadFileInput) (*models.File, error)
	GetForOrganisation(ctx context.Context, orgID string, fileID string) (*models.File, error)
	GetForProject(ctx context.Context, projectID string, fileID string) (*models.File, error)
	ListForOrganisation(
		ctx context.Context,
		orgID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.File], error)
	ListForProject(
		ctx context.Context,
		projectID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.File], error)
}

type FileServiceSpec struct {
	ComputeProvider      ComputeProviderOperationsService
	StorageBackend       storage.StorageBackend
	MaxFileSizeBytes     int64
	FilesStore           stores.FileStore
	PermissionService    auth.PermissionService
	OrganisationResolver auth.OrganisationResolver
}

type fileService struct {
	computeProvider      ComputeProviderOperationsService
	storageBackend       storage.StorageBackend
	maxFileSizeBytes     int64
	filesStore           stores.FileStore
	permissions          auth.PermissionService
	organisationResolver auth.OrganisationResolver
}

func NewFileService(spec FileServiceSpec) FileService {
	return &fileService{
		computeProvider:      spec.ComputeProvider,
		storageBackend:       spec.StorageBackend,
		maxFileSizeBytes:     spec.MaxFileSizeBytes,
		filesStore:           spec.FilesStore,
		permissions:          spec.PermissionService,
		organisationResolver: spec.OrganisationResolver,
	}
}

func (s *fileService) UploadForOrganisation(
	ctx context.Context,
	orgID string,
	input UploadFileInput,
) (*models.File, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		auth.ResourceFiles,
		"",
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	return s.uploadFile(ctx, orgID, nil, input)
}

func (s *fileService) UploadForProject(
	ctx context.Context,
	projectID string,
	input UploadFileInput,
) (*models.File, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		auth.ResourceFiles,
		"",
		auth.ActionCreate,
	); err != nil {
		return nil, err
	}

	orgID, err := s.organisationResolver.OrganisationID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return s.uploadFile(ctx, orgID, &projectID, input)
}

func (s *fileService) GetForOrganisation(
	ctx context.Context,
	orgID string,
	fileID string,
) (*models.File, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	file, err := s.filesStore.Get(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if file.OrgID != orgID || file.ProjectID != nil {
		return nil, apperrors.NotFound("File not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		auth.ResourceFiles,
		file.ID,
		auth.ActionRead,
	); err != nil {
		return nil, err
	}

	return file, nil
}

func (s *fileService) GetForProject(
	ctx context.Context,
	projectID string,
	fileID string,
) (*models.File, error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}

	file, err := s.filesStore.Get(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if file.ProjectID == nil || *file.ProjectID != projectID {
		return nil, apperrors.NotFound("File not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		auth.ResourceFiles,
		file.ID,
		auth.ActionRead,
	); err != nil {
		return nil, err
	}

	return file, nil
}

func (s *fileService) ListForOrganisation(
	ctx context.Context,
	orgID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.File], error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	access, err := s.permissions.ListAccess(ctx, auth.OrganisationScope(orgID), auth.ResourceFiles)
	if err != nil {
		return nil, err
	}

	return s.filesStore.List(ctx, orgID, nil, access, params)
}

func (s *fileService) ListForProject(
	ctx context.Context,
	projectID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.File], error) {
	if strings.TrimSpace(projectID) == "" {
		return nil, apperrors.InvalidRequest("Project ID is required.")
	}

	access, err := s.permissions.ListAccess(ctx, auth.ProjectScope(projectID), auth.ResourceFiles)
	if err != nil {
		return nil, err
	}

	orgID, err := s.organisationResolver.OrganisationID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return s.filesStore.List(ctx, orgID, &projectID, access, params)
}

func (s *fileService) OpenContentForOrganisation(
	ctx context.Context,
	orgID string,
	fileID string,
) (*models.File, io.ReadCloser, error) {
	file, err := s.GetForOrganisation(ctx, orgID, fileID)
	if err != nil {
		return nil, nil, err
	}

	return s.openFileContent(ctx, file)
}

func (s *fileService) OpenContentForProject(
	ctx context.Context,
	projectID string,
	fileID string,
) (*models.File, io.ReadCloser, error) {
	file, err := s.GetForProject(ctx, projectID, fileID)
	if err != nil {
		return nil, nil, err
	}

	return s.openFileContent(ctx, file)
}

func (s *fileService) InternalPrepareRunAttachments(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
) ([]supervisor.PreparedAttachment, error) {
	prepared := make([]supervisor.PreparedAttachment, len(run.Spec.Input.Attachments))
	group, uploadCtx := errgroup.WithContext(ctx)
	group.SetLimit(maxConcurrentAttachmentUploads)

	for index, attachment := range run.Spec.Input.Attachments {
		group.Go(func() error {
			result, err := s.prepareRunAttachment(uploadCtx, run.ID, instance, attachment)
			if err != nil {
				return fmt.Errorf("prepare attachment %q for run %s: %w", attachment.Name, run.ID, err)
			}
			prepared[index] = result
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return prepared, nil
}

func (s *fileService) prepareRunAttachment(
	ctx context.Context,
	runID string,
	instance *models.ComputeInstance,
	attachment models.RunAttachment,
) (supervisor.PreparedAttachment, error) {
	file, err := s.filesStore.Get(ctx, attachment.FileID)
	if err != nil {
		return supervisor.PreparedAttachment{}, err
	}

	destination := path.Join(
		models.ComputeInstanceAttachmentsDirectory,
		runID,
		file.ID,
		attachment.Name,
	)
	if err := s.uploadAttachmentFile(ctx, instance, file.StorageKey, destination); err != nil {
		return supervisor.PreparedAttachment{}, err
	}

	prepared := supervisor.PreparedAttachment{
		Name:      attachment.Name,
		Path:      destination,
		MediaType: attachment.MediaType,
		SizeBytes: &file.SizeBytes,
		Sha256:    &file.SHA256,
	}
	if attachment.Description != "" {
		prepared.Description = &attachment.Description
	}
	return prepared, nil
}

func (s *fileService) uploadAttachmentFile(
	ctx context.Context,
	instance *models.ComputeInstance,
	storageKey string,
	destination string,
) (uploadErr error) {
	content, err := s.storageBackend.Open(ctx, storageKey)
	if err != nil {
		return err
	}
	defer func() {
		uploadErr = errors.Join(uploadErr, content.Close())
	}()

	return s.computeProvider.Upload(ctx, instance, compute.UploadFile{
		DestinationPath: destination,
		Mode:            0644,
		DirectoryMode:   0755,
		Content:         content,
	})
}

func (s *fileService) openFileContent(
	ctx context.Context,
	file *models.File,
) (*models.File, io.ReadCloser, error) {
	content, err := s.storageBackend.Open(ctx, file.StorageKey)
	if err != nil {
		return nil, nil, fmt.Errorf("open file content: %w", err)
	}

	return file, content, nil
}

func (s *fileService) uploadFile(
	ctx context.Context,
	orgID string,
	projectID *string,
	input UploadFileInput,
) (*models.File, error) {
	if err := validateUploadFileInput(input); err != nil {
		return nil, err
	}

	file := &models.File{
		ID:        uuid.NewString(),
		OrgID:     orgID,
		ProjectID: projectID,
		Name:      input.Name,
		MediaType: input.MediaType,
	}
	file.StorageKey = models.FileStorageKey(orgID, file.ID)

	if err := s.storeFileContent(ctx, file, input.Content); err != nil {
		return nil, err
	}

	return s.createUploadedFileRecord(ctx, file)
}

func (s *fileService) storeFileContent(
	ctx context.Context,
	file *models.File,
	content io.Reader,
) error {
	sizeLimitedContent := &io.LimitedReader{
		R: content,
		N: s.maxFileSizeBytes + 1,
	}
	digest := sha256.New()

	err := s.storageBackend.Put(
		ctx,
		file.StorageKey,
		io.TeeReader(sizeLimitedContent, digest),
	)
	if err != nil {
		return fmt.Errorf("store file content: %w", err)
	}

	sizeBytes := s.maxFileSizeBytes + 1 - sizeLimitedContent.N
	if sizeBytes > s.maxFileSizeBytes {
		cleanupErr := s.storageBackend.Delete(ctx, file.StorageKey)
		return errors.Join(apperrors.FileTooLarge(s.maxFileSizeBytes), cleanupErr)
	}

	file.SizeBytes = sizeBytes
	file.SHA256 = hex.EncodeToString(digest.Sum(nil))
	return nil
}

func (s *fileService) createUploadedFileRecord(
	ctx context.Context,
	file *models.File,
) (*models.File, error) {
	created, createErr := s.filesStore.Create(ctx, file)
	if createErr == nil {
		return created, nil
	}

	if apperrors.IsCode(createErr, apperrors.CodeReferencedResourceMissing) {
		cleanupErr := s.storageBackend.Delete(ctx, file.StorageKey)
		return nil, errors.Join(createErr, cleanupErr)
	}

	saved, lookupErr := s.filesStore.Get(ctx, file.ID)
	if lookupErr == nil && saved.StorageKey == file.StorageKey {
		return saved, nil
	}

	if lookupErr != nil && !apperrors.IsNotFound(lookupErr) {
		return nil, errors.Join(createErr, lookupErr)
	}

	return nil, createErr
}

func validateUploadFileInput(input UploadFileInput) error {
	if err := filevalidator.ValidateName(input.Name); err != nil {
		return err
	}
	if err := filevalidator.ValidateMediaType(input.MediaType); err != nil {
		return err
	}
	if input.Content == nil {
		return apperrors.InvalidRequest("File content is required.")
	}
	return nil
}
