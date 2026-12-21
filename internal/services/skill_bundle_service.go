package services

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	supervisor "github.com/axernel-labs/axernel/apis/supervisor"
	"github.com/axernel-labs/axernel/internal/auth"

	apperrors "github.com/axernel-labs/axernel/internal/errors"
	"github.com/axernel-labs/axernel/internal/models"
	"github.com/axernel-labs/axernel/internal/stores"
	"github.com/axernel-labs/axernel/internal/validator"
	"github.com/axernel-labs/axernel/pkg/compute"
	"github.com/axernel-labs/axernel/pkg/storage"
	"golang.org/x/sync/errgroup"
)

const maxConcurrentSkillPreparations = 5

type CreateSkillBundleInput struct {
	Name        string
	Description string
	Source      validator.SkillBundleSourceInput
}

type UpdateSkillBundleInput struct {
	Description string
	Source      validator.SkillBundleSourceInput
}

type SkillBundleService interface {
	InternalPrepareSupervisorSkills(
		ctx context.Context,
		instance *models.ComputeInstance,
		selections []models.AgentSkillBundle,
	) ([]supervisor.SkillSource, error)
	Update(
		ctx context.Context,
		orgID string,
		bundleID string,
		input UpdateSkillBundleInput,
	) (*models.SkillBundle, error)
	Get(ctx context.Context, orgID string, bundleID string) (*models.SkillBundle, error)
	List(
		ctx context.Context,
		orgID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.SkillBundle], error)
	ListVersions(
		ctx context.Context,
		orgID string,
		bundleID string,
		params stores.ListParams,
	) (*stores.PaginatedResult[models.SkillBundleVersion], error)
	Create(ctx context.Context, orgID string, input CreateSkillBundleInput) (*models.SkillBundle, error)
}

type SkillBundleServiceSpec struct {
	FilesStore        stores.FileStore
	StorageBackend    storage.StorageBackend
	ComputeProvider   ComputeProviderOperationsService
	BundlesStore      stores.SkillBundleStore
	VersionsStore     stores.SkillBundleVersionStore
	FileService       FileService
	PermissionService auth.PermissionService
	Validator         validator.SkillBundleValidator
	AtomicExecutor    stores.AtomicExecutor
}

type skillBundleService struct {
	filesStore      stores.FileStore
	storageBackend  storage.StorageBackend
	computeProvider ComputeProviderOperationsService
	bundlesStore    stores.SkillBundleStore
	versionsStore   stores.SkillBundleVersionStore
	files           FileService
	permissions     auth.PermissionService
	validator       validator.SkillBundleValidator
	atomicExecutor  stores.AtomicExecutor
}

func NewSkillBundleService(spec SkillBundleServiceSpec) SkillBundleService {
	return &skillBundleService{
		filesStore:      spec.FilesStore,
		storageBackend:  spec.StorageBackend,
		computeProvider: spec.ComputeProvider,
		bundlesStore:    spec.BundlesStore,
		versionsStore:   spec.VersionsStore,
		files:           spec.FileService,
		permissions:     spec.PermissionService,
		validator:       spec.Validator,
		atomicExecutor:  spec.AtomicExecutor,
	}
}

func (s *skillBundleService) Create(
	ctx context.Context,
	orgID string,
	input CreateSkillBundleInput,
) (*models.SkillBundle, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(orgID),
		"",
		auth.SkillBundleCreate,
	); err != nil {
		return nil, err
	}

	if err := s.validator.ValidateName(input.Name); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateSource(ctx, orgID, input.Source); err != nil {
		return nil, err
	}

	source, err := s.prepareSource(ctx, orgID, input.Source)
	if err != nil {
		return nil, err
	}

	return s.createBundleWithInitialVersion(ctx, orgID, input, source)
}

func (s *skillBundleService) Get(
	ctx context.Context,
	orgID string,
	bundleID string,
) (*models.SkillBundle, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	bundle, err := s.bundlesStore.Get(ctx, bundleID)
	if err != nil {
		return nil, err
	}
	if bundle.OrgID != orgID {
		return nil, apperrors.NotFound("Skill bundle not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(bundle.OrgID),
		bundle.ID,
		auth.SkillBundleRead,
	); err != nil {
		return nil, err
	}

	return bundle, nil
}

func (s *skillBundleService) List(
	ctx context.Context,
	orgID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.SkillBundle], error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	access, err := s.permissions.ListAccess(
		ctx,
		auth.OrganisationScope(orgID),
		auth.ResourceSkillBundles,
	)
	if err != nil {
		return nil, err
	}

	return s.bundlesStore.List(ctx, orgID, access, params)
}

func (s *skillBundleService) ListVersions(
	ctx context.Context,
	orgID string,
	bundleID string,
	params stores.ListParams,
) (*stores.PaginatedResult[models.SkillBundleVersion], error) {
	bundle, err := s.Get(ctx, orgID, bundleID)
	if err != nil {
		return nil, err
	}

	return s.versionsStore.ListForBundle(ctx, bundle.ID, params)
}

