package services

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/Stackdome/Axernel-Strands/internal/auth"

	apperrors "github.com/Stackdome/Axernel-Strands/internal/errors"
	"github.com/Stackdome/Axernel-Strands/internal/models"
	"github.com/Stackdome/Axernel-Strands/internal/stores"
	"github.com/Stackdome/Axernel-Strands/internal/validator"
)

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
	Create(ctx context.Context, orgID string, input CreateSkillBundleInput) (*models.SkillBundle, error)
}

type SkillBundleServiceSpec struct {
	BundlesStore      stores.SkillBundleStore
	VersionsStore     stores.SkillBundleVersionStore
	FileService       FileService
	PermissionService auth.PermissionService
	Validator         validator.SkillBundleValidator
	AtomicExecutor    stores.AtomicExecutor
}

type skillBundleService struct {
	bundlesStore   stores.SkillBundleStore
	versionsStore  stores.SkillBundleVersionStore
	files          FileService
	permissions    auth.PermissionService
	validator      validator.SkillBundleValidator
	atomicExecutor stores.AtomicExecutor
}

func NewSkillBundleService(spec SkillBundleServiceSpec) SkillBundleService {
	return &skillBundleService{
		bundlesStore:   spec.BundlesStore,
		versionsStore:  spec.VersionsStore,
		files:          spec.FileService,
		permissions:    spec.PermissionService,
		validator:      spec.Validator,
		atomicExecutor: spec.AtomicExecutor,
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
		auth.ResourceSkillBundles,
		"",
		auth.ActionCreate,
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
		auth.ResourceSkillBundles,
		bundle.ID,
		auth.ActionRead,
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
		auth.ResourceSkillBundles,
		bundle.ID,
		auth.ActionWrite,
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
		return s.prepareInlineSource(ctx, orgID, *input.Inline)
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

func (s *skillBundleService) prepareInlineSource(
	ctx context.Context,
	orgID string,
	input validator.InlineSkillSourceInput,
) (models.SkillBundleSource, error) {
	archive, err := createInlineSkillArchive(input.Content)
	if err != nil {
		return models.SkillBundleSource{}, err
	}

	file, err := s.files.UploadForOrganisation(ctx, orgID, UploadFileInput{
		Name:      "skill.zip",
		MediaType: "application/zip",
		Content:   bytes.NewReader(archive),
	})
	if err != nil {
		return models.SkillBundleSource{}, err
	}

	return models.SkillBundleSource{
		Type:   models.SkillBundleSourceInline,
		Inline: &models.InlineSkillSource{FileID: file.ID},
	}, nil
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
