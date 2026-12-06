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
	"github.com/Stackdome/Axernel-Strands/internal/validator"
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

type AttachmentInput = validator.AttachmentInput

type FileService interface {
	ResolveAttachmentsForProject(
		ctx context.Context,
		projectID string,
		attachments []AttachmentInput,
	) ([]models.Attachment, error)
	InternalPrepareRunAttachments(
		ctx context.Context,
		run *models.Run,
		instance *models.ComputeInstance,
	) ([]supervisor.PreparedAttachment, error)
	InternalUploadSessionAttachments(
		ctx context.Context,
		session *models.Session,
		instance *models.ComputeInstance,
	) ([]supervisor.PreparedAttachment, error)
	InternalDescribeSessionAttachments(
		ctx context.Context,
		session *models.Session,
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
		"",
		auth.FileCreate,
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
		"",
		auth.FileCreate,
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
		file.ID,
		auth.FileRead,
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
		file.ID,
		auth.FileRead,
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

func (s *fileService) ResolveAttachmentsForProject(
	ctx context.Context,
	projectID string,
	attachments []AttachmentInput,
) ([]models.Attachment, error) {
	if len(attachments) == 0 {
		return []models.Attachment{}, nil
	}
	organisationID, err := s.organisationResolver.OrganisationID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	resolved := make([]models.Attachment, 0, len(attachments))
	for _, attachment := range attachments {
		file, err := s.filesStore.Get(ctx, attachment.FileID)
		if err != nil {
			return nil, err
		}
		if err := s.checkAttachmentFileAccess(ctx, projectID, organisationID, file); err != nil {
			return nil, err
		}
		resolved = append(resolved, models.Attachment{
			FileID:      file.ID,
			Name:        file.Name,
			MediaType:   file.MediaType,
			Description: attachment.Description,
		})
	}
	return resolved, nil
}

func (s *fileService) checkAttachmentFileAccess(
	ctx context.Context,
	projectID string,
	organisationID string,
	file *models.File,
) error {
	if file.OrgID != organisationID {
		return apperrors.NotFound("Attachment file not found.")
	}

	if file.ProjectID == nil {
		return s.permissions.Check(
			ctx,
			auth.OrganisationScope(organisationID),
			file.ID,
			auth.FileRead,
		)
	}

	if *file.ProjectID != projectID {
		return apperrors.NotFound("Attachment file not found.")
	}

	return s.permissions.Check(
		ctx,
		auth.ProjectScope(projectID),
		file.ID,
		auth.FileRead,
	)
}

func (s *fileService) InternalPrepareRunAttachments(
	ctx context.Context,
	run *models.Run,
	instance *models.ComputeInstance,
) ([]supervisor.PreparedAttachment, error) {
	directory := path.Join(models.ComputeInstanceAttachmentsDirectory, run.ID)
	return s.uploadAttachments(ctx, instance, directory, run.Spec.Input.Attachments)
}

func (s *fileService) InternalUploadSessionAttachments(
	ctx context.Context,
	session *models.Session,
	instance *models.ComputeInstance,
) ([]supervisor.PreparedAttachment, error) {
	return s.uploadAttachments(ctx, instance, models.ComputeInstanceSessionAttachmentsDirectory, session.Attachments)
}

func (s *fileService) InternalDescribeSessionAttachments(
	ctx context.Context,
	session *models.Session,
) ([]supervisor.PreparedAttachment, error) {
	described := make([]supervisor.PreparedAttachment, 0, len(session.Attachments))
	for _, attachment := range session.Attachments {
		file, err := s.filesStore.Get(ctx, attachment.FileID)
		if err != nil {
			return nil, err
		}
		described = append(described, preparedAttachment(file, attachment, models.ComputeInstanceSessionAttachmentsDirectory))
	}
	return described, nil
}

func (s *fileService) uploadAttachments(
	ctx context.Context,
	instance *models.ComputeInstance,
	directory string,
	attachments []models.Attachment,
) ([]supervisor.PreparedAttachment, error) {
	prepared := make([]supervisor.PreparedAttachment, len(attachments))
	group, uploadCtx := errgroup.WithContext(ctx)
	group.SetLimit(maxConcurrentAttachmentUploads)

	for index, attachment := range attachments {
		group.Go(func() error {
			result, err := s.uploadAttachment(uploadCtx, instance, directory, attachment)
			if err != nil {
				return fmt.Errorf("upload attachment %q to %s: %w", attachment.Name, directory, err)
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

func (s *fileService) uploadAttachment(
	ctx context.Context,
	instance *models.ComputeInstance,
	directory string,
	attachment models.Attachment,
) (supervisor.PreparedAttachment, error) {
	file, err := s.filesStore.Get(ctx, attachment.FileID)
	if err != nil {
		return supervisor.PreparedAttachment{}, err
	}

	prepared := preparedAttachment(file, attachment, directory)
	if err := s.uploadAttachmentFile(ctx, instance, file.StorageKey, prepared.Path); err != nil {
		return supervisor.PreparedAttachment{}, err
	}
	return prepared, nil
}

func preparedAttachment(file *models.File, attachment models.Attachment, directory string) supervisor.PreparedAttachment {
	prepared := supervisor.PreparedAttachment{
		Name:      attachment.Name,
		Path:      path.Join(directory, file.ID, attachment.Name),
		MediaType: attachment.MediaType,
		SizeBytes: &file.SizeBytes,
		Sha256:    &file.SHA256,
	}
	if attachment.Description != "" {
		prepared.Description = &attachment.Description
	}
	return prepared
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
