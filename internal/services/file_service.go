package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"
	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	filevalidator "github.com/Stackdome/Axernel-Strands/internal/validator/file"
	"github.com/Stackdome/Axernel-Strands/pkg/storage"
	"github.com/google/uuid"
)

type UploadFileInput struct {
	Name      string
	MediaType string
	Content   io.Reader
}

type FileService interface {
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
	StorageBackend       storage.StorageBackend
	MaxFileSizeBytes     int64
	FilesStore           stores.FileStore
	PermissionService    auth.PermissionService
	OrganisationResolver auth.OrganisationResolver
}

type fileService struct {
	storageBackend       storage.StorageBackend
	maxFileSizeBytes     int64
	filesStore           stores.FileStore
	permissions          auth.PermissionService
	organisationResolver auth.OrganisationResolver
}

func NewFileService(spec FileServiceSpec) FileService {
	return &fileService{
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