func (s *skillBundleService) Update(
	ctx context.Context,
	orgID string,
	bundleID string,
	input UpdateSkillBundleInput,
) (*models.SkillBundle, error) {
	if strings.TrimSpace(orgID) == "" {
		return nil, apperrors.InvalidRequest("Organisation ID is required.")
	}

	bundle, err := s.bundlesStore.Get(ctx, bundleID)
	if err != nil {
		return nil, err
	}
	if bundle.OrgID != orgID {
		return nil, apperrors.NotFound("Skill bundle not found.")
	}

	if err := s.permissions.Check(
		ctx,
		auth.OrganisationScope(bundle.OrgID),
		bundle.ID,
		auth.SkillBundleWrite,
	); err != nil {
		return nil, err
	}

	if err := s.validator.ValidateSource(ctx, orgID, input.Source); err != nil {
		return nil, err
	}

	source, err := s.prepareSource(ctx, orgID, input.Source)
	if err != nil {
		return nil, err
	}

	return s.updateBundleWithNewVersion(ctx, bundle.ID, input, source)
}

func (s *skillBundleService) InternalPrepareSupervisorSkills(
	ctx context.Context,
	instance *models.ComputeInstance,
	selections []models.AgentSkillBundle,
) ([]supervisor.SkillSource, error) {
	sources := make([]supervisor.SkillSource, len(selections))
	group, preparationCtx := errgroup.WithContext(ctx)
	group.SetLimit(maxConcurrentSkillPreparations)

	for index, selection := range selections {
		group.Go(func() error {
			source, err := s.prepareSupervisorSkill(preparationCtx, instance, selection.BundleVersionID)
			if err != nil {
				return fmt.Errorf(
					"prepare skill bundle %q version %d: %w",
					selection.BundleName,
					selection.Version,
					err,
				)
			}
			sources[index] = source
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}

	return sources, nil
}

func (s *skillBundleService) prepareSupervisorSkill(
	ctx context.Context,
	instance *models.ComputeInstance,
	versionID string,
) (supervisor.SkillSource, error) {
	version, err := s.versionsStore.Get(ctx, versionID)
	if err != nil {
		return supervisor.SkillSource{}, err
	}

	switch version.Source.Type {
	case models.SkillBundleSourceGitHub:
		return supervisorGitSource(*version.Source.GitHub), nil
	case models.SkillBundleSourceInline:
		return s.uploadInlineSkill(ctx, instance, versionID, version.Source.Inline.Content)
	case models.SkillBundleSourceArchive:
		return s.uploadSkillArchive(ctx, instance, versionID, version.Source.Archive.FileID)
	default:
		return supervisor.SkillSource{}, fmt.Errorf("unsupported skill bundle source %q", version.Source.Type)
	}
}

func (s *skillBundleService) uploadInlineSkill(
	ctx context.Context,
	instance *models.ComputeInstance,
	versionID string,
	content string,
) (supervisor.SkillSource, error) {
	archive, err := createInlineSkillArchive(content)
	if err != nil {
		return supervisor.SkillSource{}, err
	}

	destination := path.Join(models.ComputeInstanceSkillBundlesDirectory, versionID+".zip")
	if err := s.computeProvider.Upload(ctx, instance, compute.UploadFile{
		DestinationPath: destination,
		Mode:            0600,
		Content:         bytes.NewReader(archive),
	}); err != nil {
		return supervisor.SkillSource{}, err
	}

	checksum := fmt.Sprintf("%x", sha256.Sum256(archive))
	return supervisor.ArchiveSkillSourceAsSkillSource(
		&supervisor.ArchiveSkillSource{
			Archive: supervisor.SkillArchive{Path: destination, Sha256: &checksum},
		},
	), nil
}

func (s *skillBundleService) uploadSkillArchive(
	ctx context.Context,
	instance *models.ComputeInstance,
	versionID string,
	fileID string,
) (supervisor.SkillSource, error) {
	file, err := s.filesStore.Get(ctx, fileID)
	if err != nil {
		return supervisor.SkillSource{}, err
	}

	destination, err := skillArchivePath(versionID, file.Name)
	if err != nil {
		return supervisor.SkillSource{}, err
	}
	if err := s.copySkillArchiveToInstance(ctx, instance, file.StorageKey, destination); err != nil {
		return supervisor.SkillSource{}, err
	}

	return supervisor.ArchiveSkillSourceAsSkillSource(
		&supervisor.ArchiveSkillSource{
			Archive: supervisor.SkillArchive{
				Path:   destination,
				Sha256: &file.SHA256,
			},
		},
	), nil
}

func (s *skillBundleService) copySkillArchiveToInstance(
	ctx context.Context,
	instance *models.ComputeInstance,
	storageKey string,
	destination string,
) (copyErr error) {
	content, err := s.storageBackend.Open(ctx, storageKey)
	if err != nil {
		return err
	}
	defer func() {
		copyErr = errors.Join(copyErr, content.Close())
	}()

	return s.computeProvider.Upload(ctx, instance, compute.UploadFile{
		DestinationPath: destination,
		Mode:            0600,
		Content:         content,
	})
}

func (s *skillBundleService) updateBundleWithNewVersion(
	ctx context.Context,
	bundleID string,
	input UpdateSkillBundleInput,
	source models.SkillBundleSource,
) (*models.SkillBundle, error) {
	var updated *models.SkillBundle

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		bundle, err := s.bundlesStore.GetForUpdate(txCtx, bundleID)
		if err != nil {
			return err
		}
		if bundle.CurrentVersion == nil {
			return fmt.Errorf("skill bundle %s has no current version", bundle.ID)
		}

		version, err := s.versionsStore.Create(txCtx, &models.SkillBundleVersion{
			SkillBundleID: bundle.ID,
			Version:       bundle.CurrentVersion.Version + 1,
			Source:        source,
		})
		if err != nil {
			return err
		}

		bundle.Description = input.Description
		bundle.CurrentVersionID = &version.ID

		if err := s.bundlesStore.Update(txCtx, bundle); err != nil {
			return err
		}

		updated, err = s.bundlesStore.Get(txCtx, bundle.ID)
		return err
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *skillBundleService) createBundleWithInitialVersion(
	ctx context.Context,
	orgID string,
	input CreateSkillBundleInput,
	source models.SkillBundleSource,
) (*models.SkillBundle, error) {
	var created *models.SkillBundle

	err := s.atomicExecutor.WithTransaction(ctx, func(txCtx context.Context) error {
		bundle, err := s.bundlesStore.Create(txCtx, &models.SkillBundle{
			OrgID:       orgID,
			Name:        input.Name,
			Description: input.Description,
		})
		if err != nil {
			return err
		}

		version, err := s.versionsStore.Create(txCtx, &models.SkillBundleVersion{
			SkillBundleID: bundle.ID,
			Version:       1,
			Source:        source,
		})
		if err != nil {
			return err
		}

		if err := s.bundlesStore.SetCurrentVersion(
			txCtx,
			bundle.ID,
			version.ID,
		); err != nil {
			return err
		}

		created, err = s.bundlesStore.Get(txCtx, bundle.ID)
		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *skillBundleService) prepareSource(
	ctx context.Context,
	orgID string,
	input validator.SkillBundleSourceInput,
) (models.SkillBundleSource, error) {
	switch input.Type {
	case models.SkillBundleSourceInline:
		return models.SkillBundleSource{
			Type:   models.SkillBundleSourceInline,
			Inline: &models.InlineSkillSource{Content: input.Inline.Content},
		}, nil
	case models.SkillBundleSourceArchive:
		return s.prepareArchiveSource(ctx, orgID, *input.Archive)
	case models.SkillBundleSourceGitHub:
		source := *input.GitHub
		return models.SkillBundleSource{
			Type:   models.SkillBundleSourceGitHub,
			GitHub: &source,
		}, nil
	default:
		return models.SkillBundleSource{}, apperrors.InvalidRequest("Skill bundle source type is unsupported.")
	}
}

func (s *skillBundleService) prepareArchiveSource(
	ctx context.Context,
	orgID string,
	input models.ArchiveSkillSource,
) (models.SkillBundleSource, error) {
	file, err := s.files.GetForOrganisation(ctx, orgID, input.FileID)
	if err != nil {
		return models.SkillBundleSource{}, err
	}

	return models.SkillBundleSource{
		Type:    models.SkillBundleSourceArchive,
		Archive: &models.ArchiveSkillSource{FileID: file.ID},
	}, nil
}

func createInlineSkillArchive(content string) ([]byte, error) {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)

	file, err := archive.Create("SKILL.md")
	if err != nil {
		return nil, fmt.Errorf("create inline skill archive entry: %w", err)
	}
	if _, err := io.WriteString(file, content); err != nil {
		return nil, fmt.Errorf("write inline skill content: %w", err)
	}
	if err := archive.Close(); err != nil {
		return nil, fmt.Errorf("finish inline skill archive: %w", err)
	}

	return buffer.Bytes(), nil
}

func skillArchivePath(versionID string, fileName string) (string, error) {
	name := strings.ToLower(fileName)

	switch {
	case strings.HasSuffix(name, ".zip"):
		return path.Join(models.ComputeInstanceSkillBundlesDirectory, versionID+".zip"), nil
	case strings.HasSuffix(name, ".tar.gz"), strings.HasSuffix(name, ".tgz"):
		return path.Join(models.ComputeInstanceSkillBundlesDirectory, versionID+".tar.gz"), nil
	default:
		return "", fmt.Errorf("unsupported skill archive filename %q", fileName)
	}
}

func supervisorGitSource(source models.GitHubSkillSource) supervisor.SkillSource {
	git := supervisor.GitSkillSource{
		Url: source.URL,
		Ref: source.Ref,
	}
	if source.Path != "" {
		git.Path = &source.Path
	}

	return supervisor.RepositorySkillSourceAsSkillSource(
		&supervisor.RepositorySkillSource{Git: git},
	)
}
